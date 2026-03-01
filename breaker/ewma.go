package breaker

import (
    "math"
    "sync/atomic"
)

// EWMA of error-rate in [0..1] using lock-free CAS.
// We treat "reset to 0" as "no samples yet" (NaN sentinel) so the first Update
// initializes directly to the first sample (avoids warmup bias).
type EWMA struct {
    bits atomic.Uint64 // float64 bits
}

var ewmaNoSamples = math.Float64bits(math.NaN())

func (e *EWMA) Reset(v float64) {
    v = clamp01(v)
    if v == 0 {
        e.bits.Store(ewmaNoSamples)
        return
    }
    e.bits.Store(math.Float64bits(v))
}

func (e *EWMA) Value() float64 {
    v := math.Float64frombits(e.bits.Load())
    if math.IsNaN(v) {
        return 0
    }
    return v
}

// sample: 1.0 = failure, 0.0 = success
// alpha:  (0..1]
func (e *EWMA) Update(sample, alpha float64) float64 {
    alpha = clampAlpha(alpha)
    sample = clamp01(sample)

    for {
        oldBits := e.bits.Load()
        old := math.Float64frombits(oldBits)

        var nv float64
        if math.IsNaN(old) {
            nv = sample
        } else {
            nv = old + alpha*(sample-old)
            nv = clamp01(nv)
        }

        newBits := math.Float64bits(nv)
        if e.bits.CompareAndSwap(oldBits, newBits) {
            return nv
        }
    }
}

func (e *EWMA) Decay(factor float64) float64 {
    factor = clamp01(factor)

    for {
        oldBits := e.bits.Load()
        old := math.Float64frombits(oldBits)
        if math.IsNaN(old) {
            return 0
        }
        nv := clamp01(old * factor)

        newBits := math.Float64bits(nv)
        if e.bits.CompareAndSwap(oldBits, newBits) {
            return nv
        }
    }
}

func clamp01(v float64) float64 {
    if math.IsNaN(v) {
        return 0
    }
    if v < 0 {
        return 0
    }
    if v > 1 {
        return 1
    }
    return v
}

func clampAlpha(a float64) float64 {
    if math.IsNaN(a) {
        return 0.1
    }
    if a <= 0 {
        return 0.1
    }
    if a > 1 {
        return 1
    }
    return a
}
