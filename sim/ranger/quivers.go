package ranger

import (
	"math"
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The quivers, one at a time. The Poison and Searing ones add to each hit of a ranged spell that the
// character casts (HandleRangerQuiverHit in AscensionClassMechanics.cpp).
type quivers struct {
	quiver map[int]*core.Aura
	starts int
	// planned is whether the planner has Light Quiver on: the character sheet counts it, and it stays up.
	planned bool

	poison  *periodic
	fireHit *core.Spell
	// center is the target of the cast being played, which Searing Quiver's fire is centered on, and
	// seared whether that cast has burned yet: the fire comes once a cast (live-2026-12-20).
	center *core.Unit
	seared bool
}

var quiverSpells = []int{skirmishersQuiver, poisonQuiver, searingQuiver, lightQuiver, huntingQuiver}

// startingQuivers are the quivers each spec starts a fight with, unless the planner has one on.
var startingQuivers = map[int]int{SpecArchery: poisonQuiver, SpecFarstrider: poisonQuiver, SpecBrigand: skirmishersQuiver}

func (r *Ranger) registerQuivers() {
	r.quiver = map[int]*core.Aura{}
	r.planned = slices.ContainsFunc(r.g.Coac.ClassBuffs, func(b *coac.ClassBuff) bool { return b.ID == lightQuiver })
	r.starts = startingQuivers[r.spec]
	if r.planned {
		r.starts = lightQuiver
	}
	timer := r.g.NewTimer()
	for _, id := range quiverSpells {
		if r.has(id) {
			r.registerQuiver(id, timer)
		}
	}
	p := r.newPeriodic(r.ability(poisonArrow), 0)
	p.poisons = true
	p.onTick = func(sim *core.Simulation, _ *core.Unit) { r.enchant(sim) }
	r.poison = p.triggered()

	a := r.ability(fireArrows)
	config := triggered(r.hitSpell(a))
	r.fireHit = r.g.RegisterSpell(config)
}

// registerQuiver is one of the quivers, which puts away the one that was out.
func (r *Ranger) registerQuiver(id int, timer *core.Timer) {
	a := r.ability(id)
	aura := r.g.RegisterAura(core.Aura{Label: a.SpellName, ActionID: a.ActionID(), Duration: core.NeverExpires})
	physical := 1.0
	switch id {
	case skirmishersQuiver:
		physical += r.value(id, 0) / 100
	case lightQuiver:
		if r.planned {
			break
		}
		haste := 1 + r.value(id, 0)/100
		aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { r.g.MultiplyAttackSpeed(sim, haste) })
		aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { r.g.MultiplyAttackSpeed(sim, 1/haste) })
	}
	if id == huntingQuiver {
		r.hunt(aura)
	}
	if physical != 1 {
		school := &r.g.PseudoStats.SchoolDamageDealtMultiplier
		aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { school[stats.SchoolIndexPhysical] *= physical })
		aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { school[stats.SchoolIndexPhysical] /= physical })
	}
	r.quiver[id] = aura
	config := r.utility(a)
	config.Cast.SharedCD = core.Cooldown{Timer: timer, Duration: 3 * time.Second}
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !r.planned && !aura.IsActive() }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { r.takeQuiver(sim, id) }
	r.g.RegisterSpell(config)
}

func (r *Ranger) takeQuiver(sim *core.Simulation, id int) {
	for _, other := range quiverSpells {
		if other != id && up(r.quiver[other]) {
			r.quiver[other].Deactivate(sim)
		}
	}
	if r.quiver[id] != nil {
		r.quiver[id].Activate(sim)
	}
}

func (r *Ranger) resetQuivers(sim *core.Simulation) { r.takeQuiver(sim, r.starts) }

// quiverHit is what the quiver adds to a ranged spell's hit. Searing Quiver's fire burns the cast's target
// and up to three enemies near it, once a cast. The server takes the tuning auras out of its base, so they
// count once.
func (r *Ranger) quiverHit(sim *core.Simulation, a *coac.Ability, target *core.Unit, dealt float64) {
	if a.DmgClass != coac.DmgClassRanged {
		return
	}
	if up(r.quiver[poisonQuiver]) {
		r.poison.spell.Cast(sim, target)
	}
	if up(r.quiver[searingQuiver]) && dealt > 0 && !r.seared {
		r.seared = true
		// The fire takes PvE Power from the hit as dealt, not again on top of it.
		shown := dealt / core.PvePowerDamageMultiplier(&r.g.Unit, target)
		base := math.Ceil(shown * r.value(searingQuiver, 0) / 100 / r.g.Coac.Tuning())
		center := target
		if r.center != nil {
			center = r.center
		}
		for _, t := range r.enemies(center, 1+r.spells.Spell(fireArrows).MaxAffectedTargets) {
			r.fireHit.SpellMetrics[t.UnitIndex].Casts++
			if landed, _, _ := r.hit(sim, r.fireHit, r.ability(fireArrows), t, base, 1, 0, 0); landed {
				r.enchant(sim)
			}
		}
	}
}

// castOn starts a cast at the target, for Searing Quiver, and gives back what ends it.
func (r *Ranger) castOn(target *core.Unit) func() {
	center, seared := r.center, r.seared
	r.center, r.seared = target, false
	return func() { r.center, r.seared = center, seared }
}

// hunt has Hunting Quiver's aura raise what its prey takes from the character, and the chance to crit it.
func (r *Ranger) hunt(aura *core.Aura) {
	mult, crit := 1+r.value(huntingQuiver, 0)/100, r.value(huntingQuiver, 1)*core.CritRatingPerCritChance
	change := func(mult, crit float64) {
		for _, t := range r.g.Env.Encounter.TargetUnits {
			if hunted(t) {
				r.g.AttackTables[t.UnitIndex].DamageTakenMultiplier *= mult
				t.PseudoStats.BonusCritRatingTaken += crit
			}
		}
	}
	aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { change(mult, crit) })
	aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { change(1/mult, -crit) })
}

// hunted says whether the target is one that Hunting Quiver is for.
func hunted(target *core.Unit) bool {
	return target.MobType == proto.MobType_MobTypeBeast || target.MobType == proto.MobType_MobTypeDragonkin
}
