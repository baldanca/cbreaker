package ramp

import (
	"context"
	"math/rand"
	"sync"
	"time"
)

// PercentGate implementa gate percentual local.
// A rampa só começa quando Reset() é chamado.
// Antes disso: FAIL-CLOSED.
type PercentGate struct {
	cfg   Config
	start time.Time
	armed bool

	mu  sync.Mutex
	rng *rand.Rand
}

func NewPercentGate(cfg Config) *PercentGate {
	cfg.Normalize()
	return &PercentGate{
		cfg: cfg,
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Reset inicia a rampa a partir de agora.
func (g *PercentGate) Reset() {
	g.mu.Lock()
	g.start = time.Now()
	g.armed = true
	g.mu.Unlock()
}

func (g *PercentGate) Allow(ctx context.Context) (bool, error) {
	_ = ctx

	g.mu.Lock()
	armed := g.armed
	start := g.start
	g.mu.Unlock()

	// FAIL-CLOSED até ser armado
	if !armed {
		return false, nil
	}

	p := g.cfg.PercentSince(start, time.Now())

	if p <= 0 {
		return false, nil
	}
	if p >= 1 {
		return true, nil
	}

	g.mu.Lock()
	x := g.rng.Float64()
	g.mu.Unlock()

	return x < p, nil
}

func (g *PercentGate) CurrentPercent() float64 {
	g.mu.Lock()
	armed := g.armed
	start := g.start
	g.mu.Unlock()

	if !armed {
		return 0
	}

	return g.cfg.PercentSince(start, time.Now())
}
