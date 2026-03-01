package ramp

import (
	"math"
	"time"
)

// Config define uma rampa percentual local por pod.
// A rampa começa quando Reset() é chamado no gate.
type Config struct {
	Min       float64       // Ex: 0.01 (1%)
	Max       float64       // Ex: 1.0 (100%)
	Step      float64       // Ex: 0.01 (sobe 1% por step)
	StepEvery time.Duration // Ex: 1s
}

func (c *Config) Normalize() {
	if c.Min < 0 {
		c.Min = 0
	}
	if c.Max <= 0 {
		c.Max = 1
	}
	if c.Max > 1 {
		c.Max = 1
	}
	if c.Step < 0 {
		c.Step = 0
	}
	if c.StepEvery <= 0 {
		c.StepEvery = 1 * time.Second
	}
	if c.Min > c.Max {
		c.Min = c.Max
	}
}

func (c Config) PercentSince(start, now time.Time) float64 {
	c.Normalize()

	if now.Before(start) {
		return clamp01(c.Min)
	}

	elapsed := now.Sub(start)
	steps := int64(elapsed / c.StepEvery)

	p := c.Min + float64(steps)*c.Step
	if p > c.Max {
		p = c.Max
	}

	return clamp01(p)
}

func clamp01(v float64) float64 {
	return math.Max(0, math.Min(1, v))
}
