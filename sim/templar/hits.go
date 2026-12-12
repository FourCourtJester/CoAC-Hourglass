package templar

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// How the Templar's spells hit. A strike is one spell, its cost, gate and hits; what the Oaths, talents and
// debuffs add to a hit depends on the spell and the target, and is worked out as it lands.

// strike is how one of the Templar's damaging spells is played.
type strike struct {
	a *coac.Ability
	// base is a hit's damage before any modifier.
	base func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64
	// targets are how many enemies it hits (those it jumps to for nil, every one for 0).
	targets func() int
	// mult and crit are what the moment adds to the damage, as a multiplier, and to the crit chance, in
	// percent, besides what it adds to every spell of the class (moreDamage, moreCrit).
	mult func(sim *core.Simulation, target *core.Unit) float64
	crit func(sim *core.Simulation, target *core.Unit) float64
	// when is what else it asks of a cast, and cost what the moment leaves of its cost.
	when core.CanCastCondition
	cost func() float64
	// each runs for every enemy struck, once its damage is dealt, and done once they all have been. cast
	// says whether the character cast it, rather than another spell.
	each func(sim *core.Simulation, hit blow)
	done func(sim *core.Simulation, target *core.Unit)
}

// blow is how a strike came out on one enemy.
type blow struct {
	target *core.Unit
	cast   bool
	landed bool
	crit   bool
	dealt  float64
}

// fire registers the strike as a spell of the rotation's. Once it has landed comes what its cast brings:
// Oaths granted and broken (sworn and broken in oaths.go).
func (t *Templar) fire(s strike) *core.Spell {
	config := t.hitSpell(s.a)
	config.ExtraCastCondition = t.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		oaths := t.chain.GetStacks()
		t.strike(sim, target, spell, s, true)
		t.cast(sim, target, s.a, oaths)
	}
	return t.register(config, s)
}

