package barbarian

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// How the Barbarian's spells hit. A strike is one spell, its cost, gate and hits; what talents and debuffs
// add to a hit depends on the spell and the target, and is worked out as it lands.

// strike is how one of the Barbarian's damaging spells is played.
type strike struct {
	a *coac.Ability
	// base is a hit's damage before any modifier.
	base func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64
	// targets are how many enemies it hits (1 for nil, every one for 0).
	targets func() int
	// nth is what the hit on the nth enemy, from 0, is multiplied by; nil for 1.
	nth func(n int) float64
	// mult and crit are what the moment adds to the damage, as a multiplier, and to the crit chance, in
	// percent.
	mult func(sim *core.Simulation, target *core.Unit) float64
	crit func(sim *core.Simulation, target *core.Unit) float64
	// when is what else it asks of a cast.
	when core.CanCastCondition
	// before runs as it's cast, then each as a hit lands, then done once they all have, with how many did.
	before func(sim *core.Simulation, target *core.Unit)
	each   func(sim *core.Simulation, target *core.Unit, crit bool, dealt float64)
	done   func(sim *core.Simulation, target *core.Unit, landed int)
}

// fire registers the strike as a spell of the rotation's.
func (b *Barbarian) fire(s strike) *core.Spell {
	config := b.hitSpell(s.a)
	config.ExtraCastCondition = b.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		b.strike(sim, target, spell, s, true)
	}
	return b.register(config, s.a)
}

