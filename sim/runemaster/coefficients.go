package runemaster

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats in the spells whose shares the server's scripts or talents
// change where the data doesn't have it (AscensionRunemasterTalents.cpp, AscensionRunemasterGlyphs.cpp). The others
// have theirs in its spell_bonus_data rows, which the data has.
func (p *Runemaster) coefficients() map[classkit.Effect]classkit.Coefficient {
	// Forbidden Engraving raises the Weapon Engravings' shares of both powers too.
	runes := 1.0
	if p.Has(forbidden) {
		runes += p.Value(forbidden, 0) / 100
	}
	out := map[classkit.Effect]classkit.Coefficient{
		{Spell: firebrand}: {SP: 0.20 * runes, AP: 0.075 * runes},
		{Spell: earthHit}:  {SP: 0.115 * runes, AP: 0.0875 * runes},
		{Spell: iceHit}:    {SP: 0.36 * runes, AP: 0.24 * runes},
		{Spell: arcaneHit}: {SP: 0.30 * runes, AP: 0.05 * runes},
		// The four elemental versions of Primordial Blast have no share of any power on the server, though their
		// tooltips say so.
		{Spell: ignis}: {}, {Spell: lithos}: {}, {Spell: hydros}: {}, {Spell: stratus}: {},
		{Spell: flameScript}: {}, {Spell: frostScript}: {}, {Spell: natureScript}: {}, {Spell: arcaneScript}: {},
	}
	if p.Has(unleashedPower) {
		// The only share of spell power that Frost Glyph has.
		out[classkit.Effect{Spell: frostUnleash}] = classkit.Coefficient{SP: p.Value(unleashedPower, 0) / 100}
	}
	return out
}