// free registers the strike as one another spell or a talent casts: no cost, cooldown or gate.
func (t *Templar) free(s strike) *core.Spell {
	config := triggered(t.hitSpell(s.a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		t.strike(sim, target, spell, s, false)
	}
	return t.named(t.g.RegisterSpell(config), s.a)
}

// turned registers the strike as a spell that has the place of another's button for a while: a cast of the
// character's, with that button's cost and cooldown.
func (t *Templar) turned(s strike) *core.Spell {
	config := triggered(t.hitSpell(s.a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		oaths := t.chain.GetStacks()
		t.strike(sim, target, spell, s, true)
		t.cast(sim, target, s.a, oaths)
	}
	spell := t.named(t.g.RegisterSpell(config), s.a)
	t.byHand[spell] = true
	return spell
}

// named keeps the data behind the sim's spell.
func (t *Templar) named(spell *core.Spell, a *coac.Ability) *core.Spell {
	t.data[spell] = a
	return spell
}

// strike plays a cast of the strike.
func (t *Templar) strike(sim *core.Simulation, target *core.Unit, spell *core.Spell, s strike, cast bool) {
	most := 0
	if s.targets != nil {
		most = s.targets()
	} else {
		most = t.chained(s.a)
	}
	for _, u := range t.enemies(target, most) {
		mult, crit := 1.0, 0.0
		if s.mult != nil {
			mult = s.mult(sim, u)
		}
		if s.crit != nil {
			crit = s.crit(sim, u)
		}
		b := t.hit(sim, spell, s.a, u, s.base(sim, spell, u), mult, crit)
		b.cast = cast
		if s.each != nil {
			s.each(sim, b)
		}
		if cast && b.dealt > 0 {
			t.zealous(sim, u)
		}
	}
	if s.done != nil {
		s.done(sim, target)
	}
}

// hit deals base damage to the target by the spell's damage class, mult times, with crit percent more
// crit chance.
func (t *Templar) hit(sim *core.Simulation, spell *core.Spell, a *coac.Ability, target *core.Unit, base, mult, crit float64) blow {
	mult *= t.sworn(a) * t.moreDamage(sim, a, target)
	crits := spell.CritMultiplier
	spell.CritMultiplier = 1 + (crits-1)*(1+t.critDamage(spell.SpellSchool))
	spell.BonusCritRating += crit * core.CritRatingPerCritChance
	spell.DamageMultiplier *= mult
	result := spell.CalcDamage(sim, target, base, attack(spell, a))
	spell.DamageMultiplier /= mult
	spell.BonusCritRating -= crit * core.CritRatingPerCritChance
	spell.CritMultiplier = crits

	// What follows reads these after the result is given back.
	b := blow{target: target, landed: result.Landed(), crit: result.DidCrit(), dealt: result.Damage}
	spell.DealDamage(sim, result)
	return b
}

// moreDamage is what the target's debuffs and health multiply the damage of a spell of the class's by,
// a tick's too.
func (t *Templar) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	mult := t.condemned(a, target)
	if on(t.penance, target) && a.SchoolMask&1 != 0 {
		mult *= 1 + t.value(ironPenanceDebuff, 0)/100*stacksOf(t.penance.Get(target))
	}
	if t.has(judgement) && sim.IsExecutePhase20() && t.judged(a) {
		mult *= judgementBonus
	}
	if t.has(piousSweep) && healthy(sim) && (t.first(a) == chastise || a.ID == norgannonHit) {
		mult *= 1 + t.value(piousSweep, 0)/100
	}
	return mult
}

// judgementBonus is what Judgement multiplies Scourgebane, Scarlet Hammer and Titanstrike by on a target
// below 20% health.
const judgementBonus = 1.25

func (t *Templar) judged(a *coac.Ability) bool {
	return a.ID == scourgebane || a.ID == scarletHammer || t.first(a) == titanstrike
}

// healthy says whether the target is above 75% health, which falls as the fight goes.
func healthy(sim *core.Simulation) bool { return sim.GetRemainingDurationPercent() > 0.75 }

// masks says whether effect i of the spell id is for the ability's family.
func (t *Templar) masks(id, i int, a *coac.Ability) bool {
	for _, e := range t.spells.Spell(id).Effects() {
		if e.Index == i {
			return a.Affects(familyTemplar, e.ClassMask)
		}
	}
	return false
}

// hitSpell is the config of a spell whose one sim spell is both the cast and its hit.
func (t *Templar) hitSpell(a *coac.Ability) core.SpellConfig {
	config := t.g.DamageSpellConfig(a)
	config.SpellSchool = a.School()
	config.DamageMultiplier = a.DamageMultiplier(false)
	crit := a.Mods.Apply(coac.SpellModCriticalChance, 0)
	if id := t.rank(aggramarsRage2, aggramarsRage1); id != 0 && a.SchoolMask&2 != 0 {
		crit += t.value(id, 0)
	}
	config.BonusCritRating = crit * core.CritRatingPerCritChance
	config.Dot = core.DotConfig{}
	config.ThreatMultiplier = a.Mods.Multiplier(coac.SpellModThreat)
	bonus := a.Mods.Multiplier(coac.SpellModCritDamageBonus) - 1
	switch a.DmgClass {
	case coac.DmgClassMelee:
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = t.g.MeleeCritMultiplier(1, bonus)
	default:
		config.ProcMask = core.ProcMaskSpellDamage
		config.CritMultiplier = t.g.SpellCritMultiplier(1, bonus)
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

// gate is what the server asks of a cast besides its cost and cooldown: the Oath Chain for an Oath
// Breaker, the weapon it's for, and nothing but Righteous Tempest while that whirls.
func (t *Templar) gate(s strike) core.CanCastCondition {
	chained := s.a.CasterAuraSpell == oathChain
	armed := t.armed(s.a)
	return func(sim *core.Simulation, target *core.Unit) bool {
		if !armed || chained && !t.chain.IsActive() || up(t.whirling) {
			return false
		}
		return s.when == nil || s.when(sim, target)
	}
}

// armed says whether the character holds a weapon the spell is for. A spell of no item class is for any,
// whatever its data says of the kind.
func (t *Templar) armed(a *coac.Ability) bool {
	if a.EquippedItemClass < 0 {
		return true
	}
	wielded := coac.WieldedIn(t.g.Coac.Gear)
	return a.FitsWeapon(wielded.MainHand) || wielded.OffHand != nil && a.FitsWeapon(wielded.OffHand)
}

// utility is the config of a spell that deals no damage: its cast, cost and gate.
func (t *Templar) utility(a *coac.Ability) core.SpellConfig {
	config := t.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	if energy := a.Energy(); energy > 0 {
		config.EnergyCost = core.EnergyCostOptions{Cost: energy}
	}
	config.ExtraCastCondition = t.gate(strike{a: a})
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

// register registers the strike's spell, with the cost the moment leaves it.
func (t *Templar) register(config core.SpellConfig, s strike) *core.Spell {
	spell := t.named(t.g.RegisterSpell(config), s.a)
	t.byHand[spell] = true
	if s.cost != nil && spell.Cost != nil && config.EnergyCost.Cost > 0 {
		spell.Cost = &energyCost{SpellCost: spell.Cost, base: config.EnergyCost.Cost, share: s.cost}
	}
	return spell
}

// gainEnergy gives the character Energy.
func (t *Templar) gainEnergy(sim *core.Simulation, amount float64) {
	if amount > 0 {
		t.g.AddEnergy(sim, amount, t.energy)
	}
}

// attack is the hit roll of the spell's damage class, with crits.
func attack(spell *core.Spell, a *coac.Ability) core.OutcomeApplier {
	if a.DmgClass == coac.DmgClassMelee {
		return spell.OutcomeMeleeSpecialHitAndCrit
	}
	return spell.OutcomeMagicHitAndCrit
}

// coefficient is the share of attack power, spell power and Stamina in a spell's damage.
type coefficient struct{ ap, sp, stamina float64 }

// coefficients are the server's for each spell's damage, by its first rank (TemplarCoefficients in
// AscensionTemplarData.h). Every rank the character can have shares them.
var coefficients = map[int]coefficient{
	chastise:       {ap: 0.45, sp: 0.60},
	condemn:        {ap: 0.05, sp: 0.10},
	titanstrike:    {ap: 0.20, sp: 1.00},
	bladeOfFaith:   {ap: 0.10, sp: 0.20},
	divineForce:    {ap: 0.55, sp: 1.00},
	silverhand:     {ap: 2.00},
	pulverizingHit: {ap: 0.10, sp: 0.225},
	argentBlade:    {ap: 0.4725, sp: 1.35},
	scourgebane:    {ap: 0.25, sp: 0.25},
	tempestRituals: {ap: 0.085, sp: 0.50},
	vindication:    {ap: 0.285, sp: 0.75},
	divineFury:     {ap: 0.25, sp: 0.45},
	upheaval:       {ap: 0.45, sp: 0.45},
	golgannethHit:  {ap: 0.25, sp: 0.25},
	norgannonHit:   {ap: 1.00, sp: 1.00},
	reckoning:      {ap: 0.175, stamina: 0.50},
	eternalHit:     {ap: 0.12},
	lightkeeperHit: {ap: 0.22},
	faithGuardHit:  {ap: 0.25},
}

// power is what the character's attack power, spell power and Stamina add to the spell.
func (t *Templar) power(a *coac.Ability, spell *core.Spell) float64 {
	c := coefficients[t.first(a)]
	return c.ap*spell.MeleeAttackPower() + c.sp*t.holyPower(spell) + c.stamina*t.g.GetStat(stats.Stamina)
}

// holyPower is the character's spell power with what only Holy spells count, which is every one of the
// Templar's: Calm Combatant's share of attack power and Lorescribe's of Agility. The character sheet has both on a line of
// their own (coac.Sheet.Schools), out of the spell power every spell gets.
func (t *Templar) holyPower(spell *core.Spell) float64 {
	power := spell.SpellPower()
	if t.has(calmCombatant) {
		power += t.value(calmCombatant, 0) / 100 * spell.MeleeAttackPower()
	}
	if t.has(lorescribe) {
		power += t.value(lorescribe, 2) / 100 * t.g.GetStat(stats.Agility)
	}
	return power
}

// rolled is a hit of effect i, with what the character's stats add.
func (t *Templar) rolled(a *coac.Ability, i int) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	levels := levelPoints(a, i)
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, i) - levels + t.power(a, spell)
	}
}

// mainHand is a roll of the main hand's weapon, normalized or at its own speed.
func (t *Templar) mainHand(sim *core.Simulation, spell *core.Spell, normalized bool) float64 {
	if !t.g.HasMHWeapon() {
		return 0
	}
	if normalized {
		return t.g.AutoAttacks.MH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower())
	}
	return t.g.AutoAttacks.MH().CalculateWeaponDamage(sim, spell.MeleeAttackPower())
}

