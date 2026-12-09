package primalist

import (
	"fmt"
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The rules the CoAC server casts the Primalist's spells by, read from its source:
//
//   - The GCD is the spell's StartRecoveryTime with GLOBAL_COOLDOWN modifiers, kept between 1 and
//     1.5 sec, and hasted only when it's 1.5 sec on a spell of GCD category 133 that isn't a melee
//     or ranged attack (Spell::TriggerGlobalCooldown). The Primalist's GCDs are 1.25 sec: unhasted.
//   - A coefficient is the spell's spell_bonus_data row (else its first rank's): direct or dot
//     spell power, ap or ap_dot attack power. With no row it's the effect's EffectBonusMultiplier
//     of spell power, nothing for a spell of damage class none. BONUS_MULTIPLIER modifiers scale it.
//     The Primalist's Physical spells of the magic damage class use their Nature spell power,
//     which in the sim is spell power.
//   - Periodic damage doesn't crit.
//   - A periodic aura with SpellAttr5 START_PERIODIC_AT_APPLY (0x200) ticks when it's applied too:
//     duration/amplitude + 1 ticks.
//   - Spells of the magic damage class roll spell hit and crit, critting for 150% whatever their
//     school; armor counts against the Physical ones.

// SpellAttr5StartPeriodicAtApply: a periodic aura that ticks once at apply as well.
const SpellAttr5StartPeriodicAtApply = 0x200

// Ability is one of the class's spells at the character's level, with the talents' modifiers.
type Ability struct {
	*coac.Spell
	// The talents' modifiers that change it.
	Mods coac.SpellMods
	// The coefficients' row, nil for none.
	Bonus *coac.BonusRow
	// The caster's level, which the effects' real points per level count from.
	Level int
	// What the talents' MOD_POWER_COST_SCHOOL_PCT (72) leave of its cost: 0.95 for -5%.
	CostMultiplier float64
}

// Ability is the rank of the spell whose first rank is firstRank at the character's level, or
// the spell itself for one the class doesn't learn by rank (a triggered spell, say).
func (p *Primalist) Ability(firstRank int) *Ability {
	_, spells := coac.SimData()
	id := spells.RankAt(ClassID, firstRank, p.Coac.Level)
	if id == 0 {
		id = firstRank
	}
	s := spells.Spell(id)
	if s == nil {
		panic(fmt.Sprintf("primalist: no spell %d in the data", id))
	}
	return &Ability{Spell: s, Mods: p.Mods.For(s), Bonus: spells.Bonus(id), Level: p.Coac.Level,
		CostMultiplier: p.CostMultiplier(s.SchoolMask)}
}

// CostMultiplier is what the talents' and class buffs' MOD_POWER_COST_SCHOOL_PCT (72) leave of the
// cost of a spell of the school mask. The server adds the auras up by school and uses the mask's
// first school (Spell::CalcPowerCost).
func (p *Primalist) CostMultiplier(schoolMask int) float64 {
	first := schoolMask & -schoolMask
	if first == 0 {
		first = 1
	}
	_, spells := coac.SimData()
	pct := coac.PassiveAura(p.Coac.PassiveEffects(spells), coac.AuraModPowerCostSchoolPct,
		func(e coac.PassiveEffect) bool { return e.Misc&first != 0 })
	return 1 + pct/100
}

func (a *Ability) ActionID() core.ActionID {
	return core.ActionID{SpellID: int32(a.ID)}
}

// The game's school masks as the sim's schools.
var schoolToSim = map[int]core.SpellSchool{
	1: core.SpellSchoolPhysical, 2: core.SpellSchoolHoly, 4: core.SpellSchoolFire,
	8: core.SpellSchoolNature, 16: core.SpellSchoolFrost, 32: core.SpellSchoolShadow,
	64: core.SpellSchoolArcane,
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
	gcd := a.Mods.Apply(coac.SpellModGlobalCooldown, float64(a.StartRecoveryTime))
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
	return ms(a.Mods.Apply(coac.SpellModCooldown, float64(a.RecoveryTime)))
}

// CategoryCooldown is the cooldown it puts on the spells of its category.
func (a *Ability) CategoryCooldown() time.Duration {
	if a.CategoryRecoveryTime == 0 {
		return 0
	}
	return ms(a.Mods.Apply(coac.SpellModCooldown, float64(a.CategoryRecoveryTime)))
}

// CastTime is the unhasted cast time.
func (a *Ability) CastTime() time.Duration {
	return ms(a.Mods.Apply(coac.SpellModCastingTime, float64(a.CastTimeMs())))
}

// Rage is the Rage it costs, for a spell that costs Rage. The server counts Rage in tenths and
// drops the fraction left by the percent cost auras: 35 Rage less 5% is 33.2.
func (a *Ability) Rage() float64 {
	if a.PowerType != 1 {
		return 0
	}
	// The small margin keeps 40 less 5% at 38, not 37.9, after float rounding.
	return math.Trunc(a.Mods.Apply(coac.SpellModCost, float64(a.ManaCost))*a.costMultiplier()+1e-6) / 10
}

func (a *Ability) costMultiplier() float64 {
	if a.CostMultiplier == 0 {
		return 1
	}
	return a.CostMultiplier
}

// Mana is the mana it costs, for a spell that costs mana: a share of base mana and flat points.
func (a *Ability) Mana() core.ManaCostOptions {
	if a.PowerType != 0 || (a.ManaCostPercentage == 0 && a.ManaCost == 0) {
		return core.ManaCostOptions{}
	}
	return core.ManaCostOptions{
		BaseCost:   float64(a.ManaCostPercentage) / 100,
		FlatCost:   float64(a.ManaCost),
		Multiplier: a.Mods.Multiplier(coac.SpellModCost) * a.costMultiplier(),
	}
}

// effectOps are the modifiers of each effect's value, after ALL_EFFECTS.
var effectOps = [3]int{coac.SpellModEffect1, coac.SpellModEffect2, coac.SpellModEffect3}

// Effect is the spell's effect at index i.
func (a *Ability) Effect(i int) coac.SpellEffect {
	for _, e := range a.Effects() {
		if e.Index == i {
			return e
		}
	}
	panic(fmt.Sprintf("primalist: spell %d has no effect %d", a.ID, i))
}

// ModValue is an effect's value v with the modifiers of its value applied (SpellEffectInfo::CalcValue).
func (a *Ability) ModValue(i int, v float64) float64 {
	v = a.Mods.Apply(coac.SpellModAllEffects, v)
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
	level := a.ValueAt(e, a.Level) - float64(e.Value())
	return a.ModValue(i, level+sim.Roll(float64(lo), float64(hi)))
}

// Coefficients are the spell power and attack power coefficients of effect i's damage, direct or
// periodic.
func (a *Ability) Coefficients(i int, periodic bool) (sp, ap float64) {
	switch {
	case a.Bonus != nil && periodic:
		sp, ap = a.Bonus.DotBonus, a.Bonus.APDotBonus
	case a.Bonus != nil:
		sp, ap = a.Bonus.DirectBonus, a.Bonus.APBonus
	case a.DmgClass == 0:
		return 0, 0
	default:
		sp = a.EffectBonusMultiplier[i]
	}
	return a.Mods.Apply(coac.SpellModBonusMultiplier, sp), ap
}

// DamageMultiplier is what the talents' DAMAGE (or, for periodic damage, DOT) modifiers multiply
// its damage by.
func (a *Ability) DamageMultiplier(periodic bool) float64 {
	if periodic {
		return a.Mods.Multiplier(coac.SpellModDot)
	}
	return a.Mods.Multiplier(coac.SpellModDamage)
}

// Ticks are effect i's periodic ticks: how many the aura's duration makes, the time between them,
// and whether it ticks at apply too (one more tick).
func (a *Ability) Ticks(i int) (n int32, period time.Duration, atApply bool) {
	e := a.Effect(i)
	if e.Amplitude == 0 {
		panic(fmt.Sprintf("primalist: effect %d of spell %d isn't periodic", i, a.ID))
	}
	dur := a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))
	return int32(dur) / int32(e.Amplitude), ms(float64(e.Amplitude)), a.AttributesEx5&SpellAttr5StartPeriodicAtApply != 0
}

