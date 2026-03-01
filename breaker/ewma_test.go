package breaker

import "testing"

func TestEWMA_Update_Converges(t *testing.T) {
	var e EWMA
	e.Reset(0)

	// alpha=1 means immediate set
	v := e.Update(1, 1)
	if v != 1 {
		t.Fatalf("expected 1, got %v", v)
	}
	v = e.Update(0, 1)
	if v != 0 {
		t.Fatalf("expected 0, got %v", v)
	}
}

func TestEWMA_Decay(t *testing.T) {
	var e EWMA
	e.Reset(1)
	v := e.Decay(0.5)
	if v < 0.49 || v > 0.51 {
		t.Fatalf("expected ~0.5, got %v", v)
	}
}

func TestEWMA_FirstSampleInitializes(t *testing.T) {
	var e EWMA

	e.Reset(0)

	v := e.Update(1, 0.1)

	if v != 1 {
		t.Fatalf("expected first sample to initialize ewma to 1, got %v", v)
	}
}
