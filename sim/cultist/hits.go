package cultist

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// How the Cultist's spells hit. A hit's base is its effect's value and the script's coefficients
// (coefficients.go); crits deal the class of damage's bonus, which Dark Magician and the critical
// damage modifiers add to.

// hitSpell is a spell whose one sim spell is both the cast and its hit: cast gives the cost,
// cooldown, cast time and gate, hit the school, the crit and damage modifiers. They're the same
// spell unless the server has the cast trigger another for its damage.
func (c *Cultist) hitSpell(cast, hit *coac.Ability) core.SpellConfig {
	config := c.g.DamageSpellConfig(cast)
	config.SpellSchool = hit.School()
	config.DamageMultiplier = hit.DamageMultiplier(false)
	config.BonusCritRating = hit.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	config.Dot = core.DotConfig{}
	config.ThreatMultiplier = hit.Mods.Multiplier(coac.SpellModThreat)
	switch hit.DmgClass {
	case coac.DmgClassMelee:
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
	case coac.DmgClassRanged:
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
	default:
		config.ProcMask = core.ProcMaskSpellDamage
	}
	config.CritMultiplier = c.critMultiplier(hit)
	config.ExtraCastCondition = c.gate(cast.Spell, c.g.Resource.Gate(int32(cast.ID), nil))
	return config
}

// triggered takes the cast out of a spell another one casts: no cost, cooldown or GCD, and a
// rotation can't name it.
func triggered(config core.SpellConfig) core.SpellConfig {
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.ProcMask |= core.ProcMaskSuppressedProc
	config.ExtraCastCondition = nil
	return config
}

// critMultiplier is what the spell's crits multiply its damage by: 1.5 for magic, 2 for melee and ranged, the
// bonus over 1 raised by Dark Magician (magic only) and by the CRIT_DAMAGE_BONUS modifiers.
func (c *Cultist) critMultiplier(a *coac.Ability) float64 {
	bonus := a.Mods.Multiplier(coac.SpellModCritDamageBonus)
	if a.DmgClass == coac.DmgClassMelee || a.DmgClass == coac.DmgClassRanged {
		return c.g.MeleeCritMultiplier(1, bonus-1)
	}
	if c.has(darkMagician) {
		bonus *= 1 + c.value(darkMagician, 0)/100
	}
	return c.g.SpellCritMultiplier(1, bonus-1)
}

// damage is a hit of the spell's effect i.
func damage(sim *core.Simulation, spell *core.Spell, a *coac.Ability, i int) float64 {
	return a.Damage(sim, spell, i, false)
}

// strike is a main hand hit of a spell with a weapon percent and a bonus in Shadow damage. The
// server has the percent apply to the weapon alone, whatever the effects' order
// (AscensionFlatAfterWeaponPercent, or the percent first).
func (c *Cultist) strike(sim *core.Simulation, spell *core.Spell, a *coac.Ability) float64 {
	bonus := a.Value(a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0))
	if spell == c.slam {
		bonus += c.voidStrikes()
	}
	pct := a.Value(a.EffectIndex(coac.EffectWeaponPercentDamage, 0)) / 100
	return c.g.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower())*pct + bonus
}

// with runs do with the spell's damage multiplied by mult.
func with(spell *core.Spell, mult float64, do func()) {
	spell.DamageMultiplier *= mult
	do()
	spell.DamageMultiplier /= mult
}

