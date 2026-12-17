# ADR-002: External Secrets Operator, EKS Pod Identity, and GitHub OIDC

## Context
Embedding Kubernetes `Secret` manifests, static IAM keys, or `0.0.0.0/0` RDS security groups introduces credential leakage and lateral-movement risk.

## Decision
1. Store generated RDS credentials exclusively in KMS-encrypted AWS Secrets Manager (`infra/rds.tf`).
2. Bind IAM permissions to workloads via **EKS Pod Identity** (`infra/eks.tf`) and sync into Kubernetes via **External Secrets Operator** (`deploy/base/external-secret.yaml`).
3. Authenticate CI pipelines via **GitHub Actions OIDC** (`infra/oidc.tf`) scoped to immutable ECR repositories.
4. Restrict RDS ingress port `5432` exclusively to the EKS worker node security group.
