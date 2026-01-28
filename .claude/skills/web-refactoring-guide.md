# Web フロントエンド リファクタリングガイド

このスキルは、既存のNext.jsフロントエンドをクリーンアーキテクチャ・DDD構造へリファクタリングする手順を提供します。

## 現状分析

### 現在の構造
```
web/
├── app/
│   ├── layout.tsx
│   ├── page.tsx              # Server Action + UI が混在
│   └── api/
│       └── todos/
│           ├── route.ts      # API Routes（廃止予定）
│           └── [id]/route.ts
├── lib/
│   └── grpc-client.ts        # gRPC クライアント
└── gen/                      # 生成コード
```

### 問題点
1. `page.tsx` に Server Action とUIが混在
2. API Routes を内部通信に使用
3. ドメインモデルが存在しない
4. 再利用可能なコンポーネントがない
5. 型安全性が低い（`any` の使用）

## リファクタリング手順

### Phase 1: ディレクトリ構造の準備

```bash
# 新しいディレクトリを作成
mkdir -p web/actions/todo
mkdir -p web/actions/shared
mkdir -p web/domain/models
mkdir -p web/domain/value-objects
mkdir -p web/domain/errors
mkdir -p web/infrastructure/grpc
mkdir -p web/infrastructure/grpc/interceptors
mkdir -p web/infrastructure/mappers
mkdir -p web/components/ui
mkdir -p web/components/forms
mkdir -p web/components/feedback
mkdir -p web/hooks
mkdir -p web/types
```

### Phase 2: ドメイン層の作成

#### Step 2.1: ドメインモデルの定義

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

#### Step 2.2: 共通型の定義

```ts
// actions/shared/action-result.ts
export type ActionResult<T> =
  | { success: true; data: T }
  | { success: false; error: string };

export type ActionResultVoid =
  | { success: true }
  | { success: false; error: string };
```

### Phase 3: インフラストラクチャ層の移行

#### Step 3.1: gRPC クライアントの移行

```ts
// infrastructure/grpc/client.ts
import { createPromiseClient } from "@connectrpc/connect";
import { createGrpcTransport } from "@connectrpc/connect-node";
import { TodoService } from "@/gen/todo/v1/todo_connect";
import { getTenantId } from "./interceptors/tenant";

export function createTodoClient() {
  const tenantId = getTenantId();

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

#### Step 3.2: マッパーの作成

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
    createdAt: proto.createdAt ? new Date(proto.createdAt) : new Date(),
    updatedAt: proto.updatedAt ? new Date(proto.updatedAt) : new Date(),
  };
}

export function toTodoList(protos: ProtoTodo[]): Todo[] {
  return protos.map(toTodo);
}
```

### Phase 4: Server Actions の作成

#### Step 4.1: 一覧取得 Action

```ts
// actions/todo/list-todos.ts
"use server";

import { createTodoClient } from "@/infrastructure/grpc/client";
import { toTodoList } from "@/infrastructure/mappers/todo-mapper";
import { ActionResult } from "@/actions/shared/action-result";
import { Todo } from "@/domain/models/todo";

export async function listTodos(): Promise<ActionResult<Todo[]>> {
  try {
    const client = createTodoClient();
    const response = await client.listTodos({});
    const todos = toTodoList(response.todos);
    return { success: true, data: todos };
  } catch (error) {
    console.error("Failed to list todos:", error);
    return { success: false, error: "Failed to fetch todos" };
  }
}
```

#### Step 4.2: 作成 Action

```ts
// actions/todo/create-todo.ts
"use server";

import { revalidatePath } from "next/cache";
import { createTodoClient } from "@/infrastructure/grpc/client";
import { toTodo } from "@/infrastructure/mappers/todo-mapper";
import { ActionResult } from "@/actions/shared/action-result";
import { Todo } from "@/domain/models/todo";

export interface CreateTodoInput {
  title: string;
}

export async function createTodo(
  input: CreateTodoInput
): Promise<ActionResult<Todo>> {
  const title = input.title.trim();
  if (!title) {
    return { success: false, error: "Title is required" };
  }

  try {
    const client = createTodoClient();
    const response = await client.createTodo({ title });

    if (!response.todo) {
      return { success: false, error: "Todo creation failed" };
    }

    const todo = toTodo(response.todo);
    revalidatePath("/");
    return { success: true, data: todo };
  } catch (error) {
    console.error("Failed to create todo:", error);
    return { success: false, error: "Failed to create todo" };
  }
}
```

