package classkit

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Strike is how a damaging spell is played: one sim spell, its cost, gate and hits. What a hit deals depends
// on the spell, the moment and the target, and is worked out as it lands.
type Strike struct {
	A *coac.Ability
	// Cast is the spell the character casts for it, when the server has that trigger A for its damage; nil
	// for A itself. Its cost, cooldown and cast time count.
	Cast *coac.Ability
	// Base is a hit's damage before any modifier (Rolled, or a weapon's).
	Base func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64
	// Targets are how many enemies it hits: those its data says for nil (Reach), every one for 0.
	Targets func() int
	// Nth is what the hit on the nth enemy, from 0, is multiplied by; nil for 1.
	Nth func(n int) float64
	// Mult and Crit are what the moment adds to the damage, as a multiplier, and to the crit chance, in
	// percent, besides the Kit's MoreDamage and MoreCrit.
	Mult func(sim *core.Simulation, target *core.Unit) float64
	Crit func(sim *core.Simulation, target *core.Unit) float64
	// CD is a cooldown of its own for a spell whose data has none, as the server gives some.
	CD time.Duration
	// When is what else it asks of a cast, and Cost what the moment leaves of its cost.
	When core.CanCastCondition
	Cost func() float64
	// Before runs as it's cast. Each runs for every enemy struck, once its damage is dealt, whether it landed
	// or not, and Done once they all have been.
	Before func(sim *core.Simulation, target *core.Unit)
	Each   func(sim *core.Simulation, hit Blow)
	Done   func(sim *core.Simulation, target *core.Unit)
}

// Blow is how a strike came out on one enemy.
type Blow struct {
	Target *core.Unit
	// Cast says whether the character cast it, rather than another spell.
	Cast   bool
	Landed bool
	Crit   bool
	Dealt  float64
}

// Fire registers the strike as a spell of the rotation's.
func (k *Kit) Fire(s Strike) *core.Spell {
	config := k.HitSpell(s.A)
	if s.Cast != nil {
		cast := k.G.DamageSpellConfig(s.Cast)
		config.ActionID, config.Cast = cast.ActionID, cast.Cast
		config.ManaCost, config.RageCost, config.EnergyCost, config.RuneCost = cast.ManaCost, cast.RageCost, cast.EnergyCost, cast.RuneCost
	}
	if s.CD > 0 {
		config.Cast.CD = core.Cooldown{Timer: k.G.NewTimer(), Duration: s.CD}
	}
	config.ExtraCastCondition = k.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		k.Play(sim, target, spell, s, true)
	}
	return k.Register(config, s)
}

// Free registers the strike as one another spell or a talent casts: no cost, cooldown or gate, and a
// rotation can't name it.
func (k *Kit) Free(s Strike) *core.Spell {
	config := Triggered(k.HitSpell(s.A))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		k.Play(sim, target, spell, s, false)
	}
	return k.named(k.G.RegisterSpell(config), s.A)
}

// Turned registers the strike as a spell that has the place of another's button for a while (Becomes): a cast
// of the character's, with that button's cost and cooldown.
func (k *Kit) Turned(s Strike) *core.Spell {
	config := Triggered(k.HitSpell(s.A))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		k.Play(sim, target, spell, s, true)
	}
	spell := k.named(k.G.RegisterSpell(config), s.A)
	k.byHand[spell] = true
	return spell
}

// Becomes has a button's cast be another spell's.
func Becomes(sim *core.Simulation, target *core.Unit, button, other *core.Spell) {
	button.SpellMetrics[target.UnitIndex].Casts--
	other.Cast(sim, target)
}

// named keeps the data behind the sim's spell.
func (k *Kit) named(spell *core.Spell, a *coac.Ability) *core.Spell {
	k.data[spell] = a
	return spell
}

// Play plays a cast of the strike with the sim's spell. cast says whether the character cast it, rather than
// another spell.
func (k *Kit) Play(sim *core.Simulation, target *core.Unit, spell *core.Spell, s Strike, cast bool) {
	if cast {
		k.Begin(sim, target, s.A)
	}
	if s.Before != nil {
		s.Before(sim, target)
	}
	most := k.Reach(s.A)
	if s.Targets != nil {
		most = s.Targets()
	}
	for n, u := range k.Enemies(target, most) {
		mult, crit := 1.0, 0.0
		if s.Nth != nil {
			mult *= s.Nth(n)
		}
		if s.Mult != nil {
			mult *= s.Mult(sim, u)
		}
		if s.Crit != nil {
			crit = s.Crit(sim, u)
		}
		b := k.Hit(sim, spell, s.A, u, s.Base(sim, spell, u), mult, crit)
		b.Cast = cast
		if s.Each != nil {
			s.Each(sim, b)
		}
	}
	if s.Done != nil {
		s.Done(sim, target)
	}
	if cast && k.AfterCast != nil {
		k.AfterCast(sim, target, s.A)
	}
}

