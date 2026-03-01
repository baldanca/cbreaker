package ramp

import (
	"context"
	"testing"
	"time"
)

func TestPercentGate_FailClosedUntilReset(t *testing.T) {
	g := NewPercentGate(Config{Min: 1, Max: 1})
	ok, _ := g.Allow(context.Background())
	if ok {
		t.Fatalf("expected fail-closed before Reset")
	}

	g.Reset()
	ok, _ = g.Allow(context.Background())
	if !ok {
		t.Fatalf("expected allow after Reset when percent=1")
	}
}

func TestPercentGate_CurrentPercent_ZeroUntilReset(t *testing.T) {
	g := NewPercentGate(Config{Min: 0.1, Max: 0.2, Step: 0.1, StepEvery: time.Second})
	if p := g.CurrentPercent(); p != 0 {
		t.Fatalf("expected 0 before Reset, got %v", p)
	}
	g.Reset()
	p := g.CurrentPercent()
	if p < 0.1 || p > 0.2 {
		t.Fatalf("expected between min/max after Reset, got %v", p)
	}
}
