package barbarian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Ancestry: the Tankard, Frost damage and the Honored Ancestor (AscensionBarbarian.cpp,
// AscensionBarbarianEvents.cpp, AscensionBarbarianAbilities.cpp).
type ancestry struct {
	// tankard is Fill Level, ten stacks at most, and empty what emptying it leaves for a few seconds.
	tankard, empty *core.Aura
	brewAgain      time.Duration

	combat    *core.Spell
	frostbite *rolling
	fury      *core.Aura
	revenge   core.AuraArray
	ramhorn   *core.Aura
	// When Ramhorn Rage ends at the latest, however many hits lengthen it.
	ramhornUntil time.Duration
	ancestor
}

// fullTankard is how many Fill Levels fill the Tankard.
const fullTankard = 10

func (b *Barbarian) registerAncestry() {
	if !b.has(fillLevel) {
		return
	}
	// The resource's own aura: what the generic player's gates and the rotation's conditions read.
	b.tankard = b.buff("Fill Level", tankardStacks)
	b.tankard.Duration = core.NeverExpires
	b.empty = b.buff("Empty Tankard", emptyTankard)
	// Ice Cold Bubbles has each raise Frost damage, all of them together one bonus. Fill Level's data has it
	// take no modifiers, which the server undoes (Barbarian ADR 0018), so the talent's own value is read.
	if id := b.rank(iceColdBubbles2, iceColdBubbles1); id != 0 {
		each := b.value(id, 0) / 100
		b.tankard.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, from, to int32) {
			b.g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFrost] *= (1 + each*float64(to)) / (1 + each*float64(from))
		}
	}
	if b.has(ancestralCombat) {
		a := b.ability(ancestralCombatHit)
		b.combat = b.free(strike{a: a, base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			// A whole attack with the main hand, at its own speed.
			return b.g.AutoAttacks.MH().CalculateWeaponDamage(sim, spell.MeleeAttackPower()) * a.Value(0) / 100
		}})
	}
	if id := b.rank(frostbiteTalent); id != 0 {
		b.frostbite = b.newRolling(frostbiteBleed, frostbiteShare, false)
	}
	if b.has(frostGiantsFury) {
		pct := b.value(giantsFury, 0)
		if twoHanded(b.g.GetMHWeapon()) {
			pct += b.value(giantsFuryHeavy, 0)
		}
		b.fury = b.hasted(b.buff("Frost Giant's Fury", giantsFury), pct, false)
	}
	if b.has(hodirsRevenge) {
		mult := 1 + b.value(revengeDebuff, 0)/100
		b.revenge = b.targetAuras("Hodir's Revenge", revengeDebuff, func(t *core.Unit, aura *core.Aura) {
			aura.OnGain = func(*core.Aura, *core.Simulation) { b.g.AttackTables[t.UnitIndex].DamageTakenMultiplier *= mult }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { b.g.AttackTables[t.UnitIndex].DamageTakenMultiplier /= mult }
		})
	}
	b.registerAncestor()
}

// frostbiteShare is the share of Breath of The North that Frostbite deals again.
const frostbiteShare = 0.30

func (b *Barbarian) resetAncestry(sim *core.Simulation) {
	b.brewAgain, b.ramhornUntil = 0, 0
	if b.tankard == nil {
		return
	}
	// The Tankard is full when the fight starts: it fills by itself, every 2 sec.
	b.fill(sim, fullTankard)
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period:   time.Duration(b.spells.Spell(fillLevelEffects).Effects()[0].Amplitude) * time.Millisecond,
		OnAction: func(sim *core.Simulation) { b.fill(sim, 1) },
	})
	b.resetAncestor(sim)
}

// fill gives Fill Level.
func (b *Barbarian) fill(sim *core.Simulation, n int32) {
	if b.tankard == nil {
		return
	}
	b.tankard.Activate(sim)
	b.tankard.SetStacks(sim, min(fullTankard, b.tankard.GetStacks()+n))
}

// full says whether the Tankard is.
func (b *Barbarian) full() bool { return up(b.tankard) && b.tankard.GetStacks() >= fullTankard }

// brewed registers a spell that empties the Tankard: a tenth less cooldown for each Fill Level in it, and
// Empty Tankard, which Breath of The North asks for. The Finest Ale has Ale of The God-King leave it full.
func (b *Barbarian) brewed(config core.SpellConfig, a *coac.Ability) *core.Spell {
	keeps := b.has(finestAle) && b.spells.FirstRank(a.ID) == ale
	effect := config.ApplyEffects
	var spell *core.Spell
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, sp *core.Spell) {
		if up(b.tankard) {
			share := -b.value(tankardStacks, 0) / 100 * float64(b.tankard.GetStacks())
			cooldowns(sim, spell, func(left time.Duration) time.Duration { return time.Duration(float64(left) * (1 - share)) })
			if !keeps {
				b.tankard.Deactivate(sim)
				b.empty.Activate(sim)
			}
		}
		effect(sim, target, sp)
	}
	spell = b.register(config, a)
	return spell
}

