# API コードテンプレート集

このスキルは、クリーンアーキテクチャ・DDDに基づいたコードの雛形を提供します。

## 値オブジェクト テンプレート

### ID型の値オブジェクト
```go
// internal/domain/valueobject/{name}_id.go
package valueobject

import (
    "errors"
    "github.com/google/uuid"
)

var Err{Name}IDInvalid = errors.New("{name} ID is invalid")

type {Name}ID struct {
    value string
}

// NewXxxID は新しいIDを生成する
func New{Name}ID() {Name}ID {
    return {Name}ID{value: uuid.New().String()}
}

// Parse{Name}ID は文字列からIDを復元する
func Parse{Name}ID(s string) ({Name}ID, error) {
    if s == "" {
        return {Name}ID{}, Err{Name}IDInvalid
    }
    if _, err := uuid.Parse(s); err != nil {
        return {Name}ID{}, Err{Name}IDInvalid
    }
    return {Name}ID{value: s}, nil
}

func (id {Name}ID) String() string { return id.value }
func (id {Name}ID) IsEmpty() bool  { return id.value == "" }

// Equals は2つのIDが等しいか比較する
func (id {Name}ID) Equals(other {Name}ID) bool {
    return id.value == other.value
}
```

### 文字列型の値オブジェクト
```go
// internal/domain/valueobject/{name}.go
package valueobject

import "errors"

var (
    Err{Name}Empty   = errors.New("{name} cannot be empty")
    Err{Name}TooLong = errors.New("{name} cannot exceed {maxLength} characters")
)

const {name}MaxLength = {maxLength}

type {Name} struct {
    value string
}

func New{Name}(s string) ({Name}, error) {
    if s == "" {
        return {Name}{}, Err{Name}Empty
    }
    if len(s) > {name}MaxLength {
        return {Name}{}, Err{Name}TooLong
    }
    return {Name}{value: s}, nil
}

func (v {Name}) String() string { return v.value }

func (v {Name}) Equals(other {Name}) bool {
    return v.value == other.value
}
```

### Enum型の値オブジェクト
```go
// internal/domain/valueobject/{name}_status.go
package valueobject

import "errors"

var Err{Name}StatusInvalid = errors.New("invalid {name} status")

type {Name}Status int

const (
    {Name}StatusUnknown {Name}Status = iota
    {Name}StatusPending
    {Name}StatusActive
    {Name}StatusCompleted
)

func Parse{Name}Status(s string) ({Name}Status, error) {
    switch s {
    case "pending":
        return {Name}StatusPending, nil
    case "active":
        return {Name}StatusActive, nil
    case "completed":
        return {Name}StatusCompleted, nil
    default:
        return {Name}StatusUnknown, Err{Name}StatusInvalid
    }
}

func (s {Name}Status) String() string {
    switch s {
    case {Name}StatusPending:
        return "pending"
    case {Name}StatusActive:
        return "active"
    case {Name}StatusCompleted:
        return "completed"
    default:
        return "unknown"
    }
}

func (s {Name}Status) IsValid() bool {
    return s != {Name}StatusUnknown
}
```

## エンティティ テンプレート

```go
// internal/domain/entity/{name}.go
package entity

import (
    "time"
    "example.com/training/api/internal/domain/valueobject"
)

type {Name} struct {
    id        valueobject.{Name}ID
    tenantID  valueobject.TenantID
    // 他のフィールド
    createdAt time.Time
    updatedAt time.Time
}

// New{Name} は新しいエンティティを作成する（ファクトリメソッド）
func New{Name}(tenantID valueobject.TenantID /* 他の引数 */) (*{Name}, error) {
    now := time.Now()
    return &{Name}{
        id:        valueobject.New{Name}ID(),
        tenantID:  tenantID,
        createdAt: now,
        updatedAt: now,
    }, nil
}

// Reconstruct{Name} はDBから復元する際に使用する
func Reconstruct{Name}(
    id valueobject.{Name}ID,
    tenantID valueobject.TenantID,
    // 他の引数
    createdAt, updatedAt time.Time,
) *{Name} {
    return &{Name}{
        id:        id,
        tenantID:  tenantID,
        createdAt: createdAt,
        updatedAt: updatedAt,
    }
}

// ビジネスロジックメソッド
func (e *{Name}) DoSomething() error {
    // ビジネスルールを実装
    e.updatedAt = time.Now()
    return nil
}

// Getters
func (e *{Name}) ID() valueobject.{Name}ID        { return e.id }
func (e *{Name}) TenantID() valueobject.TenantID  { return e.tenantID }
func (e *{Name}) CreatedAt() time.Time            { return e.createdAt }
func (e *{Name}) UpdatedAt() time.Time            { return e.updatedAt }
```