// weaponHit is a weapon strike's damage from the roll of its weapon, with more flat damage for the
// character's stats. The server goes through the spell's effects in order, flat damage and percent of what
// there is so far alike (Spell::EffectWeaponDmg), but has Argent Blade's percent come first
// (AscensionFlatAfterWeaponPercent).
func weaponHit(a *coac.Ability, roll, more float64) float64 {
	pct, flat := 1.0, more
	for _, e := range a.Effects() {
		switch e.Type {
		case coac.EffectWeaponPercentDamage:
			pct *= a.Value(e.Index) / 100
			if !a.Affects(familyTemplar, argentMask) {
				flat *= a.Value(e.Index) / 100
			}
		case coac.EffectNormalizedWeaponDmg:
			flat += flatDamage(a, e)
		}
	}
	return roll*pct + flat
}

// argentMask is Argent Blade's family.
var argentMask = [3]uint32{0, 0, 0x20}

// flatDamage is the flat damage of the weapon strike's effect.
func flatDamage(a *coac.Ability, e coac.SpellEffect) float64 {
	return a.Value(e.Index) - levelPoints(a, e.Index)
}

// levelPoints is what the levels above the spell's own add to its effect i, for the spells the server takes it
// back off: Vindication, Reckoning and Scarlet Hammer (CancelsStockPointsPerLevel).
func levelPoints(a *coac.Ability, i int) float64 {
	if !a.Affects(familyTemplar, unlevelledMask) || a.ID == divineFury {
		return 0
	}
	e := a.Effect(i)
	return math.Trunc(a.ValueAt(e, a.Level) - float64(e.Value()))
}

