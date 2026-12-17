output "eks_cluster_name" {
  description = "EKS cluster name"
  value       = module.eks.cluster_name
}

output "eks_cluster_endpoint" {
  description = "EKS control plane endpoint"
  value       = module.eks.cluster_endpoint
}

output "rds_endpoint" {
  description = "Private RDS PostgreSQL endpoint"
  value       = aws_db_instance.postgres.address
}

output "db_secret_arn" {
  description = "Secrets Manager ARN storing DB credentials"
  value       = aws_secretsmanager_secret.db_link.arn
}

output "github_actions_role_arn" {
  description = "OIDC IAM Role ARN for GitHub Actions"
  value       = aws_iam_role.github_actions_ci.arn
}
