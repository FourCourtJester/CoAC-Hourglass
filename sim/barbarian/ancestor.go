package barbarian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// ancestor is the Honored Ancestor: a creature of the character's level that fights beside it from the
// start, with the character's attack power, Agility, melee crit, hit and haste besides its own
// (AscensionBarbarianCompletion.cpp, ADR 0028). It swings, and every 4 sec it uses Crushing Blow.
type ancestor struct {
	fist, whirl, crush, might *core.Spell
	// aleLeft is how many more of its hits Ale of The God-King strengthens, until aleEnds, but not again
	// before aleReady; aleBase is the spell that has what each deals before the character's attack power.
	aleLeft           int
	aleEnds, aleReady time.Duration
	aleBase           *coac.Ability
	frenzy            *core.Aura
}

// The Honored Ancestor's swing at level 60: the weapon damage of a level 60 creature, up to half as much
// again, and 2 sec of its attack power, a level 60 creature's (creature_classlevelstats) with the
// character's.
const (
	ancestorDamage      = 33.9625
	ancestorAttackPower = 252.0
	ancestorSwing       = 2 * time.Second
	ancestorCrit        = 0.05
)

func (b *Barbarian) registerAncestor() {
	if !b.has(ancestorsCallTalent) {
		return
	}
	b.fist = b.creature(ancestorsCall, 1, core.SpellSchoolPhysical)
	b.whirl = b.creature(ancestralWhirl, 0, core.SpellSchoolPhysical)
	b.crush = b.creature(crushingBlow, 0, core.SpellSchoolPhysical)
	if b.has(drunkenFrenzy) {
		b.frenzy = b.buff("Drunken Frenzy", frenzyBuff)
	}
}

// creature is a spell of the Honored Ancestor's, which nothing of the character's changes.
func (b *Barbarian) creature(id int, tag int32, school core.SpellSchool) *core.Spell {
	return b.g.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: int32(id), Tag: tag},
		SpellSchool:      school,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt | core.SpellFlagNoOnCastComplete | core.SpellFlagMeleeMetrics,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		CritMultiplier:   2,
		ApplyEffects:     func(*core.Simulation, *core.Unit, *core.Spell) {},
	})
}

func (b *Barbarian) resetAncestor(sim *core.Simulation) {
	b.aleLeft, b.aleEnds, b.aleReady = 0, 0, 0
	if b.fist == nil {
		return
	}
	var swing func(*core.Simulation)
	swing = func(sim *core.Simulation) {
		b.ancestorSwings(sim)
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt:     sim.CurrentTime + time.Duration(float64(ancestorSwing)/b.ancestorSpeed()),
			OnAction: swing,
		})
	}
	swing(sim)
	// Crushing Blow is on autocast, and nothing else holds it back.
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period:          time.Duration(b.spells.Spell(crushingBlow).RecoveryTime) * time.Millisecond,
		TickImmediately: true,
		OnAction:        b.crushingBlow,
	})
}

// ancestorSpeed is how much quicker than every 2 sec the Honored Ancestor swings: the character's melee
// haste, never slower, and Ancestral Fury, a raid aura that it has as well as the character.
func (b *Barbarian) ancestorSpeed() float64 {
	speed := max(1, b.g.SwingSpeed())
	if b.has(ancestralFury) {
		speed *= 1 + b.value(ancestralFury, 0)/100
	}
	return speed
}

// ancestorAP is the Honored Ancestor's attack power: a creature's of its level, and the character's attack
// power and Agility.
func (b *Barbarian) ancestorAP() float64 {
	return ancestorAttackPower + b.ap() + b.g.GetStat(stats.Agility)
}

// maddenAncestor is Drunken Frenzy: the Honored Ancestor hits harder for a while after Unbridled Rage.
func (b *Barbarian) maddenAncestor(sim *core.Simulation) {
	if b.frenzy != nil {
		b.frenzy.Activate(sim)
	}
}

// physical is what the Honored Ancestor's Physical damage is multiplied by.
func (b *Barbarian) physical() float64 {
	if up(b.frenzy) {
		return 1 + b.value(frenzyBuff, 0)/100
	}
	return 1
}

// ancestorSwings is one swing of the Honored Ancestor.
func (b *Barbarian) ancestorSwings(sim *core.Simulation) {
	t := b.g.CurrentTarget
	b.fist.SpellMetrics[t.UnitIndex].Casts++
	result := b.fist.CalcDamage(sim, t, b.ancestorSwing(sim)*b.physical(), b.creatureOutcome)
	b.fist.DealDamage(sim, result)
	if result.Landed() {
		b.drinks(sim, t)
	}
}

// crushingBlow is the Honored Ancestor's Crushing Blow: its points and 22% of its attack power.
func (b *Barbarian) crushingBlow(sim *core.Simulation) {
	t := b.g.CurrentTarget
	s := b.spells.Spell(crushingBlow)
	base := s.ValueAt(s.Effects()[0], b.g.Coac.Level) + crushingShare*b.ancestorAP()
	b.crush.SpellMetrics[t.UnitIndex].Casts++
	result := b.crush.CalcDamage(sim, t, base*b.physical(), b.creatureOutcome)
	b.crush.DealDamage(sim, result)
	if result.Landed() {
		b.drinks(sim, t)
	}
}

