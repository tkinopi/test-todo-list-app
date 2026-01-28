# Web フロントエンド クリーンアーキテクチャ & DDD スキル

このスキルは、Next.js App Routerを使用したフロントエンドをクリーンアーキテクチャとDDDの原則に従って設計・実装するためのガイドラインを提供します。

## 基本原則

### 1. Server Components優先
- **page.tsx は全て Server Components** として実装
- クライアント側の状態管理が必要な場合のみ Client Components を使用
- データフェッチングは全てサーバー側で実行

### 2. Server Actions によるバックエンド通信
- **gRPC 呼び出しは全て `actions/` ディレクトリ経由**
- page.tsx 内で直接 gRPC クライアントを呼び出さない
- Server Actions でビジネスロジックをカプセル化

### 3. React の原則遵守
- コンポーネントの単一責任
- Props による明示的なデータフロー
- 適切なコンポーネント分割

## ディレクトリ構造

```
web/
├── app/                              # Next.js App Router
│   ├── layout.tsx                    # ルートレイアウト
│   ├── page.tsx                      # ホームページ（Server Component）
│   ├── error.tsx                     # エラーバウンダリ
│   ├── loading.tsx                   # ローディング UI
│   ├── not-found.tsx                 # 404 ページ
│   │
│   ├── todos/                        # Todo機能
│   │   ├── page.tsx                  # 一覧ページ（Server Component）
│   │   ├── [id]/
│   │   │   └── page.tsx              # 詳細ページ（Server Component）
│   │   └── _components/              # このルート専用コンポーネント
│   │       ├── todo-list.tsx
│   │       └── todo-form.tsx
│   │
│   └── api/                          # API Routes（外部連携用、内部通信には使用しない）
│       └── webhooks/
│           └── route.ts
│
├── actions/                          # Server Actions（gRPC呼び出しの唯一の入り口）
│   ├── todo/
│   │   ├── index.ts                  # エクスポート用
│   │   ├── list-todos.ts
│   │   ├── create-todo.ts
│   │   ├── update-todo.ts
│   │   └── delete-todo.ts
│   └── shared/
│       └── action-result.ts          # 共通の戻り値型
│
├── domain/                           # ドメイン層
│   ├── models/                       # ドメインモデル（型定義）
│   │   └── todo.ts
│   ├── value-objects/                # 値オブジェクト
│   │   ├── todo-id.ts
│   │   └── todo-title.ts
│   └── errors/                       # ドメインエラー
│       └── index.ts
│
├── infrastructure/                   # インフラストラクチャ層
│   ├── grpc/                         # gRPC クライアント
│   │   ├── client.ts                 # クライアント生成
│   │   └── interceptors/
│   │       └── tenant.ts
│   └── mappers/                      # Proto <-> Domain マッパー
│       └── todo-mapper.ts
│
├── components/                       # 共有UIコンポーネント
│   ├── ui/                           # 基本UIパーツ
│   │   ├── button.tsx
│   │   ├── input.tsx
│   │   ├── card.tsx
│   │   └── index.ts
│   ├── forms/                        # フォーム関連
│   │   ├── form-field.tsx
│   │   └── submit-button.tsx
│   └── feedback/                     # フィードバック系
│       ├── error-message.tsx
│       ├── loading-spinner.tsx
│       └── toast.tsx
│
├── hooks/                            # カスタムフック（Client Components用）
│   ├── use-optimistic-action.ts
│   └── use-form-state.ts
│
├── lib/                              # ユーティリティ
│   ├── utils.ts                      # 汎用ユーティリティ
│   └── constants.ts                  # 定数
│
├── types/                            # 型定義
│   └── index.ts
│
├── gen/                              # 自動生成されたProtobufコード
│   └── todo/v1/
│
└── styles/                           # スタイル
    └── globals.css
```

## 各層の責務

### 1. App Layer (`app/`)

**責務**: ルーティングとページレンダリング

