package necromancer_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
)

// Staff of the Twisted Spirit's Necromancer's Touch stacks on the Death Necromancer's Shadow ticks, and
// Flesh to Worms ticks harder for it.
func TestStaffOfTheTwistedSpirit(t *testing.T) {
	const touch = 202083
	staff := Run(t, class.Wearing(t, death, Every, Cloth+"410028.0.221363"), 5)
	if staff.Uptime[touch] < 150 {
		t.Errorf("Necromancer's Touch up %.0f sec, want most of the fight", staff.Uptime[touch])
	}
	t.Logf("worms %.0f, %.1f DPS, Necromancer's Touch up %.0f sec", staff.Damage[worms], staff.DPS, staff.Uptime[touch])
}

// Leyline Conduit on a staff gives 110 spell power for 10 sec to a Necromancer whose spells hit.
func TestLeylineConduit(t *testing.T) {
	const leylines = 355106
	for spec, name := range map[int]string{rimeSpec: "Rime", death: "Death"} {
		plain := Run(t, class.Wearing(t, spec, Every, Cloth+"410028.0.0"), 200)
		enchanted := Run(t, class.Wearing(t, spec, Every, Cloth+"410028+355107.0.0"), 200)
		if plain.Uptime[leylines] != 0 || enchanted.Uptime[leylines] < 60 {
			t.Errorf("%s: up %.0f sec with the enchant and %.0f without, want at least 60 and none", name, enchanted.Uptime[leylines], plain.Uptime[leylines])
		}
		if enchanted.DPS < plain.DPS*1.01 {
			t.Errorf("%s: %.0f DPS with the enchant, %.0f without", name, enchanted.DPS, plain.DPS)
		}
		t.Logf("%s: %.0f DPS to %.0f, up %.0f sec", name, plain.DPS, enchanted.DPS, enchanted.Uptime[leylines])
	}
}
