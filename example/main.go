package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/baldanca/cbreaker/breaker"
	"github.com/baldanca/cbreaker/ramp"
)

func main() {
	// HalfOpen test traffic: 2%
	const testPercent = 0.02

	// Recovering ramp: 1% -> 100% (+1%/s)
	rampCfg := ramp.Config{
		Min:       0.01,
		Max:       1.0,
		Step:      0.01,
		StepEvery: 1 * time.Second,
	}

	cbCfg := breaker.Config{
		OpenFor:              10 * time.Second,
		HalfOpenFor:          2 * time.Second,
		Alpha:                0.10,
		OpenErrorRate:        0.20,
		CloseErrorRate:       0.10,
		ReopenOnFirstFailure: true,
		CloseRampPercent:     0.80,
		OpenDecayHalfLife:    10 * time.Second,
	}

	testGate := ramp.NewPercentGate(ramp.Config{
		Min:       testPercent,
		Max:       testPercent,
		Step:      0,
		StepEvery: 1 * time.Second,
	})

	recoveryGate := ramp.NewPercentGate(rampCfg)

	cb := breaker.New(cbCfg, testGate, recoveryGate)

	ctx := context.Background()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for i := 0; i < 200; i++ {
		<-ticker.C

		err := cb.Execute(ctx, func(ctx context.Context) error {
			return callUpstream(ctx)
		})

		s := cb.Snapshot()
		switch {
		case errors.Is(err, breaker.ErrCircuitOpen):
			fmt.Printf("BLOCKED state=%v ewma(closed=%.2f test=%.2f reco=%.2f) test=%.2f ramp=%.2f\n",
				s.State, s.EWMAClosed, s.EWMATest, s.EWMAReco, s.TestPercent, s.RampPercent)
		case err != nil:
			fmt.Printf("ERR %v state=%v ewma(closed=%.2f test=%.2f reco=%.2f) test=%.2f ramp=%.2f\n",
				err, s.State, s.EWMAClosed, s.EWMATest, s.EWMAReco, s.TestPercent, s.RampPercent)
		default:
			fmt.Printf("OK state=%v ewma(closed=%.2f test=%.2f reco=%.2f) test=%.2f ramp=%.2f\n",
				s.State, s.EWMAClosed, s.EWMATest, s.EWMAReco, s.TestPercent, s.RampPercent)
		}
	}
}

func callUpstream(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com", nil)
	_, err := http.DefaultClient.Do(req)
	return err
}
