package primalist

import (
	"math"
	"testing"
)

// Seismic Tremor's ticks start at 30% of its value and end at 170%, and make up the whole of it between them: the server's
// runs measured the first four of eight at 0.3, 0.5, 0.7 and 0.9.
func TestTremorTicks(t *testing.T) {
	sum := 0.0
	for i, want := range []float64{0.3, 0.5, 0.7, 0.9, 1.1, 1.3, 1.5, 1.7} {
		got := tremorTick(int32(i+1), 8)
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("tick %d deals %.3f of the spell's value, want %.1f", i+1, got, want)
		}
		sum += got
	}
	if math.Abs(sum-8) > 1e-9 {
		t.Errorf("eight ticks deal %.3f of it, want 8", sum)
	}
}
