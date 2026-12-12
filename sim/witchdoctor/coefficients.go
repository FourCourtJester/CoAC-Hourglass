package witchdoctor

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats that the server's scripts add to the spells
// (DoctorCoefficients). Hexfire's are of Fire or Nature spell power, whichever is higher, which are the same on the
// character sheet. Overflowing Juju raises those of spell power for the spells its data names.
func (p *WitchDoctor) coefficients() map[classkit.Effect]classkit.Coefficient {
	more := 1.0
	if p.Has(overflowing) {
		more += p.Value(overflowing, 0) / 100
	}
	return map[classkit.Effect]classkit.Coefficient{
		{Spell: puppets}:                {SP: 0.22},
		{Spell: voodooFire}:             {SP: 0.12, RAP: 0.125},
		{Spell: shadowflare}:            {SP: 0.35 * more, RAP: 0.10},
		{Spell: hex}:                    {SP: 0.05},
		{Spell: hex, Index: 1}:          {SP: 0.08, RAP: 0.10},
		{Spell: juju}:                   {SP: more, Spirit: 0.30},
		{Spell: voiceHit}:               {SP: 0.25},
		{Spell: volley}:                 {RAP: 0.285},
		{Spell: glaive}:                 {SP: 0.50, RAP: 0.50},
		{Spell: godslayHit}:             {SP: 0.75, RAP: 0.35},
		{Spell: arrow}:                  {SP: 0.25 * more, RAP: 0.20},
		{Spell: wrath}:                  {SP: 0.625 * more, RAP: 0.11},
		{Spell: hexfire}:                {SP: 0.55, Spirit: 0.50},
		{Spell: hexfireWrath}:           {SP: 0.75 * more},
		{Spell: hexfireWrath, Index: 1}: {SP: 0.10 * more},
		{Spell: marionetteHit}:          {SP: 0.50},
		{Spell: viperFire}:              {RAP: 0.15},
		{Spell: eclipse}:                {SP: 0.15, RAP: 0.07},
		{Spell: eclipseWide}:            {SP: 0.15, RAP: 0.15},
		{Spell: umbral}:                 {RAP: 0.10},
		{Spell: veilHit}:                {SP: 0.10, AP: 0.045},
		{Spell: wardAttack}:             {SP: 0.12},
	}
}
