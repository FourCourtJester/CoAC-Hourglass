package barbarian

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Brutality: heavy weapon strikes and twice the Energy (AscensionBarbarianAbilities.cpp,
// AscensionBarbarianCompletion.cpp).
type brutality struct {
	crushCast *core.Spell
	wounded   core.AuraArray
	// sustained is Sustaining Swings' stronger Ancestral Strike, and surely Utter Devastation's sure crits.
	sustained *core.Aura
	surely    *core.Aura
	whirling  *core.Spell

	// Brutal Swing waits for the next swing of the main hand, which it takes the place of.
	swingNext  *core.Aura
	swingSpell *core.Spell

	headlopped *rolling
	steelFury  *core.Aura
}

func (b *Barbarian) registerBrutality() {
	if b.has(sustainingSwings) {
		b.sustained = b.buff("Sustaining Swings", sustainedStrike)
	}
	if b.has(utterDevastation) {
		b.surely = b.buff("Utter Devastation", utterBuff)
	}
	if b.has(maximumCarnage) {
		a := b.ability(carnageHit)
		_, ap := a.Coefficients(0, false)
		b.whirling = b.free(strike{
			a:       a,
			targets: func() int { return a.MaxAffectedTargets },
			base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*b.ap() },
		})
	}
	if b.has(hordeBreaker) {
		mult := 1 + b.value(woundedDebuff, 0)/100
		b.wounded = b.targetAuras("Wounded", woundedDebuff, func(t *core.Unit, aura *core.Aura) {
			taken := &t.PseudoStats.SchoolDamageTakenMultiplier
			aura.OnGain = func(*core.Aura, *core.Simulation) { taken[stats.SchoolIndexPhysical] *= mult }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { taken[stats.SchoolIndexPhysical] /= mult }
		})
	}
	if b.has(headlopper) {
		b.headlopped = b.newRolling(headloppedBleed, headlopperShare, true)
	}
	if b.has(steelFury) {
		b.steelFury = b.buff("Steel Fury", steelFuryBuff)
	}
}

// headlopperShare is the share of a Decapitate crit that Headlopper's bleed deals.
const headlopperShare = 0.30

// sustain is Sustaining Swings: a melee hit has the next Ancestral Strike hit harder now and then.
func (b *Barbarian) sustain(sim *core.Simulation) {
	if b.sustained != nil && sim.Proc(b.chance(sustainingSwings), "Sustaining Swings") {
		b.sustained.Activate(sim)
	}
}

// relentless is Relentless: a crit of Ancestral Strike or Brutal Swing gives Energy back.
func (b *Barbarian) relentless(sim *core.Simulation, crit bool) {
	if crit && b.has(relentless) {
		b.gainEnergy(sim, relentlessEnergy)
	}
}

// relentlessEnergy is BARBARIAN_RELENTLESS_ENERGY: the spell the talent names would give 20.
const relentlessEnergy = 10

// autoHit is what a hit of a melee auto attack brings: Crusher readies Crush, and what's Ancestry's.
func (b *Barbarian) autoHit(sim *core.Simulation) {
	if id := b.rank(crusherReset2, crusherReset1); id != 0 && b.crushCast != nil && sim.Proc(b.chance(id), "Crusher") {
		ready(sim, b.crushCast)
	}
	b.lengthenRamhorn(sim)
}

// whirlAbout is Maximum Carnage: a hit on up to five enemies every second, with Utter Devastation's sure
// crits for the first 6 sec.
func (b *Barbarian) whirlAbout(sim *core.Simulation, target *core.Unit) {
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period: time.Second, NumTicks: int(b.duration(maximumCarnageBuff) / time.Second),
		OnAction: func(sim *core.Simulation) { b.whirling.Cast(sim, target) },
	})
	if b.surely != nil {
		b.surely.Activate(sim)
	}
}

// sureCrit is the crit chance Utter Devastation gives Crush and Decapitate. Its text has one of them use it
// up, but the server leaves it for its 6 sec.
func (b *Barbarian) sureCrit(*core.Simulation, *core.Unit) float64 {
	if up(b.surely) {
		return b.value(utterBuff, 2)
	}
	return 0
}

