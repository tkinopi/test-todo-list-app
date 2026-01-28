# API クリーンアーキテクチャ & DDD スキル

このスキルは、Go API側のコードをクリーンアーキテクチャとDDD（ドメイン駆動設計）の原則に従って設計・実装するためのガイドラインを提供します。

## ディレクトリ構造

```
api/
├── cmd/
│   └── server/
│       └── main.go              # アプリケーションのエントリーポイント
├── internal/
│   ├── domain/                  # ドメイン層（最も内側）
│   │   ├── entity/              # エンティティ（ビジネスオブジェクト）
│   │   │   └── todo.go
│   │   ├── valueobject/         # 値オブジェクト
│   │   │   ├── todo_id.go
│   │   │   ├── todo_title.go
│   │   │   └── tenant_id.go
│   │   ├── repository/          # リポジトリインターフェース
│   │   │   └── todo_repository.go
│   │   └── service/             # ドメインサービス（必要な場合）
│   │       └── todo_domain_service.go
│   │
│   ├── usecase/                 # ユースケース層（アプリケーション層）
│   │   ├── todo/
│   │   │   ├── create_todo.go
│   │   │   ├── update_todo.go
│   │   │   ├── delete_todo.go
│   │   │   ├── list_todos.go
│   │   │   └── dto.go           # Input/Output DTO
│   │   └── interfaces.go        # ユースケース共通インターフェース
│   │
│   ├── infrastructure/          # インフラストラクチャ層（最も外側）
│   │   ├── persistence/         # 永続化
│   │   │   ├── postgres/
│   │   │   │   ├── connection.go
│   │   │   │   └── todo_repository.go  # リポジトリ実装
│   │   │   └── inmemory/        # テスト用インメモリ実装
│   │   │       └── todo_repository.go
│   │   └── grpc/                # gRPCアダプター
│   │       ├── server.go
│   │       ├── handler/
│   │       │   └── todo_handler.go
│   │       ├── interceptor/
│   │       │   └── tenant.go
│   │       └── mapper/          # Proto <-> Domain マッパー
│   │           └── todo_mapper.go
│   │
│   └── shared/                  # 共有カーネル
│       ├── errors/              # ドメインエラー
│       │   └── errors.go
│       └── context/             # コンテキストヘルパー
│           └── tenant.go
│
├── gen/                         # 自動生成されたProtobufコード
│   └── todo/v1/
├── go.mod
├── go.sum
└── Dockerfile
```

## 各層の責務

### 1. ドメイン層 (`internal/domain/`)

**責務**: ビジネスロジックとルールを表現する。外部依存を持たない。

#### エンティティ (`entity/`)
```go
// todo.go
package entity

import (
    "time"
    "example.com/training/api/internal/domain/valueobject"
)

type Todo struct {
    id        valueobject.TodoID
    tenantID  valueobject.TenantID
    title     valueobject.TodoTitle
    completed bool
    createdAt time.Time
    updatedAt time.Time
}

// ファクトリメソッド - 新規作成
func NewTodo(tenantID valueobject.TenantID, title valueobject.TodoTitle) (*Todo, error) {
    return &Todo{
        id:        valueobject.NewTodoID(),
        tenantID:  tenantID,
        title:     title,
        completed: false,
        createdAt: time.Now(),
        updatedAt: time.Now(),
    }, nil
}

// ファクトリメソッド - 再構築（DBから復元時）
func ReconstructTodo(
    id valueobject.TodoID,
    tenantID valueobject.TenantID,
    title valueobject.TodoTitle,
    completed bool,
    createdAt, updatedAt time.Time,
) *Todo {
    return &Todo{
        id:        id,
        tenantID:  tenantID,
        title:     title,
        completed: completed,
        createdAt: createdAt,
        updatedAt: updatedAt,
    }
}

// ビジネスロジック
func (t *Todo) Complete() {
    t.completed = true
    t.updatedAt = time.Now()
}

func (t *Todo) Uncomplete() {
    t.completed = false
    t.updatedAt = time.Now()
}

func (t *Todo) ChangeTitle(title valueobject.TodoTitle) {
    t.title = title
    t.updatedAt = time.Now()
}

// Getters（不変性を保つため）
func (t *Todo) ID() valueobject.TodoID           { return t.id }
func (t *Todo) TenantID() valueobject.TenantID   { return t.tenantID }
func (t *Todo) Title() valueobject.TodoTitle     { return t.title }
func (t *Todo) IsCompleted() bool                { return t.completed }
func (t *Todo) CreatedAt() time.Time             { return t.createdAt }
func (t *Todo) UpdatedAt() time.Time             { return t.updatedAt }
```

