resource "aws_ecr_repository" "microservices" {
  for_each = toset([
    "auth-service",
    "product-service",
    "payment-service",
    "order-service",
    "notification-service"
  ])

  name                 = each.key
  image_tag_mutability = "MUTABLE"

  image_scanning_configuration {
    scan_on_push = true
  }

  tags = {
    Environment = "Production"
    Project     = "EKS-Microservices-Demo"
  }
}

output "ecr_repository_urls" {
  description = "URLs of the ECR repositories"
  value       = { for k, v in aws_ecr_repository.microservices : k => v.repository_url }
}
