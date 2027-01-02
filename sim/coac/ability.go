package coac

import (
	"fmt"
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// A spec's spells as the server casts them, read from the data with the character's spell
// modifiers: Ability is one spell, Caster the character that casts them. The rules are the
// server's (Spell::TriggerGlobalCooldown, Spell::CalcPowerCost, SpellEffectInfo::CalcValue):
//
//   - The GCD is the spell's StartRecoveryTime with GLOBAL_COOLDOWN modifiers, kept between 1 and
//     1.5 sec, and hasted only when it's 1.5 sec on a spell of GCD category 133 that isn't a melee
//     or ranged attack.
//   - A coefficient is the spell's spell_bonus_data row (else its first rank's): direct or dot
//     spell power, ap or ap_dot attack power. With no row it's the effect's EffectBonusMultiplier
//     of spell power, nothing for a spell of damage class none. BONUS_MULTIPLIER and the modifiers of
//     Ascension's own, for attack power and spell power, raise it: in percent of the stat, so a flat 10
//     is another 10% of it (Unit::ApplyAscensionCoefficientMods).
//     A caster that reads tooltips (TooltipCoefficients) takes an effect's tooltip coefficients
//     where the data has neither (tooltip.go).
//   - A periodic aura with SpellAttr5 START_PERIODIC_AT_APPLY (0x200) ticks when it's applied too.

// Power types: a spell's PowerType, a class's Power (the game's POWER_*).
const (
	PowerMana   = 0
	PowerRage   = 1
	PowerFocus  = 2
	PowerEnergy = 3
	PowerRunic  = 6
)

// Caster is a character that casts its spells from the data: its spell modifiers, and the
// cooldown timers its spell categories share.
type Caster struct {
	Char *core.Character
	Coac *Character
	// The talents' and class buffs' spell modifiers.
	Mods SpellMods
	// The cooldown timers of the spell categories (Cast).
	categoryTimers map[int]*core.Timer
	// The auras of the shapeshifts it casts (SelfAura): one at a time.
	shapeshifts []*core.Aura
	// The class's custom resource, which its spells' costs need; nil for none the sim keeps.
	Resource *Resource
	// Whether a spell with no coefficients in the data takes its tooltip's (TooltipCoefficients).
	TooltipCoefficients bool
}

// NewCaster is the character's caster, with the spell modifiers of its talents and class buffs.
func NewCaster(char *core.Character, c *Character) Caster {
	_, spells := SimData()
	mods, _ := spells.SpellMods(append(append(c.TalentSpells(), c.ClassBuffSpells()...), c.TuningSpells()...), c.Level)
	return Caster{Char: char, Coac: c, Mods: mods}
}

// SpellAttr5StartPeriodicAtApply: a periodic aura that ticks once at apply as well.
const SpellAttr5StartPeriodicAtApply = 0x200

// Ability is one of the class's spells at the character's level, with the talents' modifiers.
type Ability struct {
	*Spell
	// The talents' modifiers that change it.
	Mods SpellMods
	// The coefficients' row, nil for none.
	Bonus *BonusRow
	// The caster's level, which the effects' real points per level count from.
	Level int
	// What the talents' MOD_POWER_COST_SCHOOL_PCT (72) leave of its cost: 0.95 for -5%.
	CostMultiplier float64
	// Its tooltip's coefficients, for the effects the data gives none; nil for none.
	Tooltip map[int]TooltipCoefficient
}

// Ability is the rank of the spell whose first rank is firstRank at the character's level, or
// the spell itself for one the class doesn't learn by rank (a triggered spell, say).
func (c *Caster) Ability(firstRank int) *Ability {
	_, spells := SimData()
	id := spells.RankAt(c.Coac.Class.ID, firstRank, c.Coac.Level)
	if id == 0 {
		id = firstRank
	}
	s := spells.Spell(id)
	if s == nil {
		panic(fmt.Sprintf("coac: no spell %d in the data", id))
	}
	return c.AbilityOf(s)
}

// AbilityOf is the spell as the caster casts it, with its modifiers.
func (c *Caster) AbilityOf(s *Spell) *Ability {
	_, spells := SimData()
	a := &Ability{Spell: s, Mods: c.Mods.For(s), Bonus: spells.Bonus(s.ID), Level: c.Coac.Level,
		CostMultiplier: c.CostMultiplier(s.SchoolMask)}
	if c.TooltipCoefficients && a.Bonus == nil {
		a.Tooltip = s.TooltipCoefficients()
	}
	return a
}

// CostMultiplier is what the talents' and class buffs' MOD_POWER_COST_SCHOOL_PCT (72) leave of the
// cost of a spell of the school mask. The server adds the auras up by school and uses the mask's
// first school (Spell::CalcPowerCost). A cut that a spell the character casts brings (Skirmish) is only
// there while it's up, so it doesn't count.
func (c *Caster) CostMultiplier(schoolMask int) float64 {
	first := schoolMask & -schoolMask
	if first == 0 {
		first = 1
	}
	_, spells := SimData()
	pct := PassiveAura(c.Coac.PassiveEffects(spells), AuraModPowerCostSchoolPct,
		func(e PassiveEffect) bool { return e.Lasts() && e.Misc&first != 0 })
	return 1 + pct/100
}

func (a *Ability) ActionID() core.ActionID {
	return core.ActionID{SpellID: int32(a.ID)}
}

var schoolIndex = map[int]stats.SchoolIndex{
	1: stats.SchoolIndexPhysical, 2: stats.SchoolIndexHoly, 4: stats.SchoolIndexFire,
	8: stats.SchoolIndexNature, 16: stats.SchoolIndexFrost, 32: stats.SchoolIndexShadow,
	64: stats.SchoolIndexArcane,
}

// School is the spell's school; a mask of several is the sim's union of them.
func (a *Ability) School() core.SpellSchool {
	var school core.SpellSchool
	for mask, s := range schoolToSim {
		if a.SchoolMask&mask != 0 {
			school |= s
		}
	}
	return school
}

// Magic is true for a spell of the magic damage class, which rolls spell hit and crit.
func (a *Ability) Magic() bool { return a.DmgClass == 1 }

// Melee is true for a spell of the melee damage class.
func (a *Ability) Melee() bool { return a.DmgClass == 2 }

func ms(v float64) time.Duration { return time.Duration(v) * time.Millisecond }

// GCD is the global cooldown the spell triggers; 0 for none.
func (a *Ability) GCD() time.Duration {
	if a.StartRecoveryTime == 0 {
		return 0
	}
	gcd := a.Mods.Apply(SpellModGlobalCooldown, float64(a.StartRecoveryTime))
	return ms(min(max(gcd, 1000), 1500))
}

// GCDHasted says whether haste shortens the GCD (Spell::TriggerGlobalCooldown).
func (a *Ability) GCDHasted() bool {
	return a.StartRecoveryCategory == 133 && a.GCD() == 1500*time.Millisecond && a.DmgClass != 2 && a.DmgClass != 3
}

// Cooldown is the spell's own cooldown.
func (a *Ability) Cooldown() time.Duration {
	if a.RecoveryTime == 0 {
		return 0
	}
	return ms(a.Mods.Apply(SpellModCooldown, float64(a.RecoveryTime)))
}

// CategoryCooldown is the cooldown it puts on the spells of its category.
func (a *Ability) CategoryCooldown() time.Duration {
	if a.CategoryRecoveryTime == 0 {
		return 0
	}
	return ms(a.Mods.Apply(SpellModCooldown, float64(a.CategoryRecoveryTime)))
}

// CastTime is the unhasted cast time.
func (a *Ability) CastTime() time.Duration {
	return ms(a.Mods.Apply(SpellModCastingTime, float64(a.CastTimeMs())))
}

// Rage is the Rage it costs, for a spell that costs Rage. The server counts Rage in tenths and
// drops the fraction left by the percent cost auras: 35 Rage less 5% is 33.2.
func (a *Ability) Rage() float64 {
	if a.PowerType != 1 {
		return 0
	}
	// The small margin keeps 40 less 5% at 38, not 37.9, after float rounding.
	return math.Trunc(a.Mods.Apply(SpellModCost, float64(a.ManaCost))*a.costMultiplier()+1e-6) / 10
}

func (a *Ability) costMultiplier() float64 {
	if a.CostMultiplier == 0 {
		return 1
	}
	return a.CostMultiplier
}

// Energy is the energy it costs, for a spell that costs energy, or the Focus, which the sim plays on the
// energy bar.
func (a *Ability) Energy() float64 {
	if a.PowerType != PowerEnergy && a.PowerType != PowerFocus {
		return 0
	}
	return math.Max(0, a.Mods.Apply(SpellModCost, float64(a.ManaCost))*a.costMultiplier())
}

// RunicPower is the Runic Power it costs, for a spell that costs Runic Power. The data counts it
// in tenths.
func (a *Ability) RunicPower() float64 {
	if a.PowerType != PowerRunic {
		return 0
	}
	return math.Max(0, a.Mods.Apply(SpellModCost, float64(a.ManaCost))*a.costMultiplier()) / 10
}

// Mana is the mana it costs, for a spell that costs mana: a share of base mana and flat points.
func (a *Ability) Mana() core.ManaCostOptions {
	if a.PowerType != 0 || (a.ManaCostPercentage == 0 && a.ManaCost == 0) {
		return core.ManaCostOptions{}
	}
	return core.ManaCostOptions{
		BaseCost:   float64(a.ManaCostPercentage) / 100,
		FlatCost:   float64(a.ManaCost),
		Multiplier: a.Mods.Multiplier(SpellModCost) * a.costMultiplier(),
	}
}

// effectOps are the modifiers of each effect's value, after ALL_EFFECTS.
var effectOps = [3]int{SpellModEffect1, SpellModEffect2, SpellModEffect3}

// Effect is the spell's effect at index i.
func (a *Ability) Effect(i int) SpellEffect {
	for _, e := range a.Effects() {
		if e.Index == i {
			return e
		}
	}
	panic(fmt.Sprintf("coac: spell %d has no effect %d", a.ID, i))
}

// ModValue is an effect's value v with the modifiers of its value applied (SpellEffectInfo::CalcValue).
func (a *Ability) ModValue(i int, v float64) float64 {
	v = a.Mods.Apply(SpellModAllEffects, v)
	return a.Mods.Apply(effectOps[i], v)
}

// Value is effect i's value at the caster's level, its lowest roll for one that rolls dice, with
// its modifiers.
func (a *Ability) Value(i int) float64 {
	return a.ModValue(i, a.ValueAt(a.Effect(i), a.Level))
}

// Roll is a roll of effect i's value at the caster's level, with its modifiers.
func (a *Ability) Roll(sim *core.Simulation, i int) float64 {
	e := a.Effect(i)
	lo, hi := e.Range()
	return a.ModValue(i, a.RollAt(e, a.Level, sim.Roll(float64(lo), float64(hi))))
}

// Coefficients are the spell power and attack power coefficients of effect i's damage, direct or
// periodic.
func (a *Ability) Coefficients(i int, periodic bool) (sp, ap float64) {
	switch {
	case a.Bonus != nil && periodic:
		sp, ap = a.Bonus.DotBonus, a.Bonus.APDotBonus
	case a.Bonus != nil:
		sp, ap = a.Bonus.DirectBonus, a.Bonus.APBonus
	case a.EffectBonusMultiplier[i] == 0 && a.Tooltip[i] != (TooltipCoefficient{}):
		sp, ap = a.Tooltip[i].SP, a.Tooltip[i].AP
	case a.DmgClass == 0:
		return 0, 0
	default:
		sp = a.EffectBonusMultiplier[i]
	}
	spOps, apOps := []int{SpellModSpCoefficient}, []int{SpellModApCoefficient, SpellModApCoefficient2}
	if periodic {
		spOps = append(spOps, SpellModSpDotCoefficient)
		apOps = []int{SpellModApDotCoefficient, SpellModApDotCoefficient2}
	}
	sp, ap = a.modCoefficient(sp, spOps...), a.modCoefficient(ap, apOps...)
	if sp != 0 {
		sp = a.modCoefficient(sp, SpellModBonusMultiplier)
	}
	return sp, ap
}

// modCoefficient is a share of a stat with the modifiers of each op applied in turn. They work in percent of the
// stat: a flat one adds points, a percent one scales the share.
func (a *Ability) modCoefficient(share float64, ops ...int) float64 {
	for _, op := range ops {
		share = a.Mods.Apply(op, share*100) / 100
	}
	return share
}

// DamageMultiplier is what the talents' DAMAGE (or, for periodic damage, DOT) modifiers multiply
// its damage by.
func (a *Ability) DamageMultiplier(periodic bool) float64 {
	if periodic {
		return a.Mods.Multiplier(SpellModDot)
	}
	return a.Mods.Multiplier(SpellModDamage)
}

// Ticks are effect i's periodic ticks: how many the aura's duration makes, the time between them,
// and whether it ticks at apply too (one more tick).
func (a *Ability) Ticks(i int) (n int32, period time.Duration, atApply bool) {
	e := a.Effect(i)
	if e.Amplitude == 0 {
		panic(fmt.Sprintf("coac: effect %d of spell %d isn't periodic", i, a.ID))
	}
	dur := a.Mods.Apply(SpellModDuration, float64(a.DurationMs()))
	return int32(dur) / int32(e.Amplitude), ms(float64(e.Amplitude)), a.AttributesEx5&SpellAttr5StartPeriodicAtApply != 0
}

// CastSpeed is what hastes the spell's cast time (Unit::ModSpellCastTime): the ranged weapon's speed for
// a ranged spell, nothing for a melee one or one of no class, and spell haste (nil) for a magic one or one
// that asks for it.
func (s *Spell) CastSpeed() func(*core.Unit) float64 {
	const spellHasteAffects = 0x2000 // SPELL_ATTR5_SPELL_HASTE_AFFECTS_PERIODIC
	switch {
	case s.DmgClass == DmgClassRanged:
		return (*core.Unit).RangedSwingSpeed
	case s.DmgClass == DmgClassMelee, s.DmgClass == DmgClassNone && s.AttributesEx5&spellHasteAffects == 0:
		return func(*core.Unit) float64 { return 1 }
	}
	return nil
}

// Cast is the spell's cast: its GCD, cast time and cooldowns, unhasted GCD and all. Spells of a
// category share its cooldown.
func (c *Caster) Cast(a *Ability) core.CastConfig {
	cast := core.CastConfig{
		DefaultCast:     core.Cast{GCD: a.GCD(), CastTime: a.CastTime()},
		GCDIgnoresHaste: !a.GCDHasted(),
		CastSpeed:       a.CastSpeed(),
		Swings:          a.Swings(),
	}
	if cd := a.Cooldown(); cd > 0 {
		cast.CD = core.Cooldown{Timer: c.Char.NewTimer(), Duration: cd}
	}
	if cd := a.CategoryCooldown(); cd > 0 && a.Category != 0 {
		cast.SharedCD = core.Cooldown{Timer: c.CategoryTimer(a.Category), Duration: cd}
	}
	return cast
}

// CategoryTimer is the cooldown timer the spells of a category share.
func (c *Caster) CategoryTimer(category int) *core.Timer {
	if c.categoryTimers == nil {
		c.categoryTimers = map[int]*core.Timer{}
	}
	t, ok := c.categoryTimers[category]
	if !ok {
		t = c.Char.NewTimer()
		c.categoryTimers[category] = t
	}
	return t
}

// Damage is a hit of effect i: a roll of its value and its spell and attack power.
func (a *Ability) Damage(sim *core.Simulation, spell *core.Spell, i int, periodic bool) float64 {
	sp, ap := a.Coefficients(i, periodic)
	return a.Roll(sim, i) + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
}

// SpellConfig is the parts of a spell's config its data gives: action, school, costs, cast,
// damage multiplier and crit multiplier. The caller adds what it does.
func (c *Caster) SpellConfig(a *Ability) core.SpellConfig {
	config := core.SpellConfig{
		ActionID:         a.ActionID(),
		SpellSchool:      a.School(),
		Flags:            core.SpellFlagAPL | fromCaster(a.Spell),
		Cast:             c.Cast(a),
		DamageMultiplier: a.DamageMultiplier(false),
		ThreatMultiplier: 1,
	}
	switch {
	case a.Melee():
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = c.Char.DefaultMeleeCritMultiplier()
	default:
		config.ProcMask = core.ProcMaskSpellDamage
		config.CritMultiplier = c.Char.DefaultSpellCritMultiplier()
	}
	// CRITICAL_CHANCE modifiers (Spiritual Warrior's on the Spirit Charges, say) add crit chance
	// to the spell, as the server's Unit::GetUnitCriticalChance applies them.
	config.BonusCritRating = a.Mods.Apply(SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	if rage := a.Rage(); rage > 0 {
		config.RageCost = core.RageCostOptions{Cost: rage}
	}
	if mana := a.Mana(); mana.BaseCost > 0 || mana.FlatCost > 0 {
		config.ManaCost = mana
	}
	if rp := a.RunicPower(); rp > 0 && c.Char.HasRunicPowerBar() {
		config.RuneCost = core.RuneCostOptions{RunicPowerCost: rp}
	}
	return config
}

// ApplyDamageAuras puts the talents' damage done auras (MOD_DAMAGE_PERCENT_DONE, 79) onto the
// character, by school, with those a talent gives its whole party or raid, which the character is in. A
// talent that isn't passive teaches a spell, whose aura is up only once it's cast (SelfAura).
func (c *Caster) ApplyDamageAuras() {
	_, spells := SimData()
	add := func(misc int, value float64) {
		mult := 1 + value/100
		if misc&127 == 127 {
			c.Char.PseudoStats.DamageDealtMultiplier *= mult
			return
		}
		for mask, school := range schoolIndex {
			if misc&mask != 0 {
				c.Char.PseudoStats.SchoolDamageDealtMultiplier[school] *= mult
			}
		}
	}
	for _, e := range c.Coac.PassiveEffects(spells) {
		if e.Aura == AuraModDamagePercentDone && e.Lasts() {
			add(e.Misc, e.Value)
		}
	}
	for _, id := range c.Coac.TalentSpells() {
		s := spells.Spell(id)
		if s == nil || !s.IsPassive() {
			continue
		}
		for _, e := range s.Effects() {
			shared := e.Type == EffectApplyAreaAuraParty || e.Type == EffectApplyAreaAuraRaid
			if shared && e.Aura == AuraModDamagePercentDone {
				add(e.Misc, s.ValueAt(e, c.Coac.Level))
			}
		}
	}
}

// Targets is how many targets effect i hits: a chain effect's targets with the JUMP_TARGETS
// modifiers (Spell::SelectImplicitChainTargets), else the spell's MaxAffectedTargets (0 for no
// limit).
func (a *Ability) Targets(i int) int {
	if i >= 0 && a.EffectChainTarget[i] > 0 {
		return int(a.Mods.Apply(SpellModJumpTargets, float64(a.EffectChainTarget[i])))
	}
	return a.MaxAffectedTargets
}

// TargetSplit is what each hit of an area spell with SpellCustomAttr f4 = 0x80000000 deals when it hits n enemies:
// 0.5 + 0.5 / n of its damage, and 10 / n of that above 10 enemies.
func TargetSplit(n int) float64 {
	if n <= 0 {
		return 1
	}
	f := 0.5 + 0.5/float64(n)
	if n > 10 {
		f *= 10 / float64(n)
	}
	return f
}

// EffectIndex is the index of the spell's first effect of type t (Effect*), and for an aura
// effect (t EffectApplyAura) of aura type aura; -1 for none.
func (a *Ability) EffectIndex(t, aura int) int {
	for _, e := range a.Effects() {
		if e.Type == t && (t != EffectApplyAura || aura == 0 || e.Aura == aura) {
			return e.Index
		}
	}
	return -1
}
