package coac

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The gear's uses in the sim, read from the spells' data, for every item that has one: no item is
// coded by hand. A use is one of three kinds the sim plays:
//
//   - A stat buff for a while (Haste, Might of Quel'thalas): the spell's auras read as stats.
//   - Damage to the target (Smokey's Lighter, Dynamite): every effect deals damage, as IsDamageSpell
//     reads it.
//   - A proc aura for a while (Shadowhide Infusion): its PROC_TRIGGER_SPELL aura casts a damage
//     spell on the events its spell_proc row takes (ProcRule).
//   - A periodic aura for a while (Goblin Dragon Gun, Cloak of Fire): its PERIODIC_TRIGGER_SPELL
//     auras cast a damage spell on the target every period.
//   - Guardians for a while, of the creatures gearsummons.go knows.
//
// Each one is a major cooldown, as the sim's trinkets are: a rotation's Autocast Other Cooldowns
// uses it when it's ready. The rest (other summons, heals, conjures, scripted spells) is given back
// unplayed.

// AssumedUseCooldown is the cooldown of a use for which neither the item nor its spell carries
// one. The server would let it be used every global cooldown; those are mostly novelties (Brewfest
// Steins) and uses with charges, so the sim gives them a trinket's usual 2 min instead.
const AssumedUseCooldown = 2 * time.Minute

// GearUse is a use the sim plays.
type GearUse struct {
	GearSpell
	Kind  string // "stats", "damage", "proc", "periodic", "school power" or "summon"
	Spell *core.Spell
	// The spells that deal its damage: the use's own, or its aura's trigger spells.
	Strikes []*core.Spell
	// Assumed is true when the cooldown is AssumedUseCooldown, not the data's.
	Assumed bool
}

// The game's school masks as the sim's schools.
var schoolToSim = map[int]core.SpellSchool{
	1: core.SpellSchoolPhysical, 2: core.SpellSchoolHoly, 4: core.SpellSchoolFire,
	8: core.SpellSchoolNature, 16: core.SpellSchoolFrost, 32: core.SpellSchoolShadow,
	64: core.SpellSchoolArcane,
}

// SimSchool is a school mask as the sim's school; a mask of several is the sim's union of them.
func SimSchool(mask int) core.SpellSchool {
	var school core.SpellSchool
	for m, s := range schoolToSim {
		if mask&m != 0 {
			school |= s
		}
	}
	if school == 0 {
		return core.SpellSchoolPhysical
	}
	return school
}

// The spell damage classes (SpellDmgClass).
const (
	DmgClassNone   = 0
	DmgClassMagic  = 1
	DmgClassMelee  = 2
	DmgClassRanged = 3
)

// ApplyGearUses registers the gear's uses the sim can play, read from spells at the character's
// level, and returns them. left is the gear spells it doesn't play, uses and the rest.
func ApplyGearUses(character *core.Character, gear []GearSpell, spells *SpellData) (uses []GearUse, left []GearSpell) {
	r := useRegistrar{character: character, spells: spells, categories: map[int]*core.Timer{}}
	seen := map[int]int{}
	for _, gs := range gear {
		var sp *Spell
		if gs.Trigger == ItemSpellOnUse && spells != nil {
			sp = spells.Spell(gs.Spell)
		}
		if sp == nil {
			left = append(left, gs)
			continue
		}
		// Two of one item (a pair of trinkets) are two uses.
		actionID := core.ActionID{SpellID: int32(sp.ID), Tag: int32(seen[sp.ID])}
		use, ok := r.use(gs, sp, actionID)
		if !ok {
			left = append(left, gs)
			continue
		}
		seen[sp.ID]++
		uses = append(uses, use)
	}
	return uses, left
}

type useRegistrar struct {
	character *core.Character
	spells    *SpellData
	// The cooldown timers of the spell categories, which the category's uses share.
	categories map[int]*core.Timer
}

// GearUseKind is the kind of use the sim plays a spell as, "" for none.
func GearUseKind(sp *Spell, spells *SpellData, level int) string {
	switch {
	case IsDamageSpell(sp):
		return "damage"
	case sp.DurationMs() <= 0:
		return ""
	}
	if _, ok := summonEffects(sp, level); ok {
		return ProcSummon
	}
	switch {
	case sp.DurationMs() <= 0:
		return ""
	case procTriggerOf(sp, spells) != nil:
		return "proc"
	case periodicTriggersOf(sp, spells) != nil:
		return "periodic"
	}
	if _, _, ok := SchoolPower(sp, level); ok {
		return ProcSchoolPower
	}
	buff, ok := BuffStats(sp, level)
	if !ok {
		return ""
	}
	buffStats, err := ItemStats(buff.Stats, buff.Armor, buff.Resistances)
	if err != nil || buffStats.Equals(stats.Stats{}) {
		return ""
	}
	return "stats"
}

