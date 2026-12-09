package core

import (
	"math"
	"testing"
)

// MOD_RAGE_FROM_DAMAGE_DEALT scales the swing's rage after the cap and before the tenths.
func TestSwingRageMod(t *testing.T) {
	for _, c := range []struct {
		damage, speed float64
		offHand, crit bool
	}{
		{200, 2.6, false, false},
		{350, 2.6, false, true},
		{120, 1.8, true, false},
		{5, 3.0, false, false}, // At the cap of twice the damage's rage.
	} {
		base := SwingRage(c.damage, c.speed, c.offHand, c.crit)
		if got := SwingRageMod(c.damage, c.speed, c.offHand, c.crit, 1); got != base {
			t.Errorf("%+v: multiplier 1 gives %v, SwingRage %v", c, got, base)
		}
		got := SwingRageMod(c.damage, c.speed, c.offHand, c.crit, 1.1)
		if got < base || math.Abs(got-base*1.1) > 0.1+1e-9 {
			t.Errorf("%+v: multiplier 1.1 gives %v, want about %v", c, got, base*1.1)
		}
		if got != math.Floor(got*10+1e-9)/10 {
			t.Errorf("%+v: %v isn't in tenths", c, got)
		}
	}
}
