# Web フロントエンド React ベストプラクティス

このスキルは、Next.js App RouterとReact 19を使用したフロントエンド開発のベストプラクティスを提供します。

## React の基本原則

### 1. コンポーネントの単一責任原則

```tsx
// BAD: 複数の責務を持つコンポーネント
function TodoPage() {
  const [todos, setTodos] = useState([]);
  const [filter, setFilter] = useState("all");
  const [sortOrder, setSortOrder] = useState("asc");

  // データフェッチ、フィルタリング、ソート、レンダリングが全て1つに
  useEffect(() => { /* fetch logic */ }, []);

  const filteredTodos = todos.filter(/* ... */);
  const sortedTodos = filteredTodos.sort(/* ... */);

  return (
    <div>
      {/* フィルター UI */}
      {/* ソート UI */}
      {/* Todo リスト */}
      {/* 作成フォーム */}
    </div>
  );
}

// GOOD: 責務ごとに分割
// Server Component でデータ取得
async function TodoPage() {
  const todos = await listTodos();
  return (
    <main>
      <TodoFilters />
      <TodoList todos={todos} />
      <CreateTodoForm />
    </main>
  );
}

// 各コンポーネントは単一の責務
function TodoList({ todos }: { todos: Todo[] }) {
  return (
    <ul>
      {todos.map((todo) => (
        <TodoItem key={todo.id} todo={todo} />
      ))}
    </ul>
  );
}
```

### 2. Props による明示的なデータフロー

```tsx
// BAD: 暗黙的なデータ共有
function Parent() {
  return (
    <SomeContext.Provider value={/* complex state */}>
      <DeepChild />
    </SomeContext.Provider>
  );
}

function DeepChild() {
  const data = useContext(SomeContext); // どこから来たか不明
  return <div>{data.value}</div>;
}

// GOOD: Props による明示的なフロー
function Parent() {
  const data = useData();
  return <Child data={data} />;
}

function Child({ data }: { data: Data }) {
  return <div>{data.value}</div>;
}
```

### 3. コンポーネントの純粋性

```tsx
// BAD: 副作用のあるレンダリング
function TodoCount({ todos }: { todos: Todo[] }) {
  // レンダリング中に副作用を実行
  localStorage.setItem("todoCount", todos.length.toString());
  document.title = `Todos (${todos.length})`;

  return <span>{todos.length} items</span>;
}

// GOOD: 副作用は適切な場所で
function TodoCount({ todos }: { todos: Todo[] }) {
  useEffect(() => {
    localStorage.setItem("todoCount", todos.length.toString());
    document.title = `Todos (${todos.length})`;
  }, [todos.length]);

  return <span>{todos.length} items</span>;
}
```

## Server Components vs Client Components

### 選択基準

| 条件 | 選択 |
|------|------|
| データフェッチが必要 | Server Component |
| ユーザーインタラクション（onClick等） | Client Component |
| ブラウザAPIの使用 | Client Component |
| 状態管理（useState/useReducer） | Client Component |
| 副作用（useEffect） | Client Component |
| 静的なUI表示のみ | Server Component |

### パターン

```tsx
// Server Component（デフォルト）
// - async/await が使える
// - データベース、ファイルシステムに直接アクセス可能
// - バンドルサイズに含まれない
async function TodosPage() {
  const todos = await listTodos();
  return <TodoList todos={todos} />;
}

// Client Component
// - "use client" ディレクティブが必要
// - ブラウザで実行される
"use client";

import { useState } from "react";

function Counter() {
  const [count, setCount] = useState(0);
  return <button onClick={() => setCount(count + 1)}>{count}</button>;
}
```

### コンポジションパターン

```tsx
// Server Component が Client Component をラップ
async function TodosPage() {
  const todos = await listTodos();

  return (
    <main>
      {/* Server Component */}
      <TodoStats todos={todos} />

      {/* Client Component - Server から props を受け取る */}
      <InteractiveTodoList todos={todos} />
    </main>
  );
}

// Client Component
"use client";

function InteractiveTodoList({ todos }: { todos: Todo[] }) {
  const [filter, setFilter] = useState("all");
  // ...
}
```

## フォーム処理

### Server Actions を使用したフォーム

```tsx
// 推奨: Server Actions
import { createTodo } from "@/actions/todo";

function CreateTodoForm() {
  async function action(formData: FormData) {
    "use server";
    const title = formData.get("title") as string;
    await createTodo({ title });
  }

  return (
    <form action={action}>
      <input name="title" required />
      <SubmitButton>Add</SubmitButton>
    </form>
  );
}
```

