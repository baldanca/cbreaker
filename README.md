# cbreaker

<p align="center">
  <img src="assets/logo.svg" alt="cbreaker logo" width="520" />
</p>

> Ultra-low latency circuit breaker for Go.  
> Lock-free hot path. Deterministic testing. Adaptive ramp recovery.

---

## Badges (replace placeholders)

- CI:
  `https://github.com/baldanca/cbreaker/actions/workflows/ci.yml/badge.svg`
- Codecov:
  `https://codecov.io/gh/baldanca/cbreaker/graph/badge.svg`
- Bench (auto-updated by workflow):
  `https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/baldanca/cbreaker/main/.github/badges/bench.json`

Example badge markdown:

```md
![CI](https://github.com/baldanca/cbreaker/actions/workflows/ci.yml/badge.svg)
![Codecov](https://codecov.io/gh/baldanca/cbreaker/graph/badge.svg)
![Bench](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/baldanca/cbreaker/main/.github/badges/bench.json)
```

---

## Features

- ⚡ ~10ns hot path (closed state)
- 🔒 Lock-free fast path (no mutex contention)
- ♻️ CAS-based EWMA error tracking
- 📈 Adaptive ramp recovery (gradual traffic reopen)
- 🧠 Open-state decay (error-rate cool-down)
- 🧪 Deterministic testing (injectable clock)
- 🚫 Zero allocations in hot path

---

## Benchmarks

Environment:

- CPU: AMD Ryzen 5 5600G
- OS: Windows amd64
- Go: 1.xx

Command:

```bash
go test ./... -run=^$ -tags=benchcmp -bench=Compare -benchmem -count=10
```

Closed path (healthy):

| Library      |      ns/op | allocs/op |
| ------------ | ---------: | --------: |
| **cbreaker** | **~10.05** |         0 |
| gobreaker    |     ~26.52 |         0 |

≈ **2.6× faster** than gobreaker (closed path).

---

## Quick start

```go
cfg := breaker.Config{
    OpenFor: 5 * time.Second,
}
br := breaker.New(cfg, testGate, rampGate)

err := br.Execute(ctx, func(ctx context.Context) error {
    return callExternalService()
})
```

---

## Deterministic testing (no sleeps)

```go
clock := breaker.NewFakeClock(time.Unix(0, 0))
cfg.Now = clock.Now

clock.Advance(5 * time.Second)
```

---

## License

MIT