// free registers the strike as one another spell or a talent casts: no cost, cooldown or gate.
func (b *Barbarian) free(s strike) *core.Spell {
	config := triggered(b.hitSpell(s.a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		b.strike(sim, target, spell, s, false)
	}
	return b.g.RegisterSpell(config)
}

// strike plays a cast of the strike. cast says whether the character cast it, rather than another spell.
func (b *Barbarian) strike(sim *core.Simulation, target *core.Unit, spell *core.Spell, s strike, cast bool) {
	if s.before != nil {
		s.before(sim, target)
	}
	most := 1
	if s.targets != nil {
		most = s.targets()
	}
	landed := 0
	for _, t := range b.enemies(target, most) {
		mult, crit := 1.0, 0.0
		if s.nth != nil {
			mult *= s.nth(landed)
		}
		if s.mult != nil {
			mult *= s.mult(sim, t)
		}
		if s.crit != nil {
			crit += s.crit(sim, t)
		}
		hit, wasCrit, dealt := b.hit(sim, spell, s.a, t, s.base(sim, spell, t), mult, crit)
		if !hit {
			continue
		}
		landed++
		if s.each != nil {
			s.each(sim, t, wasCrit, dealt)
		}
		if wasCrit && s.a.DmgClass == coac.DmgClassRanged {
			b.rangedCrit(sim)
		}
		if wasCrit {
			b.rhythm(sim, s.a, cast)
		}
	}
	if landed > 0 && s.a.DmgClass == coac.DmgClassRanged && s.a.ID != berserkerThrow {
		b.hurled(sim, target)
	}
	if s.done != nil {
		s.done(sim, target, landed)
	}
}

// hit deals base damage to the target by the spell's damage class, mult times, with crit percent more
// crit chance. It says whether it landed, whether it crit and for how much.
func (b *Barbarian) hit(sim *core.Simulation, spell *core.Spell, a *coac.Ability, target *core.Unit, base, mult, crit float64) (landed, wasCrit bool, dealt float64) {
	if spell.SpellSchool == core.SpellSchoolPhysical {
		mult *= b.armorIgnored(target, spell)
	}
	crit += b.moreCrit(sim, spell, a, target)
	crits := spell.CritMultiplier
	spell.CritMultiplier = 1 + (crits-1)*(1+b.moreCritDamage)
	spell.BonusCritRating += crit * core.CritRatingPerCritChance
	was := spell.DamageMultiplier
	spell.DamageMultiplier *= mult
	result := spell.CalcDamage(sim, target, base, attack(spell, a))
	spell.DamageMultiplier = was
	spell.BonusCritRating -= crit * core.CritRatingPerCritChance
	spell.CritMultiplier = crits

	// What follows reads these after the result is given back.
	landed, wasCrit, dealt = result.Landed(), result.DidCrit(), result.Damage
	spell.DealDamage(sim, result)
	return landed, wasCrit, dealt
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell of the class's.
func (b *Barbarian) moreCrit(sim *core.Simulation, spell *core.Spell, a *coac.Ability, t *core.Unit) float64 {
	crit := 0.0
	if b.has(skullseeker) && healthy(sim) {
		crit += b.value(skullseeker, 0)
	}
	if b.has(overkill) && sim.IsExecutePhase20() && b.masks(overkill, 0, a) {
		crit += b.value(overkill, 0)
	}
	if up(b.enrage) && spell.SpellSchool == core.SpellSchoolFrost && b.has(ancestorsFury) {
		crit += b.value(ancestorsFury, 1)
	}
	if id := b.rank(frothingSavage2, frothingSavage1); id != 0 && (spear(a) || a.Affects(familyBarbarian, axeMask)) && b.bleeding(t) {
		crit += b.value(id, 0)
	}
	return crit
}

// healthy says whether the target is above 80% health, which falls as the fight goes.
func healthy(sim *core.Simulation) bool { return sim.GetRemainingDurationPercent() > 0.8 }

// armorIgnored is what Guts Splatter multiplies a physical spell's hit by on a target whose guts are
// spilling: the server takes the share off the whole of its armor (MOD_IGNORE_TARGET_RESIST's kin, 338).
func (b *Barbarian) armorIgnored(target *core.Unit, spell *core.Spell) float64 {
	id := b.rank(gutsSplatter2, gutsSplatter1)
	if id == 0 || !b.guts.up(target) {
		return 1
	}
	share := b.value(map[int]int{gutsSplatter1: gutsDebuff1, gutsSplatter2: gutsDebuff2}[id], 0) / 100
	armor := target.PseudoStats.ArmorMultiplier
	before := b.g.AttackTables[target.UnitIndex].GetArmorDamageModifier(spell)
	target.PseudoStats.ArmorMultiplier *= 1 - share
	after := b.g.AttackTables[target.UnitIndex].GetArmorDamageModifier(spell)
	target.PseudoStats.ArmorMultiplier = armor
	return after / before
}

// masks says whether effect i of the spell id is for the ability's family.
func (b *Barbarian) masks(id, i int, a *coac.Ability) bool {
	for _, e := range b.spells.Spell(id).Effects() {
		if e.Index == i {
			return a.Affects(familyBarbarian, e.ClassMask)
		}
	}
	return false
}

// hitSpell is the config of a spell whose one sim spell is both the cast and its hit.
func (b *Barbarian) hitSpell(a *coac.Ability) core.SpellConfig {
	config := b.g.DamageSpellConfig(a)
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
		config.CritMultiplier = b.g.MeleeCritMultiplier(1, bonus)
	case coac.DmgClassRanged:
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = b.g.MeleeCritMultiplier(1, bonus)
	default:
		config.ProcMask = core.ProcMaskSpellDamage
		config.CritMultiplier = b.g.SpellCritMultiplier(1, bonus)
	}
	return config
}

// triggered takes the cast out of a spell another one casts: no cost, cooldown or GCD, and a rotation
// can't name it.
func triggered(config core.SpellConfig) core.SpellConfig {
	config.Cast = core.CastConfig{}
	config.EnergyCost = core.EnergyCostOptions{}
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.ExtraCastCondition = nil
	return config
}

// gate is what the server asks of a cast besides its cost and cooldown.
func (b *Barbarian) gate(s strike) core.CanCastCondition {
	cond := b.g.Resource.Gate(int32(s.a.ID), nil)
	away := b.outOfReach(s.a)
	enraged := s.a.CasterAuraState == auraStateEnrage
	return func(sim *core.Simulation, target *core.Unit) bool {
		if away || enraged && !b.enraged() || s.when != nil && !s.when(sim, target) {
			return false
		}
		return cond == nil || cond(sim, target)
	}
}

// auraStateEnrage is the caster's aura state that Smash, Berserker Axe, Outrage and Ancestral Roar ask for.
const auraStateEnrage = 17

// outOfReach says whether the spell can't be cast from where the spec stands: a melee one from afar, or
// one with a least range in melee reach.
func (b *Barbarian) outOfReach(a *coac.Ability) bool {
	if b.spells.IsPositive(a.Spell) {
		return false
	}
	if b.afar() {
		return a.DmgClass == coac.DmgClassMelee && b.spells.FirstRank(a.ID) != berserkerRush
	}
	return a.Range != nil && a.Range.MinHostile > 0
}

// utility is the config of a spell that deals no damage: its cast, cost and gate.
func (b *Barbarian) utility(a *coac.Ability) core.SpellConfig {
	config := b.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	if energy := a.Energy(); energy > 0 {
		config.EnergyCost = core.EnergyCostOptions{Cost: energy}
	}
	config.ExtraCastCondition = b.gate(strike{a: a})
	return config
}

// energyCost is a spell's Energy, which the buffs on the character can change as a fight goes.
type energyCost struct {
	core.SpellCost
	base  float64
	share func() float64
}

func (e *energyCost) MeetsRequirement(sim *core.Simulation, spell *core.Spell) bool {
	spell.DefaultCast.Cost = e.base * max(0, e.share())
	spell.CurCast.Cost = spell.DefaultCast.Cost
	return e.SpellCost.MeetsRequirement(sim, spell)
}

// register registers the spell with what changes as the fight goes: its cost, by the buffs on the
// character, and its GCD, shorter while it's Enraged (Barbaric Rage).
func (b *Barbarian) register(config core.SpellConfig, a *coac.Ability) *core.Spell {
	base := max(0, config.EnergyCost.Cost-b.headhunterCut(a))
	config.EnergyCost.Cost = base
	if config.Cast.DefaultCast.GCD > 0 {
		config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) {
			if b.enraged() {
				cast.GCD = b.enragedGCD(a, cast.GCD)
			}
		}
	}
	spell := b.g.RegisterSpell(config)
	if base > 0 && spell.Cost != nil {
		spell.Cost = &energyCost{SpellCost: spell.Cost, base: base, share: func() float64 { return b.costShare(a) }}
	}
	return spell
}

