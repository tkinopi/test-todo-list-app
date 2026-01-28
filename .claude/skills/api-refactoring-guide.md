# API リファクタリングガイド

このスキルは、既存のAPIコードをクリーンアーキテクチャ・DDD構造へリファクタリングする手順を提供します。

## 現状分析

### 現在の構造
```
api/
├── cmd/server/main.go           # エントリーポイント + 初期化
├── internal/
│   ├── db/db.go                 # DB接続
│   └── grpc/
│       ├── server.go            # gRPCハンドラー + ビジネスロジック
│       └── interceptor_tenant.go # テナントインターセプター
└── gen/                         # 生成コード
```

### 問題点
1. `server.go`にビジネスロジック、データアクセス、プレゼンテーションが混在
2. テスタビリティが低い
3. ドメインモデルが存在しない
4. 依存関係が逆転していない

## リファクタリング手順

### Phase 1: ドメイン層の作成

**目標**: ビジネスルールを独立した層として抽出

#### Step 1.1: 値オブジェクトの作成
```bash
mkdir -p api/internal/domain/valueobject
```

作成するファイル:
- `api/internal/domain/valueobject/todo_id.go`
- `api/internal/domain/valueobject/tenant_id.go`
- `api/internal/domain/valueobject/todo_title.go`
- `api/internal/domain/valueobject/errors.go`

#### Step 1.2: エンティティの作成
```bash
mkdir -p api/internal/domain/entity
```

作成するファイル:
- `api/internal/domain/entity/todo.go`

#### Step 1.3: リポジトリインターフェースの定義
```bash
mkdir -p api/internal/domain/repository
```

作成するファイル:
- `api/internal/domain/repository/todo_repository.go`

### Phase 2: ユースケース層の作成

**目標**: アプリケーションロジックを独立させる

#### Step 2.1: ユースケースの作成
```bash
mkdir -p api/internal/usecase/todo
```

作成するファイル:
- `api/internal/usecase/todo/create_todo.go`
- `api/internal/usecase/todo/update_todo.go`
- `api/internal/usecase/todo/delete_todo.go`
- `api/internal/usecase/todo/list_todos.go`
- `api/internal/usecase/todo/dto.go`

### Phase 3: インフラストラクチャ層の作成

**目標**: 外部システムとの接続を実装

#### Step 3.1: リポジトリ実装
```bash
mkdir -p api/internal/infrastructure/persistence/postgres
```

作成するファイル:
- `api/internal/infrastructure/persistence/postgres/connection.go`
- `api/internal/infrastructure/persistence/postgres/todo_repository.go`

#### Step 3.2: gRPCアダプターの移行
```bash
mkdir -p api/internal/infrastructure/grpc/handler
mkdir -p api/internal/infrastructure/grpc/interceptor
mkdir -p api/internal/infrastructure/grpc/mapper
```

作成するファイル:
- `api/internal/infrastructure/grpc/server.go`
- `api/internal/infrastructure/grpc/handler/todo_handler.go`
- `api/internal/infrastructure/grpc/interceptor/tenant.go`
- `api/internal/infrastructure/grpc/mapper/todo_mapper.go`
- `api/internal/infrastructure/grpc/mapper/error_mapper.go`

### Phase 4: 共有カーネルの作成

```bash
mkdir -p api/internal/shared/errors
mkdir -p api/internal/shared/context
```

作成するファイル:
- `api/internal/shared/errors/errors.go`
- `api/internal/shared/context/tenant.go`

### Phase 5: main.goの更新

依存性注入を使用して各層を組み立てる。

## 段階的移行戦略

### 方針: Strangler Fig パターン

1. **新しい構造を並行して作成**: 既存コードを壊さない
2. **機能ごとに移行**: 1つのエンドポイントずつ移行
3. **旧コードを削除**: 全機能移行後に削除

### 移行順序

1. `ListTodos` - 最もシンプルな読み取り操作
2. `CreateTodo` - 基本的な書き込み操作
3. `UpdateTodo` - 更新操作
4. `DeleteTodo` - 削除操作

### 各エンドポイントの移行手順

