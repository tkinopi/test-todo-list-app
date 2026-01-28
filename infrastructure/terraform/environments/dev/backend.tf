# Backend configuration
# For production, use S3 backend with state locking via DynamoDB
# For development, local backend is sufficient

terraform {
  backend "local" {
    path = "terraform.tfstate"
  }
}

# Uncomment below for S3 backend (recommended for team environments)
# terraform {
#   backend "s3" {
#     bucket         = "your-terraform-state-bucket"
#     key            = "todo-app/dev/terraform.tfstate"
#     region         = "ap-northeast-1"
#     encrypt        = true
#     dynamodb_table = "terraform-state-lock"
#   }
# }
