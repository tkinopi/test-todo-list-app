# Todo App AWS Infrastructure

このディレクトリには、Todo ListアプリケーションをAWS上にデプロイするためのInfrastructure as Code（Terraform）とKubernetesマニフェストが含まれています。

## アーキテクチャ概要

```
┌─────────────────────────────────────────────────────────────┐
│                         AWS Cloud                            │
│                                                              │
│  ┌─────────────────────────────────────────────────────────┐│
│  │                          VPC                             ││
│  │                                                          ││
│  │  ┌─────────────────┐      ┌─────────────────────────┐   ││
│  │  │  Public Subnet  │      │     Private Subnet      │   ││
│  │  │                 │      │                         │   ││
│  │  │  ┌───────────┐  │      │  ┌─────────────────┐    │   ││
│  │  │  │    ALB    │──┼──────┼─▶│   EKS Cluster   │    │   ││
│  │  │  └───────────┘  │      │  │  ┌───┐  ┌───┐   │    │   ││
│  │  │                 │      │  │  │Web│  │API│   │    │   ││
│  │  │  ┌───────────┐  │      │  │  └───┘  └─┬─┘   │    │   ││
│  │  │  │NAT Gateway│  │      │  └───────────┼─────┘    │   ││
│  │  │  └───────────┘  │      │              │          │   ││
│  │  └─────────────────┘      │  ┌───────────▼─────┐    │   ││
│  │                           │  │   RDS Postgres  │    │   ││
│  │                           │  └─────────────────┘    │   ││
│  │                           └─────────────────────────┘   ││
│  └─────────────────────────────────────────────────────────┘│
│                                                              │
│  ┌─────────────┐                                             │
│  │     ECR     │  (todo-api, todo-web)                       │
│  └─────────────┘                                             │
└──────────────────────────────────────────────────────────────┘
```

## ディレクトリ構造

```
infrastructure/
├── DESIGN.md                    # 詳細設計ドキュメント
├── README.md                    # このファイル
├── terraform/
│   ├── environments/
│   │   └── dev/                 # 開発環境
│   │       ├── main.tf
│   │       ├── variables.tf
│   │       ├── outputs.tf
│   │       ├── providers.tf
│   │       ├── backend.tf
│   │       └── terraform.tfvars.example
│   └── modules/
│       ├── vpc/                 # VPCモジュール
│       ├── eks/                 # EKSモジュール
│       ├── rds/                 # RDSモジュール
│       └── ecr/                 # ECRモジュール
└── kubernetes/
    ├── base/                    # 共通マニフェスト
    │   ├── namespace.yaml
    │   ├── api-deployment.yaml
    │   ├── api-service.yaml
    │   ├── web-deployment.yaml
    │   ├── web-service.yaml
    │   ├── ingress.yaml
    │   └── kustomization.yaml
    ├── overlays/
    │   └── dev/                 # 開発環境オーバーレイ
    │       └── kustomization.yaml
    └── aws-load-balancer-controller/
        └── install.sh
```

## 前提条件

以下のツールがインストールされている必要があります：

- AWS CLI v2
- Terraform >= 1.5
- kubectl
- helm
- Docker

## デプロイ手順

### 1. AWS認証情報の設定

```bash
aws configure
# または
export AWS_ACCESS_KEY_ID="your-access-key"
export AWS_SECRET_ACCESS_KEY="your-secret-key"
export AWS_DEFAULT_REGION="ap-northeast-1"
```

### 2. Terraform変数の設定

```bash
cd infrastructure/terraform/environments/dev
cp terraform.tfvars.example terraform.tfvars
# terraform.tfvars を編集して db_password を設定
```

### 3. Terraformでインフラを作成

```bash
cd infrastructure/terraform/environments/dev

# 初期化
terraform init

# プラン確認
terraform plan

# 適用
terraform apply
```

### 4. kubectlの設定

```bash
# Terraform outputから取得したコマンドを実行
aws eks update-kubeconfig --name todo-app-dev --region ap-northeast-1
```