// headhunterCut is the Energy the level 10 passive Headhunter takes off Throw Weapon, Maiming Spear and
// Whirling Advance. The server has it in an aura the talent brings (706432), which the data doesn't link.
func (b *Barbarian) headhunterCut(a *coac.Ability) float64 {
	if b.has(headhunter) && b.masks(headhunterEffects, 1, a) {
		return -b.value(headhunterEffects, 1)
	}
	return 0
}

// costShare is what the buffs on the character leave of the spell's cost. Carnage's cut adds to the
// talents' (MOD_POWER_COST_SCHOOL_PCT), and You Want Axe? comes after.
func (b *Barbarian) costShare(a *coac.Ability) float64 {
	share := 1.0
	if up(b.carnage) {
		if always := b.g.CostMultiplier(a.SchoolMask); always > 0 {
			share = (always + b.value(carnage, 0)/100) / always
		}
	}
	if up(b.axes) && b.axes.GetStacks() > 0 && b.masks(wantAxeBuff, 1, a) {
		share *= 1 + b.value(wantAxeBuff, 1)/100
	}
	return share
}

// barbarianFamily is the spell family of the class's spells (CLASS_BARBARIAN + 6).
const barbarianFamily = 18

// rhythm is Battle Rhythm on a crit: Energy for one of a spell the character cast, or of the class's that another
// spell cast, at most once a moment, so a Smash that crits with both hands or a Whirl that crits on many enemies
// gives it once (live-2026-12-19.2).
func (b *Barbarian) rhythm(sim *core.Simulation, a *coac.Ability, cast bool) {
	if !b.has(battleRhythm) || !cast && a.SpellFamilyName != barbarianFamily || b.rhythmAt == sim.CurrentTime {
		return
	}
	b.rhythmAt = sim.CurrentTime
	b.gainEnergy(sim, b.value(battleRhythmEnergy, 0))
}