// unlevelledMask are Scarlet Hammer, Reckoning and Vindication, whose family Divine Fury shares.
var unlevelledMask = [3]uint32{0x82000, 0x20000, 0}

// copySpell is one of the server's copies (IGNORE_CASTER_MODIFIERS): damage that's a share of another
// hit's, which no modifier, crit or armor changes again.
func (t *Templar) copySpell(id int) *core.Spell {
	config := triggered(t.hitSpell(t.ability(id)))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	return t.g.RegisterSpell(config)
}

// copyHit deals the copy's damage to the target. PvE Power scales it again, as on the server.
func copyHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeAlwaysHit)
}

// targetAuras are an aura on each enemy.
func (t *Templar) targetAuras(label string, id int, config func(*core.Unit, *core.Aura)) core.AuraArray {
	s := t.spells.Spell(id)
	return t.g.NewEnemyAuraArray(func(u *core.Unit) *core.Aura {
		aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: t.duration(id)}
		if s.StackAmount > 1 {
			aura.MaxStacks = int32(s.StackAmount)
		}
		if config != nil {
			config(u, &aura)
		}
		return u.RegisterAura(aura)
	})
}

// buff is an aura of the spell's on the character, doing nothing on its own.
func (t *Templar) buff(label string, id int) *core.Aura {
	aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: t.duration(id)}
	if n := t.spells.Spell(id).StackAmount; n > 1 {
		aura.MaxStacks = int32(n)
	}
	return t.g.RegisterAura(aura)
}

// hasted has the aura speed the character's melee attacks by pct.
func (t *Templar) hasted(aura *core.Aura, pct float64) *core.Aura {
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { t.g.MultiplyMeleeSpeed(sim, 1+pct/100) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { t.g.MultiplyMeleeSpeed(sim, 1/(1+pct/100)) })
	return aura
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

// sooner takes time off what's left of the spell's cooldowns.
func sooner(sim *core.Simulation, spell *core.Spell, by time.Duration) {
	if spell == nil {
		return
	}
	for _, cd := range []core.Cooldown{spell.CD, spell.SharedCD} {
		if cd.Timer != nil && !cd.IsReady(sim) {
			cd.Set(sim.CurrentTime + max(0, cd.ReadyAt()-sim.CurrentTime-by))
		}
	}
}

// ready ends the spell's cooldowns.
func ready(sim *core.Simulation, spell *core.Spell) { sooner(sim, spell, math.MaxInt64/4) }

// scheduled is the action of a thing that happens once, d from now.
func scheduled(sim *core.Simulation, d time.Duration, do func(*core.Simulation)) *core.PendingAction {
	return core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + d, Priority: core.ActionPriorityDOT, OnAction: do})
}
