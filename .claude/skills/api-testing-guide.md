# API テストガイド

このスキルは、クリーンアーキテクチャ・DDDに基づいたAPIのテスト戦略と実装方法を提供します。

## テスト戦略

### テストピラミッド

```
                 /\
                /  \
               / E2E \         少量：システム全体の動作確認
              /______\
             /        \
            / 結合テスト \       中量：コンポーネント間の連携
           /__________\
          /            \
         /  ユニットテスト  \    大量：ビジネスロジックの検証
        /______________\
```

### 各層のテスト方針

| 層 | テスト種別 | 外部依存 | カバレッジ目標 |
|---|----------|---------|-------------|
| ドメイン層 | ユニットテスト | なし | 90%以上 |
| ユースケース層 | ユニットテスト | モック使用 | 80%以上 |
| インフラ層 | 結合テスト | 実DB/テストDB | 70%以上 |

## ディレクトリ構造

```
api/
├── internal/
│   ├── domain/
│   │   ├── entity/
│   │   │   ├── todo.go
│   │   │   └── todo_test.go
│   │   └── valueobject/
│   │       ├── todo_id.go
│   │       ├── todo_id_test.go
│   │       ├── todo_title.go
│   │       └── todo_title_test.go
│   ├── usecase/
│   │   └── todo/
│   │       ├── create_todo.go
│   │       ├── create_todo_test.go
│   │       └── mocks/
│   │           └── repository_mock.go
│   └── infrastructure/
│       └── persistence/
│           └── postgres/
│               ├── todo_repository.go
│               └── todo_repository_integration_test.go
└── testutil/                    # テストユーティリティ
    ├── fixtures/
    │   └── todo_fixtures.go
    └── testdb/
        └── testdb.go
```

## ドメイン層のテスト

### 値オブジェクトのテスト

```go
// internal/domain/valueobject/todo_title_test.go
package valueobject_test

import (
    "strings"
    "testing"
    "example.com/training/api/internal/domain/valueobject"
)

func TestNewTodoTitle(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        wantErr error
    }{
        {
            name:    "valid title",
            input:   "Buy groceries",
            wantErr: nil,
        },
        {
            name:    "empty title",
            input:   "",
            wantErr: valueobject.ErrTitleEmpty,
        },
        {
            name:    "title too long",
            input:   strings.Repeat("a", 201),
            wantErr: valueobject.ErrTitleTooLong,
        },
        {
            name:    "max length title",
            input:   strings.Repeat("a", 200),
            wantErr: nil,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            title, err := valueobject.NewTodoTitle(tt.input)

            if tt.wantErr != nil {
                if err != tt.wantErr {
                    t.Errorf("expected error %v, got %v", tt.wantErr, err)
                }
                return
            }

            if err != nil {
                t.Errorf("unexpected error: %v", err)
                return
            }

            if title.String() != tt.input {
                t.Errorf("expected %s, got %s", tt.input, title.String())
            }
        })
    }
}

func TestTodoTitle_Equals(t *testing.T) {
    title1, _ := valueobject.NewTodoTitle("Test")
    title2, _ := valueobject.NewTodoTitle("Test")
    title3, _ := valueobject.NewTodoTitle("Different")

    if !title1.Equals(title2) {
        t.Error("expected titles to be equal")
    }

    if title1.Equals(title3) {
        t.Error("expected titles to be different")
    }
}
```

### エンティティのテスト