### 5. AWS Load Balancer Controllerのインストール

```bash
cd infrastructure/kubernetes/aws-load-balancer-controller
./install.sh todo-app-dev ap-northeast-1
```

### 6. Dockerイメージのビルド・プッシュ

```bash
# ECRへのログイン
AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
aws ecr get-login-password --region ap-northeast-1 | \
  docker login --username AWS --password-stdin ${AWS_ACCOUNT_ID}.dkr.ecr.ap-northeast-1.amazonaws.com

# APIイメージのビルド・プッシュ
cd api
docker build -t todo-api .
docker tag todo-api:latest ${AWS_ACCOUNT_ID}.dkr.ecr.ap-northeast-1.amazonaws.com/todo-app-dev-api:latest
docker push ${AWS_ACCOUNT_ID}.dkr.ecr.ap-northeast-1.amazonaws.com/todo-app-dev-api:latest

# Webイメージのビルド・プッシュ
cd ../web
docker build -t todo-web .
docker tag todo-web:latest ${AWS_ACCOUNT_ID}.dkr.ecr.ap-northeast-1.amazonaws.com/todo-app-dev-web:latest
docker push ${AWS_ACCOUNT_ID}.dkr.ecr.ap-northeast-1.amazonaws.com/todo-app-dev-web:latest
```

### 7. Secretsの作成

```bash
# RDSエンドポイントを取得
RDS_ENDPOINT=$(cd infrastructure/terraform/environments/dev && terraform output -raw rds_endpoint)

# Secretを作成
kubectl create secret generic todo-app-secrets \
  --namespace todo-app \
  --from-literal=database-url="postgres://postgres:YOUR_PASSWORD@${RDS_ENDPOINT}/todoapp?sslmode=disable"
```

### 8. Kubernetesマニフェストの適用

```bash
# kustomization.yamlのイメージを更新
cd infrastructure/kubernetes/overlays/dev
# kustomization.yaml の ${AWS_ACCOUNT_ID} を実際のアカウントIDに置換

# 適用
kubectl apply -k .
```

### 9. 動作確認

```bash
# Podの確認
kubectl get pods -n todo-app

# Ingressの確認（ALB DNS名を取得）
kubectl get ingress -n todo-app

# ブラウザでアクセス
# http://<ALB_DNS_NAME>
```

## アクセス方法

ドメインを取得していないため、ALBのDNS名でアクセスします：

```bash
kubectl get ingress -n todo-app -o jsonpath='{.items[0].status.loadBalancer.ingress[0].hostname}'
```

## コスト見積もり（月額概算）

| リソース | 仕様 | 月額（USD） |
|---------|------|------------|
| EKS Cluster | 1クラスター | $72 |
| EC2 (t3.medium x 2) | オンデマンド | ~$60 |
| RDS (db.t3.micro) | シングルAZ | ~$15 |
| NAT Gateway | 1つ | ~$32 |
| ALB | 1つ | ~$16 |
| ECR | 2リポジトリ | ~$1 |
| **合計** | | **~$200/月** |

## コスト削減のヒント

- 使用しない時はEKS Node Groupを0にスケールダウン
- RDSを停止（最大7日間）
- NAT Gatewayの代わりにNAT Instanceを使用

## クリーンアップ

```bash
# Kubernetesリソースの削除
kubectl delete -k infrastructure/kubernetes/overlays/dev

# Terraformリソースの削除
cd infrastructure/terraform/environments/dev
terraform destroy
```

## トラブルシューティング

### Podが起動しない

```bash
# Podのイベントを確認
kubectl describe pod -n todo-app <pod-name>

# ログを確認
kubectl logs -n todo-app <pod-name>
```

### ALBが作成されない

```bash
# AWS Load Balancer Controllerのログを確認
kubectl logs -n kube-system -l app.kubernetes.io/name=aws-load-balancer-controller
```

### データベースに接続できない

```bash
# セキュリティグループの確認
# RDSがEKSノードからのアクセスを許可しているか確認
```
