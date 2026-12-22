package guardian_test

import (
	"math"
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/guardian"
)

// A Banner switched on in the planner gives its 5% once, on the sheet: as much as one that's cast, and
// casting it does nothing more.
func TestPlannedBanners(t *testing.T) {
	const reprisal, conquest, swiftness = 800316, 500261, 500259
	fight := func(planned, cast bool) Fight {
		lines := []Line{Cast(conquest), Cast(swiftness), Cast(reprisal)}
		if !cast {
			lines = lines[2:]
		}
		player := Priority(class.Build(t, guardian.SpecInspiration, Every), lines...)
		if planned {
			Planned(player, conquest, swiftness)
		}
		return Run(t, player, 1000)
	}
	without, cast, planned, both := fight(false, false), fight(false, true), fight(true, false), fight(true, true)
	t.Logf("%.1f DPS without, %.1f cast, %.1f switched on, %.1f both", without.DPS, cast.DPS, planned.DPS, both.DPS)
	if cast.DPS < without.DPS*1.03 {
		t.Errorf("the Banners raised %.1f DPS to %.1f, want more", without.DPS, cast.DPS)
	}
	if math.Abs(planned.DPS/cast.DPS-1) > 0.02 {
		t.Errorf("%.1f DPS with the Banners switched on, %.1f with them cast", planned.DPS, cast.DPS)
	}
	if both.Casts[conquest] != 0 || both.Casts[swiftness] != 0 || math.Abs(both.DPS/planned.DPS-1) > 0.01 {
		t.Errorf("%.1f DPS with the Banners switched on and in the rotation, %.1f without the casts", both.DPS, planned.DPS)
	}
}
