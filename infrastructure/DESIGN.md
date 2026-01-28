# Todo List App - AWS Infrastructure 設計書

## 1. 概要

このドキュメントは、Todo List アプリケーションを AWS にデプロイするための Infrastructure as Code (Terraform) の設計を記述します。

### 1.1 アプリケーション構成

```
┌─────────────────┐     gRPC      ┌─────────────────┐     SQL       ┌─────────────────┐
│   Web (Next.js) │ ──────────────▶│   API (Go/gRPC) │ ─────────────▶│   PostgreSQL    │
│   Port: 3000    │               │   Port: 50051   │               │   Port: 5432    │
└─────────────────┘               └─────────────────┘               └─────────────────┘
```

### 1.2 設計方針

- **ドメインなし**: Route53でのドメイン取得・管理は行わない
- **最小構成**: 必要なリソースのみを作成
- **開発環境向け**: コスト最適化を重視
- **EKS使用**: Kubernetesでコンテナオーケストレーション

---

## 2. アーキテクチャ図

```
                                    ┌──────────────────────────────────────────────────────────────┐
                                    │                         AWS Cloud                            │
                                    │                                                              │
┌──────────┐                        │  ┌────────────────────────────────────────────────────────┐  │
│          │                        │  │                          VPC                           │  │
│  User    │                        │  │                     10.0.0.0/16                        │  │
│          │                        │  │                                                        │  │
└────┬─────┘                        │  │  ┌──────────────────────────────────────────────────┐  │  │
     │                              │  │  │              Public Subnets (3 AZs)              │  │  │
     │ HTTPS                        │  │  │           10.0.0.0/24, 10.0.1.0/24, ...          │  │  │
     ▼                              │  │  │                                                  │  │  │
┌──────────┐                        │  │  │  ┌─────────────────────────────────────────┐    │  │  │
│   ALB    │◀───────────────────────┼──┼──┼──│     Application Load Balancer           │    │  │  │
│ (Public) │                        │  │  │  │     (Internet-facing)                   │    │  │  │
└────┬─────┘                        │  │  │  └─────────────────────────────────────────┘    │  │  │
     │                              │  │  │                                                  │  │  │
     │ HTTP                         │  │  │  ┌─────────────────────────────────────────┐    │  │  │
     │                              │  │  │  │         NAT Gateway                      │    │  │  │
     │                              │  │  │  └─────────────────────────────────────────┘    │  │  │
     │                              │  │  └──────────────────────────────────────────────────┘  │  │
     │                              │  │                                                        │  │
     │                              │  │  ┌──────────────────────────────────────────────────┐  │  │
     │                              │  │  │             Private Subnets (3 AZs)              │  │  │
     │                              │  │  │           10.0.10.0/24, 10.0.11.0/24, ...        │  │  │
     │                              │  │  │                                                  │  │  │
     ▼                              │  │  │  ┌─────────────────────────────────────────┐    │  │  │
┌──────────────────────────────────────┼──┼──│           EKS Cluster                   │    │  │  │
│                                   │  │  │  │         (Kubernetes 1.29)               │    │  │  │
│  ┌─────────────┐ gRPC ┌─────────────┐  │  │  │                                        │    │  │  │
│  │    Web      │─────▶│    API      │  │  │  │  ┌─────────┐  ┌─────────┐             │    │  │  │
│  │  (Next.js)  │      │   (Go)      │  │  │  │  │  Node   │  │  Node   │  ...        │    │  │  │
│  │  Pod x 2    │      │  Pod x 2    │  │  │  │  │ (t3.med)│  │ (t3.med)│             │    │  │  │
│  └─────────────┘      └─────────────┘  │  │  │  └─────────┘  └─────────┘             │    │  │  │
│                                   │  │  │  └─────────────────────────────────────────┘    │  │  │
└──────────────────────────────────────┼──┼──│                                              │  │  │
                                    │  │  │  │                     │                        │  │  │
                                    │  │  │  │                     │ SQL (Port 5432)        │  │  │
                                    │  │  │  │                     ▼                        │  │  │
                                    │  │  │  │  ┌─────────────────────────────────────────┐ │  │  │
                                    │  │  │  │  │         RDS PostgreSQL                  │ │  │  │
                                    │  │  │  │  │         (db.t3.micro)                   │ │  │  │
                                    │  │  │  │  │         Multi-AZ: No (dev)              │ │  │  │
                                    │  │  │  │  └─────────────────────────────────────────┘ │  │  │
                                    │  │  └──────────────────────────────────────────────────┘  │  │
                                    │  └────────────────────────────────────────────────────────┘  │
                                    │                                                              │
                                    │  ┌────────────────────────────────────────────────────────┐  │
                                    │  │                     ECR                                │  │
                                    │  │  ┌─────────────┐  ┌─────────────┐                     │  │
                                    │  │  │ todo-web    │  │ todo-api    │                     │  │
                                    │  │  │ repository  │  │ repository  │                     │  │
                                    │  │  └─────────────┘  └─────────────┘                     │  │
                                    │  └────────────────────────────────────────────────────────┘  │
                                    └──────────────────────────────────────────────────────────────┘
```