// use registers the use, when it's of a kind the sim plays.
func (r *useRegistrar) use(gs GearSpell, sp *Spell, actionID core.ActionID) (GearUse, bool) {
	character := r.character
	level := int(character.Level)
	use := GearUse{GearSpell: gs, Kind: GearUseKind(sp, r.spells, level)}
	if use.Kind == "" {
		return use, false
	}
	duration := time.Duration(sp.DurationMs()) * time.Millisecond
	label := fmt.Sprintf("%s (%s)", sp.SpellName, gs.Source)

	var cast core.CastConfig
	cast.CD, cast.SharedCD, use.Assumed = r.cooldown(gs, sp)
	cast.Swings = sp.Swings()

	var aura *core.Aura
	switch use.Kind {
	case "damage":
		// The damage spell is the use.
		use.Spell = DataDamageSpell(character, sp, r.spells, actionID, false, cast)
		use.Strikes = []*core.Spell{use.Spell}
	case "proc":
		aura = ProcTriggerAura(character, sp, r.spells, label, actionID, duration)
		use.Strikes = r.strikes(actionID, procTriggerOf(sp, r.spells))
	case "periodic":
		aura = PeriodicTriggerAura(character, sp, r.spells, label, actionID, duration)
		use.Strikes = r.strikes(actionID, periodicTriggersOf(sp, r.spells)...)
	case "stats":
		buff, _ := BuffStats(sp, level)
		buffStats, _ := ItemStats(buff.Stats, buff.Armor, buff.Resistances)
		aura = character.NewTemporaryStatsAura(label, actionID, buffStats, duration)
	case ProcSchoolPower:
		aura = SchoolPowerAura(character, sp, label, actionID, duration)
	case ProcSummon:
		summon := summonAction(character, gs, sp)
		if summon == nil {
			return use, false
		}
		use.Spell = character.RegisterSpell(core.SpellConfig{
			ActionID:     actionID,
			Flags:        core.SpellFlagNoOnCastComplete,
			Cast:         cast,
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { summon(sim) },
		})
	}
	if use.Spell == nil {
		use.Spell = character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			Flags:    core.SpellFlagNoOnCastComplete,
			Cast:     cast,
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				aura.Activate(sim)
				if aura.MaxStacks > 0 {
					aura.AddStack(sim)
				}
			},
		})
	}
	character.AddMajorCooldown(core.MajorCooldown{Spell: use.Spell, Type: core.CooldownTypeDPS})
	return use, true
}

// strikes are the sim's spells of the use's trigger spells.
func (r *useRegistrar) strikes(actionID core.ActionID, triggers ...*Spell) []*core.Spell {
	var out []*core.Spell
	for _, t := range triggers {
		out = append(out, r.character.GetSpell(core.ActionID{SpellID: int32(t.ID), Tag: actionID.Tag}))
	}
	return out
}

// cooldown is the use's cooldown, as the server's Player::AddSpellAndCategoryCooldowns picks it:
// the item's own cooldown and category cooldown, or the spell's when the item sets neither. With
// none, it's AssumedUseCooldown. A category cooldown is shared by the category's uses.
func (r *useRegistrar) cooldown(gs GearSpell, sp *Spell) (cd, shared core.Cooldown, assumed bool) {
	category, rec, catRec := gs.Category, -1, -1
	if gs.Cooldown != nil {
		rec = *gs.Cooldown
	}
	if gs.CategoryCooldown != nil {
		catRec = *gs.CategoryCooldown
	}
	if rec < 0 && catRec < 0 {
		category, rec, catRec = sp.Category, sp.RecoveryTime, sp.CategoryRecoveryTime
	}
	if rec > 0 {
		cd = core.Cooldown{Timer: r.character.NewTimer(), Duration: time.Duration(rec) * time.Millisecond}
	}
	if catRec > 0 && category != 0 {
		if r.categories[category] == nil {
			r.categories[category] = r.character.NewTimer()
		}
		shared = core.Cooldown{Timer: r.categories[category], Duration: time.Duration(catRec) * time.Millisecond}
	}
	if cd.Timer == nil && shared.Timer == nil {
		cd = core.Cooldown{Timer: r.character.NewTimer(), Duration: AssumedUseCooldown}
		assumed = true
	}
	return cd, shared, assumed
}