#### Step 4.3: インデックスファイル

```ts
// actions/todo/index.ts
export { listTodos } from "./list-todos";
export { createTodo, type CreateTodoInput } from "./create-todo";
export { updateTodo, type UpdateTodoInput } from "./update-todo";
export { deleteTodo, type DeleteTodoInput } from "./delete-todo";
```

### Phase 5: コンポーネントの分離

#### Step 5.1: 共有UIコンポーネント

```tsx
// components/ui/button.tsx
import { ButtonHTMLAttributes, forwardRef } from "react";

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "secondary" | "danger";
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  ({ variant = "primary", className, ...props }, ref) => {
    const baseStyle = "px-4 py-2 rounded font-medium transition-colors";
    const variantStyles = {
      primary: "bg-blue-600 text-white hover:bg-blue-700",
      secondary: "bg-gray-200 text-gray-800 hover:bg-gray-300",
      danger: "bg-red-600 text-white hover:bg-red-700",
    };

    return (
      <button
        ref={ref}
        className={`${baseStyle} ${variantStyles[variant]} ${className || ""}`}
        {...props}
      />
    );
  }
);

Button.displayName = "Button";
```

#### Step 5.2: フォームコンポーネント

```tsx
// components/forms/submit-button.tsx
"use client";

import { useFormStatus } from "react-dom";
import { Button } from "@/components/ui/button";

interface SubmitButtonProps {
  children: React.ReactNode;
  pendingText?: string;
}

export function SubmitButton({
  children,
  pendingText = "Submitting...",
}: SubmitButtonProps) {
  const { pending } = useFormStatus();

  return (
    <Button type="submit" disabled={pending}>
      {pending ? pendingText : children}
    </Button>
  );
}
```

### Phase 6: ページの分離

#### Step 6.1: 専用コンポーネントの作成

```tsx
// app/_components/todo-list.tsx
import { Todo } from "@/domain/models/todo";
import { TodoItem } from "./todo-item";

interface TodoListProps {
  todos: Todo[];
}

export function TodoList({ todos }: TodoListProps) {
  if (todos.length === 0) {
    return <p>No todos yet.</p>;
  }

  return (
    <ul className="space-y-2">
      {todos.map((todo) => (
        <TodoItem key={todo.id} todo={todo} />
      ))}
    </ul>
  );
}
```

```tsx
// app/_components/todo-item.tsx
import { Todo } from "@/domain/models/todo";

interface TodoItemProps {
  todo: Todo;
}

export function TodoItem({ todo }: TodoItemProps) {
  return (
    <li className="flex items-center gap-2">
      <span>{todo.completed ? "✅" : "⬜️"}</span>
      <span className={todo.completed ? "line-through" : ""}>
        {todo.title}
      </span>
    </li>
  );
}
```

```tsx
// app/_components/create-todo-form.tsx
import { createTodo } from "@/actions/todo";
import { SubmitButton } from "@/components/forms/submit-button";

export function CreateTodoForm() {
  async function action(formData: FormData) {
    "use server";
    const title = formData.get("title") as string;
    await createTodo({ title });
  }

  return (
    <form action={action} className="flex gap-2">
      <input
        name="title"
        placeholder="New todo"
        required
        className="flex-1 px-3 py-2 border rounded"
      />
      <SubmitButton>Add</SubmitButton>
    </form>
  );
}
```

#### Step 6.2: ページの更新

```tsx
// app/page.tsx
import { listTodos } from "@/actions/todo";
import { TodoList } from "./_components/todo-list";
import { CreateTodoForm } from "./_components/create-todo-form";

export default async function Page() {
  const result = await listTodos();

  if (!result.success) {
    throw new Error(result.error);
  }

  return (
    <main className="max-w-2xl mx-auto py-10 px-4">
      <h1 className="text-2xl font-bold mb-6">Todo List</h1>

      <section className="mb-8">
        <CreateTodoForm />
      </section>

      <section>
        <TodoList todos={result.data} />
      </section>
    </main>
  );
}
```

### Phase 7: API Routes の削除

#### Step 7.1: API Routes の廃止確認

すべての機能が Server Actions に移行されたことを確認後:

