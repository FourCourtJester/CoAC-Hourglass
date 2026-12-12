package classkit

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// What its owner gives a creature raises its crits, and has it miss less.
func TestHandledCreatures(t *testing.T) {
	var plain, handled *core.Spell
	play(t, func(k *Kit) {
		plain, handled = k.Creature(righteousLunge, 1, core.SpellSchoolPhysical), k.Creature(righteousLunge, 2, core.SpellSchoolPhysical)
	}, func(sim *core.Simulation) {
		target := sim.Encounter.TargetUnits[0]
		const blows = 2000
		for i := 0; i < blows; i++ {
			CreatureHit(sim, plain, target, 100)
			Handled{Crit: 0.5, Hit: 0.08, Expertise: 0.065}.Strike(sim, handled, target, 100)
		}
		was, now := plain.SpellMetrics[target.UnitIndex], handled.SpellMetrics[target.UnitIndex]
		if was.Misses == 0 || now.Misses+now.Dodges != 0 {
			t.Errorf("%d misses, and %d with its owner's hit and expertise", was.Misses, now.Misses+now.Dodges)
		}
		if share := float64(now.Crits) / float64(now.Casts); share < 0.45 || share > 0.65 {
			t.Errorf("%.2f of its blows crit, want 0.55", share)
		}
	})
}

// Versus raises the damage to creatures of its types once, and to no others.
func TestVersus(t *testing.T) {
	var kit *Kit
	play(t, func(k *Kit) {
		kit = k
		for _, target := range k.G.Env.Encounter.TargetUnits {
			target.MobType = proto.MobType_MobTypeUndead
		}
		k.Versus(5, proto.MobType_MobTypeUndead, proto.MobType_MobTypeDemon)
		k.Versus(10, proto.MobType_MobTypeBeast)
	}, func(sim *core.Simulation) {
		table := kit.G.AttackTables[sim.Encounter.TargetUnits[0].UnitIndex]
		if got := table.DamageDealtMultiplier; got < 1.0499 || got > 1.0501 {
			t.Errorf("the character deals %.3f of its damage to an undead, want 1.05", got)
		}
	})
}

// A creature's spell misses a raid boss 17% of the time and crits 5%, for half as much again.
func TestCreaturesSpells(t *testing.T) {
	var bolt *core.Spell
	play(t, func(k *Kit) { bolt = k.Creature(righteousLunge, 1, core.SpellSchoolNature) }, func(sim *core.Simulation) {
		target := sim.Encounter.TargetUnits[0]
		const bolts = 4000
		for i := 0; i < bolts; i++ {
			Handled{}.Bolt(sim, bolt, target, 100)
		}
		m := bolt.SpellMetrics[target.UnitIndex]
		if share := float64(m.Misses) / bolts; share < 0.14 || share > 0.20 {
			t.Errorf("%.3f of its spells miss, want 0.17", share)
		}
		if share := float64(m.Crits) / float64(m.Crits+m.Hits); share < 0.03 || share > 0.07 {
			t.Errorf("%.3f of those that land crit, want 0.05", share)
		}
	})
}