#### 値オブジェクト (`valueobject/`)
```go
// todo_id.go
package valueobject

import (
    "github.com/google/uuid"
)

type TodoID struct {
    value string
}

func NewTodoID() TodoID {
    return TodoID{value: uuid.New().String()}
}

func ParseTodoID(s string) (TodoID, error) {
    if _, err := uuid.Parse(s); err != nil {
        return TodoID{}, ErrInvalidTodoID
    }
    return TodoID{value: s}, nil
}

func (id TodoID) String() string { return id.value }
func (id TodoID) IsEmpty() bool  { return id.value == "" }
```

```go
// todo_title.go
package valueobject

import "errors"

var ErrTitleEmpty = errors.New("title cannot be empty")
var ErrTitleTooLong = errors.New("title cannot exceed 200 characters")

type TodoTitle struct {
    value string
}

func NewTodoTitle(s string) (TodoTitle, error) {
    if s == "" {
        return TodoTitle{}, ErrTitleEmpty
    }
    if len(s) > 200 {
        return TodoTitle{}, ErrTitleTooLong
    }
    return TodoTitle{value: s}, nil
}

func (t TodoTitle) String() string { return t.value }
```

#### リポジトリインターフェース (`repository/`)
```go
// todo_repository.go
package repository

import (
    "context"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/valueobject"
)

type TodoRepository interface {
    FindByID(ctx context.Context, id valueobject.TodoID) (*entity.Todo, error)
    FindAllByTenantID(ctx context.Context, tenantID valueobject.TenantID) ([]*entity.Todo, error)
    Save(ctx context.Context, todo *entity.Todo) error
    Delete(ctx context.Context, id valueobject.TodoID) error
}
```

### 2. ユースケース層 (`internal/usecase/`)

**責務**: アプリケーション固有のビジネスルールを調整する。

```go
// create_todo.go
package todo

import (
    "context"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/repository"
    "example.com/training/api/internal/domain/valueobject"
)

type CreateTodoInput struct {
    TenantID string
    Title    string
}

type CreateTodoOutput struct {
    ID        string
    Title     string
    Completed bool
}

type CreateTodoUseCase struct {
    todoRepo repository.TodoRepository
}

func NewCreateTodoUseCase(todoRepo repository.TodoRepository) *CreateTodoUseCase {
    return &CreateTodoUseCase{todoRepo: todoRepo}
}

func (uc *CreateTodoUseCase) Execute(ctx context.Context, input CreateTodoInput) (*CreateTodoOutput, error) {
    // 値オブジェクトの生成（バリデーション含む）
    tenantID, err := valueobject.ParseTenantID(input.TenantID)
    if err != nil {
        return nil, err
    }

    title, err := valueobject.NewTodoTitle(input.Title)
    if err != nil {
        return nil, err
    }

    // エンティティの生成
    todo, err := entity.NewTodo(tenantID, title)
    if err != nil {
        return nil, err
    }

    // 永続化
    if err := uc.todoRepo.Save(ctx, todo); err != nil {
        return nil, err
    }

    return &CreateTodoOutput{
        ID:        todo.ID().String(),
        Title:     todo.Title().String(),
        Completed: todo.IsCompleted(),
    }, nil
}
```

### 3. インフラストラクチャ層 (`internal/infrastructure/`)

**責務**: 外部システムとの接続を実装する。

#### リポジトリ実装
```go
// postgres/todo_repository.go
package postgres

import (
    "context"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/repository"
    "example.com/training/api/internal/domain/valueobject"
    "github.com/jackc/pgx/v5/pgxpool"
)

type todoRepository struct {
    pool *pgxpool.Pool
}

func NewTodoRepository(pool *pgxpool.Pool) repository.TodoRepository {
    return &todoRepository{pool: pool}
}

func (r *todoRepository) Save(ctx context.Context, todo *entity.Todo) error {
    query := `
        INSERT INTO todos (id, tenant_id, title, completed, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6)
        ON CONFLICT (id) DO UPDATE SET
            title = EXCLUDED.title,
            completed = EXCLUDED.completed,
            updated_at = EXCLUDED.updated_at
    `
    _, err := r.pool.Exec(ctx, query,
        todo.ID().String(),
        todo.TenantID().String(),
        todo.Title().String(),
        todo.IsCompleted(),
        todo.CreatedAt(),
        todo.UpdatedAt(),
    )
    return err
}

func (r *todoRepository) FindByID(ctx context.Context, id valueobject.TodoID) (*entity.Todo, error) {
    // 実装...
}
```

