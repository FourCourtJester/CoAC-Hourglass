package necromancer

import "github.com/wowsims/wotlk/sim/coac"

// coefficient is a row of the server's NecromancerCoefficients (AscensionNecromancerData.h). The
// server's contract zeroes the effect's bonus multiplier and adds, to its base value, the caster's
// spell power of the school × sp (with the spell's BONUS_MULTIPLIER modifiers), Intellect ×
// intellect and attack power × ap. The data's spell_bonus_data rows for these spells are zeros, so
// the sim takes its coefficients from here.
type coefficient struct {
	spell, effect     int
	sp, intellect, ap float64
	school            int
	healing           bool
}

var coefficients = []coefficient{
	{302509, 0, 0.5, 0, 0, 32, false},
	{500237, 0, 0.169175, 0, 0, 32, false},
	{500338, 0, 0.11055, 0, 0, 32, false},
	{500365, 1, 0.33, 0, 0, 32, false},
	{500585, 0, 0.335, 0, 0, 32, false},
	{500968, 0, 0.15, 0, 0, 32, false},
	{501855, 0, 0.11055, 0, 0, 32, false},
	{501856, 0, 0.11055, 0, 0, 32, false},
	{501857, 0, 0.11055, 0, 0, 32, false},
	{501858, 0, 0.11055, 0, 0, 32, false},
	{501859, 0, 0.11055, 0, 0, 32, false},
	{501860, 0, 0.11055, 0, 0, 32, false},
	{501861, 0, 0.11055, 0, 0, 32, false},
	{501890, 0, 0.15, 0, 0, 32, false},
	{501891, 0, 0.15, 0, 0, 32, false},
	{501892, 0, 0.15, 0, 0, 32, false},
	{501940, 0, 0.25, 0, 0, 32, false},
	{501941, 0, 0.25, 0, 0, 32, false},
	{501942, 0, 0.25, 0, 0, 32, false},
	{501969, 0, 0.86989416, 0, 0, 16, false},
	{501970, 0, 0.86989416, 0, 0, 16, false},
	{501971, 0, 0.86989416, 0, 0, 16, false},
	{501972, 0, 0.86989416, 0, 0, 16, false},
	{501973, 0, 0.86989416, 0, 0, 16, false},
	{501974, 0, 0.86989416, 0, 0, 16, false},
	{501975, 0, 0.86989416, 0, 0, 16, false},
	{501976, 0, 0.86989416, 0, 0, 16, false},
	{501977, 0, 0.86989416, 0, 0, 16, false},
	{501978, 0, 0.86989416, 0, 0, 16, false},
	{501979, 0, 0.86989416, 0, 0, 16, false},
	{501980, 0, 0.86989416, 0, 0, 16, false},
	{503095, 0, 0.25, 0, 0, 32, false},
	{503640, 0, 0.25, 0, 0, 32, false},
	{504022, 0, 0.1, 0, 0, 40, false},
	{531132, 0, 2, 0, 0.5, 32, false},
	{533240, 0, 0.55, 0, 0, 40, false},
	{570042, 1, 0.1365, 0, 0, 1, false},
	{570131, 0, 0.06, 0, 0, 32, false},
	{572842, 0, 0.15, 0, 0, 32, false},
	{572843, 0, 0.15, 0, 0, 32, false},
	{572844, 0, 0.15, 0, 0, 32, false},
	{572845, 0, 0.15, 0, 0, 32, false},
	{583255, 0, 0.15, 0, 0, 32, false},
	{583256, 0, 0.15, 0, 0, 32, false},
	{680928, 0, 1.25, 0, 0, 32, false},
	{706450, 0, 0.75, 0, 0, 16, false},
	{706662, 0, 0.75, 0, 0, 16, false},
	{707000, 0, 0.03528, 0.03528, 0, 32, true},
	{707002, 0, 0.3, 0, 0, 32, false},
	{707010, 0, 0.75, 0, 0, 40, false},
	{707284, 0, 1.125, 0, 0, 1, false},
	{707592, 0, 1.405, 0, 0, 16, false},
	{707598, 0, 0.65, 0, 0, 40, false},
	{801411, 0, 0.4, 0, 0, 1, false},
	{801513, 0, 0.8, 0, 0, 16, false},
	{801514, 0, 0.1568, 0.1568, 0, 40, false},
	{801514, 2, 0.22, 0.5, 0, 32, true},
	{801516, 0, 0.35, 0, 0, 32, false},
	{801518, 1, 0.35, 0, 0, 40, false},
	{801545, 1, 0.25, 0, 0, 32, true},
	{801722, 0, 0.86989416, 0, 0, 16, false},
	{801728, 0, 0.35, 0, 0, 16, false},
	{801945, 0, 0.25, 0, 0, 32, false},
	{802130, 0, 0.2, 0, 0, 40, false},
	{802132, 0, 0.22, 0, 0, 32, false},
	{802353, 0, 0.25, 0, 0, 8, false},
	{803779, 0, 0.5971, 0, 0, 16, false},
	{805031, 1, 0.3, 0, 0, 32, true},
	{807339, 0, 0.148824, 0.148824, 0, 16, false},
	{808016, 0, 2, 0, 0, 48, false}}

// coefficientOf is the server's row for effect i of the spell, false for none.
func coefficientOf(spell, i int) (coefficient, bool) {
	for _, c := range coefficients {
		if c.spell == spell && c.effect == i {
			return c, true
		}
	}
	return coefficient{}, false
}

// withCoefficients puts the server's spell and attack power coefficients of the ability's first
// effect into its bonus row, which Ability.Coefficients reads (with the BONUS_MULTIPLIER
// modifiers). A spell with no row, or a heal's, keeps its own.
func withCoefficients(a *coac.Ability) *coac.Ability {
	c, ok := coefficientOf(a.ID, 0)
	if !ok || c.healing {
		return a
	}
	a.Bonus = &coac.BonusRow{Entry: a.ID, DirectBonus: c.sp, APBonus: c.ap}
	// A periodic first effect (Harvest Plague's) adds it to each tick.
	if a.Effect(0).Amplitude > 0 {
		a.Bonus.DotBonus, a.Bonus.APDotBonus = c.sp, c.ap
	}
	a.Tooltip = nil
	return a
}
