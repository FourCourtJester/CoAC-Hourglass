package ranger

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// How the Ranger's spells hit. A shot (or a strike) is one spell, its cost, gate and hits; what talents
// and debuffs add to a hit depends on the spell and the target, and is worked out as it lands.

// shot is how one of the Ranger's damaging spells is played.
type shot struct {
	a *coac.Ability
	// base is a hit's damage before any modifier.
	base func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64
	// targets are how many enemies it hits (1 for 0), and falloff what each after the first takes of the
	// one before (1 for 0).
	targets func() int
	falloff float64
	// mult and crit are what the moment adds to the damage, as a multiplier, and to the crit chance, in
	// percent.
	mult func(sim *core.Simulation, target *core.Unit) float64
	crit func(sim *core.Simulation, target *core.Unit) float64
	// pierces is the share of the target's armor it ignores, 0 to 1.
	pierces float64
	// gains is how much Advantage casting it gives. A spell of the resource's tables has its there.
	gains int
	// stealthy is a spell that needs Elude.
	stealthy bool
	// when is what else it asks of a cast.
	when core.CanCastCondition
	// before runs as it's cast, then each as a hit lands, then done once they all have.
	before func(sim *core.Simulation, target *core.Unit)
	each   func(sim *core.Simulation, target *core.Unit, crit bool, dealt float64)
	done   func(sim *core.Simulation, target *core.Unit)
	// cast is the cast's own config, changed.
	cast func(*core.SpellConfig)
}

// spends says whether the spell consumes Advantage: the server has it ask for the aura.
func spends(a *coac.Ability) bool { return a.CasterAuraSpell == advantageStacks }

// fire registers the shot as a spell of the rotation's.
func (r *Ranger) fire(s shot) *core.Spell {
	config := r.hitSpell(s.a)
	config.ExtraCastCondition = r.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		r.shoot(sim, target, spell, s, true)
	}
	if s.cast != nil {
		s.cast(&config)
	}
	return r.focusSpell(config, s.a)
}

