package necromancer_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/necromancer"
)

// The server's rotation: Flesh to Worms and Plague of Undeath tick, Crypt Swarm's channel hits and
// stacks Crypt Plague, and Rot Fetishist copies the periodic damage after Virulency.
func TestDeathDefaultRotation(t *testing.T) {
	f := run(t, necro(t, "Death", necromancer.SpecDeath))
	t.Logf("%.1f DPS", f.dps)
	// Flesh to Worms, Plague of Undeath, Crypt Swarm's hits, Crypt Plague, Rot Fetishist.
	for _, id := range []int32{501861, 503640, 800343, 570131, 573242} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
}
