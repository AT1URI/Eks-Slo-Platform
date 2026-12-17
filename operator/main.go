package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/eks-slo-platform/slo-guard-operator/pkg/controller"
	"github.com/eks-slo-platform/slo-guard-operator/pkg/slo"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.ParseFloat(v, 64); err == nil {
			return parsed
		}
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func buildInClusterClient() (*http.Client, string) {
	tokenBytes, _ := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/token")
	caBytes, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/ca.crt")
	if err != nil {
		return &http.Client{Timeout: 5 * time.Second}, string(tokenBytes)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(caBytes)
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
		},
	}, string(tokenBytes)
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	promURL := envOr("PROMETHEUS_URL", "http://prometheus-operated.monitoring.svc.cluster.local:9090")
	kubeAPI := envOr("KUBERNETES_API_URL", "https://kubernetes.default.svc")
	namespace := envOr("TARGET_NAMESPACE", "eks-slo-platform")
	rolloutName := envOr("TARGET_ROLLOUT", "backend")
	pollInterval := time.Duration(envInt("POLL_INTERVAL_SECONDS", 15)) * time.Second
	metricsAddr := envOr("METRICS_ADDR", ":8081")

	client, token := buildInClusterClient()
	rec := controller.NewReconciler(promURL, kubeAPI, token, client)

	target := controller.SloGuardTarget{
		Namespace:   namespace,
		Name:        rolloutName + "-slo",
		RolloutName: rolloutName,
		Policy: slo.Policy{
			MaxErrorRate:        envFloat("MAX_ERROR_RATE", 0.01),
			MaxP99Seconds:       envFloat("MAX_P99_SECONDS", 0.25),
			ConsecutiveBreaches: envInt("CONSECUTIVE_BREACHES", 2),
			Cooldown:            time.Duration(envInt("COOLDOWN_SECONDS", 120)) * time.Second,
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		reconciles, aborts, errs := rec.Metrics.Snapshot()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = fmt.Fprintf(
			w,
			"# TYPE slo_guard_reconciliations_total counter\nslo_guard_reconciliations_total %d\n"+
				"# TYPE slo_guard_rollout_aborts_total counter\nslo_guard_rollout_aborts_total %d\n"+
				"# TYPE slo_guard_reconcile_errors_total counter\nslo_guard_reconcile_errors_total %d\n",
			reconciles, aborts, errs,
		)
	})

	srv := &http.Server{Addr: metricsAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		logger.Info("starting metrics server", "addr", metricsAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("metrics server error", "error", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	logger.Info("slo-guard-operator started", "namespace", namespace, "rollout", rolloutName)
	for {
		select {
		case <-ctx.Done():
			logger.Info("shutting down slo-guard-operator")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = srv.Shutdown(shutdownCtx)
			cancel()
			return
		case now := <-ticker.C:
			dec, err := rec.ReconcileOnce(ctx, target, now)
			if err != nil {
				logger.Error("reconcile failed", "error", err)
				continue
			}
			logger.Info("reconciled", "breached", dec.Breached, "should_abort", dec.ShouldAbort, "reason", dec.Reason)
		}
	}
}
