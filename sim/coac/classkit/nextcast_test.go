package classkit

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// A buff for the next cast is used up by it, unless it came again while the cast was being made.
func TestNextCastBuffs(t *testing.T) {
	var k *Kit
	var buff *core.Aura
	play(t, func(kit *Kit) {
		k = kit
		buff = k.Buff(righteousLunge)
		buff.Duration = time.Minute
	}, func(sim *core.Simulation) {
		After(sim, time.Second, func(sim *core.Simulation) {
			k.Give(sim, buff)
			k.Begin(sim, k.G.CurrentTarget, k.Ability(righteousLunge))
			if !k.Seen(buff) || !k.UseUp(sim, buff) || buff.IsActive() {
				t.Error("the cast leaves the buff there")
			}
			k.Give(sim, buff)
			k.Begin(sim, k.G.CurrentTarget, k.Ability(righteousLunge))
			k.Give(sim, buff)
			if k.UseUp(sim, buff) || !buff.IsActive() {
				t.Error("the cast uses up a buff that came during it")
			}
			k.Begin(sim, k.G.CurrentTarget, k.Ability(righteousLunge))
			if !k.UseUp(sim, buff) {
				t.Error("the cast after it leaves the buff there")
			}
		})
	})
}
