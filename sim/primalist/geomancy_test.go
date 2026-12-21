package primalist

import (
	"math"
	"testing"
)

// Seismic Tremor's ticks deal 55% of what its aura holds, then 85%, 115% and 145%, two ticks at a time and no more after,
// and the eight make up the whole of it between them (live-2026-12-20).
func TestTremorTicks(t *testing.T) {
	sum := 0.0
	for i, want := range []float64{0.55, 0.55, 0.85, 0.85, 1.15, 1.15, 1.45, 1.45, 1.45, 1.45} {
		got := tremorTick(int32(i + 1))
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("tick %d deals %.3f of the spell's value, want %.2f", i+1, got, want)
		}
		if i < 8 {
			sum += got
		}
	}
	if math.Abs(sum-8) > 1e-9 {
		t.Errorf("eight ticks deal %.3f of it, want 8", sum)
	}
}
