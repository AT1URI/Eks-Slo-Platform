# ADR-001: Go `slo-guard-operator` for Closed-Loop Canary Abort

## Context
Manual `kubectl rollout undo` and passive alerts leave broken releases serving production traffic during error-budget burn spikes.

## Decision
Implement a lightweight Go Kubernetes operator (`operator/`) using level-triggered reconciliation against Prometheus SLI queries (`http_requests_total` 5xx ratio and `http_request_duration_seconds` P99 histogram).

## Design Safeguards
- **Hysteresis (`consecutiveBreaches`)**: Requires consecutive violations before patching the Argo Rollout `spec.abort: true`, preventing false aborts on single-scrape jitter.
- **Cooldown damping**: Prevents repeated patch storms within `cooldownSeconds`.
- **Least-privilege RBAC**: Scoped strictly to `eks-slo-platform` namespace (`rollouts` patch, `sloguards/status`, and `leases`).
