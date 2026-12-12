package starcaller

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// terms are what the server adds to an effect's value from the caster's stats (StarcallerCoefficients
// in AscensionStarcallerData.h): shares of Arcane spell power, attack power, ranged attack power,
// Intellect and maximum mana.
type terms struct{ sp, ap, rap, intellect, mana float64 }

// coefficients are the effects' terms, by the spell's first rank and the effect. A Starcaller spell's
// spell_bonus_data row is empty, so one that isn't here deals its value alone.
var coefficients = map[[2]int]terms{
	{huntressShot, 0}:        {sp: 0.25, mana: 0.0385},
	{starsunder, 1}:          {sp: 0.30, mana: 0.042},
	{lunarLance, 0}:          {sp: 0.35, ap: 0.21},
	{lunarLance, 1}:          {sp: 0.10, ap: 0.05},
	{moonArrow, 0}:           {sp: 0.33, rap: 0.48, intellect: 0.15},
	{starfireShot, 0}:        {mana: 0.09},
	{trueshotHit, 1}:         {sp: 0.185, mana: 0.03},
	{starcall, 0}:            {sp: 0.33},
	{fanOfKnives, 0}:         {sp: 0.30, mana: 0.03},
	{umbralHit, 0}:           {sp: 0.635, ap: 0.22},
	{astralBlade, 0}:         {sp: 1, ap: 1, mana: 0.10},
	{sentinelGlaive, 1}:      {mana: 0.03},
	{starburst, 0}:           {sp: 0.30, ap: 0.15, mana: 0.05},
	{starsweep, 0}:           {sp: 0.35, ap: 0.30},
	{arrowOfTheGoddess, 0}:   {mana: 0.45},
	{moonblade, 0}:           {intellect: 1},
	{starfireBarrage, 0}:     {sp: 0.40},
	{barrageTicks, 0}:        {sp: 0.075},
	{arrowsInTheNightHit, 0}: {sp: 0.081429, rap: 0.03},
	{unleashedWisp, 0}:       {sp: 0.135},
	{secondMoonHit, 0}:       {sp: 0.30},
	{lunarChargeHit, 0}:      {sp: 0.2875, ap: 0.05},
	{precisionBlade, 0}:      {sp: 0.245},
	{avatarStrike, 0}:        {sp: 0.065, intellect: 0.22},
	{starFlare, 0}:           {sp: 0.10, ap: 0.07},
	{bondsOfJusticeHit, 0}:   {sp: 1.2},
	{scatteredStar, 0}:       {sp: 0.182183},
}

// ability is the spell as the character casts it. The stats a Starcaller spell adds are in amount,
// not in the data's coefficients.
func (c *Starcaller) ability(s *coac.Spell) *coac.Ability {
	a := c.g.AbilityOf(s)
	if s.SpellFamilyName == familyStarcaller {
		a.Tooltip = nil
		a.Bonus = &coac.BonusRow{Entry: s.ID}
	}
	return a
}

// amount is a roll of the effect's value with the caster's stats in it, then the modifiers of its
// value (starcaller_scaling::ModifySpellEffectBaseValue, before SpellEffectInfo::CalcValue's mods).
func (c *Starcaller) amount(sim *core.Simulation, spell *core.Spell, a *coac.Ability, i int) float64 {
	e := a.Effect(i)
	lo, hi := e.Range()
	return a.ModValue(i, a.RollAt(e, a.Level, sim.Roll(float64(lo), float64(hi)))+c.statTerms(spell, a, i))
}

// statTerms are what the caster's stats add to the effect's value now.
func (c *Starcaller) statTerms(spell *core.Spell, a *coac.Ability, i int) float64 {
	k, ok := c.termsOf(a.ID, i)
	if !ok {
		return 0
	}
	return k.sp*max(0, spell.SpellPower()) +
		k.ap*c.g.GetStat(stats.AttackPower) +
		k.rap*c.g.GetStat(stats.RangedAttackPower) +
		k.intellect*c.g.GetStat(stats.Intellect) +
		k.mana*c.g.MaxMana()
}

// termsOf are the terms of the spell's effect. Trueshot's hits are four spells of their own in the data,
// not the ranks of one.
func (c *Starcaller) termsOf(id, i int) (terms, bool) {
	first := c.spells.FirstRank(id)
	if first > trueshotHit && first <= trueshotHit+3 {
		first = trueshotHit
	}
	k, ok := coefficients[[2]int{first, i}]
	return k, ok
}
