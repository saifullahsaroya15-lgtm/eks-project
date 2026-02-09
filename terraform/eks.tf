module "eks" {
  source  = "terraform-aws-modules/eks/aws"
  version = "~> 19.15"

  cluster_name    = var.cluster_name
  # Use a currently supported EKS Kubernetes version
  cluster_version = "1.30"

  cluster_endpoint_public_access  = true

  vpc_id                   = module.vpc.vpc_id
  subnet_ids               = module.vpc.private_subnets
  control_plane_subnet_ids = module.vpc.private_subnets

  # OIDC Provider for Service Accounts (IRSA)
  enable_irsa = true

  eks_managed_node_group_defaults = {
    ami_type       = "AL2_x86_64"
    instance_types = ["t3.medium"] # Cost effective for demo using 5 microservices
    iam_role_attach_cni_policy = true
  }

  eks_managed_node_groups = {
    default_node_group = {
      min_size     = 2
      max_size     = 5
      desired_size = 3

      instance_types = ["t3.medium"]
      capacity_type  = "ON_DEMAND"
    }
  }

  # Cluster Access Entry
  # To allow the user creating the cluster to access it (if using newer EKS access method)
  manage_aws_auth_configmap = true
  
  tags = {
    Environment = "prod"
    Terraform   = "true"
  }
}

## (Optional) Example IAM Role for a Service Account (IRSA)
## Disabled to keep Terraform configuration simple and error-free.
## If you later want a dedicated IAM role for the payment service, you can
## uncomment this block and ensure the referenced module version/path exists.
#
# module "payment_service_irsa_role" {
#   source  = "terraform-aws-modules/iam/aws//modules/iam-role-for-service-accounts-eks"
#   version = "5.54.1"
#   role_name = "payment-service-role"
#
#   role_policy_arns = {
#     policy = "arn:aws:iam::aws:policy/SecretsManagerReadWrite"
#   }
#
#   oidc_providers = {
#     ex = {
#       provider_arn               = module.eks.oidc_provider_arn
#       namespace_service_accounts = ["default:payment-service"]
#     }
#   }
# }
