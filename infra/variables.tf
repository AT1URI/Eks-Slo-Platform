variable "aws_region" {
  description = "AWS region for all EKS, VPC, and RDS resources"
  type        = string
  default     = "ap-south-1"
}

variable "project_name" {
  description = "Platform identifier"
  type        = string
  default     = "eks-slo-platform"
}

variable "environment" {
  description = "Deployment environment (dev, staging, prod)"
  type        = string
  default     = "dev"
}

variable "eks_cluster_version" {
  description = "Kubernetes control plane version for EKS"
  type        = string
  default     = "1.32"
}

variable "vpc_cidr" {
  description = "VPC CIDR block"
  type        = string
  default     = "10.0.0.0/16"
}

variable "github_repositories" {
  description = "GitHub repositories permitted to assume the OIDC deploy role"
  type = list(object({
    org    = string
    repo   = string
    branch = string
  }))
  default = [
    {
      org    = "AT1URI"
      repo   = "eks-slo-platform"
      branch = "main"
    }
  ]
}

variable "db_settings" {
  description = "PostgreSQL RDS sizing and lifecycle configuration"
  type = object({
    allocated_storage       = number
    max_allocated_storage   = number
    engine_version          = string
    instance_class          = string
    backup_retention_period = number
    db_name                 = string
    db_admin_username       = string
    deletion_protection     = bool
    skip_final_snapshot     = bool
  })
  default = {
    allocated_storage       = 30
    max_allocated_storage   = 100
    engine_version          = "16.4"
    instance_class          = "db.t3.micro"
    backup_retention_period = 7
    db_name                 = "eks_slo_platform"
    db_admin_username       = "app_admin"
    deletion_protection     = false
    skip_final_snapshot     = true
  }
}
