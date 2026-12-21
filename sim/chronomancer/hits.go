package chronomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// How the Chronomancer's spells hit. A hit's base is its effect's value and the spell's
// coefficients (coefficients.go); crits deal the class of damage's bonus, which the critical damage
// modifiers add to.

// noPartialResists is SpellAttr5 NO_PARTIAL_RESISTS, which most of the Chronomancer's Chromatic
// spells have: they hit or miss, and never lose a share of their damage (Unit::CalcAbsorbResist).
const noPartialResists = 0x800000

// hitSpell is a spell whose one sim spell is both the cast and its hit: cast gives the cost,
// cooldown, cast time and gate, hit the school, the crit and damage modifiers. They're the same
// spell unless the server has the cast trigger another for its damage.
func (c *Chronomancer) hitSpell(cast, hit *coac.Ability) core.SpellConfig {
	config := c.g.DamageSpellConfig(cast)
	config.SpellSchool = hit.School()
	config.DamageMultiplier = hit.DamageMultiplier(false)
	config.BonusCritRating = hit.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	config.Dot = core.DotConfig{}
	config.ThreatMultiplier = hit.Mods.Multiplier(coac.SpellModThreat)
	config.ProcMask = core.ProcMaskSpellDamage
	if hit.DmgClass == coac.DmgClassRanged {
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
	}
	config.CritMultiplier = c.critMultiplier(hit)
	config.ExtraCastCondition = c.g.Resource.Gate(int32(cast.ID), nil)
	if hit.AttributesEx5&noPartialResists != 0 {
		config.Flags |= core.SpellFlagIgnoreResists
	}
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

// critMultiplier is what the spell's crits multiply its damage by: 1.5 for magic and 2 for a wand
// attack, the bonus over 1 raised by Intuition (MOD_CRIT_DAMAGE_BONUS) and by the CRIT_DAMAGE_BONUS
// modifiers (Infinity Crash's).
func (c *Chronomancer) critMultiplier(a *coac.Ability) float64 {
	bonus := a.Mods.Multiplier(coac.SpellModCritDamageBonus)
	if c.has(intuition) {
		bonus *= 1 + c.value(intuition, 0)/100
	}
	if a.DmgClass == coac.DmgClassRanged {
		return c.g.MeleeCritMultiplier(1, bonus-1)
	}
	return c.g.SpellCritMultiplier(1, bonus-1)
}

// utility is the config of a spell that deals no damage: its cast, cost and gate.
func (c *Chronomancer) utility(a *coac.Ability) core.SpellConfig {
	config := c.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = c.g.Resource.Gate(int32(a.ID), nil)
	if !c.g.HasManaBar() {
		config.ManaCost = core.ManaCostOptions{}
	}
	return config
}

// with runs do with the spell's damage multiplied by mult.
func with(spell *core.Spell, mult float64, do func()) {
	spell.DamageMultiplier *= mult
	do()
	spell.DamageMultiplier /= mult
}

// alwaysCrits is the spell's hit roll with a crit for every hit that lands.
func alwaysCrits(spell *core.Spell) core.OutcomeApplier {
	return func(sim *core.Simulation, result *core.SpellResult, table *core.AttackTable) {
		const sure = 1000 * core.CritRatingPerCritChance
		spell.BonusCritRating += sure
		spell.OutcomeMagicHitAndCrit(sim, result, table)
		spell.BonusCritRating -= sure
	}
}

// copySpell is one of the server's copies (AscensionInheritsResolvedAmount): damage that's a share of
// another hit's, which no modifier, resist or crit changes again.
func (c *Chronomancer) copySpell(id int) *core.Spell {
	a := c.ability(c.spells.Spell(id))
	config := triggered(c.hitSpell(a, a))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	return c.g.RegisterSpell(config)
}

// copyHit deals the copy's damage to each of the targets. PvE Power scales it again, as on the server.
func copyHit(sim *core.Simulation, spell *core.Spell, amount float64, targets ...*core.Unit) {
	for _, target := range targets {
		spell.SpellMetrics[target.UnitIndex].Casts++
		spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeMagicHit)
	}
}