// gainEnergy gives the character Energy.
func (b *Barbarian) gainEnergy(sim *core.Simulation, amount float64) {
	if amount > 0 {
		b.g.AddEnergy(sim, amount, b.energy)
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

func (b *Barbarian) thrown(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
	if !b.g.HasRangedWeapon() {
		return 0
	}
	return b.g.AutoAttacks.Ranged().CalculateNormalizedWeaponDamage(sim, spell.RangedAttackPower(target))
}

func (b *Barbarian) mainHand(sim *core.Simulation, spell *core.Spell) float64 {
	if !b.g.HasMHWeapon() {
		return 0
	}
	return b.g.AutoAttacks.MH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower())
}

// offHand is a roll of the off hand weapon, which deals half.
func (b *Barbarian) offHand(sim *core.Simulation, spell *core.Spell) float64 {
	return b.g.AutoAttacks.OH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) / 2
}

// weaponHit is a weapon strike's damage from the roll of its weapon. The server goes through the spell's
// effects in order, flat damage and percent of what there is so far alike (Spell::EffectWeaponDmg), but for
// the spells it has the percent come first for (AscensionFlatAfterWeaponPercent). more is flat damage its
// scripts add, and hand what the off hand leaves of it all, which the roll has already.
func weaponHit(a *coac.Ability, roll, more, hand float64) float64 {
	pct, flat := 1.0, more*hand
	for _, e := range a.Effects() {
		switch e.Type {
		case coac.EffectWeaponPercentDamage:
			pct *= a.Value(e.Index) / 100
			if !percentFirst(a.ID) {
				flat *= a.Value(e.Index) / 100
			}
		case coac.EffectNormalizedWeaponDmg:
			flat += a.Value(e.Index) * hand
		}
	}
	return roll*pct + flat
}

// percentFirst says whether the server takes the spell's percent of the weapon before its flat damage,
// whatever their order: every rank of Smash, Throw Weapon, Brutal Swing, Decapitate, Headhunter's, Barbed
// and Impaling Spear, and Javelin Toss (FlatAfterWeaponPercent in AscensionBarbarianCompletion.cpp).
func percentFirst(id int) bool {
	for _, ranks := range [][2]int{
		{801755, 801755}, {501027, 501035}, {570724, 570724}, {578277, 578285},
		{804136, 804136}, {806876, 806881}, {572614, 572614},
		{500913, 500913}, {500996, 501002},
		{804414, 804414}, {806905, 806908}, {573228, 573228},
		{804137, 804137}, {503402, 503407}, {504712, 504712},
		{560881, 560881}, {560555, 560559},
		{500984, 500984}, {503088, 503093},
		{504217, 504217},
	} {
		if id >= ranks[0] && id <= ranks[1] {
			return true
		}
	}
	return false
}

// rap and ap are the character's attack powers.
func (b *Barbarian) rap() float64 { return b.g.GetStat(stats.RangedAttackPower) }
func (b *Barbarian) ap() float64  { return b.g.GetStat(stats.AttackPower) }

// copySpell is one of the server's copies (IGNORE_CASTER_MODIFIERS): damage that's a share of another
// hit's, which no modifier, crit or armor changes again.
func (b *Barbarian) copySpell(id int) *core.Spell {
	config := triggered(b.hitSpell(b.ability(id)))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	return b.g.RegisterSpell(config)
}

// copyHit deals the copy's damage to the target. PvE Power scales it again, as on the server.
func copyHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeAlwaysHit)
}