```tsx
// app/todos/page.tsx
import { listTodos } from "@/actions/todo";
import { TodoList } from "./_components/todo-list";
import { CreateTodoForm } from "./_components/todo-form";

// Server Component - async function として定義
export default async function TodosPage() {
  // Server Action経由でデータ取得
  const result = await listTodos();

  if (!result.success) {
    throw new Error(result.error);
  }

  return (
    <main className="container mx-auto py-8">
      <h1 className="text-2xl font-bold mb-6">Todo List</h1>
      <CreateTodoForm />
      <TodoList todos={result.data} />
    </main>
  );
}
```

### 2. Actions Layer (`actions/`)

**責務**: gRPC呼び出しのカプセル化、バリデーション、エラーハンドリング

```ts
// actions/todo/create-todo.ts
"use server";

import { revalidatePath } from "next/cache";
import { createTodoClient } from "@/infrastructure/grpc/client";
import { toTodo } from "@/infrastructure/mappers/todo-mapper";
import { TodoTitle } from "@/domain/value-objects/todo-title";
import { ActionResult } from "@/actions/shared/action-result";
import { Todo } from "@/domain/models/todo";

export interface CreateTodoInput {
  title: string;
}

export async function createTodo(
  input: CreateTodoInput
): Promise<ActionResult<Todo>> {
  // 1. バリデーション
  const titleResult = TodoTitle.create(input.title);
  if (!titleResult.success) {
    return { success: false, error: titleResult.error };
  }

  try {
    // 2. gRPC 呼び出し
    const client = createTodoClient();
    const response = await client.createTodo({
      title: titleResult.data.value,
    });

    if (!response.todo) {
      return { success: false, error: "Todo creation failed" };
    }

    // 3. ドメインモデルへ変換
    const todo = toTodo(response.todo);

    // 4. キャッシュ更新
    revalidatePath("/todos");

    return { success: true, data: todo };
  } catch (error) {
    console.error("Failed to create todo:", error);
    return { success: false, error: "Failed to create todo" };
  }
}
```

```ts
// actions/shared/action-result.ts
export type ActionResult<T> =
  | { success: true; data: T }
  | { success: false; error: string };

export type ActionResultVoid =
  | { success: true }
  | { success: false; error: string };
```

### 3. Domain Layer (`domain/`)

**責務**: ビジネスルールとドメインモデルの定義

```ts
// domain/models/todo.ts
export interface Todo {
  id: string;
  tenantId: string;
  title: string;
  completed: boolean;
  createdAt: Date;
  updatedAt: Date;
}
```

```ts
// domain/value-objects/todo-title.ts
import { ActionResult } from "@/actions/shared/action-result";

export class TodoTitle {
  private constructor(public readonly value: string) {}

  static create(value: string): ActionResult<TodoTitle> {
    const trimmed = value.trim();

    if (trimmed.length === 0) {
      return { success: false, error: "Title cannot be empty" };
    }

    if (trimmed.length > 200) {
      return { success: false, error: "Title cannot exceed 200 characters" };
    }

    return { success: true, data: new TodoTitle(trimmed) };
  }
}
```

### 4. Infrastructure Layer (`infrastructure/`)

**責務**: 外部システムとの接続

```ts
// infrastructure/grpc/client.ts
import { createPromiseClient } from "@connectrpc/connect";
import { createGrpcTransport } from "@connectrpc/connect-node";
import { TodoService } from "@/gen/todo/v1/todo_connect";
import { headers } from "next/headers";

export function createTodoClient() {
  // Server Component/Action 内でヘッダーからテナントIDを取得
  const headersList = headers();
  const tenantId = headersList.get("x-tenant-id") || "default";

  const transport = createGrpcTransport({
    baseUrl: `http://${process.env.GRPC_API_ADDR || "api:50051"}`,
    httpVersion: "2",
    interceptors: [
      (next) => async (req) => {
        req.header.set("x-tenant-id", tenantId);
        return next(req);
      },
    ],
  });

  return createPromiseClient(TodoService, transport);
}
```

```ts
// infrastructure/mappers/todo-mapper.ts
import { Todo as ProtoTodo } from "@/gen/todo/v1/todo_pb";
import { Todo } from "@/domain/models/todo";

