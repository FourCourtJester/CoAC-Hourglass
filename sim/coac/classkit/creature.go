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
	landed, _ := Handled{}.Strike(sim, spell, target, base)
	return landed
}

// Handled is what its owner gives a creature's blows on top of its own chances, as shares: crit chance, crit damage
// over a crit's own, and what comes off its chance to miss and to be dodged.
type Handled struct{ Crit, CritDamage, Hit, Expertise float64 }

// Strike has the creature's spell hit the target for base damage, with what its owner gives it. It returns whether it
// landed and whether it crit.
func (h Handled) Strike(sim *core.Simulation, spell *core.Spell, target *core.Unit, base float64) (landed, crit bool) {
	result := h.Swing(sim, spell, target, base)
	return result.Landed(), result.DidCrit()
}

// Swing is Strike, giving back the blow's result.
func (h Handled) Swing(sim *core.Simulation, spell *core.Spell, target *core.Unit, base float64) *core.SpellResult {
	return h.deal(sim, spell, target, base, h.swing(spell))
}

// Bolt has the creature's spell hit the target for base damage, rolled as magic is. It returns whether it landed and whether
// it crit.
func (h Handled) Bolt(sim *core.Simulation, spell *core.Spell, target *core.Unit, base float64) (landed, crit bool) {
	return h.play(sim, spell, target, base, h.magic(spell))
}

// play deals a creature's blow with the roll.
func (h Handled) play(sim *core.Simulation, spell *core.Spell, target *core.Unit, base float64, roll core.OutcomeApplier) (landed, crit bool) {
	result := h.deal(sim, spell, target, base, roll)
	return result.Landed(), result.DidCrit()
}

// deal deals a creature's blow with the roll, and gives back its result.
func (h Handled) deal(sim *core.Simulation, spell *core.Spell, target *core.Unit, base float64, roll core.OutcomeApplier) *core.SpellResult {
	spell.SpellMetrics[target.UnitIndex].Casts++
	result := spell.CalcDamage(sim, target, base, roll)
	spell.DealDamage(sim, result)
	return result
}

// magic is a level 60 creature's roll for a spell against a raid boss: 17% to miss and its own 5% to crit, for half as
// much again. Nothing is its owner's (Unit::MagicSpellHitResult, Unit::SpellDoneCritChance).
func (h Handled) magic(spell *core.Spell) core.OutcomeApplier {
	miss, crit := max(0, 0.17-h.Hit), 0.05+h.Crit
	return func(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		metrics := &spell.SpellMetrics[result.Target.UnitIndex]
		switch {
		case sim.RandomFloat("Creature's spell") < miss:
			result.Outcome = core.OutcomeMiss
			result.Damage = 0
			metrics.Misses++
		case sim.RandomFloat("Creature's crit") < crit:
			result.Outcome = core.OutcomeCrit
			result.Damage *= 1.5 + h.CritDamage
			metrics.Crits++
		default:
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}

// swing is a level 60 creature's roll against a raid boss from behind: 8% to miss, 6.5% dodged and its own 5% to crit.
func (h Handled) swing(spell *core.Spell) core.OutcomeApplier {
	miss, dodge, crit := max(0, 0.08-h.Hit), max(0, 0.065-h.Expertise), 0.05+h.Crit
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
			result.Damage *= 2 + h.CritDamage
			metrics.Crits++
		default:
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}