### useActionState によるフォーム状態管理

```tsx
"use client";

import { useActionState } from "react";
import { createTodo } from "@/actions/todo";
import { ActionResult } from "@/actions/shared/action-result";
import { Todo } from "@/domain/models/todo";

type State = ActionResult<Todo> | null;

export function CreateTodoFormWithState() {
  const [state, formAction, isPending] = useActionState<State, FormData>(
    async (prevState, formData) => {
      const title = formData.get("title") as string;
      return await createTodo({ title });
    },
    null
  );

  return (
    <form action={formAction}>
      <input name="title" required disabled={isPending} />
      <button type="submit" disabled={isPending}>
        {isPending ? "Adding..." : "Add"}
      </button>
      {state && !state.success && (
        <p className="text-red-500">{state.error}</p>
      )}
    </form>
  );
}
```

### useFormStatus によるサブミット状態

```tsx
"use client";

import { useFormStatus } from "react-dom";

function SubmitButton({ children }: { children: React.ReactNode }) {
  const { pending } = useFormStatus();

  return (
    <button type="submit" disabled={pending}>
      {pending ? "Submitting..." : children}
    </button>
  );
}
```

## Optimistic Updates

### useOptimistic による楽観的更新

```tsx
"use client";

import { useOptimistic, useTransition } from "react";
import { toggleTodo } from "@/actions/todo";
import { Todo } from "@/domain/models/todo";

interface TodoItemProps {
  todo: Todo;
}

export function TodoItem({ todo }: TodoItemProps) {
  const [optimisticTodo, setOptimisticTodo] = useOptimistic(todo);
  const [isPending, startTransition] = useTransition();

  const handleToggle = () => {
    startTransition(async () => {
      // 即座にUIを更新（楽観的）
      setOptimisticTodo({
        ...optimisticTodo,
        completed: !optimisticTodo.completed,
      });

      // サーバーに送信
      await toggleTodo({
        id: todo.id,
        completed: !todo.completed,
      });
    });
  };

  return (
    <li className={isPending ? "opacity-50" : ""}>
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

## エラーハンドリング

### Error Boundary

```tsx
// app/todos/error.tsx
"use client";

import { useEffect } from "react";

interface ErrorProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function Error({ error, reset }: ErrorProps) {
  useEffect(() => {
    // エラーログをサービスに送信
    console.error("Unhandled error:", error);
  }, [error]);

  return (
    <div className="error-container">
      <h2>Something went wrong!</h2>
      <p>{error.message}</p>
      <button onClick={reset}>Try again</button>
    </div>
  );
}
```

### Action レベルのエラーハンドリング

```tsx
// Action の戻り値でエラーを表現
export async function createTodo(input: CreateTodoInput): Promise<ActionResult<Todo>> {
  try {
    // 処理
    return { success: true, data: todo };
  } catch (error) {
    // 詳細ログはサーバー側で
    console.error("Failed to create todo:", error);

    // ユーザーには汎用メッセージ
    return { success: false, error: "Failed to create todo" };
  }
}

// コンポーネントでのハンドリング
function TodoForm() {
  const [state, formAction] = useActionState(async (_, formData: FormData) => {
    const result = await createTodo({ title: formData.get("title") as string });
    return result;
  }, null);

  return (
    <form action={formAction}>
      <input name="title" />
      <button type="submit">Add</button>
      {state && !state.success && (
        <ErrorMessage message={state.error} />
      )}
    </form>
  );
}
```

## パフォーマンス最適化

### 1. 適切なキー

```tsx
// BAD: インデックスをキーに使用
{todos.map((todo, index) => (
  <TodoItem key={index} todo={todo} />
))}

// GOOD: 一意の識別子をキーに使用
{todos.map((todo) => (
  <TodoItem key={todo.id} todo={todo} />
))}
```

### 2. コンポーネントの分割

```tsx
// BAD: 全体が再レンダリング
function TodoList({ todos }: { todos: Todo[] }) {
  const [selectedId, setSelectedId] = useState<string | null>(null);

  return (
    <ul>
      {todos.map((todo) => (
        <li
          key={todo.id}
          className={todo.id === selectedId ? "selected" : ""}
          onClick={() => setSelectedId(todo.id)}
        >
          {todo.title}
        </li>
      ))}
    </ul>
  );
}