// IsDamageSpell is true for a spell that deals damage to its target and does nothing else the sim
// plays: each effect is school damage, health leech, weapon damage, a periodic damage aura on the
// target, or one procIgnored leaves out (a stun, a slow, a heal on the caster).
func IsDamageSpell(sp *Spell) bool {
	return IsDamageSpellBeside(sp, nil)
}

// IsDamageSpellBeside is IsDamageSpell, with the effects beside the damage that also says the sim
// leaves out (or plays elsewhere).
func IsDamageSpellBeside(sp *Spell, also func(sp *Spell, e SpellEffect) bool) bool {
	damage := false
	for _, e := range sp.Effects() {
		switch {
		case isDamageEffect(sp, e):
			damage = true
		case !procIgnored(sp, e) && (also == nil || !also(sp, e)):
			return false
		}
	}
	return damage
}

// OnCaster says whether the spell's effect i lands on its caster.
func OnCaster(sp *Spell, i int) bool { return onCaster(sp, i) }

// isDamageEffect is true for an effect that deals damage to the spell's target.
// UsesRangedWeapon reports whether a ranged spell strikes with the ranged weapon, as the server's
// IsRangedWeaponSpell reads it (Spell.cpp:606): a hunter spell, one that needs a bow, gun, crossbow or
// thrown weapon, or one that uses the ranged slot. Any other ranged spell, such as Inferno Gavel's
// thrown hammer, strikes with the main hand.
func (sp *Spell) UsesRangedWeapon() bool {
	const rangedWeapons = 1<<2 | 1<<3 | 1<<16 | 1<<18
	return sp.DmgClass == DmgClassRanged &&
		(sp.SpellFamilyName == 9 && sp.SpellFamilyFlags[1]&0x10000000 == 0 ||
			sp.EquippedItemSubClassMask&rangedWeapons != 0 || sp.Attributes&0x2 != 0)
}

func isDamageEffect(sp *Spell, e SpellEffect) bool {
	return isDirectDamage(e) || isWeaponDamage(e) || isPeriodicDamage(sp, e)
}

// isDirectDamage is true for school damage and health leech (whose heal the sim leaves out).
func isDirectDamage(e SpellEffect) bool {
	return e.Type == EffectSchoolDamage || e.Type == EffectHealthLeech
}

// isWeaponDamage is true for an effect of a weapon strike (Spell::EffectWeaponDmg).
func isWeaponDamage(e SpellEffect) bool {
	switch e.Type {
	case EffectWeaponDamage, EffectWeaponDamageNoschool, EffectNormalizedWeaponDmg, EffectWeaponPercentDamage:
		return true
	}
	return false
}

// isPeriodicDamage is true for a periodic damage aura on the spell's target, not its caster.
func isPeriodicDamage(sp *Spell, e SpellEffect) bool {
	return (e.Type == EffectApplyAura || e.Type == EffectPersistentAreaAura) &&
		e.Aura == AuraPeriodicDamage && e.Amplitude > 0 && !onCaster(sp, e.Index)
}

// onCaster is true for an effect that lands on its caster.
func onCaster(sp *Spell, i int) bool {
	a, b := sp.EffectImplicitTargetA[i], sp.EffectImplicitTargetB[i]
	return a == targetUnitCaster || (a == 0 && b == targetUnitCaster)
}

// TARGET_UNIT_CASTER.
const targetUnitCaster = 1

// procTriggerOf is the damage spell a proc aura casts: the trigger spell of its PROC_TRIGGER_SPELL
// aura, when that's the aura's only effect and the trigger spell only deals damage.
func procTriggerOf(sp *Spell, spells *SpellData) *Spell {
	effects := sp.Effects()
	if len(effects) != 1 || effects[0].Type != EffectApplyAura || effects[0].Aura != AuraProcTriggerSpell {
		return nil
	}
	trigger := spells.Spell(effects[0].Trigger)
	if trigger == nil || !IsDamageSpell(trigger) {
		return nil
	}
	return trigger
}