// ancestralCombat is Ancestral Combat: a direct Physical hit now and then brings a Frost attack with the
// main hand and a Fill Level. Unified Rage has it come more often under Unbridled Rage.
func (b *Barbarian) ancestralCombat(sim *core.Simulation, t *core.Unit) {
	if b.combat == nil {
		return
	}
	chance := b.chance(ancestralCombat)
	if up(b.enrage) {
		chance += b.value(unbridledRage, 1) / 100
	}
	if !sim.Proc(chance, "Ancestral Combat") {
		return
	}
	b.fill(sim, 1)
	b.combat.Cast(sim, t)
	if b.has(mightOfUtgarde) {
		b.mimic(sim, t)
	}
}

// drink is Drinking Frenzy: a melee hit fills the Tankard a little now and then.
func (b *Barbarian) drink(sim *core.Simulation) {
	if b.has(drinkingFrenzy) && sim.Proc(b.chance(drinkingFrenzy), "Drinking Frenzy") {
		b.fill(sim, 1)
	}
}

// brewCold is Cold Brew: a Frost crit does too, once a second.
func (b *Barbarian) brewCold(sim *core.Simulation) {
	if b.has(coldBrew) && sim.CurrentTime >= b.brewAgain {
		b.brewAgain = sim.CurrentTime + time.Second
		b.fill(sim, 1)
	}
}

// registerKegSmash is Keg Smash: Physical damage to the target and Frost to it and four near it.
func (b *Barbarian) registerKegSmash(a *coac.Ability) *core.Spell {
	h := b.ability(kegFrost)
	_, ap := a.Coefficients(0, false)
	_, frost := h.Coefficients(0, false)
	splash := b.free(strike{
		a:       h,
		targets: func() int { return h.MaxAffectedTargets },
		base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 1) + frost*b.ap() },
	})
	s := strike{
		a:    a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*b.ap() },
		done: func(sim *core.Simulation, t *core.Unit, _ int) {
			splash.Cast(sim, t)
			if b.has(theSpins) {
				b.mimic(sim, t)
			}
		},
	}
	config := b.hitSpell(a)
	config.ExtraCastCondition = b.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		b.strike(sim, target, spell, s, true)
	}
	return b.brewed(config, a)
}

// registerBreath is Breath of The North, on everyone in front, in the seconds after the Tankard is emptied.
func (b *Barbarian) registerBreath(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	return b.fire(strike{
		a:       a,
		targets: func() int { return 0 },
		when:    func(*core.Simulation, *core.Unit) bool { return up(b.empty) },
		before: func(sim *core.Simulation, _ *core.Unit) {
			if b.fury != nil {
				b.fury.Activate(sim)
			}
		},
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*b.ap() },
		each: func(sim *core.Simulation, t *core.Unit, _ bool, dealt float64) { b.frostbite.add(sim, t, dealt) },
	})
}

// registerTankard is Frozen Tankard: its Frost damage and 35% of the character's attack power. Raid bosses
// can't be stunned, so they're never Frozen.
func (b *Barbarian) registerTankard(a *coac.Ability) *core.Spell {
	return b.fire(strike{
		a: a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 {
			return a.Roll(sim, 1) + tankardShare*b.ap()
		},
		each: func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) {
			if b.revenge != nil {
				b.revenge.Get(t).Activate(sim)
			}
		},
	})
}

// tankardShare is the share of the character's attack power in Frozen Tankard.
const tankardShare = 0.35

// registerRamhorn is Ramhorn Rage, an enrage of 3 sec that auto attacks lengthen, up to 15 in all.
func (b *Barbarian) registerRamhorn(a *coac.Ability) *core.Spell {
	b.ramhorn = b.enraging("Ramhorn Rage", a.ID)
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		b.ramhornUntil = sim.CurrentTime + max(ramhornMost, b.ramhorn.Duration)
		b.ramhorn.Activate(sim)
	}
	return b.brewed(config, a)
}

// ramhornMost is the longest Ramhorn Rage lasts (805807's duration).
const ramhornMost = 15 * time.Second

// lengthenRamhorn is a melee auto attack's hit while Ramhorn Rage is up.
func (b *Barbarian) lengthenRamhorn(*core.Simulation) {
	if up(b.ramhorn) {
		b.ramhorn.UpdateExpires(max(b.ramhorn.ExpiresAt(), min(b.ramhornUntil, b.ramhorn.ExpiresAt()+2*time.Second)))
	}
}

// registerWarCry is War Cry: haste and attack power for 20 sec.
func (b *Barbarian) registerWarCry(a *coac.Ability) *core.Spell {
	aura := b.hasted(b.buff("War Cry", a.ID), a.Value(0), true)
	power := stats.Stats{stats.AttackPower: a.Value(1), stats.RangedAttackPower: a.Value(1)}
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { b.g.AddStatsDynamic(sim, power) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { b.g.AddStatsDynamic(sim, power.Multiply(-1)) })
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
	return b.register(config, a)
}