// GOOD: 選択状態を持つ部分を分離
function TodoList({ todos }: { todos: Todo[] }) {
  return (
    <ul>
      {todos.map((todo) => (
        <SelectableTodoItem key={todo.id} todo={todo} />
      ))}
    </ul>
  );
}

function SelectableTodoItem({ todo }: { todo: Todo }) {
  const [isSelected, setIsSelected] = useState(false);

  return (
    <li
      className={isSelected ? "selected" : ""}
      onClick={() => setIsSelected(!isSelected)}
    >
      {todo.title}
    </li>
  );
}
```

### 3. memo の適切な使用

```tsx
import { memo } from "react";

// 高コストなレンダリングを持つコンポーネント
const ExpensiveComponent = memo(function ExpensiveComponent({
  data,
}: {
  data: Data;
}) {
  // 重い計算やレンダリング
  return <div>{/* ... */}</div>;
});

// 注意: 全てに memo を使うのは避ける
// - 単純なコンポーネントには不要
// - props がオブジェクトの場合は注意（参照が変わると再レンダリング）
```

### 4. useMemo / useCallback の適切な使用

```tsx
"use client";

import { useMemo, useCallback } from "react";

function TodoList({ todos, onSelect }: { todos: Todo[]; onSelect: (id: string) => void }) {
  // 高コストな計算結果をメモ化
  const sortedTodos = useMemo(() => {
    return [...todos].sort((a, b) => a.title.localeCompare(b.title));
  }, [todos]);

  // コールバックをメモ化（子コンポーネントの最適化用）
  const handleSelect = useCallback((id: string) => {
    onSelect(id);
  }, [onSelect]);

  return (
    <ul>
      {sortedTodos.map((todo) => (
        <TodoItem key={todo.id} todo={todo} onSelect={handleSelect} />
      ))}
    </ul>
  );
}
```

## アクセシビリティ

### セマンティックHTML

```tsx
// BAD
<div onClick={handleClick}>Click me</div>

// GOOD
<button onClick={handleClick}>Click me</button>

// BAD
<div className="navigation">
  <div>Home</div>
  <div>About</div>
</div>

// GOOD
<nav>
  <ul>
    <li><a href="/">Home</a></li>
    <li><a href="/about">About</a></li>
  </ul>
</nav>
```

### フォームのラベル

```tsx
// BAD
<input placeholder="Email" />

// GOOD
<label htmlFor="email">Email</label>
<input id="email" type="email" />

// または
<label>
  Email
  <input type="email" />
</label>
```

### キーボードナビゲーション

```tsx
"use client";

function InteractiveCard({ onAction }: { onAction: () => void }) {
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      onAction();
    }
  };

  return (
    <div
      role="button"
      tabIndex={0}
      onClick={onAction}
      onKeyDown={handleKeyDown}
      aria-label="Action description"
    >
      Content
    </div>
  );
}
```

## コード品質

### 型安全性

```tsx
// Props の型を明示的に定義
interface TodoItemProps {
  todo: Todo;
  onToggle: (id: string) => void;
  onDelete: (id: string) => void;
}

function TodoItem({ todo, onToggle, onDelete }: TodoItemProps) {
  // ...
}

// children の型
interface LayoutProps {
  children: React.ReactNode;
}

// イベントハンドラーの型
function Form() {
  const handleSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    // ...
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    // ...
  };
}
```

### コンポーネントの配置

```
app/
├── todos/
│   ├── page.tsx              # ページ（エントリーポイント）
│   ├── layout.tsx            # レイアウト
│   ├── loading.tsx           # ローディングUI
│   ├── error.tsx             # エラーUI
│   └── _components/          # このページ専用コンポーネント
│       ├── todo-list.tsx
│       ├── todo-item.tsx
│       └── create-todo-form.tsx

components/                    # 共有コンポーネント
├── ui/                       # 基本UI
│   ├── button.tsx
│   └── input.tsx
└── forms/                    # フォーム関連
    └── submit-button.tsx
```

### 命名規則

```tsx
// コンポーネント: PascalCase
function TodoList() {}
function SubmitButton() {}

// ファイル名: kebab-case
// todo-list.tsx
// submit-button.tsx

// カスタムフック: useCamelCase
function useFormState() {}
function useTodoActions() {}

// イベントハンドラー: handleXxx または onXxx
const handleClick = () => {};
const handleSubmit = () => {};

// Boolean props: is/has/should プレフィックス
interface Props {
  isLoading: boolean;
  hasError: boolean;
  shouldAutoFocus: boolean;
}
```
