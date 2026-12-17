package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/eks-slo-platform/slo-guard-operator/pkg/slo"
)

func TestReconcilerAbortsRolloutOnConsecutiveSloBreach(t *testing.T) {
	var patchCalls atomic.Int32
	var lastReason string

	promSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		val := "0.002"
		if strings.Contains(q, `status=~"5.."`) {
			val = "0.08"
		} else if strings.Contains(q, "histogram_quantile") {
			val = "0.42"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "success",
			"data": map[string]any{
				"result": []any{
					map[string]any{"value": []any{1700000000, val}},
				},
			},
		})
	}))
	defer promSrv.Close()

	kubeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Fatalf("expected PATCH, got %s", r.Method)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		meta := body["metadata"].(map[string]any)
		ann := meta["annotations"].(map[string]any)
		lastReason = ann["slo-guard.platform.eks.io/abort-reason"].(string)
		patchCalls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer kubeSrv.Close()

	rec := NewReconciler(promSrv.URL, kubeSrv.URL, "test-sa-token", promSrv.Client())
	target := SloGuardTarget{
		Namespace:   "eks-slo-platform",
		Name:        "backend-slo",
		RolloutName: "backend",
		Policy: slo.Policy{
			MaxErrorRate:        0.01,
			MaxP99Seconds:       0.25,
			ConsecutiveBreaches: 2,
			Cooldown:            2 * time.Minute,
		},
	}

	t0 := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	d1, err := rec.ReconcileOnce(context.Background(), target, t0)
	if err != nil {
		t.Fatalf("unexpected error on 1st reconcile: %v", err)
	}
	if d1.ShouldAbort || patchCalls.Load() != 0 {
		t.Fatalf("expected no abort on 1st breach, patches=%d", patchCalls.Load())
	}

	d2, err := rec.ReconcileOnce(context.Background(), target, t0.Add(20*time.Second))
	if err != nil {
		t.Fatalf("unexpected error on 2nd reconcile: %v", err)
	}
	if !d2.ShouldAbort || patchCalls.Load() != 1 {
		t.Fatalf("expected 1 abort patch on 2nd consecutive breach, patches=%d", patchCalls.Load())
	}
	if lastReason != "error_rate_and_p99_latency_exceeded" {
		t.Fatalf("unexpected abort reason: %s", lastReason)
	}

	reconciles, aborts, errs := rec.Metrics.Snapshot()
	if reconciles != 2 || aborts != 1 || errs != 0 {
		t.Fatalf("unexpected metrics snapshot: reconciles=%d aborts=%d errs=%d", reconciles, aborts, errs)
	}
}
