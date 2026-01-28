#!/bin/bash
set -e

# AWS Load Balancer Controller installation script
# Run this after EKS cluster is created

CLUSTER_NAME="${1:-todo-app-dev}"
REGION="${2:-ap-northeast-1}"

echo "Installing AWS Load Balancer Controller for cluster: ${CLUSTER_NAME}"

# Get the IAM role ARN from Terraform output
# You need to run this from the terraform/environments/dev directory or provide the ARN
# IAM_ROLE_ARN=$(terraform output -raw eks_load_balancer_controller_role_arn)

# Add the EKS chart repo
helm repo add eks https://aws.github.io/eks-charts
helm repo update

# Install the AWS Load Balancer Controller
helm upgrade --install aws-load-balancer-controller eks/aws-load-balancer-controller \
  -n kube-system \
  --set clusterName=${CLUSTER_NAME} \
  --set serviceAccount.create=true \
  --set serviceAccount.name=aws-load-balancer-controller \
  --set region=${REGION} \
  --set vpcId=$(aws eks describe-cluster --name ${CLUSTER_NAME} --query "cluster.resourcesVpcConfig.vpcId" --output text)

# Note: For production, you should also set:
# --set serviceAccount.annotations."eks\.amazonaws\.com/role-arn"=${IAM_ROLE_ARN}

echo "AWS Load Balancer Controller installed successfully!"
echo ""
echo "Verify the installation with:"
echo "  kubectl get deployment -n kube-system aws-load-balancer-controller"
