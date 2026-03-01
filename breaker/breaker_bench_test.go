package breaker

import (
	"context"
	"testing"
	"time"
)

func BenchmarkBreaker_Allow_Closed(b *testing.B) {
	clock := NewFakeClock(time.Unix(0, 0))
	tg := &fakeGate{allow: true, pct: 1}
	rg := &fakeGate{allow: true, pct: 1}
	br := New(newCfg(clock), tg, rg)

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = br.Allow(ctx)
	}
}

func BenchmarkBreaker_ConcurrentAllow_Closed(b *testing.B) {
	clock := NewFakeClock(time.Unix(0, 0))
	tg := &fakeGate{allow: true, pct: 1}
	rg := &fakeGate{allow: true, pct: 1}
	br := New(newCfg(clock), tg, rg)

	ctx := context.Background()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = br.Allow(ctx)
		}
	})
}

func BenchmarkBreaker_FailurePath(b *testing.B) {
	clock := NewFakeClock(time.Unix(0, 0))
	tg := &fakeGate{allow: true, pct: 1}
	rg := &fakeGate{allow: true, pct: 1}
	cfg := newCfg(clock)
	cfg.OpenErrorRate = 0.5
	cfg.Alpha = 1
	br := New(cfg, tg, rg)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		br.OnFailure()
		_, _ = br.Allow(ctx)
		// fast-forward to avoid getting stuck in Open
		if br.Snapshot().State == Open {
			clock.Advance(cfg.OpenFor + time.Nanosecond)
		}
	}
}