## リポジトリインターフェース テンプレート

```go
// internal/domain/repository/{name}_repository.go
package repository

import (
    "context"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/valueobject"
)

type {Name}Repository interface {
    // 単一取得
    FindByID(ctx context.Context, id valueobject.{Name}ID) (*entity.{Name}, error)

    // 複数取得
    FindAllByTenantID(ctx context.Context, tenantID valueobject.TenantID) ([]*entity.{Name}, error)

    // 保存（作成・更新）
    Save(ctx context.Context, entity *entity.{Name}) error

    // 削除
    Delete(ctx context.Context, id valueobject.{Name}ID) error

    // 存在確認
    Exists(ctx context.Context, id valueobject.{Name}ID) (bool, error)
}
```

## ユースケース テンプレート

### 作成ユースケース
```go
// internal/usecase/{name}/create_{name}.go
package {name}

import (
    "context"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/repository"
    "example.com/training/api/internal/domain/valueobject"
)

type Create{Name}Input struct {
    TenantID string
    // 他の入力フィールド
}

type Create{Name}Output struct {
    ID string
    // 他の出力フィールド
}

type Create{Name}UseCase struct {
    repo repository.{Name}Repository
}

func NewCreate{Name}UseCase(repo repository.{Name}Repository) *Create{Name}UseCase {
    return &Create{Name}UseCase{repo: repo}
}

func (uc *Create{Name}UseCase) Execute(ctx context.Context, input Create{Name}Input) (*Create{Name}Output, error) {
    // 1. 値オブジェクトの生成
    tenantID, err := valueobject.ParseTenantID(input.TenantID)
    if err != nil {
        return nil, err
    }

    // 2. エンティティの生成
    newEntity, err := entity.New{Name}(tenantID)
    if err != nil {
        return nil, err
    }

    // 3. 永続化
    if err := uc.repo.Save(ctx, newEntity); err != nil {
        return nil, err
    }

    // 4. 出力の生成
    return &Create{Name}Output{
        ID: newEntity.ID().String(),
    }, nil
}
```

### 更新ユースケース
```go
// internal/usecase/{name}/update_{name}.go
package {name}

import (
    "context"
    "example.com/training/api/internal/domain/repository"
    "example.com/training/api/internal/domain/valueobject"
    "example.com/training/api/internal/shared/errors"
)

type Update{Name}Input struct {
    TenantID string
    ID       string
    // 更新するフィールド
}

type Update{Name}Output struct {
    ID string
    // 他の出力フィールド
}

type Update{Name}UseCase struct {
    repo repository.{Name}Repository
}

func NewUpdate{Name}UseCase(repo repository.{Name}Repository) *Update{Name}UseCase {
    return &Update{Name}UseCase{repo: repo}
}

func (uc *Update{Name}UseCase) Execute(ctx context.Context, input Update{Name}Input) (*Update{Name}Output, error) {
    // 1. IDのパース
    id, err := valueobject.Parse{Name}ID(input.ID)
    if err != nil {
        return nil, err
    }

    // 2. エンティティの取得
    existingEntity, err := uc.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    if existingEntity == nil {
        return nil, errors.ErrNotFound
    }

    // 3. テナントIDの検証
    tenantID, err := valueobject.ParseTenantID(input.TenantID)
    if err != nil {
        return nil, err
    }
    if !existingEntity.TenantID().Equals(tenantID) {
        return nil, errors.ErrForbidden
    }

    // 4. エンティティの更新
    // existingEntity.UpdateXxx(...)

    // 5. 永続化
    if err := uc.repo.Save(ctx, existingEntity); err != nil {
        return nil, err
    }

    // 6. 出力の生成
    return &Update{Name}Output{
        ID: existingEntity.ID().String(),
    }, nil
}
```