export function toTodo(proto: ProtoTodo): Todo {
  return {
    id: proto.id,
    tenantId: proto.tenantId,
    title: proto.title,
    completed: proto.done,
    createdAt: new Date(proto.createdAt),
    updatedAt: new Date(proto.updatedAt),
  };
}

export function toTodoList(protos: ProtoTodo[]): Todo[] {
  return protos.map(toTodo);
}
```

### 5. Components Layer (`components/`)

**責務**: 再利用可能なUIコンポーネント

```tsx
// components/ui/button.tsx
import { ButtonHTMLAttributes, forwardRef } from "react";

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "secondary" | "danger";
  size?: "sm" | "md" | "lg";
  loading?: boolean;
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  ({ variant = "primary", size = "md", loading, children, disabled, ...props }, ref) => {
    return (
      <button
        ref={ref}
        disabled={disabled || loading}
        {...props}
      >
        {loading ? "Loading..." : children}
      </button>
    );
  }
);

Button.displayName = "Button";
```

## コンポーネント設計原則

### Server Components vs Client Components

```
┌─────────────────────────────────────────────────────────────┐
│                     Server Components                        │
│  ・データフェッチング                                          │
│  ・Server Actions の呼び出し                                  │
│  ・認証/認可チェック                                           │
│  ・ページレイアウト                                            │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                     Client Components                        │
│  ・ユーザーインタラクション（onClick, onChange等）             │
│  ・ブラウザAPI使用（localStorage, window等）                   │
│  ・リアルタイム更新                                            │
│  ・アニメーション                                              │
└─────────────────────────────────────────────────────────────┘
```

### コンポーネント分割の基準

```tsx
// BAD: 巨大なコンポーネント
export default async function TodosPage() {
  const todos = await listTodos();
  return (
    <main>
      {/* 100行のJSX... */}
    </main>
  );
}

// GOOD: 適切に分割されたコンポーネント
export default async function TodosPage() {
  const result = await listTodos();

  return (
    <main className="container">
      <PageHeader title="Todos" />
      <CreateTodoForm />
      <TodoList todos={result.data} />
    </main>
  );
}
```

## データフローパターン

### パターン1: Server Component + Server Action（推奨）

```tsx
// app/todos/page.tsx (Server Component)
import { listTodos } from "@/actions/todo";
import { TodoList } from "./_components/todo-list";

export default async function Page() {
  const result = await listTodos();
  return <TodoList todos={result.data} />;
}

// app/todos/_components/todo-list.tsx (Server Component)
import { Todo } from "@/domain/models/todo";
import { TodoItem } from "./todo-item";

interface TodoListProps {
  todos: Todo[];
}

export function TodoList({ todos }: TodoListProps) {
  return (
    <ul>
      {todos.map((todo) => (
        <TodoItem key={todo.id} todo={todo} />
      ))}
    </ul>
  );
}
```

### パターン2: Form Action（フォーム送信）

```tsx
// app/todos/_components/todo-form.tsx
import { createTodo } from "@/actions/todo";
import { SubmitButton } from "@/components/forms/submit-button";

export function CreateTodoForm() {
  async function action(formData: FormData) {
    "use server";
    const title = formData.get("title") as string;
    await createTodo({ title });
  }

  return (
    <form action={action}>
      <input name="title" placeholder="New todo" required />
      <SubmitButton>Add</SubmitButton>
    </form>
  );
}
```

### パターン3: useActionState（フォーム状態管理）

```tsx
// app/todos/_components/todo-form-with-state.tsx
"use client";

import { useActionState } from "react";
import { createTodo } from "@/actions/todo";

export function CreateTodoFormWithState() {
  const [state, formAction, isPending] = useActionState(
    async (prevState: any, formData: FormData) => {
      const title = formData.get("title") as string;
      const result = await createTodo({ title });
      return result;
    },
    null
  );

  return (
    <form action={formAction}>
      <input name="title" placeholder="New todo" required />
      <button type="submit" disabled={isPending}>
        {isPending ? "Adding..." : "Add"}
      </button>
      {state && !state.success && (
        <p className="error">{state.error}</p>
      )}
    </form>
  );
}
```

### パターン4: Optimistic Updates

```tsx
// app/todos/_components/todo-item-optimistic.tsx
"use client";

