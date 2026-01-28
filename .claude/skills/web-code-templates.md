# Web フロントエンド コードテンプレート集

このスキルは、Next.js App Routerを使用したフロントエンドのコード雛形を提供します。

## Server Action テンプレート

### 一覧取得 Action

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

### 作成 Action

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
  // バリデーション
  const titleResult = TodoTitle.create(input.title);
  if (!titleResult.success) {
    return { success: false, error: titleResult.error };
  }

  try {
    const client = createTodoClient();
    const response = await client.createTodo({
      title: titleResult.data.value,
    });

    if (!response.todo) {
      return { success: false, error: "Todo creation failed" };
    }

    const todo = toTodo(response.todo);

    revalidatePath("/todos");

    return { success: true, data: todo };
  } catch (error) {
    console.error("Failed to create todo:", error);
    return { success: false, error: "Failed to create todo" };
  }
}
```

### 更新 Action

```ts
// actions/todo/update-todo.ts
"use server";

import { revalidatePath } from "next/cache";
import { createTodoClient } from "@/infrastructure/grpc/client";
import { toTodo } from "@/infrastructure/mappers/todo-mapper";
import { ActionResult } from "@/actions/shared/action-result";
import { Todo } from "@/domain/models/todo";

export interface UpdateTodoInput {
  id: string;
  title?: string;
  completed?: boolean;
}

export async function updateTodo(
  input: UpdateTodoInput
): Promise<ActionResult<Todo>> {
  if (!input.id) {
    return { success: false, error: "Todo ID is required" };
  }

  try {
    const client = createTodoClient();
    const response = await client.updateTodo({
      id: input.id,
      title: input.title,
      done: input.completed,
    });

    if (!response.todo) {
      return { success: false, error: "Todo not found" };
    }

    const todo = toTodo(response.todo);

    revalidatePath("/todos");

    return { success: true, data: todo };
  } catch (error) {
    console.error("Failed to update todo:", error);
    return { success: false, error: "Failed to update todo" };
  }
}
```

### 削除 Action

```ts
// actions/todo/delete-todo.ts
"use server";

import { revalidatePath } from "next/cache";
import { createTodoClient } from "@/infrastructure/grpc/client";
import { ActionResultVoid } from "@/actions/shared/action-result";

export interface DeleteTodoInput {
  id: string;
}

export async function deleteTodo(
  input: DeleteTodoInput
): Promise<ActionResultVoid> {
  if (!input.id) {
    return { success: false, error: "Todo ID is required" };
  }

  try {
    const client = createTodoClient();
    await client.deleteTodo({ id: input.id });

    revalidatePath("/todos");

    return { success: true };
  } catch (error) {
    console.error("Failed to delete todo:", error);
    return { success: false, error: "Failed to delete todo" };
  }
}
```

### Action インデックス

```ts
// actions/todo/index.ts
export { listTodos } from "./list-todos";
export { createTodo, type CreateTodoInput } from "./create-todo";
export { updateTodo, type UpdateTodoInput } from "./update-todo";
export { deleteTodo, type DeleteTodoInput } from "./delete-todo";
```

### 共通型定義

```ts
// actions/shared/action-result.ts
export type ActionResult<T> =
  | { success: true; data: T }
  | { success: false; error: string };

export type ActionResultVoid =
  | { success: true }
  | { success: false; error: string };
```

## ドメインモデル テンプレート

### エンティティ型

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

// 作成用の入力型（IDなし）
export type TodoCreateInput = Omit<Todo, "id" | "createdAt" | "updatedAt">;

// 更新用の入力型（部分更新）
export type TodoUpdateInput = Partial<Pick<Todo, "title" | "completed">>;
```

### 値オブジェクト

