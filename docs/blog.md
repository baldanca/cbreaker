# cbreaker: a 10ns lock-free circuit breaker for Go

This post explains the design choices behind **cbreaker**, a circuit breaker optimized for ultra-low latency Go services.

## Motivation

In high-throughput systems, even small per-request overheads add up quickly. Many circuit breakers are robust and flexible, but their default implementations often pay for that flexibility with extra synchronization, indirect calls, or bookkeeping on the hot path.

The goal of cbreaker was straightforward:

- keep the **healthy path** as close as possible to "a couple atomics + a branch"
- keep allocations at **zero**
- make tests **deterministic** (no flakey sleeps)

## State machine

The breaker uses a pragmatic state machine:

- **Closed**: allow traffic; record successes/failures
- **Open**: block traffic for a configured duration
- **HalfOpen**: allow limited probes
- **Recovering**: ramp traffic progressively back to Closed

The ramp avoids the classic "thundering herd" when a dependency comes back.

## EWMA without warmup bias

Error rates are tracked with an EWMA. A subtle but important detail is how the EWMA is initialized.

If the accumulator starts at 0 and you apply `v = v + alpha*(sample-v)`, then the first failure yields `alpha`, not `1.0`. With `alpha < 1`, that delays opening and can produce unintuitive behavior.

cbreaker treats "no samples yet" as a sentinel state and initializes the first update directly to the sample.

## Deterministic time (injectable clock)

Sleep-based tests are fragile on CI and on Windows.

cbreaker supports injecting `Config.Now` to control time. Tests use a fake clock and advance time instantly.

## Benchmarks

Command:

```bash
go test ./... -run=^$ -tags=benchcmp -bench=Compare -benchmem -count=10
```

Results on Ryzen 5600G (Windows/amd64):

- cbreaker (Execute Closed): ~10ns/op, 0 allocs
- gobreaker (Execute Closed): ~26.5ns/op, 0 allocs

This is about **2.6×** faster on the closed/healthy path.

## Reproducibility

Benchmarks are noisy by nature. Use `-count` (and optionally `-benchtime`) and compare with `benchstat`.

A simple workflow in `.github/workflows/bench.yml` updates a Shields endpoint badge in `.github/badges/bench.json` daily.

## Closing thoughts

cbreaker is intentionally opinionated: it optimizes the hot path and test determinism while keeping the API simple.

If you want a drop-in circuit breaker with many knobs, gobreaker is great. If you want a tiny, fast breaker for hot paths, cbreaker is a good fit.

---

Published: 2026-02-28