// Reach is how many enemies the data has the spell hit: those it jumps to from its target, one for a spell of
// one, and every one for a spell of an area with no limit.
func (k *Kit) Reach(a *coac.Ability) int {
	for _, e := range a.Effects() {
		if !isDamage(e.Type) {
			continue
		}
		if a.EffectChainTarget[e.Index] > 0 {
			return a.Targets(e.Index)
		}
		if coac.AreaEffect(a.Spell, e.Index) {
			return a.MaxAffectedTargets
		}
		return 1
	}
	return 1
}

// Hit deals base damage to the target by the spell's damage class, mult times, with crit percent more crit
// chance.
func (k *Kit) Hit(sim *core.Simulation, spell *core.Spell, a *coac.Ability, target *core.Unit, base, mult, crit float64) Blow {
	mult *= k.moreDamage(sim, a, target, false)
	if k.MoreCrit != nil {
		crit += k.MoreCrit(sim, a, target)
	}
	crits := spell.CritMultiplier
	spell.CritMultiplier = k.critMultiplier(a, target, crits)
	spell.BonusCritRating += crit * core.CritRatingPerCritChance
	spell.DamageMultiplier *= mult
	armor := target.PseudoStats.ArmorMultiplier
	target.PseudoStats.ArmorMultiplier *= k.armorLeft(a, target)
	result := spell.CalcDamage(sim, target, base, attack(spell, a))
	target.PseudoStats.ArmorMultiplier = armor
	spell.DamageMultiplier /= mult
	spell.BonusCritRating -= crit * core.CritRatingPerCritChance
	spell.CritMultiplier = crits

	// What follows reads these after the result is given back.
	b := Blow{Target: target, Landed: result.Landed(), Crit: result.DidCrit(), Dealt: result.Damage}
	spell.DealDamage(sim, result)
	return b
}

// armorLeft is the share of the target's armor that counts against the spell.
func (k *Kit) armorLeft(a *coac.Ability, target *core.Unit) float64 {
	left := max(0, a.Mods.Multiplier(coac.SpellModIgnoreArmor))
	if k.ArmorLeft != nil {
		left *= k.ArmorLeft(a, target)
	}
	return left
}

// CritMultiplier is the spell's crit multiplier with what the moment adds to its bonus, for damage a class deals
// by itself.
func (k *Kit) CritMultiplier(a *coac.Ability, target *core.Unit, crits float64) float64 {
	return k.critMultiplier(a, target, crits)
}

// critMultiplier is the spell's crit multiplier with what the moment adds to its bonus.
func (k *Kit) critMultiplier(a *coac.Ability, target *core.Unit, crits float64) float64 {
	bonus := 1 + k.CritBonus(a.SchoolMask)
	if k.MoreCritDamage != nil {
		bonus *= 1 + k.MoreCritDamage(a, target)
	}
	return 1 + (crits-1)*bonus
}

// Attributes the hits read (SharedDefines.h).
const (
	attr2CantCrit         = 0x20000000
	attr5NoPartialResists = 0x00800000
)

// attack is the hit roll of the spell's damage class, with crits. A spell of no class always lands and never
// crits.
func attack(spell *core.Spell, a *coac.Ability) core.OutcomeApplier {
	never := a.AttributesEx2&attr2CantCrit != 0
	switch {
	case a.DmgClass == coac.DmgClassMelee && never:
		return spell.OutcomeMeleeSpecialHit
	case a.DmgClass == coac.DmgClassMelee:
		return spell.OutcomeMeleeSpecialHitAndCrit
	case a.DmgClass == coac.DmgClassRanged && never:
		return spell.OutcomeRangedHit
	case a.DmgClass == coac.DmgClassRanged:
		return spell.OutcomeRangedHitAndCrit
	case a.DmgClass == coac.DmgClassNone:
		return spell.OutcomeAlwaysHit
	case never:
		return spell.OutcomeMagicHit
	case a.SchoolMask&1 != 0:
		return magicStrike(spell)
	}
	return spell.OutcomeMagicHitAndCrit
}

