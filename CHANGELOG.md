# Changelog

All notable changes to Eks-Slo-Platform will be documented in this file.

## Unreleased

- Added CONTRIBUTING.md, SECURITY.md, and this CHANGELOG.
- Added grouped Dependabot configuration (`.github/dependabot.yml`).

## Initial platform (as documented in README.md)

- 3-tier application (React frontend, Flask backend, PostgreSQL) on AWS EKS
  with OpenTofu IaC, EKS Pod Identity, and External Secrets.
- Argo CD GitOps with Argo Rollouts canary gates and a custom Go
  `slo-guard-operator` that aborts rollouts on SLO burn.
- OpenTelemetry/Prometheus observability, Kyverno/Cosign supply-chain
  policies, Trivy/SBOM/Cosign CI gates, and k6/Chaos Mesh benchmarks.

This is the first changelog entry; earlier history is in the Git log and no
release has been tagged from this changelog yet.
