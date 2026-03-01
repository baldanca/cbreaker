package breaker

import (
	"context"
	"errors"
	"math"
	"sync/atomic"
	"time"
)

var ErrCircuitOpen = errors.New("circuit breaker open (fail-fast)")
var ErrLimiterBusy = errors.New("concurrency limiter busy")

type State int32

const (
	Closed State = iota
	Open
	HalfOpen
	Recovering
)

type Gate interface {
	Allow(ctx context.Context) (bool, error)
}

type ResettableGate interface {
	Gate
	Reset()
}

type PercentReadable interface {
	CurrentPercent() float64
}

type Config struct {
	// Now returns current time. If nil, defaults to time.Now.
	Now func() time.Time

	// OPEN (cooldown)
	OpenFor time.Duration

	// EWMA
	Alpha          float64
	OpenErrorRate  float64
	CloseErrorRate float64

	// HalfOpen
	HalfOpenFor          time.Duration
	ReopenOnFirstFailure bool

	// Close before 100%
	CloseRampPercent float64

	// Decay EWMA while Open
	OpenDecayHalfLife time.Duration
}

type Breaker struct {
	cfg Config

	state atomic.Int32

	openedAt    atomic.Value // time.Time
	halfAt      atomic.Value // time.Time
	recoAt      atomic.Value // time.Time
	openDecayAt atomic.Value // time.Time

	ewmaClosed EWMA
	ewmaTest   EWMA
	ewmaReco   EWMA

	// store Allow funcs to avoid interface dispatch on hot path
	testAllow func(context.Context) (bool, error)
	rampAllow func(context.Context) (bool, error)

	testGate Gate
	rampGate Gate

	testPct PercentReadable
	rampPct PercentReadable
}

func New(cfg Config, testGate Gate, rampGate Gate) *Breaker {
	if cfg.OpenFor <= 0 {
		cfg.OpenFor = 10 * time.Second
	}
	if cfg.HalfOpenFor <= 0 {
		cfg.HalfOpenFor = 2 * time.Second
	}
	if cfg.Alpha <= 0 {
		cfg.Alpha = 0.1
	}
	if cfg.Alpha > 1 {
		cfg.Alpha = 1
	}
	if cfg.OpenErrorRate <= 0 {
		cfg.OpenErrorRate = 0.20
	}
	if cfg.OpenErrorRate > 1 {
		cfg.OpenErrorRate = 1
	}
	if cfg.CloseErrorRate <= 0 {
		cfg.CloseErrorRate = 0.10
	}
	if cfg.CloseErrorRate > 1 {
		cfg.CloseErrorRate = 1
	}
	if cfg.CloseRampPercent <= 0 {
		cfg.CloseRampPercent = 0.80
	}
	if cfg.CloseRampPercent > 1 {
		cfg.CloseRampPercent = 1
	}
	if cfg.OpenDecayHalfLife <= 0 {
		cfg.OpenDecayHalfLife = 10 * time.Second
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}

	b := &Breaker{cfg: cfg, testGate: testGate, rampGate: rampGate}
	b.state.Store(int32(Closed))
	b.openedAt.Store(time.Time{})
	b.halfAt.Store(time.Time{})
	b.recoAt.Store(time.Time{})
	b.openDecayAt.Store(time.Time{})

	b.ewmaClosed.Reset(0)
	b.ewmaTest.Reset(0)
	b.ewmaReco.Reset(0)

	if testGate != nil {
		b.testAllow = testGate.Allow
		if p, ok := testGate.(PercentReadable); ok {
			b.testPct = p
		}
	}
	if rampGate != nil {
		b.rampAllow = rampGate.Allow
		if p, ok := rampGate.(PercentReadable); ok {
			b.rampPct = p
		}
	}
	return b
}

func (b *Breaker) now() time.Time { return b.cfg.Now() }

func (b *Breaker) Execute(ctx context.Context, fn func(context.Context) error) error {
	ok, _ := b.Allow(ctx)
	if !ok {
		return ErrCircuitOpen
	}

	err := fn(ctx)
	if err != nil {
		b.OnFailure()
		return err
	}
	b.OnSuccess()
	return nil
}

func (b *Breaker) Allow(ctx context.Context) (bool, error) {
	switch State(b.state.Load()) {
	case Closed:
		return true, nil

	case Open:
		b.applyOpenDecay()
		opened := b.openedAt.Load().(time.Time)
		if !opened.IsZero() && b.now().Sub(opened) >= b.cfg.OpenFor {
			b.toHalfOpen()
			return b.allowTest(ctx)
		}
		return false, nil

	case HalfOpen:
		b.applyOpenDecay()
		half := b.halfAt.Load().(time.Time)
		if !half.IsZero() && b.now().Sub(half) >= b.cfg.HalfOpenFor && b.ewmaTest.Value() <= b.cfg.CloseErrorRate {
			b.toRecovering()
			return b.allowRamp(ctx)
		}
		return b.allowTest(ctx)

	case Recovering:
		if b.ewmaReco.Value() <= b.cfg.CloseErrorRate && b.currentRampPercent() >= b.cfg.CloseRampPercent {
			b.toClosed()
			return true, nil
		}
		return b.allowRamp(ctx)
	default:
		return false, nil
	}
}

