package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// How the Starcaller's spells hit. A hit's base is its effect's value with the caster's stats in it
// (coefficients.go); crits deal the class of damage's bonus, which the critical damage modifiers add to.

// noPartialResists is SpellAttr5 NO_PARTIAL_RESISTS: the spell hits or misses, and never loses a share
// of its damage (Unit::CalcAbsorbResist).
const noPartialResists = 0x800000

// hitSpell is a spell whose one sim spell is both the cast and its hit: cast gives the cost,
// cooldown, cast time and gate, hit the school, the crit and damage modifiers. They're the same
// spell unless the server has the cast trigger another for its damage.
func (c *Starcaller) hitSpell(cast, hit *coac.Ability) core.SpellConfig {
	config := c.g.DamageSpellConfig(cast)
	config.SpellSchool = hit.School()
	config.DamageMultiplier = hit.DamageMultiplier(false)
	config.BonusCritRating = hit.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	config.Dot = core.DotConfig{}
	config.ThreatMultiplier = hit.Mods.Multiplier(coac.SpellModThreat)
	config.ProcMask = core.ProcMaskSpellDamage
	switch hit.DmgClass {
	case coac.DmgClassMelee:
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
	case coac.DmgClassRanged:
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
	}
	config.CritMultiplier = c.critMultiplier(hit)
	config.ExtraCastCondition = c.gate(cast)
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

// critMultiplier is what the spell's crits multiply its damage by: 1.5 for magic and 2 for melee and
// ranged, the bonus over 1 raised by Wrath of the Moon for Arcane (MOD_CRIT_DAMAGE_BONUS) and by the
// CRIT_DAMAGE_BONUS modifiers.
func (c *Starcaller) critMultiplier(a *coac.Ability) float64 {
	bonus := a.Mods.Multiplier(coac.SpellModCritDamageBonus)
	if a.SchoolMask&arcane != 0 && c.has(wrathOfTheMoon) {
		bonus *= 1 + c.value(wrathOfTheMoon, 0)/100
	}
	if a.DmgClass == coac.DmgClassMelee || a.DmgClass == coac.DmgClassRanged {
		return c.g.MeleeCritMultiplier(1, bonus-1)
	}
	return c.g.SpellCritMultiplier(1, bonus-1)
}

// arcane is the school mask's Arcane bit.
const arcane = 1 << 6

// utility is the config of a spell that deals no damage: its cast, cost and gate.
func (c *Starcaller) utility(a *coac.Ability) core.SpellConfig {
	config := c.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = c.gate(a)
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

// copySpell is one of the server's copies (AscensionInheritsResolvedAmount): damage that's a share of
// another hit's, or a fixed amount, which no modifier or crit changes again.
func (c *Starcaller) copySpell(id int) *core.Spell {
	a := c.ability(c.spells.Spell(id))
	config := triggered(c.hitSpell(a, a))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	return c.g.RegisterSpell(config)
}

// targetAuras are an aura on each enemy.
func (c *Starcaller) targetAuras(label string, id int, config func(*core.Unit, *core.Aura)) core.AuraArray {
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
func (c *Starcaller) damageTaken(t *core.Unit, aura *core.Aura, pct float64) {
	mult := 1 + pct/100
	aura.OnGain = func(*core.Aura, *core.Simulation) { c.g.AttackTables[t.UnitIndex].DamageTakenMultiplier *= mult }
	aura.OnExpire = func(*core.Aura, *core.Simulation) { c.g.AttackTables[t.UnitIndex].DamageTakenMultiplier /= mult }
}

// buff is an aura of the spell's on the character, doing nothing on its own.
func (c *Starcaller) buff(label string, id int) *core.Aura {
	aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: c.duration(id)}
	if n := c.spells.Spell(id).StackAmount; n > 1 {
		aura.MaxStacks = int32(n)
	}
	return c.g.RegisterAura(aura)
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

// gate is what the server asks of a cast besides its cost and cooldown: the custom resource, a
// Scattered Star on the target for the spells that consume them (the spells' TargetAuraSpell, and
// starcaller_spells::OnSpellCheckCast for Starfire Shot), and the reach of an archer who stands back.
func (c *Starcaller) gate(a *coac.Ability) core.CanCastCondition {
	cond := c.g.Resource.Gate(int32(a.ID), nil)
	needsStar := a.TargetAuraSpell == scatteredStars
	outOfReach := c.outOfReach(a)
	return func(sim *core.Simulation, target *core.Unit) bool {
		if outOfReach || needsStar && !up(c.starred.Get(target)) {
			return false
		}
		return cond == nil || cond(sim, target)
	}
}

// outOfReach says whether the spell is a melee one that an archer can't cast from where it stands. A
// bow can't be fired in melee reach. Glaive Tossing has Warden's Blade reach 25 yards, which an archer
// who stands past 30 for Huntress of Elune is beyond too.
func (c *Starcaller) outOfReach(a *coac.Ability) bool {
	if !c.shoots() {
		return false
	}
	switch c.spells.FirstRank(a.ID) {
	case wardensBlade:
		return c.far() || !c.has(glaiveTossing)
	case starsunder, celestialStrike, celestialCleave:
		return true
	}
	return false
}

// attack is the hit roll of the spell's damage class, with crits.
func attack(spell *core.Spell, a *coac.Ability) core.OutcomeApplier {
	switch a.DmgClass {
	case coac.DmgClassMelee:
		return spell.OutcomeMeleeSpecialHitAndCrit
	case coac.DmgClassRanged:
		return spell.OutcomeRangedHitAndCrit
	}
	return spell.OutcomeMagicHitAndCrit
}

// withCrit runs do with the spell's crit chance raised by pct.
func withCrit(spell *core.Spell, pct float64, do func()) {
	spell.BonusCritRating += pct * core.CritRatingPerCritChance
	do()
	spell.BonusCritRating -= pct * core.CritRatingPerCritChance
}

// sureCrit is a crit chance that nothing lowers below certain.
const sureCrit = 1000

// hit deals the damage to the target by the spell's damage class, critMult more when it crits, and
// says how it went: whether it landed, whether it crit, and for how much.
func hit(sim *core.Simulation, spell *core.Spell, a *coac.Ability, target *core.Unit, base, critMult float64) (landed, crit bool, dealt float64) {
	result := spell.CalcDamage(sim, target, base, attack(spell, a))
	if result.DidCrit() {
		result.Damage *= critMult
	}
	landed, crit, dealt = result.Landed(), result.DidCrit(), result.Damage
	spell.DealDamage(sim, result)
	return landed, crit, dealt
}

// bow is a roll of the ranged weapon's normalized damage, with ranged attack power.
func (c *Starcaller) bow(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
	if !c.g.HasRangedWeapon() {
		return 0
	}
	return c.g.AutoAttacks.Ranged().CalculateNormalizedWeaponDamage(sim, spell.RangedAttackPower(target))
}

// blade is a roll of the main hand weapon's normalized damage, with attack power and what Lunar
// Combatant adds.
func (c *Starcaller) blade(sim *core.Simulation, spell *core.Spell) float64 {
	if !c.g.HasMHWeapon() {
		return 0
	}
	return c.g.AutoAttacks.MH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + c.combatantDamage(spell)
}

// nest runs what the server runs inside a hit or a proc, where its casts proc nothing more.
func (c *Starcaller) nest(do func()) {
	old := c.nested
	c.nested = true
	do()
	c.nested = old
}

// launched runs a cast whose hit comes after the event that made it, so it procs as any other.
func (c *Starcaller) launched(do func()) {
	old := c.nested
	c.nested = false
	do()
	c.nested = old
}

// shareCost has the spell cost a share of the character's maximum mana as it's cast
// (SpellInfo::UsesMaxManaForCost).
type shareCost struct {
	core.SpellCost
	// share is the share of maximum mana the cast costs now.
	share func() float64
}

func (s *shareCost) MeetsRequirement(sim *core.Simulation, spell *core.Spell) bool {
	spell.DefaultCast.Cost = s.share() * spell.Unit.MaxMana()
	spell.CurCast.Cost = spell.DefaultCast.Cost
	return s.SpellCost.MeetsRequirement(sim, spell)
}

// costsShare registers a spell that costs pct of maximum mana (StarcallerCosts), with the modifiers
// the data has for it and times, which can change as the fight goes.
func (c *Starcaller) costsShare(config core.SpellConfig, a *coac.Ability, pct float64, times func() float64) *core.Spell {
	base := a.Mods.Apply(coac.SpellModCost, pct) / 100
	config.ManaCost = core.ManaCostOptions{FlatCost: base * c.g.MaxMana()}
	spell := c.g.RegisterSpell(config)
	spell.Cost = &shareCost{SpellCost: spell.Cost, share: func() float64 {
		if times == nil {
			return base
		}
		return base * max(0, times())
	}}
	return spell
}
