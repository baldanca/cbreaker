//go:build benchcmp

package breaker

import (
	"context"
	"testing"
	"time"

	"github.com/sony/gobreaker"
)

func BenchmarkCompare_cbreaker_Execute_Closed(b *testing.B) {
	clock := NewFakeClock(time.Unix(0, 0))
	tg := &fakeGate{allow: true, pct: 1}
	rg := &fakeGate{allow: true, pct: 1}
	br := New(newCfg(clock), tg, rg)

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = br.Execute(ctx, func(context.Context) error { return nil })
	}
}

func BenchmarkCompare_gobreaker_Execute_Closed(b *testing.B) {
	st := gobreaker.Settings{
		Name:        "cmp",
		ReadyToTrip: func(counts gobreaker.Counts) bool { return false },
		Interval:    0,
		Timeout:     5 * time.Second,
	}
	gb := gobreaker.NewCircuitBreaker(st)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = gb.Execute(func() (interface{}, error) { return nil, nil })
	}
}