```go
// internal/domain/entity/todo_test.go
package entity_test

import (
    "testing"
    "time"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/valueobject"
)

func TestNewTodo(t *testing.T) {
    tenantID, _ := valueobject.ParseTenantID("tenant-123")
    title, _ := valueobject.NewTodoTitle("Test Todo")

    todo, err := entity.NewTodo(tenantID, title)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if todo.ID().IsEmpty() {
        t.Error("expected ID to be set")
    }

    if !todo.TenantID().Equals(tenantID) {
        t.Error("tenant ID mismatch")
    }

    if !todo.Title().Equals(title) {
        t.Error("title mismatch")
    }

    if todo.IsCompleted() {
        t.Error("new todo should not be completed")
    }
}

func TestTodo_Complete(t *testing.T) {
    tenantID, _ := valueobject.ParseTenantID("tenant-123")
    title, _ := valueobject.NewTodoTitle("Test Todo")
    todo, _ := entity.NewTodo(tenantID, title)

    beforeUpdate := todo.UpdatedAt()
    time.Sleep(1 * time.Millisecond) // 時間差を作る

    todo.Complete()

    if !todo.IsCompleted() {
        t.Error("todo should be completed")
    }

    if !todo.UpdatedAt().After(beforeUpdate) {
        t.Error("updatedAt should be updated")
    }
}

func TestTodo_Uncomplete(t *testing.T) {
    tenantID, _ := valueobject.ParseTenantID("tenant-123")
    title, _ := valueobject.NewTodoTitle("Test Todo")
    todo, _ := entity.NewTodo(tenantID, title)
    todo.Complete()

    todo.Uncomplete()

    if todo.IsCompleted() {
        t.Error("todo should not be completed")
    }
}

func TestTodo_ChangeTitle(t *testing.T) {
    tenantID, _ := valueobject.ParseTenantID("tenant-123")
    originalTitle, _ := valueobject.NewTodoTitle("Original")
    todo, _ := entity.NewTodo(tenantID, originalTitle)

    newTitle, _ := valueobject.NewTodoTitle("New Title")
    todo.ChangeTitle(newTitle)

    if !todo.Title().Equals(newTitle) {
        t.Error("title should be updated")
    }
}
```

## ユースケース層のテスト

### モックの作成

```go
// internal/usecase/todo/mocks/repository_mock.go
package mocks

import (
    "context"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/valueobject"
)

type MockTodoRepository struct {
    FindByIDFunc          func(ctx context.Context, id valueobject.TodoID) (*entity.Todo, error)
    FindAllByTenantIDFunc func(ctx context.Context, tenantID valueobject.TenantID) ([]*entity.Todo, error)
    SaveFunc              func(ctx context.Context, todo *entity.Todo) error
    DeleteFunc            func(ctx context.Context, id valueobject.TodoID) error
}

func (m *MockTodoRepository) FindByID(ctx context.Context, id valueobject.TodoID) (*entity.Todo, error) {
    if m.FindByIDFunc != nil {
        return m.FindByIDFunc(ctx, id)
    }
    return nil, nil
}

func (m *MockTodoRepository) FindAllByTenantID(ctx context.Context, tenantID valueobject.TenantID) ([]*entity.Todo, error) {
    if m.FindAllByTenantIDFunc != nil {
        return m.FindAllByTenantIDFunc(ctx, tenantID)
    }
    return nil, nil
}

func (m *MockTodoRepository) Save(ctx context.Context, todo *entity.Todo) error {
    if m.SaveFunc != nil {
        return m.SaveFunc(ctx, todo)
    }
    return nil
}

func (m *MockTodoRepository) Delete(ctx context.Context, id valueobject.TodoID) error {
    if m.DeleteFunc != nil {
        return m.DeleteFunc(ctx, id)
    }
    return nil
}
```

### ユースケースのテスト