---

## 3. 作成するAWSリソース一覧

### 3.1 必須リソース

| リソース | 用途 | 仕様 |
|---------|------|------|
| VPC | ネットワーク基盤 | 10.0.0.0/16 |
| Public Subnet x 3 | ALB, NAT Gateway配置 | 各AZに1つ |
| Private Subnet x 3 | EKS Nodes, RDS配置 | 各AZに1つ |
| Internet Gateway | インターネット接続 | 1つ |
| NAT Gateway | Private Subnetからの外部通信 | 1つ（コスト削減） |
| EKS Cluster | Kubernetes管理 | v1.29 |
| EKS Node Group | ワーカーノード | t3.medium x 2 |
| RDS PostgreSQL | データベース | db.t3.micro |
| ALB | ロードバランサー | Internet-facing |
| ECR | コンテナイメージ保存 | 2リポジトリ |
| Security Groups | アクセス制御 | 複数 |
| IAM Roles | 権限管理 | EKS用 |

### 3.2 オプショナル（今回は作成しない）

| リソース | 理由 |
|---------|------|
| Route53 | ドメイン不要 |
| ACM | HTTPSはALBのデフォルト証明書で対応可能 |
| CloudFront | CDN不要 |
| WAF | 開発環境のため不要 |
| CloudTrail | 監査ログ不要 |

---

## 4. ディレクトリ構造

```
infrastructure/
├── DESIGN.md                    # 本ドキュメント
├── terraform/
│   ├── environments/
│   │   └── dev/                 # 開発環境
│   │       ├── main.tf          # メインエントリーポイント
│   │       ├── variables.tf     # 変数定義
│   │       ├── outputs.tf       # 出力定義
│   │       ├── providers.tf     # プロバイダー設定
│   │       ├── backend.tf       # Terraformバックエンド（ローカル）
│   │       └── terraform.tfvars # 環境変数
│   │
│   └── modules/
│       ├── vpc/                 # VPCモジュール
│       │   ├── main.tf
│       │   ├── variables.tf
│       │   └── outputs.tf
│       │
│       ├── eks/                 # EKSモジュール
│       │   ├── main.tf
│       │   ├── variables.tf
│       │   └── outputs.tf
│       │
│       ├── rds/                 # RDSモジュール
│       │   ├── main.tf
│       │   ├── variables.tf
│       │   └── outputs.tf
│       │
│       ├── alb/                 # ALBモジュール
│       │   ├── main.tf
│       │   ├── variables.tf
│       │   └── outputs.tf
│       │
│       ├── ecr/                 # ECRモジュール
│       │   ├── main.tf
│       │   ├── variables.tf
│       │   └── outputs.tf
│       │
│       └── security-group/      # セキュリティグループモジュール
│           ├── main.tf
│           ├── variables.tf
│           └── outputs.tf
│
└── kubernetes/
    ├── base/                    # 共通マニフェスト
    │   ├── namespace.yaml
    │   ├── api-deployment.yaml
    │   ├── api-service.yaml
    │   ├── web-deployment.yaml
    │   ├── web-service.yaml
    │   └── ingress.yaml
    │
    └── overlays/
        └── dev/                 # 開発環境オーバーレイ
            └── kustomization.yaml
```

---

## 5. 実装手順

### Phase 1: Terraformモジュール作成

1. **VPCモジュール** (`modules/vpc/`)
   - VPC作成
   - Public/Private Subnet作成
   - Internet Gateway作成
   - NAT Gateway作成
   - Route Table作成

2. **Security Groupモジュール** (`modules/security-group/`)
   - ALB用セキュリティグループ
   - EKS Node用セキュリティグループ
   - RDS用セキュリティグループ

3. **EKSモジュール** (`modules/eks/`)
   - EKSクラスター作成
   - Node Group作成
   - IAMロール作成

4. **RDSモジュール** (`modules/rds/`)
   - RDS PostgreSQLインスタンス作成
   - Subnet Group作成

5. **ALBモジュール** (`modules/alb/`)
   - ALB作成
   - Target Group作成
   - Listener作成

6. **ECRモジュール** (`modules/ecr/`)
   - todo-web リポジトリ作成
   - todo-api リポジトリ作成

### Phase 2: 環境設定

1. **開発環境設定** (`environments/dev/`)
   - 各モジュールの呼び出し
   - 環境固有の変数設定

### Phase 3: Kubernetesマニフェスト作成

1. **基本リソース**
   - Namespace
   - Deployment (web, api)
   - Service (web, api)
   - Ingress (ALB Ingress Controller)