func (b *Breaker) allowTest(ctx context.Context) (bool, error) {
	if b.testAllow == nil {
		return false, nil
	}
	return b.testAllow(ctx)
}
func (b *Breaker) allowRamp(ctx context.Context) (bool, error) {
	if b.rampAllow == nil {
		return false, nil
	}
	return b.rampAllow(ctx)
}

func (b *Breaker) OnFailure() {
	st := State(b.state.Load())
	switch st {
	case Closed:
		r := b.ewmaClosed.Update(1, b.cfg.Alpha)
		if r >= b.cfg.OpenErrorRate {
			b.toOpen()
		}
	case HalfOpen:
		b.ewmaTest.Update(1, b.cfg.Alpha)
		if b.cfg.ReopenOnFirstFailure {
			b.toOpen()
		} else if b.ewmaTest.Value() >= b.cfg.OpenErrorRate {
			b.toOpen()
		}
	case Recovering:
		r := b.ewmaReco.Update(1, b.cfg.Alpha)
		if r >= b.cfg.OpenErrorRate {
			b.toOpen()
		}
	case Open:
		// no-op
	}
}

func (b *Breaker) OnSuccess() {
	st := State(b.state.Load())
	switch st {
	case Closed:
		b.ewmaClosed.Update(0, b.cfg.Alpha)
	case HalfOpen:
		b.ewmaTest.Update(0, b.cfg.Alpha)
	case Recovering:
		b.ewmaReco.Update(0, b.cfg.Alpha)
	case Open:
		// no-op
	}
}

func (b *Breaker) toOpen() {
	now := b.now()
	b.state.Store(int32(Open))
	b.openedAt.Store(now)
	b.openDecayAt.Store(now)

	b.halfAt.Store(time.Time{})
	b.recoAt.Store(time.Time{})
	b.ewmaTest.Reset(0)
	b.ewmaReco.Reset(0)
}

func (b *Breaker) toHalfOpen() {
	now := b.now()
	b.state.Store(int32(HalfOpen))
	b.halfAt.Store(now)
	b.openDecayAt.Store(now)
	b.ewmaTest.Reset(0)

	if rg, ok := b.testGate.(ResettableGate); ok {
		rg.Reset()
	}
}

func (b *Breaker) toRecovering() {
	now := b.now()
	b.state.Store(int32(Recovering))
	b.recoAt.Store(now)
	b.ewmaReco.Reset(0)

	if rg, ok := b.rampGate.(ResettableGate); ok {
		rg.Reset()
	}
}

func (b *Breaker) toClosed() {
	b.state.Store(int32(Closed))
	b.ewmaClosed.Reset(0)
	b.ewmaTest.Reset(0)
	b.ewmaReco.Reset(0)

	b.openedAt.Store(time.Time{})
	b.halfAt.Store(time.Time{})
	b.recoAt.Store(time.Time{})
	b.openDecayAt.Store(time.Time{})
}

func (b *Breaker) applyOpenDecay() {
	halfLife := b.cfg.OpenDecayHalfLife
	if halfLife <= 0 {
		return
	}

	now := b.now()
	last := b.openDecayAt.Load().(time.Time)
	if last.IsZero() {
		b.openDecayAt.Store(now)
		return
	}
	dt := now.Sub(last)
	if dt < 250*time.Millisecond {
		return
	}

	factor := math.Pow(0.5, float64(dt)/float64(halfLife))
	b.ewmaClosed.Decay(factor)
	b.ewmaTest.Decay(factor)
	b.ewmaReco.Decay(factor)

	b.openDecayAt.Store(now)
}

func (b *Breaker) currentRampPercent() float64 {
	if b.rampPct == nil {
		return 0
	}
	return b.rampPct.CurrentPercent()
}

type Snapshot struct {
	State       State
	EWMAClosed  float64
	EWMATest    float64
	EWMAReco    float64
	TestPercent float64
	RampPercent float64
}

func (b *Breaker) Snapshot() Snapshot {
	var tp, rp float64
	if b.testPct != nil {
		tp = b.testPct.CurrentPercent()
	}
	if b.rampPct != nil {
		rp = b.rampPct.CurrentPercent()
	}

	return Snapshot{
		State:       State(b.state.Load()),
		EWMAClosed:  b.ewmaClosed.Value(),
		EWMATest:    b.ewmaTest.Value(),
		EWMAReco:    b.ewmaReco.Value(),
		TestPercent: tp,
		RampPercent: rp,
	}
}