```go
// internal/usecase/todo/create_todo_test.go
package todo_test

import (
    "context"
    "errors"
    "testing"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/valueobject"
    "example.com/training/api/internal/usecase/todo"
    "example.com/training/api/internal/usecase/todo/mocks"
)

func TestCreateTodoUseCase_Execute(t *testing.T) {
    t.Run("success", func(t *testing.T) {
        mockRepo := &mocks.MockTodoRepository{
            SaveFunc: func(ctx context.Context, todo *entity.Todo) error {
                return nil
            },
        }

        uc := todo.NewCreateTodoUseCase(mockRepo)
        output, err := uc.Execute(context.Background(), todo.CreateTodoInput{
            TenantID: "tenant-123",
            Title:    "Test Todo",
        })

        if err != nil {
            t.Fatalf("unexpected error: %v", err)
        }

        if output.ID == "" {
            t.Error("expected ID to be set")
        }

        if output.Title != "Test Todo" {
            t.Errorf("expected title 'Test Todo', got %s", output.Title)
        }

        if output.Completed {
            t.Error("new todo should not be completed")
        }
    })

    t.Run("invalid tenant ID", func(t *testing.T) {
        mockRepo := &mocks.MockTodoRepository{}

        uc := todo.NewCreateTodoUseCase(mockRepo)
        _, err := uc.Execute(context.Background(), todo.CreateTodoInput{
            TenantID: "",
            Title:    "Test Todo",
        })

        if err == nil {
            t.Error("expected error for invalid tenant ID")
        }
    })

    t.Run("empty title", func(t *testing.T) {
        mockRepo := &mocks.MockTodoRepository{}

        uc := todo.NewCreateTodoUseCase(mockRepo)
        _, err := uc.Execute(context.Background(), todo.CreateTodoInput{
            TenantID: "tenant-123",
            Title:    "",
        })

        if !errors.Is(err, valueobject.ErrTitleEmpty) {
            t.Errorf("expected ErrTitleEmpty, got %v", err)
        }
    })

    t.Run("repository error", func(t *testing.T) {
        expectedErr := errors.New("database error")
        mockRepo := &mocks.MockTodoRepository{
            SaveFunc: func(ctx context.Context, todo *entity.Todo) error {
                return expectedErr
            },
        }

        uc := todo.NewCreateTodoUseCase(mockRepo)
        _, err := uc.Execute(context.Background(), todo.CreateTodoInput{
            TenantID: "tenant-123",
            Title:    "Test Todo",
        })

        if !errors.Is(err, expectedErr) {
            t.Errorf("expected database error, got %v", err)
        }
    })
}
```

## インフラストラクチャ層のテスト（結合テスト）

### テストDB設定

```go
// testutil/testdb/testdb.go
package testdb

import (
    "context"
    "fmt"
    "os"
    "testing"
    "github.com/jackc/pgx/v5/pgxpool"
)

func SetupTestDB(t *testing.T) *pgxpool.Pool {
    t.Helper()

    dsn := os.Getenv("TEST_DATABASE_URL")
    if dsn == "" {
        dsn = "postgres://postgres:postgres@localhost:5432/testdb?sslmode=disable"
    }

    pool, err := pgxpool.New(context.Background(), dsn)
    if err != nil {
        t.Fatalf("failed to connect to test database: %v", err)
    }

    // テーブルをクリーンアップ
    _, err = pool.Exec(context.Background(), "TRUNCATE TABLE todos CASCADE")
    if err != nil {
        t.Fatalf("failed to truncate tables: %v", err)
    }

    t.Cleanup(func() {
        pool.Close()
    })

    return pool
}
```

### リポジトリ結合テスト

```go
// internal/infrastructure/persistence/postgres/todo_repository_integration_test.go
//go:build integration

package postgres_test

import (
    "context"
    "testing"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/valueobject"
    "example.com/training/api/internal/infrastructure/persistence/postgres"
    "example.com/training/api/testutil/testdb"
)

func TestTodoRepository_Save(t *testing.T) {
    pool := testdb.SetupTestDB(t)
    repo := postgres.NewTodoRepository(pool)

    tenantID, _ := valueobject.ParseTenantID("tenant-123")
    title, _ := valueobject.NewTodoTitle("Test Todo")
    todo, _ := entity.NewTodo(tenantID, title)

    err := repo.Save(context.Background(), todo)
    if err != nil {
        t.Fatalf("failed to save todo: %v", err)
    }

    // 保存されたことを確認
    found, err := repo.FindByID(context.Background(), todo.ID())
    if err != nil {
        t.Fatalf("failed to find todo: %v", err)
    }

    if found == nil {
        t.Fatal("expected to find todo")
    }

    if !found.ID().Equals(todo.ID()) {
        t.Error("ID mismatch")
    }
}

func TestTodoRepository_FindByID_NotFound(t *testing.T) {
    pool := testdb.SetupTestDB(t)
    repo := postgres.NewTodoRepository(pool)

    nonExistentID := valueobject.NewTodoID()
    found, err := repo.FindByID(context.Background(), nonExistentID)

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if found != nil {
        t.Error("expected nil for non-existent todo")
    }
}

func TestTodoRepository_FindAllByTenantID(t *testing.T) {
    pool := testdb.SetupTestDB(t)
    repo := postgres.NewTodoRepository(pool)

    tenantID, _ := valueobject.ParseTenantID("tenant-123")
    otherTenantID, _ := valueobject.ParseTenantID("tenant-456")

    // tenant-123 に2つ作成
    for i := 0; i < 2; i++ {
        title, _ := valueobject.NewTodoTitle(fmt.Sprintf("Todo %d", i))
        todo, _ := entity.NewTodo(tenantID, title)
        repo.Save(context.Background(), todo)
    }

    // 別のテナントに1つ作成
    title, _ := valueobject.NewTodoTitle("Other Tenant Todo")
    otherTodo, _ := entity.NewTodo(otherTenantID, title)
    repo.Save(context.Background(), otherTodo)

    // tenant-123 の一覧取得
    todos, err := repo.FindAllByTenantID(context.Background(), tenantID)
    if err != nil {
        t.Fatalf("failed to list todos: %v", err)
    }

    if len(todos) != 2 {
        t.Errorf("expected 2 todos, got %d", len(todos))
    }
}

func TestTodoRepository_Delete(t *testing.T) {
    pool := testdb.SetupTestDB(t)
    repo := postgres.NewTodoRepository(pool)

    tenantID, _ := valueobject.ParseTenantID("tenant-123")
    title, _ := valueobject.NewTodoTitle("To Delete")
    todo, _ := entity.NewTodo(tenantID, title)

    // 保存
    repo.Save(context.Background(), todo)

    // 削除
    err := repo.Delete(context.Background(), todo.ID())
    if err != nil {
        t.Fatalf("failed to delete todo: %v", err)
    }

    // 存在しないことを確認
    found, _ := repo.FindByID(context.Background(), todo.ID())
    if found != nil {
        t.Error("todo should be deleted")
    }
}
```

