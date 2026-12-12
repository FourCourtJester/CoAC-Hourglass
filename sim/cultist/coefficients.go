package cultist

import "github.com/wowsims/wotlk/sim/coac"

// coefficient is a spell's share of Shadow spell power and attack power.
type coefficient struct{ sp, ap float64 }

// coefficients are the spells' coefficients as the server's script adds them to the base value
// (cultist_scaling in AscensionCultistContracts.cpp, from AscensionCultistData.h). The database's
// spell_bonus_data rows for them are zero on purpose, so the data alone has the spells hit for their
// base damage. Only the level 60 ranks are here, the ones a character casts.
var coefficients = map[int]coefficient{
	354191: {sp: 1.00},               // Ancient Curse, the delayed hit
	500712: {sp: 1.50},               // Ancient Curse
	502241: {sp: 0.52, ap: 0.10},     // Malevolence
	572141: {sp: 0.23, ap: 0.09},     // Twilight Shieldtoss
	680576: {sp: 0.76255, ap: 0.125}, // Eldritch Force
	807815: {ap: 0.50},               // Dreadfall
	502122: {sp: 0.15, ap: 0.25},     // Blade of the Empire (0.30 with Presence of C'Thun)
	502182: {sp: 0.714},              // Horrorbolt
	504719: {sp: 0.28},               // Horrorbolt Volley
	504904: {sp: 1.00},               // Wrath of the Black Empire
	520332: {sp: 0.50, ap: 0.20},     // Gaze of C'Thun
	573311: {sp: 0.225, ap: 0.1},     // Eldritch Command
	800432: {sp: 0.55, ap: 0.10},     // Psychic Suppression, each tick
	803083: {sp: 0.18},               // Presence of Yogg-Saron
	803398: {sp: 0.44},               // Eldritch Devastation, each tick
	804999: {sp: 0.08, ap: 0.03},     // Tentacle of C'Thun
	807632: {sp: 0.135, ap: 0.075},   // Despoiled Ground, each tick
	805573: {sp: 0.65},               // Obliteration Beam
	806039: {sp: 0.12, ap: 0.005},    // Black Prayer, each tick
	806596: {sp: 0.75},               // Thoughtseize, each tick
	808045: {sp: 0.4641},             // Eldritch Shock
}

// ability is the spell as the character casts it, with the script's coefficients. A Cultist spell
// the script has none for gets none: the tooltip's would be a guess.
func (c *Cultist) ability(s *coac.Spell) *coac.Ability {
	a := c.g.AbilityOf(s)
	if s.SpellFamilyName != familyCultist {
		return a
	}
	k := coefficients[s.ID]
	a.Bonus = &coac.BonusRow{Entry: s.ID, DirectBonus: k.sp, DotBonus: k.sp, APBonus: k.ap, APDotBonus: k.ap}
	a.Tooltip = nil
	return a
}