```ts
// domain/value-objects/todo-title.ts
import { ActionResult } from "@/actions/shared/action-result";

const MIN_LENGTH = 1;
const MAX_LENGTH = 200;

export class TodoTitle {
  private constructor(public readonly value: string) {}

  static create(value: string): ActionResult<TodoTitle> {
    const trimmed = value.trim();

    if (trimmed.length < MIN_LENGTH) {
      return { success: false, error: "Title cannot be empty" };
    }

    if (trimmed.length > MAX_LENGTH) {
      return {
        success: false,
        error: `Title cannot exceed ${MAX_LENGTH} characters`,
      };
    }

    return { success: true, data: new TodoTitle(trimmed) };
  }

  equals(other: TodoTitle): boolean {
    return this.value === other.value;
  }
}
```

```ts
// domain/value-objects/todo-id.ts
import { ActionResult } from "@/actions/shared/action-result";

export class TodoId {
  private constructor(public readonly value: string) {}

  static create(value: string): ActionResult<TodoId> {
    if (!value || value.trim().length === 0) {
      return { success: false, error: "Todo ID cannot be empty" };
    }

    return { success: true, data: new TodoId(value.trim()) };
  }

  equals(other: TodoId): boolean {
    return this.value === other.value;
  }

  toString(): string {
    return this.value;
  }
}
```

### ドメインエラー

```ts
// domain/errors/index.ts
export class DomainError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "DomainError";
  }
}

export class ValidationError extends DomainError {
  constructor(message: string) {
    super(message);
    this.name = "ValidationError";
  }
}

export class NotFoundError extends DomainError {
  constructor(resource: string) {
    super(`${resource} not found`);
    this.name = "NotFoundError";
  }
}
```

## インフラストラクチャ テンプレート

### gRPC クライアント

```ts
// infrastructure/grpc/client.ts
import { createPromiseClient, PromiseClient } from "@connectrpc/connect";
import { createGrpcTransport } from "@connectrpc/connect-node";
import { TodoService } from "@/gen/todo/v1/todo_connect";
import { getTenantId } from "./interceptors/tenant";

let clientCache: PromiseClient<typeof TodoService> | null = null;

export function createTodoClient(): PromiseClient<typeof TodoService> {
  // サーバーコンポーネントではリクエストごとに新規作成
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

### テナント取得

```ts
// infrastructure/grpc/interceptors/tenant.ts
import { headers } from "next/headers";

const DEFAULT_TENANT_ID = "default";

export function getTenantId(): string {
  try {
    const headersList = headers();
    return headersList.get("x-tenant-id") || DEFAULT_TENANT_ID;
  } catch {
    // headers() が使えない場合（ビルド時など）
    return DEFAULT_TENANT_ID;
  }
}
```

### マッパー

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

// ドメインモデルからProtoへの変換（必要な場合）
export function toProtoTodo(todo: Todo): Partial<ProtoTodo> {
  return {
    id: todo.id,
    tenantId: todo.tenantId,
    title: todo.title,
    done: todo.completed,
  };
}
```

## ページ テンプレート

### 一覧ページ（Server Component）

```tsx
// app/todos/page.tsx
import { Suspense } from "react";
import { listTodos } from "@/actions/todo";
import { TodoList } from "./_components/todo-list";
import { CreateTodoForm } from "./_components/create-todo-form";
import { LoadingSpinner } from "@/components/feedback/loading-spinner";

export const metadata = {
  title: "Todo List",
  description: "Manage your todos",
};

export default async function TodosPage() {
  const result = await listTodos();

  if (!result.success) {
    throw new Error(result.error);
  }

  return (
    <main className="container mx-auto py-8 px-4">
      <h1 className="text-2xl font-bold mb-6">Todo List</h1>

      <section className="mb-8">
        <CreateTodoForm />
      </section>

      <section>
        <Suspense fallback={<LoadingSpinner />}>
          <TodoList todos={result.data} />
        </Suspense>
      </section>
    </main>
  );
}
```

### 詳細ページ（Server Component）

