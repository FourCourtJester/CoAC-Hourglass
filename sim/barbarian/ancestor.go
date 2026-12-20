package barbarian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// ancestor is the Honored Ancestor: a creature of the character's level that fights beside it from the
// start. Nothing of the character's raises what it deals (AscensionSummonDamage.cpp gives it a creature's
// weapon and attack power of its level) but Ancestral Fury's haste, which is the whole raid's, Drunken
// Frenzy, and Ale of The God-King.
type ancestor struct {
	fist, whirl, might *core.Spell
	// aleLeft is how many more of its swings Ale of The God-King strengthens, until aleEnds, and aleBase the
	// spell that has what each deals before the character's attack power.
	aleLeft int
	aleEnds time.Duration
	aleBase *coac.Ability
	frenzy  *core.Aura
}

// The Honored Ancestor's swing at level 60: the weapon damage of a level 60 creature, up to half as much
// again, and 2 sec of its attack power (creature_classlevelstats).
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
	creature := func(id int, tag int32, school core.SpellSchool) *core.Spell {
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
	b.fist = creature(ancestorsCall, 1, core.SpellSchoolPhysical)
	b.whirl = creature(ancestralWhirl, 0, core.SpellSchoolPhysical)
	b.might = creature(godKingsMight, 0, core.SpellSchoolFrost)
	if b.has(drunkenFrenzy) {
		b.frenzy = b.buff("Drunken Frenzy", frenzyBuff)
	}
}

func (b *Barbarian) resetAncestor(sim *core.Simulation) {
	b.aleLeft, b.aleEnds = 0, 0
	if b.fist == nil {
		return
	}
	speed := 1.0
	if b.has(ancestralFury) {
		speed += b.value(ancestralFury, 0) / 100
	}
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period: time.Duration(float64(ancestorSwing) / speed), TickImmediately: true,
		OnAction: b.ancestorSwings,
	})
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

// ancestorSwings is one swing of the Honored Ancestor, and what Ale of The God-King adds to it.
func (b *Barbarian) ancestorSwings(sim *core.Simulation) {
	t := b.g.CurrentTarget
	base := b.ancestorSwing(sim)
	b.fist.SpellMetrics[t.UnitIndex].Casts++
	result := b.fist.CalcDamage(sim, t, base*b.physical(), creatureOutcome)
	landed := result.Landed()
	b.fist.DealDamage(sim, result)
	if !landed || b.aleLeft <= 0 || sim.CurrentTime > b.aleEnds {
		return
	}
	b.aleLeft--
	amount := b.aleBase.Roll(sim, 0) + aleShare*b.ap()
	for _, near := range b.enemies(t, b.spells.Spell(godKingsMight).MaxAffectedTargets) {
		b.might.SpellMetrics[near.UnitIndex].Casts++
		b.might.CalcAndDealDamage(sim, near, amount, b.might.OutcomeAlwaysHit)
	}
}

// ancestorSwing is what a swing of the Honored Ancestor's weapon deals before the multipliers on it.
func (b *Barbarian) ancestorSwing(sim *core.Simulation) float64 {
	return ancestorDamage*sim.Roll(1, 1.5) + ancestorAttackPower/14*ancestorSwing.Seconds()
}

// aleShare is the share of the character's attack power in each swing's Ale of The God-King.
const aleShare = 0.20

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
		b.whirl.CalcAndDealDamage(sim, near, base*b.physical(), creatureOutcome)
	}
}

// creatureOutcome is a level 60 creature's roll against a raid boss from behind: 8% to miss, 6.5% dodged and
// its own 5% to crit.
func creatureOutcome(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
	const miss, dodge = 0.08, 0.065
	switch roll := sim.RandomFloat("Honored Ancestor"); {
	case roll < miss+dodge:
		result.Outcome = core.OutcomeMiss
		result.Damage = 0
	case roll < miss+dodge+ancestorCrit:
		result.Outcome = core.OutcomeCrit
		result.Damage *= 2
	default:
		result.Outcome = core.OutcomeHit
	}
}

// registerAle is Ale of The God-King, with a full Tankard: the Honored Ancestor's next swings deal Frost
// damage too, ten of them, or twenty with Rage of the North.
func (b *Barbarian) registerAle(a *coac.Ability) *core.Spell {
	b.aleBase = b.ability(a.Effect(0).Trigger)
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