// periodicTriggersOf are the damage spells a periodic aura casts on the target each period, one for
// each of its PERIODIC_TRIGGER_SPELL auras, when those are its only effects and each casts a damage
// spell. A trigger spell that lands on the caster isn't cast.
func periodicTriggersOf(sp *Spell, spells *SpellData) []*Spell {
	var out []*Spell
	for _, e := range sp.Effects() {
		if (e.Type != EffectApplyAura && e.Type != EffectPersistentAreaAura) || e.Aura != AuraPeriodicTriggerSpell || e.Amplitude <= 0 {
			return nil
		}
		trigger := spells.Spell(e.Trigger)
		if trigger == nil || !IsDamageSpell(trigger) {
			return nil
		}
		if !onCaster(trigger, 0) {
			out = append(out, trigger)
		}
	}
	return out
}

// DataDamageSpell is a damage spell played from its data: each effect's roll at the character's
// level, plus its coefficients of spell and attack power (spell_bonus_data, else the effect's bonus
// multiplier for a spell of a damage class). A periodic damage aura ticks its duration out from a
// snapshot when the spell lands, its ticks with the bonus row's dot coefficients. It rolls the table of its damage class: melee and
// ranged hit and crit, spell hit and crit, or always hits for a spell of no class. A triggered spell
// is marked as one, so it procs only what triggered spells proc.
func DataDamageSpell(character *core.Character, sp *Spell, spells *SpellData, actionID core.ActionID, triggered bool, cast core.CastConfig) *core.Spell {
	a := &Ability{Spell: sp, Bonus: spells.Bonus(sp.ID), Level: int(character.Level)}
	return character.RegisterSpell(damageSpellConfig(character, a, actionID, triggered, cast))
}

// DamageSpell is one of the caster's damage spells, as DataDamageSpell plays it, with its spell
// modifiers (values, coefficients, damage, periodic damage, duration, crit chance), its costs and
// its cast (Cast). A rotation can name it.
func (c *Caster) DamageSpell(a *Ability) *core.Spell {
	return c.Char.RegisterSpell(c.DamageSpellConfig(a))
}

