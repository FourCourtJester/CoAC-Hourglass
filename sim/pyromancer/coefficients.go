package pyromancer

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of Fire spell power that the server's scripts add to each spell's effects, by its
// first rank (PyromancerCoefficients in AscensionPyromancerData.h). Every rank shares them. The healing ones
// aren't here.
func coefficients() map[classkit.Effect]classkit.Coefficient {
	out := map[classkit.Effect]classkit.Coefficient{}
	for effect, sp := range map[classkit.Effect]float64{
		{Spell: flareBolt}: 0.571, {Spell: explode}: 1.13, {Spell: lavaShard}: 0.95, {Spell: blaze}: 0.29375,
		{Spell: neltharion}: 0.48, {Spell: meteorHit}: 1.25, {Spell: dragonLeap}: 0.30, {Spell: ignisHit}: 1.00,
		{Spell: circleHit}: 0.31, {Spell: firestormHit}: 0.40,
		{Spell: ignite}: 0.09, {Spell: infernus}: 0.20, {Spell: pillar}: 0.3124, {Spell: pillar, Index: 1}: 0.34364,
		{Spell: echo}: 1.05, {Spell: firefall}: 0.3124, {Spell: maw}: 1.00, {Spell: dragonsWrath}: 0.30, {Spell: volcano}: 0.11,
		{Spell: cleansingHit}: 0.148, {Spell: emberheartHit}: 0.35,
	} {
		out[effect] = classkit.Coefficient{SP: sp}
	}
	return out
}