## テストフィクスチャ

```go
// testutil/fixtures/todo_fixtures.go
package fixtures

import (
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/valueobject"
)

type TodoFixture struct {
    TenantID string
    Title    string
}

var DefaultTodoFixture = TodoFixture{
    TenantID: "tenant-test",
    Title:    "Test Todo",
}

func (f TodoFixture) Build() *entity.Todo {
    tenantID, _ := valueobject.ParseTenantID(f.TenantID)
    title, _ := valueobject.NewTodoTitle(f.Title)
    todo, _ := entity.NewTodo(tenantID, title)
    return todo
}

func (f TodoFixture) WithTitle(title string) TodoFixture {
    f.Title = title
    return f
}

func (f TodoFixture) WithTenantID(tenantID string) TodoFixture {
    f.TenantID = tenantID
    return f
}
```

## テストコマンド

### Makefile に追加

```makefile
# ユニットテスト
test:
	cd api && go test ./internal/domain/... ./internal/usecase/... -v

# 結合テスト
test-integration:
	cd api && go test ./internal/infrastructure/... -tags=integration -v

# 全テスト
test-all:
	cd api && go test ./... -tags=integration -v

# カバレッジ
test-coverage:
	cd api && go test ./... -coverprofile=coverage.out
	cd api && go tool cover -html=coverage.out -o coverage.html

# 特定パッケージのテスト
test-domain:
	cd api && go test ./internal/domain/... -v

test-usecase:
	cd api && go test ./internal/usecase/... -v
```

### docker-compose.yml にテストDB追加

```yaml
services:
  testdb:
    image: postgres:16
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: testdb
    ports:
      - "5433:5432"
    volumes:
      - testdb_data:/var/lib/postgresql/data

volumes:
  testdb_data:
```

## ベストプラクティス

### 1. テストの独立性
- 各テストは他のテストに依存しない
- テスト間でデータを共有しない
- テスト終了後にクリーンアップ

### 2. テストの可読性
- テスト名は振る舞いを説明する
- Arrange-Act-Assert パターンを使用
- テーブル駆動テストで網羅性を高める

### 3. テストのメンテナンス性
- ヘルパー関数とフィクスチャを活用
- マジックナンバーを避ける
- モックは最小限に

### 4. CI/CD 統合
```yaml
# .github/workflows/test.yml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_USER: postgres
          POSTGRES_PASSWORD: postgres
          POSTGRES_DB: testdb
        ports:
          - 5432:5432
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      - name: Run tests
        run: |
          cd api
          go test ./... -tags=integration -v
        env:
          TEST_DATABASE_URL: postgres://postgres:postgres@localhost:5432/testdb?sslmode=disable
```