---

## 6. リソース仕様詳細

### 6.1 VPC

```hcl
CIDR: 10.0.0.0/16

Public Subnets:
  - 10.0.0.0/24  (ap-northeast-1a)
  - 10.0.1.0/24  (ap-northeast-1c)
  - 10.0.2.0/24  (ap-northeast-1d)

Private Subnets:
  - 10.0.10.0/24 (ap-northeast-1a)
  - 10.0.11.0/24 (ap-northeast-1c)
  - 10.0.12.0/24 (ap-northeast-1d)
```

### 6.2 EKS

```hcl
Cluster:
  - Name: todo-app-dev
  - Version: 1.29
  - Endpoint: Private + Public

Node Group:
  - Name: todo-app-nodes
  - Instance Type: t3.medium
  - Desired: 2
  - Min: 1
  - Max: 3
  - Disk: 20GB
```

### 6.3 RDS

```hcl
Engine: PostgreSQL 16
Instance Class: db.t3.micro
Storage: 20GB (gp3)
Multi-AZ: false
Database Name: todoapp
Username: postgres
Backup Retention: 7 days
```

### 6.4 ALB

```hcl
Type: Application Load Balancer
Scheme: Internet-facing
Listeners:
  - HTTP (80) -> Target Group (Web)
```

---

## 7. アクセス方法（デプロイ後）

### ドメインなしでのアクセス

ALBのDNS名を使用してアクセスします：

```
http://<alb-dns-name>.ap-northeast-1.elb.amazonaws.com
```

ALBのDNS名は以下のコマンドで取得できます：

```bash
terraform output alb_dns_name
```

### Kubernetesへのアクセス

```bash
# kubeconfigの更新
aws eks update-kubeconfig --name todo-app-dev --region ap-northeast-1

# Podの確認
kubectl get pods -n todo-app

# ログの確認
kubectl logs -n todo-app -l app=todo-api
kubectl logs -n todo-app -l app=todo-web
```

---

## 8. コスト見積もり（月額概算）

| リソース | 仕様 | 月額（USD） |
|---------|------|------------|
| EKS Cluster | 1クラスター | $72 |
| EC2 (t3.medium x 2) | オンデマンド | ~$60 |
| RDS (db.t3.micro) | シングルAZ | ~$15 |
| NAT Gateway | 1つ | ~$32 |
| ALB | 1つ | ~$16 |
| ECR | 2リポジトリ | ~$1 |
| データ転送 | 軽量使用 | ~$5 |
| **合計** | | **~$200/月** |

※ 開発環境のため、使用しない時は Node Group を 0 にスケールダウンすることでコスト削減可能

---

## 9. 前提条件

### 必要なツール

- AWS CLI v2
- Terraform >= 1.5
- kubectl
- Docker

### AWS認証情報

```bash
# AWS CLIの設定
aws configure

# または環境変数
export AWS_ACCESS_KEY_ID="xxx"
export AWS_SECRET_ACCESS_KEY="xxx"
export AWS_DEFAULT_REGION="ap-northeast-1"
```

---

## 10. デプロイ手順

### Step 1: Terraformでインフラ作成

```bash
cd infrastructure/terraform/environments/dev

# 初期化
terraform init

# プラン確認
terraform plan

# 適用
terraform apply
```

### Step 2: Dockerイメージのビルド・プッシュ

```bash
# ECRログイン
aws ecr get-login-password --region ap-northeast-1 | docker login --username AWS --password-stdin <account-id>.dkr.ecr.ap-northeast-1.amazonaws.com

# APIイメージ
cd api
docker build -t todo-api .
docker tag todo-api:latest <account-id>.dkr.ecr.ap-northeast-1.amazonaws.com/todo-api:latest
docker push <account-id>.dkr.ecr.ap-northeast-1.amazonaws.com/todo-api:latest

# Webイメージ
cd ../web
docker build -t todo-web .
docker tag todo-web:latest <account-id>.dkr.ecr.ap-northeast-1.amazonaws.com/todo-web:latest
docker push <account-id>.dkr.ecr.ap-northeast-1.amazonaws.com/todo-web:latest
```

### Step 3: Kubernetesデプロイ

```bash
# kubeconfigの更新
aws eks update-kubeconfig --name todo-app-dev --region ap-northeast-1

# マニフェスト適用
kubectl apply -k infrastructure/kubernetes/overlays/dev
```

### Step 4: 動作確認

```bash
# ALB DNS名の取得
kubectl get ingress -n todo-app

# ブラウザでアクセス
open http://<alb-dns-name>
```

---

## 11. クリーンアップ

```bash
# Kubernetesリソース削除
kubectl delete -k infrastructure/kubernetes/overlays/dev

# Terraformリソース削除
cd infrastructure/terraform/environments/dev
terraform destroy
```
