package slo

import "time"

// Policy defines the error-budget and latency guardrails for a target Rollout.
type Policy struct {
	MaxErrorRate        float64
	MaxP99Seconds       float64
	ConsecutiveBreaches int
	Cooldown            time.Duration
}

// Sample represents a point-in-time Prometheus SLI measurement.
type Sample struct {
	ErrorRate  float64
	P99Seconds float64
	Timestamp  time.Time
}

// State tracks consecutive violations and last abort time to prevent flapping.
type State struct {
	BreachCount int
	LastAbortAt time.Time
}

// Decision describes the controller's action for the current reconciliation cycle.
type Decision struct {
	Breached    bool
	ShouldAbort bool
	Reason      string
	NextState   State
}

// Evaluate applies threshold checks, consecutive breach hysteresis, and cooldown damping.
func Evaluate(policy Policy, sample Sample, prev State) Decision {
	if policy.ConsecutiveBreaches <= 0 {
		policy.ConsecutiveBreaches = 1
	}

	errBreach := sample.ErrorRate > policy.MaxErrorRate
	latBreach := sample.P99Seconds > policy.MaxP99Seconds

	if !errBreach && !latBreach {
		return Decision{
			Breached:    false,
			ShouldAbort: false,
			Reason:      "healthy",
			NextState:   State{BreachCount: 0, LastAbortAt: prev.LastAbortAt},
		}
	}

	reason := "error_rate_exceeded"
	if latBreach && errBreach {
		reason = "error_rate_and_p99_latency_exceeded"
	} else if latBreach {
		reason = "p99_latency_exceeded"
	}

	nextCount := prev.BreachCount + 1
	nextState := State{
		BreachCount: nextCount,
		LastAbortAt: prev.LastAbortAt,
	}

	inCooldown := !prev.LastAbortAt.IsZero() && sample.Timestamp.Sub(prev.LastAbortAt) < policy.Cooldown
	shouldAbort := nextCount >= policy.ConsecutiveBreaches && !inCooldown
	if shouldAbort {
		nextState.LastAbortAt = sample.Timestamp
		nextState.BreachCount = 0
	}

	return Decision{
		Breached:    true,
		ShouldAbort: shouldAbort,
		Reason:      reason,
		NextState:   nextState,
	}
}