### 削除ユースケース
```go
// internal/usecase/{name}/delete_{name}.go
package {name}

import (
    "context"
    "example.com/training/api/internal/domain/repository"
    "example.com/training/api/internal/domain/valueobject"
    "example.com/training/api/internal/shared/errors"
)

type Delete{Name}Input struct {
    TenantID string
    ID       string
}

type Delete{Name}UseCase struct {
    repo repository.{Name}Repository
}

func NewDelete{Name}UseCase(repo repository.{Name}Repository) *Delete{Name}UseCase {
    return &Delete{Name}UseCase{repo: repo}
}

func (uc *Delete{Name}UseCase) Execute(ctx context.Context, input Delete{Name}Input) error {
    // 1. IDのパース
    id, err := valueobject.Parse{Name}ID(input.ID)
    if err != nil {
        return err
    }

    // 2. エンティティの取得（存在確認・権限確認）
    existingEntity, err := uc.repo.FindByID(ctx, id)
    if err != nil {
        return err
    }
    if existingEntity == nil {
        return errors.ErrNotFound
    }

    // 3. テナントIDの検証
    tenantID, err := valueobject.ParseTenantID(input.TenantID)
    if err != nil {
        return err
    }
    if !existingEntity.TenantID().Equals(tenantID) {
        return errors.ErrForbidden
    }

    // 4. 削除
    return uc.repo.Delete(ctx, id)
}
```

### 一覧取得ユースケース
```go
// internal/usecase/{name}/list_{name}s.go
package {name}

import (
    "context"
    "example.com/training/api/internal/domain/repository"
    "example.com/training/api/internal/domain/valueobject"
)

type List{Name}sInput struct {
    TenantID string
}

type List{Name}sOutput struct {
    Items []List{Name}sItem
}

type List{Name}sItem struct {
    ID string
    // 他のフィールド
}

type List{Name}sUseCase struct {
    repo repository.{Name}Repository
}

func NewList{Name}sUseCase(repo repository.{Name}Repository) *List{Name}sUseCase {
    return &List{Name}sUseCase{repo: repo}
}

func (uc *List{Name}sUseCase) Execute(ctx context.Context, input List{Name}sInput) (*List{Name}sOutput, error) {
    // 1. テナントIDのパース
    tenantID, err := valueobject.ParseTenantID(input.TenantID)
    if err != nil {
        return nil, err
    }

    // 2. エンティティの取得
    entities, err := uc.repo.FindAllByTenantID(ctx, tenantID)
    if err != nil {
        return nil, err
    }

    // 3. 出力の生成
    items := make([]List{Name}sItem, len(entities))
    for i, e := range entities {
        items[i] = List{Name}sItem{
            ID: e.ID().String(),
        }
    }

    return &List{Name}sOutput{Items: items}, nil
}
```

## リポジトリ実装 テンプレート