#### gRPCハンドラー
```go
// handler/todo_handler.go
package handler

import (
    "context"
    todov1 "example.com/training/api/gen/todo/v1"
    "example.com/training/api/internal/infrastructure/grpc/mapper"
    todouc "example.com/training/api/internal/usecase/todo"
    "example.com/training/api/internal/shared/context"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type TodoHandler struct {
    todov1.UnimplementedTodoServiceServer
    createTodo *todouc.CreateTodoUseCase
    updateTodo *todouc.UpdateTodoUseCase
    deleteTodo *todouc.DeleteTodoUseCase
    listTodos  *todouc.ListTodosUseCase
}

func NewTodoHandler(
    createTodo *todouc.CreateTodoUseCase,
    updateTodo *todouc.UpdateTodoUseCase,
    deleteTodo *todouc.DeleteTodoUseCase,
    listTodos  *todouc.ListTodosUseCase,
) *TodoHandler {
    return &TodoHandler{
        createTodo: createTodo,
        updateTodo: updateTodo,
        deleteTodo: deleteTodo,
        listTodos:  listTodos,
    }
}

func (h *TodoHandler) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
    tenantID := sharedctx.GetTenantID(ctx)
    if tenantID == "" {
        return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
    }

    output, err := h.createTodo.Execute(ctx, todouc.CreateTodoInput{
        TenantID: tenantID,
        Title:    req.GetTitle(),
    })
    if err != nil {
        return nil, mapper.ToGRPCError(err)
    }

    return &todov1.CreateTodoResponse{
        Todo: mapper.ToProtoTodo(output),
    }, nil
}
```

## DDD原則の適用

### 1. ユビキタス言語
- コード内で使用する用語はドメインエキスパートと共通のものを使用
- 例: `Todo`, `complete`, `title` など

### 2. 境界づけられたコンテキスト
- 現在は単一のコンテキスト（Todo管理）
- 将来的に拡張する場合は、コンテキストごとにディレクトリを分離

### 3. 集約
- `Todo`は単一のエンティティとして集約ルート
- 複雑な関連がある場合は集約を明確に定義

### 4. 値オブジェクト
- 識別子（ID）や属性（Title）は値オブジェクトとして定義
- 不変性とバリデーションを内包

### 5. リポジトリパターン
- ドメイン層でインターフェースを定義
- インフラストラクチャ層で実装を提供
- DIP（依存性逆転の原則）を適用

## 依存性注入

### main.go での組み立て
```go
func main() {
    // インフラストラクチャ
    pool := postgres.NewConnectionPool(os.Getenv("DATABASE_URL"))
    todoRepo := postgres.NewTodoRepository(pool)

    // ユースケース
    createTodo := todouc.NewCreateTodoUseCase(todoRepo)
    updateTodo := todouc.NewUpdateTodoUseCase(todoRepo)
    deleteTodo := todouc.NewDeleteTodoUseCase(todoRepo)
    listTodos := todouc.NewListTodosUseCase(todoRepo)

    // ハンドラー
    todoHandler := handler.NewTodoHandler(createTodo, updateTodo, deleteTodo, listTodos)

    // gRPCサーバー
    server := grpc.NewServer(
        grpc.UnaryInterceptor(interceptor.TenantInterceptor()),
    )
    todov1.RegisterTodoServiceServer(server, todoHandler)

    // 起動
    lis, _ := net.Listen("tcp", ":50051")
    server.Serve(lis)
}
```

## テスト戦略

### 1. ドメイン層のテスト
- 純粋なユニットテスト
- 外部依存なし

### 2. ユースケース層のテスト
- モックリポジトリを使用
- ビジネスロジックのテスト

### 3. インフラストラクチャ層のテスト
- インテグレーションテスト
- テストDBまたはインメモリ実装を使用

## 注意事項

1. **過度な抽象化を避ける**: 必要になるまで抽象化しない
2. **ドメイン層の純粋性**: 外部パッケージへの依存を最小限に
3. **エラーハンドリング**: ドメインエラーを定義し、各層で適切に変換
4. **トランザクション**: ユースケース層で管理（必要に応じてUnit of Workパターン）