```tsx
// app/todos/[id]/page.tsx
import { notFound } from "next/navigation";
import { getTodo } from "@/actions/todo";
import { TodoDetail } from "./_components/todo-detail";

interface PageProps {
  params: Promise<{ id: string }>;
}

export default async function TodoDetailPage({ params }: PageProps) {
  const { id } = await params;
  const result = await getTodo({ id });

  if (!result.success) {
    notFound();
  }

  return (
    <main className="container mx-auto py-8 px-4">
      <TodoDetail todo={result.data} />
    </main>
  );
}
```

### レイアウト

```tsx
// app/todos/layout.tsx
import { ReactNode } from "react";
import Link from "next/link";

interface LayoutProps {
  children: ReactNode;
}

export default function TodosLayout({ children }: LayoutProps) {
  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-white shadow-sm">
        <div className="container mx-auto px-4 py-4">
          <Link href="/todos" className="text-lg font-semibold">
            Todo App
          </Link>
        </div>
      </nav>
      {children}
    </div>
  );
}
```

### ローディング UI

```tsx
// app/todos/loading.tsx
import { LoadingSpinner } from "@/components/feedback/loading-spinner";

export default function Loading() {
  return (
    <div className="container mx-auto py-8 px-4">
      <div className="flex justify-center items-center min-h-[200px]">
        <LoadingSpinner size="lg" />
      </div>
    </div>
  );
}
```

### エラー UI

```tsx
// app/todos/error.tsx
"use client";

import { useEffect } from "react";
import { Button } from "@/components/ui/button";

interface ErrorProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function Error({ error, reset }: ErrorProps) {
  useEffect(() => {
    console.error("Todo page error:", error);
  }, [error]);

  return (
    <div className="container mx-auto py-8 px-4">
      <div className="text-center">
        <h2 className="text-xl font-semibold text-red-600 mb-4">
          Something went wrong!
        </h2>
        <p className="text-gray-600 mb-6">{error.message}</p>
        <Button onClick={reset}>Try again</Button>
      </div>
    </div>
  );
}
```

## コンポーネント テンプレート

### 一覧表示コンポーネント（Server Component）

```tsx
// app/todos/_components/todo-list.tsx
import { Todo } from "@/domain/models/todo";
import { TodoItem } from "./todo-item";

interface TodoListProps {
  todos: Todo[];
}

export function TodoList({ todos }: TodoListProps) {
  if (todos.length === 0) {
    return (
      <div className="text-center py-12 text-gray-500">
        <p>No todos yet. Create your first one!</p>
      </div>
    );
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

### アイテムコンポーネント（Server Component）

```tsx
// app/todos/_components/todo-item.tsx
import { Todo } from "@/domain/models/todo";
import { TodoActions } from "./todo-actions";

interface TodoItemProps {
  todo: Todo;
}

export function TodoItem({ todo }: TodoItemProps) {
  return (
    <li className="flex items-center gap-4 p-4 bg-white rounded-lg shadow-sm">
      <span
        className={`flex-1 ${todo.completed ? "line-through text-gray-400" : ""}`}
      >
        {todo.title}
      </span>
      <TodoActions todo={todo} />
    </li>
  );
}
```

### フォームコンポーネント

```tsx
// app/todos/_components/create-todo-form.tsx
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
        type="text"
        name="title"
        placeholder="What needs to be done?"
        required
        className="flex-1 px-4 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
      />
      <SubmitButton>Add Todo</SubmitButton>
    </form>
  );
}
```

### アクションボタン（Client Component）

```tsx
// app/todos/_components/todo-actions.tsx
"use client";

import { useTransition } from "react";
import { updateTodo, deleteTodo } from "@/actions/todo";
import { Todo } from "@/domain/models/todo";
import { Button } from "@/components/ui/button";

interface TodoActionsProps {
  todo: Todo;
}