// targetAuras are an aura on each enemy.
func (b *Barbarian) targetAuras(label string, id int, config func(*core.Unit, *core.Aura)) core.AuraArray {
	s := b.spells.Spell(id)
	return b.g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: b.duration(id)}
		if s.StackAmount > 1 {
			aura.MaxStacks = int32(s.StackAmount)
		}
		if config != nil {
			config(t, &aura)
		}
		return t.RegisterAura(aura)
	})
}

// armorCut is a debuff that takes a share of the target's armor for each stack (MOD_RESISTANCE_PCT). Only
// the strongest of them counts (the server's stack group 1015, Major Armor Debuffs).
func (b *Barbarian) armorCut(label string, id int) core.AuraArray {
	each := -b.value(id, 0) / 100
	auras := b.targetAuras(label, id, func(_ *core.Unit, aura *core.Aura) {
		aura.OnStacksChange = func(aura *core.Aura, sim *core.Simulation, _, stacks int32) {
			aura.ExclusiveEffects[0].SetPriority(sim, each*float64(stacks))
		}
	})
	for _, aura := range auras {
		if aura == nil {
			continue
		}
		// Its priority is the share it takes.
		aura.NewExclusiveEffect(majorArmor, false, core.ExclusiveEffect{
			OnGain: func(ee *core.ExclusiveEffect, _ *core.Simulation) {
				ee.Aura.Unit.PseudoStats.ArmorMultiplier *= 1 - ee.Priority
			},
			OnExpire: func(ee *core.ExclusiveEffect, _ *core.Simulation) {
				ee.Aura.Unit.PseudoStats.ArmorMultiplier /= 1 - ee.Priority
			},
		})
	}
	return auras
}

// majorArmor is the category of the server's Major Armor Debuffs.
const majorArmor = "Major Armor Debuffs"

// buff is an aura of the spell's on the character, doing nothing on its own.
func (b *Barbarian) buff(label string, id int) *core.Aura {
	aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: b.duration(id)}
	if n := b.spells.Spell(id).StackAmount; n > 1 {
		aura.MaxStacks = int32(n)
	}
	return b.g.RegisterAura(aura)
}

// hasted has the aura speed the character's attacks, melee and ranged or melee alone, by pct.
func (b *Barbarian) hasted(aura *core.Aura, pct float64, ranged bool) *core.Aura {
	speed := b.g.MultiplyMeleeSpeed
	if ranged {
		speed = b.g.MultiplyAttackSpeed
	}
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { speed(sim, 1+pct/100) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { speed(sim, 1/(1+pct/100)) })
	return aura
}

// critChance is pct more chance to crit with attacks and spells.
func critChance(pct float64) stats.Stats {
	return stats.Stats{stats.MeleeCrit: pct * core.CritRatingPerCritChance, stats.SpellCrit: pct * core.CritRatingPerCritChance}
}

// up says whether the aura is there and active.
func up(aura *core.Aura) bool { return aura != nil && aura.IsActive() }

// on says whether the aura is there and on the target.
func on(auras core.AuraArray, target *core.Unit) bool { return auras != nil && up(auras.Get(target)) }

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

// readyAt is when the spell's cooldowns are over.
func readyAt(spell *core.Spell) time.Duration {
	at := time.Duration(0)
	for _, cd := range []core.Cooldown{spell.CD, spell.SharedCD} {
		if cd.Timer != nil {
			at = max(at, cd.ReadyAt())
		}
	}
	return at
}

// sooner takes time off what's left of the spell's cooldowns, and ready all of it.
func sooner(sim *core.Simulation, spell *core.Spell, by time.Duration) {
	cooldowns(sim, spell, func(left time.Duration) time.Duration { return left - by })
}

func ready(sim *core.Simulation, spell *core.Spell) { sooner(sim, spell, math.MaxInt64/4) }

// scheduled is the action of a thing that happens once, d from now.
func scheduled(sim *core.Simulation, d time.Duration, do func(*core.Simulation)) *core.PendingAction {
	return core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + d, Priority: core.ActionPriorityDOT, OnAction: do})
}