// magicStrike is the hit roll of a Physical spell of magic's class: none of the character's crit chance counts,
// only what its talents and the moment give the spell (Unit::SpellDoneCritChance).
func magicStrike(spell *core.Spell) core.OutcomeApplier {
	return func(sim *core.Simulation, result *core.SpellResult, table *core.AttackTable) {
		spell.OutcomeMagicHit(sim, result, table)
		chance := spell.BonusCritRating / core.CritRatingPerCritChance / 100
		if !result.Landed() || sim.RandomFloat("Magical Crit Roll") >= chance {
			return
		}
		result.Outcome = core.OutcomeCrit
		result.Damage *= spell.CritMultiplier
		metrics := &spell.SpellMetrics[result.Target.UnitIndex]
		metrics.Hits--
		metrics.Crits++
	}
}

// HitSpell is the config of a spell whose one sim spell is both the cast and its hit, for a class that deals
// its damage itself.
func (k *Kit) HitSpell(a *coac.Ability) core.SpellConfig {
	config := k.G.DamageSpellConfig(a)
	config.SpellSchool = a.School()
	config.DamageMultiplier = a.DamageMultiplier(false)
	config.BonusCritRating = a.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	config.Dot = core.DotConfig{}
	config.ThreatMultiplier = a.Mods.Multiplier(coac.SpellModThreat)
	bonus := a.Mods.Multiplier(coac.SpellModCritDamageBonus) - 1
	switch a.DmgClass {
	case coac.DmgClassMelee:
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = k.G.MeleeCritMultiplier(1, bonus)
	case coac.DmgClassRanged:
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = k.G.MeleeCritMultiplier(1, bonus)
	default:
		config.ProcMask = core.ProcMaskSpellDamage
		config.CritMultiplier = k.G.SpellCritMultiplier(1, bonus)
	}
	if a.AttributesEx5&attr5NoPartialResists != 0 && a.SchoolMask&1 == 0 {
		config.Flags |= core.SpellFlagIgnoreResists
	}
	return config
}

// Triggered takes the cast out of a spell another one casts: no cost, cooldown or GCD, and a rotation can't
// name it.
func Triggered(config core.SpellConfig) core.SpellConfig {
	config.Cast = core.CastConfig{}
	config.ManaCost, config.RageCost, config.EnergyCost, config.RuneCost = core.ManaCostOptions{}, core.RageCostOptions{}, core.EnergyCostOptions{}, core.RuneCostOptions{}
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.ExtraCastCondition = nil
	return config
}

// gate is what the server asks of a cast besides its cost and cooldown: the weapon it's for, the class's
// resource, the Kit's Gate and the strike's own When.
func (k *Kit) gate(s Strike) core.CanCastCondition {
	a := s.A
	if s.Cast != nil {
		a = s.Cast
	}
	armed := k.Armed(a)
	resource := k.G.Resource.Gate(int32(a.ID), nil)
	var class core.CanCastCondition
	if k.Gate != nil {
		class = k.Gate(a)
	}
	return func(sim *core.Simulation, target *core.Unit) bool {
		for _, cond := range []core.CanCastCondition{resource, class, s.When} {
			if cond != nil && !cond(sim, target) {
				return false
			}
		}
		return armed
	}
}

// Utility is the config of a spell that deals no damage: its cast, cost and gate.
func (k *Kit) Utility(a *coac.Ability) core.SpellConfig {
	config := k.G.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	if !k.G.HasManaBar() {
		config.ManaCost = core.ManaCostOptions{}
	}
	if energy := a.Energy(); energy > 0 && k.G.HasEnergyBar() {
		config.EnergyCost = core.EnergyCostOptions{Cost: energy}
	}
	config.ExtraCastCondition = k.gate(Strike{A: a})
	return config
}

// Use registers the spell as one of the rotation's that deals no damage itself: do is what a cast brings, and
// when, if not nil, what else it asks.
func (k *Kit) Use(a *coac.Ability, when core.CanCastCondition, do func(sim *core.Simulation, target *core.Unit)) *core.Spell {
	config := k.Utility(a)
	config.ExtraCastCondition = k.gate(Strike{A: a, When: when})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		k.Begin(sim, target, a)
		do(sim, target)
		if k.AfterCast != nil {
			k.AfterCast(sim, target, a)
		}
	}
	return k.Register(config, Strike{A: a})
}

// Nothing registers a spell the fight has no place for: it's in the spell book and never cast.
func (k *Kit) Nothing(a *coac.Ability) *core.Spell {
	return k.Use(a, func(*core.Simulation, *core.Unit) bool { return false }, func(*core.Simulation, *core.Unit) {})
}