// free registers the shot as one another spell or a talent casts: no cost, cooldown or gate, and the
// casts' events leave it alone.
func (r *Ranger) free(s shot) *core.Spell {
	config := triggered(r.hitSpell(s.a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		r.shoot(sim, target, spell, s, false)
	}
	return r.g.RegisterSpell(config)
}

// shoot plays a cast of the shot: its hits, then the Advantage it gives or spends. cast says whether the
// character cast it, rather than another spell.
func (r *Ranger) shoot(sim *core.Simulation, target *core.Unit, spell *core.Spell, s shot, cast bool) {
	if s.before != nil {
		s.before(sim, target)
	}
	if cast && s.gains > 0 {
		r.gainAdvantage(sim, s.gains)
	}
	n := 1
	if s.targets != nil {
		n = max(1, s.targets())
	}
	fall := 1.0
	landed := false
	if cast {
		defer r.castOn(target)()
	}
	for _, t := range r.enemies(target, n) {
		mult, crit := fall*r.against(t, s.a), 0.0
		if s.mult != nil {
			mult *= s.mult(sim, t)
		}
		if s.crit != nil {
			crit += s.crit(sim, t)
		}
		if up(r.elude) && r.has(woodlandStalker) {
			crit += r.eludeCrit()
		}
		hit, wasCrit, dealt := r.hit(sim, spell, s.a, t, s.base(sim, spell, t), mult, crit, s.pierces)
		if s.falloff != 0 {
			fall *= s.falloff
		}
		if !hit {
			continue
		}
		landed = true
		if s.each != nil {
			s.each(sim, t, wasCrit, dealt)
		}
		if cast {
			r.abilityHit(sim, spell, s.a, t, wasCrit, dealt)
		}
	}
	if s.done != nil {
		s.done(sim, target)
	}
	if cast {
		r.leaveElude(sim)
		r.castDone(sim, target, s.a, landed)
	}
}

// hit deals base damage to the target by the spell's damage class, mult times, with crit percent more
// crit chance and ignoring a share of armor. It says whether it landed, whether it crit and for how much.
func (r *Ranger) hit(sim *core.Simulation, spell *core.Spell, a *coac.Ability, target *core.Unit, base, mult, crit, pierces float64) (landed, wasCrit bool, dealt float64) {
	if spell.SpellSchool == core.SpellSchoolPhysical {
		mult *= r.armorIgnored(sim, target, spell, pierces, a)
	}
	crits := spell.CritMultiplier
	spell.CritMultiplier = 1 + (crits-1)*r.critBonus(sim)
	spell.BonusCritRating += crit * core.CritRatingPerCritChance
	spell.DamageMultiplier *= mult
	result := spell.CalcDamage(sim, target, base, attack(spell, a))
	spell.DamageMultiplier /= mult
	spell.BonusCritRating -= crit * core.CritRatingPerCritChance
	spell.CritMultiplier = crits

	landed, wasCrit, dealt = result.Landed(), result.DidCrit(), result.Damage
	spell.DealDamage(sim, result)
	return landed, wasCrit, dealt
}

// critBonus is what auras on the character multiply a crit's bonus by now.
func (r *Ranger) critBonus(sim *core.Simulation) float64 {
	bonus := 0.0
	if up(r.quiver[skirmishersQuiver]) {
		bonus += r.value(skirmishersQuiver, 1)
	}
	if r.coordination != nil {
		bonus += float64(r.coordination.GetStacks())
	}
	if r.has(dastardly) {
		if sim.IsExecutePhase20() || healthy(sim) {
			bonus += r.value(dastardly, 0)
		}
	}
	return 1 + bonus/100
}

// healthy says whether the target is above 80% health, which falls as the fight goes.
func healthy(sim *core.Simulation) bool { return sim.GetRemainingDurationPercent() > 0.8 }

// armorIgnored is what ignoring a share of the target's armor multiplies a physical hit by.
func (r *Ranger) armorIgnored(sim *core.Simulation, target *core.Unit, spell *core.Spell, pierces float64, a *coac.Ability) float64 {
	if r.has(skirmisher) && r.poisoned(target) && r.masks(skirmisher, 2, a) {
		pierces = 1 - (1-pierces)*(1-r.value(skirmisher, 2)/100)
	}
	if up(r.beatdown) && r.masks(beatdownReady, 0, a) {
		pierces = 1
		r.beatdown.Deactivate(sim)
	}
	if pierces <= 0 {
		return 1
	}
	table := r.g.AttackTables[target.UnitIndex]
	armor := target.Armor() * (1 - pierces)
	reduction := math.Min(armor/(armor+core.ClassicArmorConstant(r.g.Level)), 0.75)
	return (1 - reduction) / table.GetArmorDamageModifier(spell)
}

// masks says whether effect i of the spell id is for the ability's family.
func (r *Ranger) masks(id, i int, a *coac.Ability) bool {
	for _, e := range r.spells.Spell(id).Effects() {
		if e.Index == i {
			return a.Affects(familyRanger, e.ClassMask)
		}
	}
	return false
}

// hitSpell is the config of a spell whose one sim spell is both the cast and its hit.
func (r *Ranger) hitSpell(a *coac.Ability) core.SpellConfig {
	config := r.g.DamageSpellConfig(a)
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
		config.CritMultiplier = r.g.MeleeCritMultiplier(1, bonus)
	case coac.DmgClassRanged:
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = r.g.MeleeCritMultiplier(1, bonus)
	default:
		config.ProcMask = core.ProcMaskSpellDamage
		config.CritMultiplier = r.g.SpellCritMultiplier(1, bonus)
	}
	return config
}