export function TodoActions({ todo }: TodoActionsProps) {
  const [isPending, startTransition] = useTransition();

  const handleToggle = () => {
    startTransition(async () => {
      await updateTodo({
        id: todo.id,
        completed: !todo.completed,
      });
    });
  };

  const handleDelete = () => {
    startTransition(async () => {
      await deleteTodo({ id: todo.id });
    });
  };

  return (
    <div className="flex gap-2">
      <Button
        variant="secondary"
        size="sm"
        onClick={handleToggle}
        disabled={isPending}
      >
        {todo.completed ? "Undo" : "Complete"}
      </Button>
      <Button
        variant="danger"
        size="sm"
        onClick={handleDelete}
        disabled={isPending}
      >
        Delete
      </Button>
    </div>
  );
}
```

## 共有 UI コンポーネント テンプレート

### Button

```tsx
// components/ui/button.tsx
import { ButtonHTMLAttributes, forwardRef } from "react";
import { cn } from "@/lib/utils";

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "secondary" | "danger" | "ghost";
  size?: "sm" | "md" | "lg";
}

const variantStyles = {
  primary: "bg-blue-600 text-white hover:bg-blue-700",
  secondary: "bg-gray-200 text-gray-800 hover:bg-gray-300",
  danger: "bg-red-600 text-white hover:bg-red-700",
  ghost: "bg-transparent hover:bg-gray-100",
};

const sizeStyles = {
  sm: "px-3 py-1.5 text-sm",
  md: "px-4 py-2",
  lg: "px-6 py-3 text-lg",
};

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  ({ variant = "primary", size = "md", className, disabled, ...props }, ref) => {
    return (
      <button
        ref={ref}
        disabled={disabled}
        className={cn(
          "rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2",
          variantStyles[variant],
          sizeStyles[size],
          disabled && "opacity-50 cursor-not-allowed",
          className
        )}
        {...props}
      />
    );
  }
);

Button.displayName = "Button";
```

### Submit Button

```tsx
// components/forms/submit-button.tsx
"use client";

import { useFormStatus } from "react-dom";
import { Button } from "@/components/ui/button";
import { ButtonHTMLAttributes } from "react";

interface SubmitButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  pendingText?: string;
}

export function SubmitButton({
  children,
  pendingText = "Submitting...",
  ...props
}: SubmitButtonProps) {
  const { pending } = useFormStatus();

  return (
    <Button type="submit" disabled={pending} {...props}>
      {pending ? pendingText : children}
    </Button>
  );
}
```

### Loading Spinner

```tsx
// components/feedback/loading-spinner.tsx
import { cn } from "@/lib/utils";

interface LoadingSpinnerProps {
  size?: "sm" | "md" | "lg";
  className?: string;
}

const sizeStyles = {
  sm: "w-4 h-4",
  md: "w-8 h-8",
  lg: "w-12 h-12",
};

export function LoadingSpinner({ size = "md", className }: LoadingSpinnerProps) {
  return (
    <div
      className={cn(
        "animate-spin rounded-full border-2 border-gray-300 border-t-blue-600",
        sizeStyles[size],
        className
      )}
    />
  );
}
```

### Error Message

```tsx
// components/feedback/error-message.tsx
interface ErrorMessageProps {
  message: string;
}

export function ErrorMessage({ message }: ErrorMessageProps) {
  return (
    <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-lg">
      <p>{message}</p>
    </div>
  );
}
```

## ユーティリティ テンプレート

### cn (classnames ユーティリティ)

```ts
// lib/utils.ts
import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatDate(date: Date): string {
  return new Intl.DateTimeFormat("ja-JP", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}
```

### 定数

```ts
// lib/constants.ts
export const APP_NAME = "Todo App";

export const ROUTES = {
  HOME: "/",
  TODOS: "/todos",
  TODO_DETAIL: (id: string) => `/todos/${id}`,
} as const;

export const API_ENDPOINTS = {
  TODOS: "/api/todos",
} as const;
```
