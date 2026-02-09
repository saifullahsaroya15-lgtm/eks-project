data "aws_availability_zones" "available" {}

locals {
  name   = "eks-demo-vpc"
  region = var.region

  vpc_cidr = "10.0.0.0/16"
  azs      = slice(data.aws_availability_zones.available.names, 0, 3)
}

module "vpc" {
  source  = "terraform-aws-modules/vpc/aws"
  version = "~> 5.0"

  name = local.name
  cidr = local.vpc_cidr

  azs             = local.azs
  private_subnets = [for k, v in local.azs : cidrsubnet(local.vpc_cidr, 8, k)]
  public_subnets  = [for k, v in local.azs : cidrsubnet(local.vpc_cidr, 8, k + 4)]

  enable_nat_gateway   = true
  single_nat_gateway   = true # For cost saving in demo. Set to false for full production HA.
  enable_dns_hostnames = true

  # Tags required for generic load balancer controller and Karpenter
  public_subnet_tags = {
    "kubernetes.io/role/elb" = 1
  }

  private_subnet_tags = {
    "kubernetes.io/role/internal-elb" = 1
    # "karpenter.sh/discovery"          = var.cluster_name # If we were using Karpenter
  }

  tags = {
    Terraform = "true"
    Environment = "prod"
  }
}