// triggered takes the cast out of a spell another one casts: no cost, cooldown or GCD, and a rotation
// can't name it.
func triggered(config core.SpellConfig) core.SpellConfig {
	config.Cast = core.CastConfig{}
	config.EnergyCost = core.EnergyCostOptions{}
	config.ManaCost = core.ManaCostOptions{}
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.ProcMask |= core.ProcMaskSuppressedProc
	config.ExtraCastCondition = nil
	return config
}

// gate is what the server asks of a cast besides its cost and cooldown.
func (r *Ranger) gate(s shot) core.CanCastCondition {
	cond := r.g.Resource.Gate(int32(s.a.ID), nil)
	spender := spends(s.a)
	tooFar := r.tooFar(s.a)
	return func(sim *core.Simulation, target *core.Unit) bool {
		switch {
		case tooFar, spender && r.g.Resource.Stacks() == 0, s.stealthy && !r.hidden():
			return false
		case s.when != nil && !s.when(sim, target):
			return false
		}
		return cond == nil || cond(sim, target)
	}
}

// tooFar says whether the spell is a melee one that an archer can't cast from where it stands. A bow
// can't be fired in melee reach, and a spec with Auto Shot in its rules fires it all fight. Instinct is
// of the melee class too, but it's for the character itself.
func (r *Ranger) tooFar(a *coac.Ability) bool {
	return r.g.Coac.FightsAtRange() && a.DmgClass == coac.DmgClassMelee && !r.spells.IsPositive(r.spells.Spell(a.ID))
}

// utility is the config of a spell that deals no damage: its cast, cost and gate.
func (r *Ranger) utility(a *coac.Ability) core.SpellConfig {
	config := r.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	// A Ranger has no mana, which Wild Blessing asks for: the server has it cost nothing then.
	config.ManaCost = core.ManaCostOptions{}
	if focus := a.Energy(); focus > 0 {
		config.EnergyCost = core.EnergyCostOptions{Cost: focus}
	}
	config.ExtraCastCondition = r.gate(shot{a: a})
	return config
}

// focusCost is a spell's Focus, which the buffs on the character can change as a fight goes.
type focusCost struct {
	core.SpellCost
	base  float64
	share func() float64
}

func (f *focusCost) MeetsRequirement(sim *core.Simulation, spell *core.Spell) bool {
	spell.DefaultCast.Cost = f.base * max(0, f.share())
	spell.CurCast.Cost = spell.DefaultCast.Cost
	return f.SpellCost.MeetsRequirement(sim, spell)
}

// focusSpell registers the spell with a cost that the buffs on the character change.
func (r *Ranger) focusSpell(config core.SpellConfig, a *coac.Ability) *core.Spell {
	base := config.EnergyCost.Cost
	spell := r.g.RegisterSpell(config)
	if base > 0 && spell.Cost != nil {
		spell.Cost = &focusCost{SpellCost: spell.Cost, base: base, share: func() float64 { return r.costShare(a) }}
	}
	return spell
}

// costShare is what the buffs on the character leave of the spell's cost. The server adds up those that
// are for every spell (MOD_POWER_COST_SCHOOL_PCT).
func (r *Ranger) costShare(a *coac.Ability) float64 {
	all := 0.0
	if up(r.quiver[lightQuiver]) && !r.planned {
		all += r.value(lightQuiver, 2)
	}
	if up(r.skirmish) {
		all += r.value(skirmish, 2)
	}
	if up(r.horns[hornOfPerseverance]) {
		all += r.value(hornOfPerseverance, 0)
	}
	mult := 1 + all/100
	if up(r.ready) && r.spells.FirstRank(a.ID) == quickShot {
		mult *= r.falconCost
		if up(r.freeFalcon) {
			return 0
		}
	}
	if up(r.playing) && r.spells.FirstRank(a.ID) == assault {
		mult *= r.punchCost
	}
	if up(r.threaded) && r.masks(threadedBuff, 1, a) {
		mult *= max(0, 1+r.value(threadedBuff, 1)/100*float64(r.threaded.GetStacks()))
	}
	return mult
}