```go
// internal/infrastructure/persistence/postgres/{name}_repository.go
package postgres

import (
    "context"
    "errors"
    "example.com/training/api/internal/domain/entity"
    "example.com/training/api/internal/domain/repository"
    "example.com/training/api/internal/domain/valueobject"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type {name}Repository struct {
    pool *pgxpool.Pool
}

func New{Name}Repository(pool *pgxpool.Pool) repository.{Name}Repository {
    return &{name}Repository{pool: pool}
}

func (r *{name}Repository) FindByID(ctx context.Context, id valueobject.{Name}ID) (*entity.{Name}, error) {
    query := `
        SELECT id, tenant_id, created_at, updated_at
        FROM {table_name}
        WHERE id = $1
    `

    row := r.pool.QueryRow(ctx, query, id.String())

    var (
        idStr       string
        tenantIDStr string
        createdAt   time.Time
        updatedAt   time.Time
    )

    err := row.Scan(&idStr, &tenantIDStr, &createdAt, &updatedAt)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, nil
        }
        return nil, err
    }

    entityID, _ := valueobject.Parse{Name}ID(idStr)
    tenantID, _ := valueobject.ParseTenantID(tenantIDStr)

    return entity.Reconstruct{Name}(entityID, tenantID, createdAt, updatedAt), nil
}

func (r *{name}Repository) FindAllByTenantID(ctx context.Context, tenantID valueobject.TenantID) ([]*entity.{Name}, error) {
    query := `
        SELECT id, tenant_id, created_at, updated_at
        FROM {table_name}
        WHERE tenant_id = $1
        ORDER BY created_at DESC
    `

    rows, err := r.pool.Query(ctx, query, tenantID.String())
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var result []*entity.{Name}
    for rows.Next() {
        var (
            idStr       string
            tenantIDStr string
            createdAt   time.Time
            updatedAt   time.Time
        )

        if err := rows.Scan(&idStr, &tenantIDStr, &createdAt, &updatedAt); err != nil {
            return nil, err
        }

        entityID, _ := valueobject.Parse{Name}ID(idStr)
        tid, _ := valueobject.ParseTenantID(tenantIDStr)

        result = append(result, entity.Reconstruct{Name}(entityID, tid, createdAt, updatedAt))
    }

    return result, rows.Err()
}

func (r *{name}Repository) Save(ctx context.Context, e *entity.{Name}) error {
    query := `
        INSERT INTO {table_name} (id, tenant_id, created_at, updated_at)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (id) DO UPDATE SET
            updated_at = EXCLUDED.updated_at
    `

    _, err := r.pool.Exec(ctx, query,
        e.ID().String(),
        e.TenantID().String(),
        e.CreatedAt(),
        e.UpdatedAt(),
    )

    return err
}

func (r *{name}Repository) Delete(ctx context.Context, id valueobject.{Name}ID) error {
    query := `DELETE FROM {table_name} WHERE id = $1`
    _, err := r.pool.Exec(ctx, query, id.String())
    return err
}

func (r *{name}Repository) Exists(ctx context.Context, id valueobject.{Name}ID) (bool, error) {
    query := `SELECT EXISTS(SELECT 1 FROM {table_name} WHERE id = $1)`

    var exists bool
    err := r.pool.QueryRow(ctx, query, id.String()).Scan(&exists)
    return exists, err
}
```

## gRPCハンドラー テンプレート