// Cast is the spell's cast: its GCD, cast time and cooldowns, unhasted GCD and all. Spells of a
// category share its cooldown.
func (p *Primalist) Cast(a *Ability) core.CastConfig {
	cast := core.CastConfig{
		DefaultCast:     core.Cast{GCD: a.GCD(), CastTime: a.CastTime()},
		GCDIgnoresHaste: !a.GCDHasted(),
	}
	if cd := a.Cooldown(); cd > 0 {
		cast.CD = core.Cooldown{Timer: p.NewTimer(), Duration: cd}
	}
	if cd := a.CategoryCooldown(); cd > 0 && a.Category != 0 {
		cast.SharedCD = core.Cooldown{Timer: p.CategoryTimer(a.Category), Duration: cd}
	}
	return cast
}

// CategoryTimer is the cooldown timer the spells of a category share.
func (p *Primalist) CategoryTimer(category int) *core.Timer {
	if p.categoryTimers == nil {
		p.categoryTimers = map[int]*core.Timer{}
	}
	t, ok := p.categoryTimers[category]
	if !ok {
		t = p.NewTimer()
		p.categoryTimers[category] = t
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
func (p *Primalist) SpellConfig(a *Ability) core.SpellConfig {
	config := core.SpellConfig{
		ActionID:         a.ActionID(),
		SpellSchool:      a.School(),
		Flags:            core.SpellFlagAPL,
		Cast:             p.Cast(a),
		DamageMultiplier: a.DamageMultiplier(false),
		ThreatMultiplier: 1,
	}
	switch {
	case a.Melee():
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = p.DefaultMeleeCritMultiplier()
	default:
		config.ProcMask = core.ProcMaskSpellDamage
		config.CritMultiplier = p.DefaultSpellCritMultiplier()
	}
	// CRITICAL_CHANCE modifiers (Spiritual Warrior's on the Spirit Charges, say) add crit chance
	// to the spell, as the server's Unit::GetUnitCriticalChance applies them.
	config.BonusCritRating = a.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	if rage := a.Rage(); rage > 0 {
		config.RageCost = core.RageCostOptions{Cost: rage}
	}
	if mana := a.Mana(); mana.BaseCost > 0 || mana.FlatCost > 0 {
		config.ManaCost = mana
	}
	return config
}

// ApplyDamageAuras puts the talents' damage done auras (MOD_DAMAGE_PERCENT_DONE, 79) onto the
// character, by school.
func (p *Primalist) ApplyDamageAuras() {
	_, spells := coac.SimData()
	for _, e := range p.Coac.PassiveEffects(spells) {
		if e.Aura != coac.AuraModDamagePercentDone {
			continue
		}
		mult := 1 + e.Value/100
		if e.Misc&127 == 127 {
			p.PseudoStats.DamageDealtMultiplier *= mult
			continue
		}
		for mask, school := range schoolIndex {
			if e.Misc&mask != 0 {
				p.PseudoStats.SchoolDamageDealtMultiplier[school] *= mult
			}
		}
	}
}

// Targets is how many targets effect i hits: a chain effect's targets with the JUMP_TARGETS
// modifiers (Spell::SelectImplicitChainTargets), else the spell's MaxAffectedTargets (0 for no
// limit).
func (a *Ability) Targets(i int) int {
	if i >= 0 && a.EffectChainTarget[i] > 0 {
		return int(a.Mods.Apply(coac.SpellModJumpTargets, float64(a.EffectChainTarget[i])))
	}
	return a.MaxAffectedTargets
}

// EffectIndex is the index of the spell's first effect of type t (Effect*), and for an aura
// effect (t EffectApplyAura) of aura type aura; -1 for none.
func (a *Ability) EffectIndex(t, aura int) int {
	for _, e := range a.Effects() {
		if e.Type == t && (t != coac.EffectApplyAura || aura == 0 || e.Aura == aura) {
			return e.Index
		}
	}
	return -1
}
