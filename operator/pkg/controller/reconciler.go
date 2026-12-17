package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/eks-slo-platform/slo-guard-operator/pkg/slo"
)

type SloGuardTarget struct {
	Namespace   string
	Name        string
	RolloutName string
	Policy      slo.Policy
}

type Metrics struct {
	mu              sync.Mutex
	Reconciliations uint64
	Aborts          uint64
	Errors          uint64
}

func (m *Metrics) Snapshot() (uint64, uint64, uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Reconciliations, m.Aborts, m.Errors
}

type Reconciler struct {
	HTTPClient    *http.Client
	PrometheusURL string
	KubeAPIURL    string
	BearerToken   string
	Metrics       Metrics

	mu     sync.Mutex
	states map[string]slo.State
}

func NewReconciler(promURL, kubeAPIURL, token string, client *http.Client) *Reconciler {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &Reconciler{
		HTTPClient:    client,
		PrometheusURL: promURL,
		KubeAPIURL:    kubeAPIURL,
		BearerToken:   token,
		states:        make(map[string]slo.State),
	}
}

type promResponse struct {
	Status string `json:"status"`
	Data   struct {
		Result []struct {
			Value [2]any `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func (r *Reconciler) QueryScalar(ctx context.Context, promQL string) (float64, error) {
	endpoint := fmt.Sprintf("%s/api/v1/query?query=%s", r.PrometheusURL, url.QueryEscape(promQL))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}
	resp, err := r.HTTPClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 0, fmt.Errorf("prometheus returned status %d", resp.StatusCode)
	}
	var parsed promResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return 0, err
	}
	if len(parsed.Data.Result) == 0 {
		return 0, nil
	}
	raw, ok := parsed.Data.Result[0].Value[1].(string)
	if !ok {
		return 0, fmt.Errorf("unexpected prometheus scalar payload")
	}
	return strconv.ParseFloat(raw, 64)
}

func (r *Reconciler) AbortRollout(ctx context.Context, namespace, rollout, reason string) error {
	patchURL := fmt.Sprintf(
		"%s/apis/argoproj.io/v1alpha1/namespaces/%s/rollouts/%s",
		r.KubeAPIURL, namespace, rollout,
	)
	payload := map[string]any{
		"metadata": map[string]any{
			"annotations": map[string]string{
				"slo-guard.platform.eks.io/abort-reason": reason,
				"slo-guard.platform.eks.io/aborted-at":   time.Now().UTC().Format(time.RFC3339),
			},
		},
		"spec": map[string]any{
			"abort": true,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, patchURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/merge-patch+json")
	if r.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+r.BearerToken)
	}
	resp, err := r.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("kubernetes API patch returned status %d", resp.StatusCode)
	}
	return nil
}

func (r *Reconciler) ReconcileOnce(ctx context.Context, target SloGuardTarget, now time.Time) (slo.Decision, error) {
	r.Metrics.mu.Lock()
	r.Metrics.Reconciliations++
	r.Metrics.mu.Unlock()

	errQuery := `sum(rate(http_requests_total{status=~"5.."}[1m])) / clamp_min(sum(rate(http_requests_total[1m])), 1)`
	p99Query := `histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[1m])) by (le))`

	errRate, err := r.QueryScalar(ctx, errQuery)
	if err != nil {
		r.Metrics.mu.Lock()
		r.Metrics.Errors++
		r.Metrics.mu.Unlock()
		return slo.Decision{}, err
	}
	p99, err := r.QueryScalar(ctx, p99Query)
	if err != nil {
		r.Metrics.mu.Lock()
		r.Metrics.Errors++
		r.Metrics.mu.Unlock()
		return slo.Decision{}, err
	}

	key := target.Namespace + "/" + target.Name
	r.mu.Lock()
	prev := r.states[key]
	r.mu.Unlock()

	decision := slo.Evaluate(target.Policy, slo.Sample{
		ErrorRate:  errRate,
		P99Seconds: p99,
		Timestamp:  now,
	}, prev)

	if decision.ShouldAbort {
		if err := r.AbortRollout(ctx, target.Namespace, target.RolloutName, decision.Reason); err != nil {
			r.Metrics.mu.Lock()
			r.Metrics.Errors++
			r.Metrics.mu.Unlock()
			return decision, err
		}
		r.Metrics.mu.Lock()
		r.Metrics.Aborts++
		r.Metrics.mu.Unlock()
	}

	r.mu.Lock()
	r.states[key] = decision.NextState
	r.mu.Unlock()

	return decision, nil
}
