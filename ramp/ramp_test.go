package ramp

import (
	"testing"
	"time"
)

func TestConfig_PercentSince_Increases(t *testing.T) {
	cfg := Config{Min: 0.1, Max: 0.5, Step: 0.1, StepEvery: time.Second}
	start := time.Unix(1000, 0)

	p0 := cfg.PercentSince(start, start)
	if p0 != 0.1 {
		t.Fatalf("expected 0.1, got %v", p0)
	}

	p1 := cfg.PercentSince(start, start.Add(1*time.Second))
	if p1 != 0.2 {
		t.Fatalf("expected 0.2, got %v", p1)
	}

	p5 := cfg.PercentSince(start, start.Add(10*time.Second))
	if p5 != 0.5 {
		t.Fatalf("expected capped 0.5, got %v", p5)
	}
}
