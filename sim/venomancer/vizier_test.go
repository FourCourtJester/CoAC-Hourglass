package venomancer_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/venomancer"
)

// Vizier's cooldowns last as long as they say, and leave the character with more casts of what costs mana, or more crits.
func TestVizierCooldowns(t *testing.T) {
	const extraction, mycelial = 805884, 706021
	if f := Run(t, Priority(class.Build(t, venomancer.SpecVizier, Only(extraction)), Cast(extraction), Cast(bolt)), 20); !Near(f.Uptime[extraction], 15*f.Casts[extraction], 0.02) || f.Casts[extraction] < 1 {
		t.Errorf("%.1f Extractions for %.0f sec, want 15 each", f.Casts[extraction], f.Uptime[extraction])
	}
	with := Run(t, Priority(class.Build(t, venomancer.SpecVizier, Only(mycelial)), Cast(mycelial), Cast(bolt)), 300)
	without := Run(t, Priority(class.Build(t, venomancer.SpecVizier, Only(mycelial)), Cast(bolt)), 300)
	if with.Casts[mycelial] != 2 || with.Crits[bolt]/with.Landed(bolt) < without.Crits[bolt]/without.Landed(bolt)+0.01 {
		t.Errorf("%.1f Mycelial Replenishments, %.3f crits for each Venom Bolt, and %.3f without", with.Casts[mycelial], with.Crits[bolt]/with.Landed(bolt), without.Crits[bolt]/without.Landed(bolt))
	}
	if with.Casts[bolt] <= without.Casts[bolt] {
		t.Errorf("%.1f Venom Bolts, and %.1f without its mana", with.Casts[bolt], without.Casts[bolt])
	}
}
