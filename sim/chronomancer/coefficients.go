package chronomancer

import "github.com/wowsims/wotlk/sim/coac"

// ability is the spell as the character casts it, with the coefficients the server has for it. A
// Chronomancer spell with none gets none: Melt Reality and Decomposition deal their base damage alone.
func (c *Chronomancer) ability(s *coac.Spell) *coac.Ability {
	a := c.g.AbilityOf(s)
	if s.SpellFamilyName != familyChronomancer {
		return a
	}
	a.Tooltip = nil
	row := coac.BonusRow{Entry: s.ID}
	if a.Bonus != nil {
		row = *a.Bonus
	}
	penalty := levelPenalty(s, a.Level)
	row.DirectBonus *= penalty
	row.DotBonus *= penalty
	a.Bonus = &row
	if c.has(unearthedPools) && a.PowerType == coac.PowerMana && s.CastTimeMs() == 0 && s.AttributesEx&channeled == 0 {
		// ASCENSION_MOD_INSTANT_MANA_COST_PCT, on top of the school's (SpellInfo::CalcPowerCost). A wand
		// spell's shot takes time of its own, so it isn't one.
		a.CostMultiplier -= float64(c.spells.Spell(unearthedPools).Effects()[0].Value()) / 100
	}
	return a
}

// channeled is SpellAttr1 IS_CHANNELED and IS_SELF_CHANNELED.
const channeled = 0x44

// levelPenalty is what a rank learned long ago keeps of its spell power coefficient
// (Unit::CalculateLevelPenalty): (its level + 6) over the caster's, for a rank with a higher one
// after it.
func levelPenalty(s *coac.Spell, level int) float64 {
	if s.SpellLevel <= 0 || s.SpellLevel >= s.MaxLevel {
		return 1
	}
	factor := min(1, float64(s.SpellLevel+6)/float64(level))
	if s.SpellLevel < 20 {
		factor *= 1 - float64(20-s.SpellLevel)*3.75/100
	}
	return factor
}