// DamageSpellConfig is DamageSpell's config, for a spec to change before it registers it (a
// channel, say).
func (c *Caster) DamageSpellConfig(a *Ability) core.SpellConfig {
	config := damageSpellConfig(c.Char, a, a.ActionID(), false, c.Cast(a))
	config.Flags = config.Flags&^core.SpellFlagNoOnCastComplete | core.SpellFlagAPL
	config.DamageMultiplier = a.DamageMultiplier(false)
	config.BonusCritRating = a.Mods.Apply(SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	if rage := a.Rage(); rage > 0 {
		config.RageCost = core.RageCostOptions{Cost: rage}
	}
	if mana := a.Mana(); (mana.BaseCost > 0 || mana.FlatCost > 0) && c.Char.HasManaBar() {
		config.ManaCost = mana
	}
	if energy := a.Energy(); energy > 0 && c.Char.HasEnergyBar() {
		config.EnergyCost = core.EnergyCostOptions{Cost: energy}
	}
	if rp := a.RunicPower(); rp > 0 && c.Char.HasRunicPowerBar() {
		config.RuneCost = core.RuneCostOptions{RunicPowerCost: rp}
	}
	config.ExtraCastCondition = c.Resource.Gate(int32(a.ID), config.ExtraCastCondition)
	c.energizeCaster(a, &config)
	return config
}

// TriggeredDamageSpell is a damage spell another spell or a talent casts, as DamageSpell plays it
// with its spell modifiers, but with no cast, cost or cooldown, and marked as triggered. A rotation
// can't name it.
func (c *Caster) TriggeredDamageSpell(a *Ability) *core.Spell {
	config := damageSpellConfig(c.Char, a, a.ActionID(), true, core.CastConfig{})
	config.DamageMultiplier = a.DamageMultiplier(false)
	config.BonusCritRating = a.Mods.Apply(SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	return c.Char.RegisterSpell(config)
}

// energizeCaster gives the caster the spell's ENERGIZE_PCT (137) effects on it, mana (misc 0) as a
// percent of its maximum, when it casts (Discharge's 15%, say).
func (c *Caster) energizeCaster(a *Ability, config *core.SpellConfig) {
	if !c.Char.HasManaBar() {
		return
	}
	pct := 0.0
	for _, e := range a.Effects() {
		if e.Type == EffectEnergizePct && e.Misc == PowerMana && onCaster(a.Spell, e.Index) {
			pct += a.ModValue(e.Index, float64(e.Value())) / 100
		}
	}
	if pct <= 0 {
		return
	}
	metrics := c.Char.NewManaMetrics(config.ActionID)
	apply := config.ApplyEffects
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		apply(sim, target, spell)
		c.Char.AddMana(sim, pct*c.Char.MaxMana(), metrics)
	}
}

// damageSpellConfig is DataDamageSpell's config, with the ability's spell modifiers.
func damageSpellConfig(character *core.Character, a *Ability, actionID core.ActionID, triggered bool, cast core.CastConfig) core.SpellConfig {
	sp, level := a.Spell, a.Level
	effects := sp.Effects()

	config := core.SpellConfig{
		ActionID:         actionID,
		SpellSchool:      SimSchool(sp.SchoolMask),
		Cast:             cast,
		Flags:            core.SpellFlagNoOnCastComplete | fromCaster(sp),
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		CritMultiplier:   character.DefaultSpellCritMultiplier(),
	}
	outcome := func(spell *core.Spell) core.OutcomeApplier { return spell.OutcomeMagicHitAndCrit }
	// The hit roll alone, for a spell that only applies its periodic damage.
	hit := func(spell *core.Spell) core.OutcomeApplier { return spell.OutcomeMagicHit }
	attackPower := func(spell *core.Spell, _ *core.Unit) float64 { return spell.MeleeAttackPower() }
	switch sp.DmgClass {
	case DmgClassMelee:
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = character.DefaultMeleeCritMultiplier()
		outcome = func(spell *core.Spell) core.OutcomeApplier { return spell.OutcomeMeleeSpecialHitAndCrit }
		hit = func(spell *core.Spell) core.OutcomeApplier { return spell.OutcomeMeleeSpecialHit }
	case DmgClassRanged:
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = character.DefaultMeleeCritMultiplier()
		outcome = func(spell *core.Spell) core.OutcomeApplier { return spell.OutcomeRangedHitAndCrit }
		hit = func(spell *core.Spell) core.OutcomeApplier { return spell.OutcomeRangedHit }
		attackPower = func(spell *core.Spell, target *core.Unit) float64 { return spell.RangedAttackPower(target) }
	case DmgClassMagic:
		config.ProcMask = core.ProcMaskSpellDamage
	default:
		config.ProcMask = core.ProcMaskSpellDamage
		outcome = func(spell *core.Spell) core.OutcomeApplier { return spell.OutcomeAlwaysHit }
		hit = outcome
	}
	if triggered {
		config.ProcMask |= core.ProcMaskSuppressedProc
	}

	// An effect's roll at the character's level, plus its coefficients.
	roll := func(sim *core.Simulation, spell *core.Spell, target *core.Unit, e SpellEffect, periodic bool) float64 {
		lo, hi := e.Range()
		damage := a.ModValue(e.Index, sp.RollAt(e, level, sim.Roll(float64(lo), float64(hi))))
		spCoef, apCoef := a.Coefficients(e.Index, periodic)
		return damage + spCoef*spell.SpellPower() + apCoef*attackPower(spell, target)
	}
	var direct, weapon, ticks []SpellEffect
	for _, e := range effects {
		switch {
		case isDirectDamage(e):
			direct = append(direct, e)
		case isWeaponDamage(e):
			weapon = append(weapon, e)
		case isPeriodicDamage(sp, e):
			ticks = append(ticks, e)
		}
	}
	// A weapon strike's damage, as Spell::EffectWeaponDmg sums its effects: a swing of the main hand
	// (the ranged weapon for a ranged spell), normalized for a normalized effect, plus the effects'
	// flat bonus, times their percents. With no weapon it deals none.
	weaponDamage := func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		bonus, pct, normalized := spell.BonusWeaponDamage(), 1.0, false
		for _, e := range weapon {
			v := a.ModValue(e.Index, sp.ValueAt(e, level))
			switch e.Type {
			case EffectWeaponPercentDamage:
				pct *= v / 100
			case EffectNormalizedWeaponDmg:
				normalized = true
				bonus += v
			default:
				bonus += v
			}
		}
		aa := &character.AutoAttacks
		var base float64
		switch {
		case sp.UsesRangedWeapon():
			if w := aa.Ranged(); w.SwingSpeed == 0 || w.AttackPowerPerDPS == 0 {
				return 0
			}
			base = character.RangedWeaponDamage(sim, spell.RangedAttackPower(target))
		case aa.MH().SwingSpeed == 0 || aa.MH().AttackPowerPerDPS == 0:
			// Unarmed, as the server reads it (StatSystem.cpp:760, Unit::GetAPMultiplier): 1-2 damage,
			// with attack power over a 2 s swing, or 2.4 s normalized.
			speed := 2.0
			if normalized {
				speed = 2.4
			}
			base = 1 + sim.RandomFloat("Unarmed Damage") + spell.MeleeAttackPower()/core.DefaultAttackPowerPerDPS*speed
		case normalized:
			base = character.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower())
		default:
			base = character.MHWeaponDamage(sim, spell.MeleeAttackPower())
		}
		return (base + bonus) * pct
	}
	if len(ticks) > 0 {
		period := time.Duration(ticks[0].Amplitude) * time.Millisecond
		n := int32(ms(a.Mods.Apply(SpellModDuration, float64(sp.DurationMs()))) / period)
		// The DOT modifiers, not the DAMAGE ones the spell's multiplier holds, scale the ticks.
		tickMultiplier := 1.0
		if direct := a.DamageMultiplier(false); direct != 0 {
			tickMultiplier = a.DamageMultiplier(true) / direct
		}
		config.Dot = core.DotConfig{
			// Two items may proc spells of one name, so the label has the spell too.
			Aura:          core.Aura{Label: fmt.Sprintf("%s (%d) %d", sp.SpellName, sp.ID, actionID.Tag)},
			NumberOfTicks: max(n, 1),
			TickLength:    period,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
				dot.SnapshotBaseDamage = 0
				for _, e := range ticks {
					dot.SnapshotBaseDamage += roll(sim, dot.Spell, target, e, true)
				}
				dot.SnapshotBaseDamage *= tickMultiplier
				dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(dot.Spell.Unit.AttackTables[target.UnitIndex])
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		}
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		var result *core.SpellResult
		if len(direct) > 0 || len(weapon) > 0 {
			damage := 0.0
			for _, e := range direct {
				damage += roll(sim, spell, target, e, false)
			}
			if len(weapon) > 0 {
				damage += weaponDamage(sim, spell, target)
			}
			result = spell.CalcAndDealDamage(sim, target, damage, outcome(spell))
		}
		if len(ticks) == 0 {
			return
		}
		if result == nil {
			result = spell.CalcOutcome(sim, target, hit(spell))
			spell.DealOutcome(sim, result)
		}
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
	}
	return config
}

