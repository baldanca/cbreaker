package breaker

import (
	"context"
	"testing"
	"time"
)

func BenchmarkEWMA_Update(b *testing.B) {
	var e EWMA
	e.Reset(0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Update(1, 0.1)
		e.Update(0, 0.1)
	}
}

type benchGate struct{}

func (g benchGate) Allow(ctx context.Context) (bool, error) { return true, nil }
func (g benchGate) Reset()                                  {}
func (g benchGate) CurrentPercent() float64                 { return 1 }

func BenchmarkBreaker_Execute_Closed(b *testing.B) {
	cb := New(Config{
		OpenFor:              10 * time.Second,
		HalfOpenFor:          1 * time.Second,
		Alpha:                0.1,
		OpenErrorRate:        0.2,
		CloseErrorRate:       0.1,
		ReopenOnFirstFailure: true,
		CloseRampPercent:     0.8,
		OpenDecayHalfLife:    10 * time.Second,
	}, benchGate{}, benchGate{})

	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = cb.Execute(ctx, func(context.Context) error { return nil })
	}
}

func BenchmarkBreaker_Allow_OpenBlocked(b *testing.B) {
	cb := New(Config{
		OpenFor:              10 * time.Second,
		HalfOpenFor:          1 * time.Second,
		Alpha:                1,
		OpenErrorRate:        0.01,
		CloseErrorRate:       0.1,
		ReopenOnFirstFailure: true,
		CloseRampPercent:     0.8,
		OpenDecayHalfLife:    10 * time.Second,
	}, benchGate{}, benchGate{})

	cb.OnFailure() // force Open
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = cb.Allow(ctx)
	}
}
