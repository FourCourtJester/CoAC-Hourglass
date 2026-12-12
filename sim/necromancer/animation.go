package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// SpecAnimation is Animation's spec ID.
const SpecAnimation = 35

const (
	blightTick    = 500237 // Blight's Shadow damage, at its cast and every 4 sec.
	expungeBlight = 500267 // Blight's Nature damage when it runs its course.
)

func isBlight(s *coac.Spell) bool { return s.SpellName == "Blight" }

// Animation is the Animation Necromancer's spells and talents.
type Animation struct {
	necro

	blight, blightHit, expunge, lichfrost *core.Spell
	minions                               *minions
}

// newAnimation builds the spec with its minions, which are pets: they must be there when the
// character is built.
func newAnimation(g *generic.Generic) generic.Spec {
	an := &Animation{necro: necro{g: g}}
	an.minions = an.buildMinions()
	return an
}

func (an *Animation) Initialize(g *generic.Generic) {
	_, spells := coac.SimData()
	an.initClass()
	an.minions.register()
	for _, id := range g.Coac.LearnedSpells(spells) {
		s := spells.Spell(id)
		if s == nil || s.SpellFamilyName != familyNecromancer || s.IsPassive() {
			continue
		}
		switch {
		case isBlight(s) && an.blight == nil:
			an.registerBlight(s)
		case isLichfrost(s) && an.lichfrost == nil:
			an.lichfrost = an.registerLichfrost(s)
		default:
			an.registerClassSpell(s)
		}
	}
}

func (an *Animation) Reset(_ *core.Simulation) {}

// registerBlight is Blight: Shadow damage at its cast and every 4 sec for 20 sec (its first and
// third effects trigger its tick with their value), and, when it runs its course, Expunge Blight's
// Nature damage of its second effect's value (the server's aura script; its periodic trigger is
// stopped).
func (an *Animation) registerBlight(s *coac.Spell) {
	g := an.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	tickA := withCoefficients(g.AbilityOf(spells.Spell(blightTick)))
	expungeA := withCoefficients(g.AbilityOf(spells.Spell(expungeBlight)))
	tickSP, _ := tickA.Coefficients(0, false)
	expungeSP, _ := expungeA.Coefficients(0, false)

	tc := an.hitSpell(tickA)
	tc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, a.Roll(sim, 0)+tickSP*spell.SpellPower(), spell.OutcomeMagicHitAndCrit)
	}
	an.blightHit = g.RegisterSpell(tc)

	ec := an.hitSpell(expungeA)
	ec.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, a.Roll(sim, 1)+expungeSP*spell.SpellPower(), spell.OutcomeMagicHitAndCrit)
	}
	an.expunge = g.RegisterSpell(ec)

	period := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	ticks := int32(time.Duration(s.DurationMs()) * time.Millisecond / period)
	config := g.SpellConfig(a)
	config.Dot = core.DotConfig{
		Aura: core.Aura{
			Label: "Blight",
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				// Run its course: not when a recast refreshes it.
				if aura.RemainingDuration(sim) <= 0 {
					an.expunge.Cast(sim, aura.Unit)
				}
			},
		},
		NumberOfTicks: ticks,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			an.blightHit.Cast(sim, target)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		if !result.Landed() {
			return
		}
		an.blightHit.Cast(sim, target)
		spell.Dot(target).Apply(sim)
	}
	an.blight = g.RegisterSpell(config)
}

// registerLichfrost is Lichfrost: its Frost damage, and Runic Power on a hit (its trigger's).
func (n *necro) registerLichfrost(s *coac.Spell) *core.Spell {
	g := n.g
	_, spells := coac.SimData()
	a := withCoefficients(g.AbilityOf(s))
	energize := g.AbilityOf(spells.Spell(lichfrostEnergize))
	n.rpMetricsFor(int32(s.ID))
	config := g.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealDamage(sim, target, a.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit)
		if result.Landed() {
			n.gainRP(sim, int32(s.ID), energize.Roll(sim, 1)/10)
		}
	}
	return g.RegisterSpell(config)
}

var animationStatus = generic.SpecStatus(SpecAnimation, animationCoverages)

func (an *Animation) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return animationStatus(t, spell)
}
