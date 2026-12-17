# Runbook: Canary Abort & RDS Connection Saturation

## Symptom 1: Canary Aborted by `slo-guard-operator`
1. Inspect abort annotation: `kubectl get rollout backend -n eks-slo-platform -o jsonpath='{.metadata.annotations}'`
2. Check Prometheus 5xx ratio and P99 latency in Grafana.
3. Inspect structured JSON logs from canary pods: `kubectl logs -n eks-slo-platform -l app=backend --tail=100`
4. Verify `/readyz` status; if `503`, check RDS connectivity before promoting a fix commit.

## Symptom 2: `/readyz` Returns 503 Under HPA Scale-Out
1. Calculate total pool ceiling: `replicas * (DB_POOL_SIZE + DB_MAX_OVERFLOW)` (default `10 * (5 + 5) = 100`).
2. Ensure RDS `max_connections` exceeds HPA `maxReplicas` ceiling or front RDS with RDS Proxy.