// dot is the config of the spell's periodic damage (effect i): its ticks with the duration and
// ACTIVATION_TIME modifiers (Call of C'Thun's shorter period), from a snapshot of the caster at the
// cast, and crits when crit says they can. Spell haste changes neither the ticks nor a channel's
// length: none of the Cultist's has SPELL_HASTE_AFFECTS_PERIODIC.
func (c *Cultist) dot(a *coac.Ability, i int, crit bool) core.DotConfig {
	e := a.Effect(i)
	period := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(e.Amplitude))) * time.Millisecond
	length := time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
	// The spell's multiplier holds the DAMAGE modifiers; ticks take the DOT ones.
	ticks := a.DamageMultiplier(true) / a.DamageMultiplier(false)
	config := core.DotConfig{
		Aura:          core.Aura{Label: fmt.Sprintf("%s (%d)", a.SpellName, a.ID)},
		NumberOfTicks: int32(length / period),
		TickLength:    period,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			dot.SnapshotBaseDamage = a.Damage(sim, dot.Spell, i, true) * ticks
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(c.g.AttackTables[target.UnitIndex])
			dot.SnapshotCritChance = dot.Spell.SpellCritChance(target)
		},
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			outcome := dot.OutcomeTick
			if crit {
				outcome = dot.OutcomeSnapshotCrit
			}
			dot.CalcAndDealPeriodicSnapshotDamage(sim, target, outcome)
		},
	}
	return config
}

// applyDot is the effect of a spell that only puts up its dot: the hit roll, then the dot. then
// runs when it lands.
func applyDot(then func(*core.Simulation, *core.Unit)) core.ApplySpellResults {
	return func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		landed := result.Landed()
		spell.DealOutcome(sim, result)
		if !landed {
			return
		}
		if then != nil {
			then(sim, target)
		}
		spell.Dot(target).Apply(sim)
	}
}

// copySpell is one of the server's copies (CultistCopies): damage that's a share of another hit's,
// which no modifier, resist or crit changes again.
func (c *Cultist) copySpell(id int) *core.Spell {
	a := c.ability(c.spells.Spell(id))
	config := triggered(c.hitSpell(a, a))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	return c.g.RegisterSpell(config)
}

// copyHit deals the copy's damage.
func copyHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.CalcAndDealDamage(sim, target, resolved(spell, target, amount), spell.OutcomeAlwaysHit)
}

// resolved is a copy's amount with PvE Power taken back out: the server keeps the amount as it is
// (AscensionInheritsPowerScaling), so the PvE Power of the hit it copies isn't counted twice.
func resolved(spell *core.Spell, target *core.Unit, amount float64) float64 {
	return amount / core.PvePowerDamageMultiplier(spell.Unit, target)
}

// targetAuras are an aura on each enemy.
func (c *Cultist) targetAuras(label string, id int, config func(*core.Unit, *core.Aura)) core.AuraArray {
	s := c.spells.Spell(id)
	return c.g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		aura := core.Aura{
			Label:    label,
			ActionID: core.ActionID{SpellID: int32(id)},
			Duration: c.duration(id),
		}
		if n := c.maxStacks(s); n > 1 {
			aura.MaxStacks = n
		}
		config(t, &aura)
		return t.RegisterAura(aura)
	})
}

// maxStacks is how far the spell's aura stacks, with the modifiers (Book of N'Zoth's).
func (c *Cultist) maxStacks(s *coac.Spell) int32 {
	return int32(c.ability(s).Mods.Apply(coac.SpellModMaxAuraStacks, float64(max(s.StackAmount, 1))))
}

// stack gives a stack of the aura, at its full duration.
func stack(sim *core.Simulation, aura *core.Aura) {
	aura.Activate(sim)
	if aura.MaxStacks > 0 {
		aura.AddStack(sim)
	}
}

// reduce takes d off what's left of the spell's cooldowns, all of it for d below 0.
func reduce(sim *core.Simulation, spell *core.Spell, d time.Duration) {
	if spell == nil {
		return
	}
	for _, cd := range []core.Cooldown{spell.CD, spell.SharedCD} {
		if cd.Timer == nil || cd.IsReady(sim) {
			continue
		}
		if d < 0 {
			cd.Set(sim.CurrentTime)
		} else {
			cd.Set(max(sim.CurrentTime, cd.ReadyAt()-d))
		}
	}
}

// cooldownCut is how much the spell's effect i takes off a cooldown (ASCENSION_MODIFY_COOLDOWN).
func (c *Cultist) cooldownCut(id, i int) time.Duration {
	return time.Duration(-c.value(id, i)) * time.Millisecond
}
