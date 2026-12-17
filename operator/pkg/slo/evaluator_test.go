package slo

import (
	"testing"
	"time"
)

func TestEvaluateHealthyResetsBreachCount(t *testing.T) {
	now := time.Now()
	policy := Policy{
		MaxErrorRate:        0.01,
		MaxP99Seconds:       0.25,
		ConsecutiveBreaches: 2,
		Cooldown:            2 * time.Minute,
	}
	prev := State{BreachCount: 1}
	dec := Evaluate(policy, Sample{ErrorRate: 0.002, P99Seconds: 0.10, Timestamp: now}, prev)
	if dec.Breached || dec.ShouldAbort || dec.NextState.BreachCount != 0 {
		t.Fatalf("expected healthy reset, got %+v", dec)
	}
}

func TestEvaluateHysteresisAndCooldown(t *testing.T) {
	t0 := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	policy := Policy{
		MaxErrorRate:        0.01,
		MaxP99Seconds:       0.25,
		ConsecutiveBreaches: 2,
		Cooldown:            5 * time.Minute,
	}

	// First breach does not abort immediately
	d1 := Evaluate(policy, Sample{ErrorRate: 0.05, P99Seconds: 0.10, Timestamp: t0}, State{})
	if !d1.Breached || d1.ShouldAbort || d1.NextState.BreachCount != 1 {
		t.Fatalf("expected breach count 1 without abort, got %+v", d1)
	}

	// Second consecutive breach triggers abort and sets cooldown
	d2 := Evaluate(policy, Sample{ErrorRate: 0.05, P99Seconds: 0.30, Timestamp: t0.Add(30 * time.Second)}, d1.NextState)
	if !d2.ShouldAbort || d2.Reason != "error_rate_and_p99_latency_exceeded" {
		t.Fatalf("expected abort on 2nd consecutive breach, got %+v", d2)
	}

	// Breaches inside cooldown window are suppressed
	d3 := Evaluate(policy, Sample{ErrorRate: 0.05, P99Seconds: 0.30, Timestamp: t0.Add(1 * time.Minute)}, d2.NextState)
	d4 := Evaluate(policy, Sample{ErrorRate: 0.05, P99Seconds: 0.30, Timestamp: t0.Add(2 * time.Minute)}, d3.NextState)
	if d4.ShouldAbort {
		t.Fatalf("expected cooldown to suppress duplicate abort, got %+v", d4)
	}
}