// registerDecapitate is Decapitate, on a target below 35% health. It takes half of the Energy left after its
// cost, 55 at most, and deals 2.5% more for each against a creature (ADR 0028).
func (b *Barbarian) registerDecapitate(a *coac.Ability) *core.Spell {
	spent := 0.0
	return b.fire(strike{
		a:    a,
		when: func(sim *core.Simulation, _ *core.Unit) bool { return sim.IsExecutePhase35() },
		before: func(sim *core.Simulation, _ *core.Unit) {
			spent = math.Floor(min(b.g.CurrentEnergy()/2, decapitateMost))
			if spent > 0 {
				b.g.SpendEnergy(sim, spent, b.energy)
			}
		},
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(a, b.mainHand(sim, spell), 0, 1)
		},
		mult: func(*core.Simulation, *core.Unit) float64 { return 1 + spent*decapitatePer },
		crit: b.sureCrit,
		each: func(sim *core.Simulation, t *core.Unit, crit bool, dealt float64) {
			if crit {
				b.headlopped.add(sim, t, dealt)
			}
		},
	})
}

// decapitateMost is the most Energy Decapitate takes besides its cost: its third effect's value, which is
// of no type the data reads.
const decapitateMost = 55

// decapitatePer is what each of that Energy adds to Decapitate's damage against a creature.
const decapitatePer = 0.025

// registerCrush is Crush, on everyone in front. Raid bosses can't be stunned, by it or by Headbutt, so Horde
// Breaker's sure crits never come; its Wounded does.
func (b *Barbarian) registerCrush(a *coac.Ability) *core.Spell {
	monsters := 1.0
	if b.has(hailOfHammers) {
		monsters += b.value(hailOfHammers, 1) / 100
	}
	b.crushCast = b.fire(strike{
		a:       a,
		targets: func() int { return 0 },
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(a, b.mainHand(sim, spell), b.trauma(), 1)
		},
		mult: func(*core.Simulation, *core.Unit) float64 { return monsters },
		crit: b.sureCrit,
		each: func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) {
			if b.wounded != nil {
				b.wounded.Get(t).Activate(sim)
			}
		},
	})
	return b.crushCast
}

// registerBrutalSwing is Brutal Swing: the next swing of the main hand is it, on up to three enemies, for its
// Energy. With Rancor each one hit brings two more swings at the target.
func (b *Barbarian) registerBrutalSwing(a *coac.Ability) *core.Spell {
	b.swingNext = b.g.RegisterAura(core.Aura{Label: "Brutal Swing", ActionID: a.ActionID(), Duration: core.NeverExpires})
	blow := b.hitSpell(a)
	blow.ActionID = a.ActionID().WithTag(1)
	blow.Flags &^= core.SpellFlagAPL
	s := strike{
		a:       a,
		targets: func() int { return a.Targets(0) },
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(a, b.mainHand(sim, spell), 0, 1)
		},
		each: func(sim *core.Simulation, _ *core.Unit, crit bool, _ float64) {
			b.relentless(sim, crit)
			if b.has(rancor) {
				for i := 0; i < rancorSwings; i++ {
					b.g.AutoAttacks.MHAuto().Cast(sim, b.g.CurrentTarget)
				}
			}
		},
	}
	blow.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		b.strike(sim, target, spell, s, true)
	}
	b.swingSpell = b.register(blow, a)

	b.g.AutoAttacks.SetReplaceMHSwing(func(sim *core.Simulation, swing *core.Spell) *core.Spell {
		if !b.swingNext.IsActive() {
			return swing
		}
		b.swingNext.Deactivate(sim)
		if !b.swingSpell.CanCast(sim, b.g.CurrentTarget) {
			return swing
		}
		return b.swingSpell
	})

	// The button only readies it.
	config := b.utility(a)
	config.EnergyCost = core.EnergyCostOptions{}
	config.Flags |= core.SpellFlagNoMetrics
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return !b.swingNext.IsActive() && b.g.CurrentEnergy() >= a.Energy()*b.costShare(a)
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { b.swingNext.Activate(sim) }
	return b.g.RegisterSpell(config)
}

// rancorSwings is how many more swings Rancor brings for each enemy Brutal Swing hits.
const rancorSwings = 2

// registerStorm is Storm of Steel: a strike at once and one every half second, while the character goes on
// with its other spells. Steel Fury has it last longer and each strike raise the next ones.
func (b *Barbarian) registerStorm(a *coac.Ability) *core.Spell {
	h := b.ability(stormHit)
	blow := b.free(strike{
		a: h,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(h, b.mainHand(sim, spell), 0, 1)
		},
		mult: func(*core.Simulation, *core.Unit) float64 {
			if up(b.steelFury) {
				return 1 + b.value(steelFuryBuff, 0)/100*float64(b.steelFury.GetStacks())
			}
			return 1
		},
		each: func(sim *core.Simulation, _ *core.Unit, _ bool, _ float64) {
			if b.steelFury != nil {
				stack(sim, b.steelFury)
			}
		},
	})
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: every, NumTicks: 1 + int(length(a)/every), TickImmediately: true,
			OnAction: func(sim *core.Simulation) { blow.Cast(sim, target) },
		})
	}
	return b.register(config, a)
}
