# cbreaker

Ultra low-overhead, lock-free circuit breaker for Go.

## Highlights

- **Hot-path ~10ns/op** in `Closed` with **0 allocs/op**
- State machine: `Closed → Open → HalfOpen → Recovering → Closed`
- Error-rate tracking via **EWMA** (with first-sample initialization to avoid warmup bias)
- **Deterministic tests** via injectable clock (`Config.Now`)
- Optional **adaptive concurrency limiter** (AIMD) to reduce tail latency under load
- Optional benchmark comparison vs `github.com/sony/gobreaker` (build tag)

## Install

```bash
go get github.com/baldanca/cbreaker
```

## Quick start

```go
cfg := breaker.Config{
    OpenFor:       5 * time.Second,
    HalfOpenFor:   2 * time.Second,
    Alpha:         0.1,
    OpenErrorRate: 0.20,
    CloseErrorRate: 0.10,
}

b := breaker.New(cfg, breaker.FixedPercentGate(0.02), breaker.RampGate( /* ... */ ))

err := b.Execute(ctx, func(ctx context.Context) error {
    return callDownstream(ctx)
})
if errors.Is(err, breaker.ErrCircuitOpen) {
    // fail-fast
}
```

## Gates

A *gate* decides if a request is allowed in a given phase:

- **test gate**: used in `HalfOpen` (small fixed %)
- **ramp gate**: used in `Recovering` (progressive %)

This library accepts any type implementing:

```go
type Gate interface {
    Allow(ctx context.Context) (bool, error)
}
```

If the gate also implements:

- `Reset()`, breaker calls it when entering its phase.
- `CurrentPercent() float64`, breaker exposes it in `Snapshot()`.

For performance, breaker stores the gate `Allow` functions at construction time to avoid interface dispatch on the hot path.

## Deterministic time (no flakes)

Set `Config.Now` in tests:

```go
clock := NewFakeClock(time.Unix(0, 0))
cfg.Now = clock.Now
```

Breaker uses `b.now().Sub(t)` (never `time.Since`) so the fake clock fully controls time.

## Adaptive concurrency limiting (optional)

You can attach an AIMD limiter:

```go
cfg.Limiter = breaker.NewAIMDLimiter(breaker.AIMDConfig{
    Min:  10,
    Max:  1000,
    Add:  5,
    Mult: 0.9,
})
```

`Execute()` will `Acquire()` before running your function and `Release()` after.
On success/failure it nudges the limit (additive increase, multiplicative decrease).

## Benchmarks

Run:

```bash
go test ./... -run=^$ -bench=. -benchmem
go test ./... -run=^$ -bench=. -benchmem -cpu=1,2,4,8
```

### Compare with gobreaker

This benchmark is behind a tag (so you don't pull deps by default):

```bash
go test ./... -run=^$ -tags=benchcmp -bench=Compare -benchmem
```

## Snapshot / Observability

```go
s := b.Snapshot()
// s.State, s.EWMAClosed, s.EWMATest, s.EWMAReco, s.TestPercent, s.RampPercent
```
