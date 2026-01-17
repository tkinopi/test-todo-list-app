# Todo List App

Next.js (BFF) + Go (gRPC) + PostgreSQL のマルチテナント対応 Todo アプリケーション

## アーキテクチャ

```
┌─────────────┐      ┌─────────────┐      ┌─────────────┐
│   Browser   │─────▶│   Next.js   │─────▶│   Go API    │─────▶│  PostgreSQL │
│             │ HTTP │   (BFF)     │ gRPC │   Server    │      │             │
└─────────────┘      └─────────────┘      └─────────────┘      └─────────────┘
                      :3000               :50051 (gRPC)         :5432
                                          :8080  (health)
```

- **Next.js (BFF)**: Server Components + Server Actions でフロントエンドを提供。API Routes で gRPC クライアントとして Go API と通信
- **Go API**: gRPC サーバー。テナント ID による分離を interceptor で実現
- **PostgreSQL**: データ永続化

## 前提条件

- Docker & Docker Compose
- [buf](https://buf.build/docs/installation) (proto 生成用)
- Go 1.22+ (ローカル開発時)
- Node.js 20+ / Yarn (ローカル開発時)

```bash
# buf のインストール (macOS)
brew install bufbuild/buf/buf
```

## ディレクトリ構成

```
.
├── proto/                    # Protocol Buffers 定義
│   └── todo/v1/todo.proto
├── api/                      # Go gRPC サーバー
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── db/db.go
│   │   └── grpc/
│   │       ├── server.go
│   │       └── interceptor_tenant.go
│   └── gen/                  # 生成されるファイル (gitignore)
│       └── todo/v1/
├── web/                      # Next.js フロントエンド
│   ├── app/
│   │   ├── layout.tsx
│   │   ├── page.tsx
│   │   └── api/todos/
│   │       ├── route.ts
│   │       └── [id]/route.ts
│   ├── lib/grpc-client.ts
│   └── gen/                  # 生成されるファイル (gitignore)
│       └── todo/v1/
├── db/
│   ├── migrations/
│   └── seed.sql
├── buf.yaml                  # buf モジュール設定
├── buf.gen.yaml              # buf 生成設定
├── docker-compose.yml
├── Makefile
└── .env.example
```

## セットアップ

### 1. Proto ファイルの生成

```bash
make proto-gen
```

これにより以下が生成されます：
- `api/gen/todo/v1/` - Go 用 (protobuf + gRPC)
- `web/gen/todo/v1/` - TypeScript 用 (connect-es)

### 2. Go 依存関係の解決

```bash
cd api && go mod tidy && cd ..
```

### 3. サービスの起動

```bash
make up
```

### 4. DB マイグレーション

```bash
make migrate-up
```

### 5. (オプション) シードデータ投入

```bash
make seed
```

### 6. アクセス

http://localhost:3000

## 開発フロー

### Proto 定義を変更した場合

```bash
# 生成ファイルをクリーン & 再生成
make proto-clean && make proto-gen

# Go の依存関係を更新
cd api && go mod tidy && cd ..

# サービス再起動
make down && make up
```

### DB スキーマを変更した場合

1. `db/migrations/` に新しいマイグレーションファイルを追加
2. マイグレーション実行：
   ```bash
   make migrate-up
   ```

## Makefile コマンド一覧

| コマンド | 説明 |
|---------|------|
| `make up` | Docker Compose でサービスを起動 |
| `make down` | サービスを停止 |
| `make migrate-up` | DB マイグレーションを実行 |
| `make seed` | シードデータを投入 |
| `make proto-gen` | Proto ファイルから Go/TS コードを生成 |
| `make proto-clean` | 生成されたファイルを削除 |

## 環境変数

| 変数名 | デフォルト値 | 説明 |
|--------|-------------|------|
| `API_HTTP_PORT` | 8080 | Go API の HTTP ポート (health check) |
| `API_GRPC_PORT` | 50051 | Go API の gRPC ポート |
| `DATABASE_URL` | postgres://app:app@db:5432/app?sslmode=disable | DB 接続文字列 |
| `GRPC_API_ADDR` | api:50051 | Next.js から見た gRPC サーバーアドレス |

## API

### HTTP API (Next.js BFF)

すべてのリクエストに `X-Tenant-ID` ヘッダーが必要です。

| Method | Path | 説明 |
|--------|------|------|
| GET | /api/todos | Todo 一覧取得 |
| POST | /api/todos | Todo 作成 |
| PATCH | /api/todos/:id | Todo 更新 |
| DELETE | /api/todos/:id | Todo 削除 |

### gRPC API (Go)

`proto/todo/v1/todo.proto` を参照。メタデータ `x-tenant-id` が必須。

## ログ確認

```bash
# 全サービス
docker compose logs -f

# 特定のサービス
docker compose logs -f api
docker compose logs -f web
docker compose logs -f db
```

## トラブルシューティング

### Proto 生成でエラーが出る

buf がインストールされているか確認：
```bash
buf --version
```

### Go API が起動しない

依存関係を再解決：
```bash
cd api && go mod tidy && cd ..
make down && make up
```

### DB 接続エラー

DB コンテナが healthy か確認：
```bash
docker compose ps
```

### 型エラーが出る (TypeScript)

Proto を再生成：
```bash
make proto-clean && make proto-gen
```
