package breaker

import (
	"context"
	"sync"
	"testing"
	"time"
)

type fakeGate struct {
	allow      bool
	resetCalls int
	pct        float64
}

func (g *fakeGate) Allow(ctx context.Context) (bool, error) { return g.allow, nil }
func (g *fakeGate) Reset()                                  { g.resetCalls++ }
func (g *fakeGate) CurrentPercent() float64                 { return g.pct }

func newCfg(clock *FakeClock) Config {
	return Config{
		Now:                  clock.Now,
		OpenFor:              5 * time.Millisecond,
		HalfOpenFor:          5 * time.Millisecond,
		Alpha:                1,
		OpenErrorRate:        0.01,
		CloseErrorRate:       0.10,
		ReopenOnFirstFailure: true,
		CloseRampPercent:     0.8,
		OpenDecayHalfLife:    10 * time.Millisecond,
	}
}

func TestBreaker_ClosedToOpen_ToHalfOpen(t *testing.T) {
	clock := NewFakeClock(time.Unix(0, 0))
	tg := &fakeGate{allow: true, pct: 1}
	rg := &fakeGate{allow: true, pct: 1}

	cfg := newCfg(clock)
	cfg.OpenFor = 5 * time.Millisecond

	b := New(cfg, tg, rg)

	b.OnFailure()
	if b.Snapshot().State != Open {
		t.Fatalf("expected Open")
	}

	ok, _ := b.Allow(context.Background())
	if ok {
		t.Fatalf("expected blocked during Open before timeout")
	}

	clock.Advance(6 * time.Millisecond)
	ok, _ = b.Allow(context.Background())
	if !ok {
		t.Fatalf("expected allow HalfOpen")
	}

	s := b.Snapshot()
	if s.State != HalfOpen {
		t.Fatalf("expected HalfOpen got %v", s.State)
	}
	if tg.resetCalls == 0 {
		t.Fatalf("expected test gate reset")
	}
}

func TestBreaker_Recovering_ClosesBefore100Percent(t *testing.T) {
	clock := NewFakeClock(time.Unix(0, 0))
	tg := &fakeGate{allow: true, pct: 1}
	rg := &fakeGate{allow: true, pct: 1}

	cfg := newCfg(clock)
	cfg.OpenFor = 2 * time.Millisecond
	cfg.HalfOpenFor = 5 * time.Millisecond
	cfg.Alpha = 0.5
	cfg.OpenErrorRate = 0.9
	cfg.CloseErrorRate = 0.2
	cfg.OpenDecayHalfLife = 50 * time.Millisecond

	b := New(cfg, tg, rg)

	b.OnFailure()
	clock.Advance(3 * time.Millisecond)
	_, _ = b.Allow(context.Background())

	b.OnSuccess()
	b.OnSuccess()

	clock.Advance(6 * time.Millisecond)
	_, _ = b.Allow(context.Background())

	if b.Snapshot().State != Recovering {
		t.Fatalf("expected Recovering")
	}
	if rg.resetCalls == 0 {
		t.Fatalf("expected ramp reset")
	}

	b.OnSuccess()
	_, _ = b.Allow(context.Background())
	if b.Snapshot().State != Closed {
		t.Fatalf("expected Closed")
	}
}

type FakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func NewFakeClock(start time.Time) *FakeClock {
	return &FakeClock{now: start}
}

func (c *FakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *FakeClock) Advance(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	return c.now
}