```bash
# API Routes を削除
rm -rf web/app/api/todos
```

#### Step 7.2: 古い lib の移行確認

```bash
# 古い grpc-client.ts を infrastructure に移行後削除
rm web/lib/grpc-client.ts
```

## 移行チェックリスト

### Phase 1: ディレクトリ構造
- [ ] `actions/` ディレクトリ作成
- [ ] `domain/` ディレクトリ作成
- [ ] `infrastructure/` ディレクトリ作成
- [ ] `components/` ディレクトリ作成

### Phase 2: ドメイン層
- [ ] `Todo` モデル定義
- [ ] `ActionResult` 型定義
- [ ] 値オブジェクト作成（必要に応じて）

### Phase 3: インフラストラクチャ層
- [ ] gRPC クライアント移行
- [ ] テナント取得ロジック分離
- [ ] マッパー作成

### Phase 4: Server Actions
- [ ] `listTodos` Action 作成
- [ ] `createTodo` Action 作成
- [ ] `updateTodo` Action 作成
- [ ] `deleteTodo` Action 作成
- [ ] インデックスファイル作成

### Phase 5: コンポーネント
- [ ] `Button` コンポーネント作成
- [ ] `SubmitButton` コンポーネント作成
- [ ] `LoadingSpinner` コンポーネント作成
- [ ] `ErrorMessage` コンポーネント作成

### Phase 6: ページ
- [ ] `TodoList` コンポーネント分離
- [ ] `TodoItem` コンポーネント分離
- [ ] `CreateTodoForm` コンポーネント分離
- [ ] `page.tsx` 更新

### Phase 7: クリーンアップ
- [ ] API Routes 削除
- [ ] 古い lib ファイル削除
- [ ] 未使用インポート削除
- [ ] TypeScript エラー解消

## Before / After

### Before: page.tsx

```tsx
import { revalidatePath } from "next/cache";

export default async function Page() {
  const tenantId = "demo";

  const res = await fetch("http://localhost:3000/api/todos", {
    headers: { "X-Tenant-ID": tenantId },
    cache: "no-store",
  });
  const todos = await res.json();

  async function add(formData: FormData) {
    "use server";
    const title = String(formData.get("title") || "").trim();
    if (!title) return;

    await fetch("http://localhost:3000/api/todos", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Tenant-ID": tenantId },
      body: JSON.stringify({ title }),
    });
    revalidatePath("/");
  }

  return (
    <main style={{ maxWidth: 720, margin: "40px auto", fontFamily: "system-ui" }}>
      <h1>Next.js(BFF) → gRPC → Go</h1>
      <form action={add} style={{ display: "flex", gap: 8, marginTop: 16 }}>
        <input name="title" placeholder="new todo" style={{ flex: 1, padding: 8 }} />
        <button type="submit" style={{ padding: "8px 12px" }}>Add</button>
      </form>
      <ul style={{ marginTop: 24 }}>
        {todos.map((t: any) => (
          <li key={t.id}>#{t.id} {t.done ? "✅" : "⬜️"} {t.title}</li>
        ))}
      </ul>
    </main>
  );
}
```

### After: page.tsx

```tsx
import { listTodos } from "@/actions/todo";
import { TodoList } from "./_components/todo-list";
import { CreateTodoForm } from "./_components/create-todo-form";

export default async function Page() {
  const result = await listTodos();

  if (!result.success) {
    throw new Error(result.error);
  }

  return (
    <main className="max-w-2xl mx-auto py-10 px-4">
      <h1 className="text-2xl font-bold mb-6">Todo List</h1>

      <section className="mb-8">
        <CreateTodoForm />
      </section>

      <section>
        <TodoList todos={result.data} />
      </section>
    </main>
  );
}
```

## 注意事項

### 1. 段階的移行

- 一度に全てを変更しない
- 各フェーズでテストを実行
- 動作確認後に次のフェーズへ

### 2. 型安全性の維持

- `any` の使用を避ける
- 明示的な型定義を使用
- TypeScript の strict モードを維持

### 3. Server Components の維持

- `page.tsx` は常に Server Component
- `"use client"` は必要な場合のみ
- データフェッチは常にサーバー側で

### 4. API Routes について

- 内部通信には Server Actions を使用
- API Routes は外部からの Webhook 等のみに使用
- 移行完了後に削除