import { useOptimistic } from "react";
import { toggleTodo } from "@/actions/todo";
import { Todo } from "@/domain/models/todo";

interface TodoItemProps {
  todo: Todo;
}

export function TodoItemOptimistic({ todo }: TodoItemProps) {
  const [optimisticTodo, setOptimisticTodo] = useOptimistic(todo);

  async function handleToggle() {
    setOptimisticTodo({ ...optimisticTodo, completed: !optimisticTodo.completed });
    await toggleTodo({ id: todo.id, completed: !todo.completed });
  }

  return (
    <li>
      <input
        type="checkbox"
        checked={optimisticTodo.completed}
        onChange={handleToggle}
      />
      <span>{optimisticTodo.title}</span>
    </li>
  );
}
```

## 命名規則

### ファイル命名

| 種類 | 命名規則 | 例 |
|-----|---------|-----|
| ページ | `page.tsx` | `app/todos/page.tsx` |
| レイアウト | `layout.tsx` | `app/todos/layout.tsx` |
| Server Action | `kebab-case.ts` | `actions/todo/create-todo.ts` |
| コンポーネント | `kebab-case.tsx` | `components/ui/button.tsx` |
| ドメインモデル | `kebab-case.ts` | `domain/models/todo.ts` |
| 値オブジェクト | `kebab-case.ts` | `domain/value-objects/todo-title.ts` |

### 関数/コンポーネント命名

| 種類 | 命名規則 | 例 |
|-----|---------|-----|
| Server Action | `camelCase` | `createTodo`, `listTodos` |
| React Component | `PascalCase` | `TodoList`, `SubmitButton` |
| カスタムフック | `useCamelCase` | `useOptimisticAction` |
| ユーティリティ | `camelCase` | `formatDate`, `cn` |

## 禁止事項

### 1. page.tsx での直接 gRPC 呼び出し禁止

```tsx
// BAD
import { createTodoClient } from "@/infrastructure/grpc/client";

export default async function Page() {
  const client = createTodoClient();  // 直接呼び出し禁止
  const todos = await client.listTodos({});
  // ...
}

// GOOD
import { listTodos } from "@/actions/todo";

export default async function Page() {
  const result = await listTodos();  // Action経由
  // ...
}
```

### 2. Client Components でのデータフェッチ禁止

```tsx
// BAD
"use client";

export function TodoList() {
  const [todos, setTodos] = useState([]);

  useEffect(() => {
    fetch("/api/todos").then(/* ... */);  // Client側でフェッチ禁止
  }, []);
}

// GOOD
// Server Component でデータ取得し、propsで渡す
export function TodoList({ todos }: { todos: Todo[] }) {
  return (/* ... */);
}
```

### 3. API Routes を内部通信に使用禁止

```tsx
// BAD: page.tsx から API Routes を呼び出す
export default async function Page() {
  const res = await fetch("http://localhost:3000/api/todos");
  // ...
}

// GOOD: Server Actions を使用
export default async function Page() {
  const result = await listTodos();
  // ...
}
```

## エラーハンドリング

### Action でのエラー処理

```ts
// actions/todo/create-todo.ts
export async function createTodo(input: CreateTodoInput): Promise<ActionResult<Todo>> {
  try {
    // ... 処理
  } catch (error) {
    // 詳細なエラーログ（サーバー側のみ）
    console.error("Failed to create todo:", error);

    // ユーザー向けの汎用メッセージ
    return { success: false, error: "Failed to create todo" };
  }
}
```

### ページでのエラー境界

```tsx
// app/todos/error.tsx
"use client";

interface ErrorProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function Error({ error, reset }: ErrorProps) {
  return (
    <div>
      <h2>Something went wrong!</h2>
      <button onClick={reset}>Try again</button>
    </div>
  );
}
```
