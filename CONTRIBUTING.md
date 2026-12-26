# Contributing to Eks-Slo-Platform

Thanks for your interest in contributing. This repository is a cloud-native
3-tier Kubernetes platform on AWS EKS (React + Flask + PostgreSQL) with
OpenTofu IaC, Argo CD / Argo Rollouts canary gates, OpenTelemetry,
Kyverno/Cosign policies, and a custom Go `slo-guard-operator`. See
[README.md](README.md) for the architecture and
[docs/adr/](docs/adr/) for the decisions behind it.

## Getting started

1. Fork the repository and clone your fork.
2. Create a branch from `main`.
3. Make your change, keeping it scoped to one concern.
4. Run the relevant checks below.
5. Open a pull request against `main` describing the change and how you
   verified it.

## Local checks

These are the same entry points CI uses (`.github/workflows/ci.yaml`):

```bash
make test-backend                    # backend pytest suite (apps/backend)
make test-operator build-operator    # Go vet, race tests, operator build (operator/)
make test-all                        # backend + operator
make up-local                        # local compose stack (PostgreSQL + backend + frontend + Prometheus)
```

The frontend is built in CI from `apps/frontend` (`npm ci`, tests, production
build). Infrastructure changes under `infra/` are OpenTofu/Terraform; run
`tofu plan` with your own `terraform.tfvars` (copied from
`terraform.tfvars.example`) and never commit state, tfvars with real values,
or credentials.

## Pull requests

- Keep image references immutable (SHA-pinned); `:latest` is rejected by policy.
- Do not weaken the supply-chain gates (Trivy CRITICAL/HIGH, SBOM, Cosign,
  Kyverno) or the network/secret controls described in the README without
  discussing it in an issue first.
- Update the relevant ADR or runbook under `docs/` when behavior changes.
- CI must pass: backend tests, operator tests, frontend build, and the IaC
  security scan.

## Issues

Bug reports and feature requests are welcome via GitHub issues. Include what
you ran, what you expected, and relevant logs (with secrets removed).
