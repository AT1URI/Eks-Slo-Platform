# eks-slo-platform

**Cloud-native 3-tier Kubernetes platform on AWS EKS (`React` + `Flask` + `PostgreSQL`) featuring OpenTofu IaC, EKS Pod Identity + External Secrets, Argo CD & Argo Rollouts canary gates, OpenTelemetry, Kyverno/Cosign enforcement, and a custom Go `slo-guard-operator`.**

[![CI - Test, Scan, Sign & Publish](https://github.com/AT1URI/eks-slo-platform/actions/workflows/ci.yaml/badge.svg)](https://github.com/AT1URI/eks-slo-platform/actions/workflows/ci.yaml)
![Go 1.23+](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)
![Python 3.12](https://img.shields.io/badge/Python-3.12-3776AB?logo=python&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-EKS%20%7C%20Argo%20Rollouts-326CE5?logo=kubernetes&logoColor=white)
![OpenTofu](https://img.shields.io/badge/IaC-OpenTofu%20%7C%20Terraform-FFDA18?logo=opentofu&logoColor=black)
![Security](https://img.shields.io/badge/Supply%20Chain-Trivy%20%2B%20Cosign%20%2B%20Kyverno-10B981)
![License](https://img.shields.io/badge/License-MIT-blue)

---

## Why This Project Exists

Most sample 3-tier Kubernetes repositories stop at `kubectl apply` with `:latest` tags, static IAM keys, plaintext secrets, and `0.0.0.0/0` database security groups. **`eks-slo-platform`** demonstrates production-oriented platform engineering across **infrastructure security, GitOps progressive delivery, observability, and custom Kubernetes control-plane automation in Go**.

| Engineering Area | Baseline Antipattern Replaced | Implemented Control in `eks-slo-platform` |
|---|---|---|
| **Canary Rollback** | Manual `kubectl rollout undo` after outage | Custom Go **`slo-guard-operator`** + Argo Rollouts `AnalysisTemplate` |
| **Database Network** | `0.0.0.0/0` ingress on PostgreSQL `5432` | Ingress locked exclusively to EKS worker node security group ([`rds.tf`](infra/rds.tf)) |
| **Secrets & IAM** | Static `secrets.yaml` & long-lived AWS keys | **EKS Pod Identity** + **External Secrets Operator** + **GitHub Actions OIDC** |
| **Supply Chain** | Mutable `:latest` images & unsigned builds | SHA-pinned tags, **Trivy** CVE gate, **Syft SPDX SBOM**, **Cosign** + **Kyverno** |
| **Containers & Proxy** | Root containers + broken Nginx `/api` rewrite | Multi-stage non-root (`UID 10001` / `101`), fixed `/api` pass-through, `NetworkPolicy` |
| **Observability** | `print()` logs & unmonitored Flask routes | Structured JSON logs, Prometheus `/metrics`, `/healthz` + `/readyz`, OTel OTLP |

---

## System Architecture

```mermaid
flowchart LR
    Dev["Developer PR"] --> GHA["GitHub Actions CI<br/>(pytest, go test -race, Trivy, SBOM, Cosign)"]
    GHA -->|"Signed Immutable SHA"| GitOps["deploy/overlays/dev"]
    GitOps -->|"Argo CD Pull Sync"| Rollout["Argo Rollouts Canary<br/>(20% → 50% → 100%)"]
    Traffic["HTTPS Users"] --> ALB["AWS ALB Ingress (TLS 1.3)"]
    ALB --> FE["Frontend<br/>(Nginx Unprivileged :8080)"]
    ALB --> BE["Backend<br/>(Flask + Gunicorn :8000, Non-Root)"]
    BE -->|"Private SG :5432 + Pod Identity ESO"| RDS["AWS RDS PostgreSQL 16 (KMS)"]
    BE -->|"OTLP gRPC :4317"| OTel["OpenTelemetry Collector"]
    BE -->|"/metrics"| Prom["Prometheus + SLO Rules"]
    Prom -->|"SLI Burn Query"| Op["Go slo-guard-operator"]
    Op -->|"Patch spec.abort=true"| Rollout
    Kyverno["Kyverno Admission Policies"] -.->|"Enforce Non-Root, No :latest, Cosign"| BE
```

### Closed-Loop Canary Abort Flow (`slo-guard-operator`)

```mermaid
sequenceDiagram
    autonumber
    participant Argo as Argo Rollouts
    participant App as Backend Canary Pods
    participant Prom as Prometheus
    participant Op as Go slo-guard-operator

    Argo->>App: Shift 20% traffic to canary revision
    App-->>Prom: Scrape /metrics (http_requests_total, latency histogram)
    loop Every 15s Reconciliation
        Op->>Prom: Query 5xx error ratio & P99 latency
        Prom-->>Op: Error rate > 1% or P99 > 250ms
        Op->>Op: Increment breach count (hysteresis check)
    end
    Note over Op: Consecutive breach threshold reached (outside cooldown)
    Op->>Argo: PATCH Rollout spec.abort=true + abort-reason annotation
    Argo->>App: Drain canary & route 100% traffic to stable revision
```

---

## Repository Structure

```text
eks-slo-platform/
├── .github/workflows/
│   ├── ci.yaml                    # Backend pytest, Go -race tests, Frontend build, Trivy, SBOM, Cosign
│   └── gitops-promote.yaml        # Updates deploy/overlays/dev image tags on green CI
├── apps/
│   ├── backend/                   # Hardened Flask API, /healthz, /readyz, /metrics, OTel, pytest suite
│   └── frontend/                  # React SPA + unprivileged Nginx (:8080) with fixed /api proxy
├── operator/                      # Go slo-guard-operator (CRD, RBAC, reconciler, -race tests, distroless)
├── infra/                         # OpenTofu/Terraform AWS VPC, EKS, Pod Identity, RDS, KMS, ECR, OIDC
├── deploy/
│   ├── base/                      # Rollout, AnalysisTemplate, ExternalSecret, NetworkPolicy, PDB, HPA
│   ├── gitops/                    # Argo CD Application & OpenTelemetry Collector manifests
│   ├── policies/                  # Kyverno policies (non-root, disallow :latest, Cosign verification)
│   └── overlays/dev/              # Kustomize dev overlay
├── benchmarks/                    # k6 load-test script & Chaos Mesh PodChaos experiment
└── docs/                          # Architecture Decision Records (ADRs) & incident runbooks
```

---

## Verification & Quality Gates

### Verified Local Checks
| Check | Scope | Observed Result |
|---|---|---|
| **Backend Unit & API Suite** | `apps/backend` (`pytest -v`, in-memory SQLite `TestConfig`) | **9/9 passed** (`/healthz`, `/readyz`, `/metrics`, Bearer auth `401`/`403`/`201`, `409` conflicts, quiz scoring, `400` bounds) |
| **Go Operator Static & Race Tests** | `operator/` (`go vet ./...`, `go test -race -v ./...`, `go build`) | **3/3 test suites passed** (`pkg/slo` & `pkg/controller` mock Prom/K8s API tests) + static binary built |
| **Manifest & Security Hygiene** | All `deploy/`, `.github/`, `operator/`, `benchmarks/` YAMLs + `infra/rds.tf` | **27 YAML files** parsed cleanly; `0` `0.0.0.0/0` RDS rules; `0` `:latest` tags; `0` committed certs/keys |

### Cluster & Pipeline Validation (Executed in CI / Target Cluster)
- **CI Pipeline ([`.github/workflows/ci.yaml`](.github/workflows/ci.yaml)):** Runs backend/operator/frontend tests, `trivy` IaC & container CVE scans (`CRITICAL,HIGH` fail gate), SPDX SBOM generation, and keyless Sigstore Cosign signing to `ghcr.io/at1uri/*`.
- **Load & Chaos Validation ([`benchmarks/`](benchmarks/)):**
  - `benchmarks/k6-load-test.js` enforces `http_req_failed < 1%`, `P95 < 150ms`, and `P99 < 250ms` up to 200 VUs.
  - `benchmarks/chaos-pod-kill.yaml` tests pod-disruption resiliency (`PodDisruptionBudget` + `/readyz` traffic draining).

---

## Quickstart

### 1. Run Tests Locally
```bash
# Backend pytest suite
make test-backend

# Go operator vet, race-detector tests, and binary build
make test-operator build-operator
```

### 2. Run Local Container Stack (PostgreSQL + Backend + Frontend + Prometheus)
```bash
make up-local
# Frontend: http://localhost:8080 | Backend: http://localhost:8000/healthz | Prometheus: http://localhost:9090
```

### 3. Provision AWS EKS & RDS with OpenTofu / Terraform
```bash
cd infra
cp terraform.tfvars.example terraform.tfvars
tofu init -backend-config="bucket=<YOUR_STATE_BUCKET>" -backend-config="region=ap-south-1"
tofu plan -var-file=terraform.tfvars
```

---

## Architecture Decisions & Runbooks
- [ADR-001: Go `slo-guard-operator` for Closed-Loop Canary Abort](docs/adr/001-slo-guard-operator.md)
- [ADR-002: External Secrets Operator, EKS Pod Identity, and GitHub OIDC](docs/adr/002-external-secrets-and-oidc.md)
- [Runbook: Canary Abort & RDS Connection Saturation](docs/runbooks/canary-rollback-and-rds-saturation.md)

## License
Distributed under the terms of the [LICENSE](LICENSE) file.
