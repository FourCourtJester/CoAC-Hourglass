package classkit

import "github.com/wowsims/wotlk/sim/core"

// Creature registers a spell that a creature of the character's uses: nothing of the character's raises what
// it deals but what the class's code multiplies it by. tag tells it from the character's own spell of that ID.
func (k *Kit) Creature(id int, tag int32, school core.SpellSchool) *core.Spell {
	return k.G.RegisterSpell(core.SpellConfig{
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

// CreatureAttackPower is a level 60 creature's attack power (creature_classlevelstats), and CreatureDamage the
// base damage of its weapon, which each swing rolls up to half as much again of.
const (
	CreatureAttackPower = 252.0
	CreatureDamage      = 33.9625
)

// CreatureHit has the creature's spell hit the target for base damage, with a swing's roll.
func CreatureHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, base float64) bool {
	spell.SpellMetrics[target.UnitIndex].Casts++
	result := spell.CalcDamage(sim, target, base, creatureSwing(spell))
	landed := result.Landed()
	spell.DealDamage(sim, result)
	return landed
}

// creatureSwing is a level 60 creature's roll against a raid boss from behind: 8% to miss, 6.5% dodged and its
// own 5% to crit.
func creatureSwing(spell *core.Spell) core.OutcomeApplier {
	const miss, dodge, crit = 0.08, 0.065, 0.05
	return func(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		metrics := &spell.SpellMetrics[result.Target.UnitIndex]
		switch roll := sim.RandomFloat("Creature's swing"); {
		case roll < miss:
			result.Outcome = core.OutcomeMiss
			result.Damage = 0
			metrics.Misses++
		case roll < miss+dodge:
			result.Outcome = core.OutcomeDodge
			result.Damage = 0
			metrics.Dodges++
		case roll < miss+dodge+crit:
			result.Outcome = core.OutcomeCrit
			result.Damage *= 2
			metrics.Crits++
		default:
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}