// gainFocus gives the character Focus.
func (r *Ranger) gainFocus(sim *core.Simulation, amount float64, metrics *core.ResourceMetrics) {
	if amount > 0 {
		r.g.AddEnergy(sim, amount, metrics)
	}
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

// The weapons' rolls, normalized, with attack power.

func (r *Ranger) bow(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
	if !r.g.HasRangedWeapon() {
		return 0
	}
	return r.g.AutoAttacks.Ranged().CalculateNormalizedWeaponDamage(sim, spell.RangedAttackPower(target))
}

func (r *Ranger) mainHand(sim *core.Simulation, spell *core.Spell) float64 {
	if !r.g.HasMHWeapon() {
		return 0
	}
	return r.g.AutoAttacks.MH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower())
}

// offHandRoll is a roll of the off hand weapon, which deals half.
func (r *Ranger) offHandRoll(sim *core.Simulation, spell *core.Spell) float64 {
	return r.g.AutoAttacks.OH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) / 2 * r.offHandMultiplier()
}

// rap and ap are the character's attack powers.
func (r *Ranger) rap() float64 { return r.g.GetStat(stats.RangedAttackPower) }
func (r *Ranger) ap() float64  { return r.g.GetStat(stats.AttackPower) }

// copySpell is one of the server's copies (IGNORE_CASTER_MODIFIERS): damage that's a share of another
// hit's, which no modifier or crit changes again.
func (r *Ranger) copySpell(id int) *core.Spell {
	config := triggered(r.hitSpell(r.ability(id)))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	return r.g.RegisterSpell(config)
}

// copyHit deals the copy's damage to the target. The amount is a share of a hit as dealt, PvE Power and
// all, and the copies take it as it is (AscensionInheritsPowerScaling, live-2026-12-20).
func copyHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.CalcAndDealDamage(sim, target, amount/core.PvePowerDamageMultiplier(spell.Unit, target), spell.OutcomeAlwaysHit)
}

// targetAuras are an aura on each enemy.
func (r *Ranger) targetAuras(label string, id int, config func(*core.Unit, *core.Aura)) core.AuraArray {
	s := r.spells.Spell(id)
	return r.g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: r.duration(id)}
		if s.StackAmount > 1 {
			aura.MaxStacks = int32(s.StackAmount)
		}
		if config != nil {
			config(t, &aura)
		}
		return t.RegisterAura(aura)
	})
}

// on says whether the aura is there and on the target.
func on(auras core.AuraArray, target *core.Unit) bool { return auras != nil && up(auras.Get(target)) }

// buff is an aura of the spell's on the character, doing nothing on its own.
func (r *Ranger) buff(label string, id int) *core.Aura {
	aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: r.duration(id)}
	if n := r.spells.Spell(id).StackAmount; n > 1 {
		aura.MaxStacks = int32(n)
	}
	return r.g.RegisterAura(aura)
}

// statBuff is a buff that gives the character stats while it's up.
func (r *Ranger) statBuff(label string, id int, bonus stats.Stats) *core.Aura {
	aura := r.buff(label, id)
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { r.g.AddStatsDynamic(sim, bonus) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { r.g.AddStatsDynamic(sim, bonus.Multiply(-1)) })
	return aura
}

// critChance is pct more chance to crit with attacks and spells.
func critChance(pct float64) stats.Stats {
	return stats.Stats{stats.MeleeCrit: pct * core.CritRatingPerCritChance, stats.SpellCrit: pct * core.CritRatingPerCritChance}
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

// drop takes a stack off the aura, and the last one ends it.
func drop(sim *core.Simulation, aura *core.Aura) {
	if aura.GetStacks() > 1 {
		aura.RemoveStack(sim)
	} else {
		aura.Deactivate(sim)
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

// scheduled is the action of a thing that happens once, d from now.
func scheduled(sim *core.Simulation, d time.Duration, do func(*core.Simulation)) *core.PendingAction {
	return core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + d, Priority: core.ActionPriorityDOT, OnAction: do})
}