```go
// internal/infrastructure/grpc/handler/{name}_handler.go
package handler

import (
    "context"
    {name}v1 "example.com/training/api/gen/{name}/v1"
    "example.com/training/api/internal/infrastructure/grpc/mapper"
    {name}uc "example.com/training/api/internal/usecase/{name}"
    sharedctx "example.com/training/api/internal/shared/context"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type {Name}Handler struct {
    {name}v1.Unimplemented{Name}ServiceServer
    create{Name} *{name}uc.Create{Name}UseCase
    update{Name} *{name}uc.Update{Name}UseCase
    delete{Name} *{name}uc.Delete{Name}UseCase
    list{Name}s  *{name}uc.List{Name}sUseCase
}

func New{Name}Handler(
    create{Name} *{name}uc.Create{Name}UseCase,
    update{Name} *{name}uc.Update{Name}UseCase,
    delete{Name} *{name}uc.Delete{Name}UseCase,
    list{Name}s  *{name}uc.List{Name}sUseCase,
) *{Name}Handler {
    return &{Name}Handler{
        create{Name}: create{Name},
        update{Name}: update{Name},
        delete{Name}: delete{Name},
        list{Name}s:  list{Name}s,
    }
}

func (h *{Name}Handler) Create{Name}(ctx context.Context, req *{name}v1.Create{Name}Request) (*{name}v1.Create{Name}Response, error) {
    tenantID := sharedctx.GetTenantID(ctx)
    if tenantID == "" {
        return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
    }

    output, err := h.create{Name}.Execute(ctx, {name}uc.Create{Name}Input{
        TenantID: tenantID,
        // 他のフィールド
    })
    if err != nil {
        return nil, mapper.ToGRPCError(err)
    }

    return &{name}v1.Create{Name}Response{
        // レスポンス
    }, nil
}

func (h *{Name}Handler) Update{Name}(ctx context.Context, req *{name}v1.Update{Name}Request) (*{name}v1.Update{Name}Response, error) {
    tenantID := sharedctx.GetTenantID(ctx)
    if tenantID == "" {
        return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
    }

    output, err := h.update{Name}.Execute(ctx, {name}uc.Update{Name}Input{
        TenantID: tenantID,
        ID:       req.GetId(),
        // 他のフィールド
    })
    if err != nil {
        return nil, mapper.ToGRPCError(err)
    }

    return &{name}v1.Update{Name}Response{
        // レスポンス
    }, nil
}

func (h *{Name}Handler) Delete{Name}(ctx context.Context, req *{name}v1.Delete{Name}Request) (*{name}v1.Delete{Name}Response, error) {
    tenantID := sharedctx.GetTenantID(ctx)
    if tenantID == "" {
        return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
    }

    err := h.delete{Name}.Execute(ctx, {name}uc.Delete{Name}Input{
        TenantID: tenantID,
        ID:       req.GetId(),
    })
    if err != nil {
        return nil, mapper.ToGRPCError(err)
    }

    return &{name}v1.Delete{Name}Response{}, nil
}

func (h *{Name}Handler) List{Name}s(ctx context.Context, req *{name}v1.List{Name}sRequest) (*{name}v1.List{Name}sResponse, error) {
    tenantID := sharedctx.GetTenantID(ctx)
    if tenantID == "" {
        return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
    }

    output, err := h.list{Name}s.Execute(ctx, {name}uc.List{Name}sInput{
        TenantID: tenantID,
    })
    if err != nil {
        return nil, mapper.ToGRPCError(err)
    }

    return &{name}v1.List{Name}sResponse{
        // レスポンス
    }, nil
}
```

## エラーマッパー テンプレート

```go
// internal/infrastructure/grpc/mapper/error_mapper.go
package mapper

import (
    "errors"
    "example.com/training/api/internal/domain/valueobject"
    sharederrors "example.com/training/api/internal/shared/errors"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

func ToGRPCError(err error) error {
    if err == nil {
        return nil
    }

    // ドメインエラーのマッピング
    switch {
    case errors.Is(err, sharederrors.ErrNotFound):
        return status.Error(codes.NotFound, err.Error())
    case errors.Is(err, sharederrors.ErrForbidden):
        return status.Error(codes.PermissionDenied, err.Error())
    case errors.Is(err, valueobject.ErrTodoIDInvalid):
        return status.Error(codes.InvalidArgument, err.Error())
    case errors.Is(err, valueobject.ErrTitleEmpty):
        return status.Error(codes.InvalidArgument, err.Error())
    case errors.Is(err, valueobject.ErrTitleTooLong):
        return status.Error(codes.InvalidArgument, err.Error())
    default:
        return status.Error(codes.Internal, "internal server error")
    }
}
```

## 共有エラー テンプレート

```go
// internal/shared/errors/errors.go
package errors

import "errors"

var (
    ErrNotFound     = errors.New("resource not found")
    ErrForbidden    = errors.New("access denied")
    ErrConflict     = errors.New("resource conflict")
    ErrInternal     = errors.New("internal error")
)
```

## コンテキストヘルパー テンプレート

```go
// internal/shared/context/tenant.go
package context

import "context"

type tenantIDKey struct{}

func WithTenantID(ctx context.Context, tenantID string) context.Context {
    return context.WithValue(ctx, tenantIDKey{}, tenantID)
}

func GetTenantID(ctx context.Context) string {
    if v := ctx.Value(tenantIDKey{}); v != nil {
        return v.(string)
    }
    return ""
}
```