// resolvedHit is copyHit for a copy that PvE Power doesn't scale again (AscensionInheritsPowerScaling).
func resolvedHit(sim *core.Simulation, spell *core.Spell, amount float64, targets ...*core.Unit) {
	for _, target := range targets {
		copyHit(sim, spell, amount/core.PvePowerDamageMultiplier(spell.Unit, target), target)
	}
}

// targetAuras are an aura on each enemy.
func (c *Chronomancer) targetAuras(label string, id int, config func(*core.Unit, *core.Aura)) core.AuraArray {
	s := c.spells.Spell(id)
	return c.g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		aura := core.Aura{
			Label:    label,
			ActionID: core.ActionID{SpellID: int32(id)},
			Duration: c.duration(id),
		}
		if s.StackAmount > 1 {
			aura.MaxStacks = int32(s.StackAmount)
		}
		config(t, &aura)
		return t.RegisterAura(aura)
	})
}

// damageTaken has the aura raise what the target takes from the character alone
// (MOD_DAMAGE_FROM_CASTER) by pct.
func (c *Chronomancer) damageTaken(t *core.Unit, aura *core.Aura, pct float64) {
	mult := 1 + pct/100
	aura.OnGain = func(*core.Aura, *core.Simulation) { c.g.AttackTables[t.UnitIndex].DamageTakenMultiplier *= mult }
	aura.OnExpire = func(*core.Aura, *core.Simulation) { c.g.AttackTables[t.UnitIndex].DamageTakenMultiplier /= mult }
}

// buff is an aura of the spell's on the character, doing nothing on its own.
func (c *Chronomancer) buff(label string, id int) *core.Aura {
	aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: c.duration(id)}
	if n := c.spells.Spell(id).StackAmount; n > 1 {
		aura.MaxStacks = int32(n)
	}
	return c.g.RegisterAura(aura)
}

// hasteBuff is an aura on the character that speeds its casts, and its attacks with swings.
func (c *Chronomancer) hasteBuff(label string, id int, pct float64, swings bool) *core.Aura {
	mult := 1 + pct/100
	haste := func(sim *core.Simulation, by float64) {
		c.g.MultiplyCastSpeed(by)
		if swings {
			c.g.MultiplyAttackSpeed(sim, by)
		}
	}
	aura := c.buff(label, id)
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { haste(sim, mult) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { haste(sim, 1/mult) })
	return aura
}

// up says whether the aura is there and active.
func up(aura *core.Aura) bool { return aura != nil && aura.IsActive() }

// stack gives a stack of the aura, at its full duration.
func stack(sim *core.Simulation, aura *core.Aura) {
	aura.Activate(sim)
	if aura.MaxStacks > 0 {
		aura.AddStack(sim)
	}
}

// cooldowns changes what's left of the spell's cooldowns.
func cooldowns(sim *core.Simulation, spell *core.Spell, change func(left time.Duration) time.Duration) {
	if spell == nil {
		return
	}
	for _, cd := range []core.Cooldown{spell.CD, spell.SharedCD} {
		if cd.Timer != nil && !cd.IsReady(sim) {
			cd.Set(sim.CurrentTime + max(0, change(cd.ReadyAt()-sim.CurrentTime)))
		}
	}
}

// resetCooldown has the spell ready again.
func resetCooldown(sim *core.Simulation, spell *core.Spell) {
	cooldowns(sim, spell, func(time.Duration) time.Duration { return 0 })
}

// scheduled is the action of a thing that happens once, d from now.
func scheduled(sim *core.Simulation, d time.Duration, do func(*core.Simulation)) *core.PendingAction {
	return core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + d, Priority: core.ActionPriorityDOT, OnAction: do})
}