// crushingShare is the share of the Honored Ancestor's attack power in Crushing Blow.
const crushingShare = 0.22

// drinks is Ale of The God-King, as a swing or a melee spell of the Honored Ancestor's lands: God-King's
// Might at the target, which jumps to as many as four more, each for 60% of the last. It comes at most once
// every 250 ms, and God-King's Might itself doesn't bring it.
func (b *Barbarian) drinks(sim *core.Simulation, t *core.Unit) {
	if b.might == nil || b.aleLeft <= 0 || sim.CurrentTime > b.aleEnds || sim.CurrentTime < b.aleReady {
		return
	}
	b.aleLeft--
	b.aleReady = sim.CurrentTime + aleCooldown
	amount := b.aleBase.Roll(sim, 0) + aleShare*b.ap()
	jump := b.aleBase.EffectDamageMultiplier[0]
	for _, near := range b.enemies(t, b.aleBase.Targets(0)) {
		b.might.SpellMetrics[near.UnitIndex].Casts++
		result := b.might.CalcDamage(sim, near, amount, b.creatureOutcome)
		b.might.DealDamage(sim, result)
		if result.Landed() {
			amount *= jump
		}
	}
}

// ancestorSwing is what a swing of the Honored Ancestor's weapon deals before the multipliers on it.
func (b *Barbarian) ancestorSwing(sim *core.Simulation) float64 {
	return ancestorDamage*sim.Roll(1, 1.5) + b.ancestorAP()/14*ancestorSwing.Seconds()
}

// aleShare is the share of the character's attack power in God-King's Might, and aleCooldown how soon
// Ale of The God-King can bring another.
const (
	aleShare    = 0.20
	aleCooldown = 250 * time.Millisecond
)

// mimic is the Honored Ancestor's Ancestral Whirl, as the character whirls: its points and a swing of its
// weapon at each enemy (spell_ascension_barbarian_ancestral_whirl).
func (b *Barbarian) mimic(sim *core.Simulation, t *core.Unit) {
	if b.whirl == nil {
		return
	}
	s := b.spells.Spell(ancestralWhirl)
	for _, near := range b.enemies(t, s.MaxAffectedTargets) {
		b.whirl.SpellMetrics[near.UnitIndex].Casts++
		base := s.ValueAt(s.Effects()[0], b.g.Coac.Level) + b.ancestorSwing(sim)
		result := b.whirl.CalcDamage(sim, near, base*b.physical(), b.creatureOutcome)
		b.whirl.DealDamage(sim, result)
		if result.Landed() {
			b.drinks(sim, near)
		}
	}
}

// creatureOutcome is the Honored Ancestor's roll against a raid boss from behind: a level 60 creature's 8%
// to miss, less the character's hit chance, 6.5% dodged, and its own 5% to crit or the character's melee
// crit chance if that's more.
func (b *Barbarian) creatureOutcome(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
	const dodge = 0.065
	miss := max(0, 0.08-b.g.GetStat(stats.MeleeHit)/(core.MeleeHitRatingPerHitChance*100))
	crit := ancestorCrit + max(0, b.g.GetStat(stats.MeleeCrit)/(core.CritRatingPerCritChance*100)-ancestorCrit)
	switch roll := sim.RandomFloat("Honored Ancestor"); {
	case roll < miss+dodge:
		result.Outcome = core.OutcomeMiss
		result.Damage = 0
	case roll < miss+dodge+crit:
		result.Outcome = core.OutcomeCrit
		result.Damage *= 2
	default:
		result.Outcome = core.OutcomeHit
	}
}

// registerAle is Ale of The God-King, with a full Tankard: the Honored Ancestor's next hits bring God-King's
// Might, ten of them, or twenty with Rage of the North. Each rank brings its own.
func (b *Barbarian) registerAle(a *coac.Ability) *core.Spell {
	b.aleBase = b.ability(a.Effect(0).Trigger)
	if b.fist != nil {
		b.might = b.creature(b.aleBase.ID, 0, core.SpellSchoolFrost)
	}
	swings := a.ProcCharges
	if b.has(rageOfTheNorth) {
		swings += int(b.value(rageOfTheNorth, 0))
	}
	aura := b.buff("Ale of The God-King", a.ID)
	config := b.utility(a)
	// A full Tankard leaves it no cooldown, but one that's still strengthening swings isn't worth a GCD.
	config.ExtraCastCondition = func(sim *core.Simulation, _ *core.Unit) bool {
		return b.fist != nil && b.full() && (b.aleLeft <= 0 || sim.CurrentTime > b.aleEnds)
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		aura.Activate(sim)
		b.aleLeft, b.aleEnds = swings, sim.CurrentTime+aura.Duration
	}
	return b.brewed(config, a)
}