```
1. ドメインモデルが既存の場合はスキップ、なければ作成
2. ユースケースを作成
3. リポジトリメソッドを実装
4. gRPCハンドラーを更新
5. main.goで依存性を注入
6. テストを実行して動作確認
7. 古いコードを削除
```

## コード変換例

### Before: server.go（混在状態）
```go
func (s *todoServer) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
    title := req.GetTitle()
    if title == "" {
        return nil, status.Error(codes.InvalidArgument, "title is required")
    }

    tenantID := ctx.Value(tenantIDKey{}).(string)

    var id string
    err := s.pool.QueryRow(ctx,
        `INSERT INTO todos (tenant_id, title, completed) VALUES ($1, $2, false) RETURNING id`,
        tenantID, title,
    ).Scan(&id)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to create todo: %v", err)
    }

    return &todov1.CreateTodoResponse{
        Todo: &todov1.Todo{Id: id, Title: title, Completed: false},
    }, nil
}
```

### After: 分離された構造

**handler/todo_handler.go**
```go
func (h *TodoHandler) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
    tenantID := sharedctx.GetTenantID(ctx)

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

**usecase/todo/create_todo.go**
```go
func (uc *CreateTodoUseCase) Execute(ctx context.Context, input CreateTodoInput) (*CreateTodoOutput, error) {
    tenantID, err := valueobject.ParseTenantID(input.TenantID)
    if err != nil {
        return nil, err
    }

    title, err := valueobject.NewTodoTitle(input.Title)
    if err != nil {
        return nil, err
    }

    todo, err := entity.NewTodo(tenantID, title)
    if err != nil {
        return nil, err
    }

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

**persistence/postgres/todo_repository.go**
```go
func (r *todoRepository) Save(ctx context.Context, todo *entity.Todo) error {
    _, err := r.pool.Exec(ctx,
        `INSERT INTO todos (id, tenant_id, title, completed, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6)
         ON CONFLICT (id) DO UPDATE SET
             title = EXCLUDED.title,
             completed = EXCLUDED.completed,
             updated_at = EXCLUDED.updated_at`,
        todo.ID().String(),
        todo.TenantID().String(),
        todo.Title().String(),
        todo.IsCompleted(),
        todo.CreatedAt(),
        todo.UpdatedAt(),
    )
    return err
}
```

## テスト追加

### ディレクトリ構造
```
api/
├── internal/
│   ├── domain/
│   │   ├── entity/
│   │   │   └── todo_test.go
│   │   └── valueobject/
│   │       ├── todo_id_test.go
│   │       └── todo_title_test.go
│   ├── usecase/
│   │   └── todo/
│   │       ├── create_todo_test.go
│   │       └── mocks/
│   │           └── todo_repository_mock.go
│   └── infrastructure/
│       └── persistence/
│           └── postgres/
│               └── todo_repository_test.go  # integration test
```

### モック生成
```bash
# mockgenを使用
go install github.com/golang/mock/mockgen@latest

mockgen -source=internal/domain/repository/todo_repository.go \
        -destination=internal/usecase/todo/mocks/todo_repository_mock.go \
        -package=mocks
```

## チェックリスト

### Phase 1 完了条件
- [ ] 全ての値オブジェクトが作成され、バリデーションが実装されている
- [ ] エンティティがビジネスルールを内包している
- [ ] リポジトリインターフェースが定義されている

### Phase 2 完了条件
- [ ] 全てのユースケースが独立して実装されている
- [ ] 入出力DTOが定義されている
- [ ] ドメイン層のみに依存している

### Phase 3 完了条件
- [ ] PostgreSQLリポジトリが実装されている
- [ ] gRPCハンドラーがユースケースを呼び出している
- [ ] マッパーがProto↔Domain変換を行っている

### Phase 4 完了条件
- [ ] main.goで依存性注入が行われている
- [ ] 全てのエンドポイントが動作する
- [ ] 旧コードが削除されている

### Phase 5 完了条件
- [ ] ユニットテストが作成されている
- [ ] インテグレーションテストが作成されている
- [ ] テストカバレッジが十分である