// ProcTriggerAura is a proc aura's buff: for its duration, each event its ProcRule takes casts its
// trigger spell, a damage spell, on the event's target.
func ProcTriggerAura(character *core.Character, sp *Spell, spells *SpellData, label string, actionID core.ActionID, duration time.Duration) *core.Aura {
	trigger := procTriggerOf(sp, spells)
	strike := DataDamageSpell(character, trigger, spells, core.ActionID{SpellID: int32(trigger.ID), Tag: actionID.Tag}, true, core.CastConfig{})
	rule := NewProcRule(sp, spells)
	var icd core.Cooldown
	if rule.Cooldown > 0 {
		icd = core.Cooldown{Timer: character.NewTimer(), Duration: rule.Cooldown}
	}
	fire := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool) {
		if spell == strike || !rule.Takes(spell, result, periodic) {
			return
		}
		if icd.Timer != nil && !icd.IsReady(sim) {
			return
		}
		if !rule.Roll(sim, spell, label) {
			return
		}
		if icd.Timer != nil {
			icd.Use(sim)
		}
		strike.Cast(sim, result.Target)
	}
	return character.RegisterAura(core.Aura{
		Label:    label,
		ActionID: actionID,
		Duration: duration,
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			fire(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			fire(sim, spell, result, true)
		},
	})
}

// PeriodicTriggerAura is a periodic aura's buff: every period of its duration, each of its trigger
// spells, damage spells, is cast on the character's target. The first is one period in.
func PeriodicTriggerAura(character *core.Character, sp *Spell, spells *SpellData, label string, actionID core.ActionID, duration time.Duration) *core.Aura {
	var strikes []*core.Spell
	for _, trigger := range periodicTriggersOf(sp, spells) {
		strikes = append(strikes, DataDamageSpell(character, trigger, spells,
			core.ActionID{SpellID: int32(trigger.ID), Tag: actionID.Tag}, true, core.CastConfig{}))
	}
	// The auras share a period; the first one's is the use's.
	period := time.Duration(sp.Effects()[0].Amplitude) * time.Millisecond
	n := max(int(duration/period), 1)
	return character.RegisterAura(core.Aura{
		Label:    label,
		ActionID: actionID,
		Duration: duration,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				NumTicks: n,
				OnAction: func(sim *core.Simulation) {
					for _, strike := range strikes {
						strike.Cast(sim, character.CurrentTarget)
					}
				},
			})
		},
	})
}
