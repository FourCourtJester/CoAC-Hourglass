package templar

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Testament of Hope's copies of the character: creatures of its level that swing as often as it does, for
// half its weapon's damage and a creature's own attack power besides (npc_ascension_templar_hope).

// copyAttackPower is a level 60 creature's attack power (creature_classlevelstats), and copyCrit its chance
// to crit.
const (
	copyAttackPower = 252.0
	copyCrit        = 0.05
)

// registerHope is Testament of Hope: two copies of the character, or three with Tyr's Guard.
func (t *Templar) registerHope(a *coac.Ability) *core.Spell {
	swing := t.g.RegisterSpell(core.SpellConfig{
		ActionID:         a.ActionID().WithTag(1),
		SpellSchool:      core.SpellSchoolPhysical,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt | core.SpellFlagNoOnCastComplete | core.SpellFlagMeleeMetrics,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		CritMultiplier:   2,
		ApplyEffects:     func(*core.Simulation, *core.Unit, *core.Spell) {},
	})
	copies := int(a.Value(0))
	lasts := length(a)
	config := t.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		mh := t.g.AutoAttacks.MH()
		if mh == nil || mh.SwingSpeed == 0 {
			return
		}
		// They take the character's swing as it is when they come.
		every := time.Duration(float64(time.Second) * mh.SwingSpeed / t.g.SwingSpeed())
		ap := t.g.GetStat(stats.AttackPower)
		for i := 0; i < copies; i++ {
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period: every, NumTicks: int(lasts / every),
				OnAction: func(sim *core.Simulation) {
					base := mh.CalculateWeaponDamage(sim, ap)/2 + copyAttackPower/14*every.Seconds()
					swing.SpellMetrics[target.UnitIndex].Casts++
					swing.CalcAndDealDamage(sim, target, base, copyOutcome(swing))
				},
			})
		}
	}
	return t.g.RegisterSpell(config)
}

// copyOutcome is a level 60 creature's roll against a raid boss from behind: 8% to miss, 6.5% dodged and its
// own 5% to crit.
func copyOutcome(swing *core.Spell) core.OutcomeApplier {
	const miss, dodge = 0.08, 0.065
	return func(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		metrics := &swing.SpellMetrics[result.Target.UnitIndex]
		switch roll := sim.RandomFloat("Testament of Hope"); {
		case roll < miss:
			result.Outcome = core.OutcomeMiss
			result.Damage = 0
			metrics.Misses++
		case roll < miss+dodge:
			result.Outcome = core.OutcomeDodge
			result.Damage = 0
			metrics.Dodges++
		case roll < miss+dodge+copyCrit:
			result.Outcome = core.OutcomeCrit
			result.Damage *= 2
			metrics.Crits++
		default:
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}