// share is a spell's cost that the buffs on the character can change as a fight goes.
type share struct {
	core.SpellCost
	base float64
	left func() float64
}

func (c *share) MeetsRequirement(sim *core.Simulation, spell *core.Spell) bool {
	spell.DefaultCast.Cost = c.base * max(0, c.left())
	spell.CurCast.Cost = spell.DefaultCast.Cost
	return c.SpellCost.MeetsRequirement(sim, spell)
}

// Register registers the strike's spell, with the cost the moment leaves it, as one the character casts.
func (k *Kit) Register(config core.SpellConfig, s Strike) *core.Spell {
	a := s.A
	if s.Cast != nil {
		a = s.Cast
	}
	if k.Modify != nil {
		config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) { k.Modify(a, cast) }
	}
	play := config.ApplyEffects
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		k.leaveStealth(sim, a)
		play(sim, target, spell)
	}
	spell := k.named(k.G.RegisterSpell(config), s.A)
	k.byHand[spell] = true
	if spell.Cost == nil || spell.DefaultCast.Cost <= 0 || s.Cost == nil && k.CostShare == nil {
		return spell
	}
	spell.Cost = &share{SpellCost: spell.Cost, base: spell.DefaultCast.Cost, left: func() float64 {
		left := 1.0
		if k.CostShare != nil {
			left *= k.CostShare(a)
		}
		if s.Cost != nil {
			left *= s.Cost()
		}
		return left
	}}
	return spell
}

// Coefficient is the share of each of the character's stats in a spell's effect.
type Coefficient struct {
	// Attack power, ranged attack power and spell power.
	AP, RAP, SP float64
	// Attributes.
	Strength, Agility, Stamina, Intellect, Spirit float64
}

// Power is what the character's stats add to effect i of the spell: the server's scripts' shares where the
// class has them, for the rank or its first one, else those of the spell's data.
func (k *Kit) Power(a *coac.Ability, i int, periodic bool, spell *core.Spell) float64 {
	c, ok := k.Coefficients[Effect{a.ID, i}]
	if !ok {
		c, ok = k.Coefficients[Effect{k.First(a), i}]
	}
	if !ok {
		c.SP, c.AP = a.Coefficients(i, periodic)
		if a.DmgClass == coac.DmgClassRanged {
			c.AP, c.RAP = 0, c.AP
		}
	}
	power := c.AP * spell.MeleeAttackPower()
	if c.RAP != 0 {
		power += c.RAP * k.G.GetStat(stats.RangedAttackPower)
	}
	if c.SP != 0 {
		power += c.SP * k.SpellPower(a, spell)
	}
	for _, s := range []struct {
		stat  stats.Stat
		share float64
	}{
		{stats.Strength, c.Strength}, {stats.Agility, c.Agility}, {stats.Stamina, c.Stamina},
		{stats.Intellect, c.Intellect}, {stats.Spirit, c.Spirit},
	} {
		if s.share != 0 {
			power += s.share * k.G.GetStat(s.stat)
		}
	}
	return power
}

// SpellPower is the character's spell power for the spell.
func (k *Kit) SpellPower(a *coac.Ability, spell *core.Spell) float64 {
	power := spell.SpellPower()
	if k.MorePower != nil {
		power += k.MorePower(a, spell)
	}
	return power
}

// Rolled is a hit of effect i, with what the character's stats add, for a Strike's Base.
func (k *Kit) Rolled(a *coac.Ability, i int) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, i) + k.Power(a, i, false, spell)
	}
}

// DamageEffect is the index of the spell's first effect that deals direct damage of its own.
func DamageEffect(a *coac.Ability) int {
	for _, e := range a.Effects() {
		if e.Type == coac.EffectSchoolDamage || e.Type == coac.EffectHealthLeech {
			return e.Index
		}
	}
	return 0
}

// isDamage says whether the effect deals direct damage.
func isDamage(effect int) bool {
	switch effect {
	case coac.EffectSchoolDamage, coac.EffectHealthLeech, coac.EffectWeaponDamage, coac.EffectWeaponDamageNoschool,
		coac.EffectNormalizedWeaponDmg, coac.EffectWeaponPercentDamage:
		return true
	}
	return false
}

// Around registers effect i of the spell as a strike that another spell or a talent casts, on as many
// enemies as its data says, or every one near for a spell of an area.
func (k *Kit) Around(id, i int) *core.Spell {
	a := k.Ability(id)
	return k.Free(Strike{A: a, Base: k.Rolled(a, i)})
}
