package felsworn

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats that the server's scripts add to the spells
// (FelswornCoefficients and felsworn_scaling). The Shadowflame ones take the higher of Fire and Shadow spell power,
// which are the same on the character sheet.
func coefficients() map[classkit.Effect]classkit.Coefficient {
	out := map[classkit.Effect]classkit.Coefficient{
		{Spell: smite}:              {AP: 0.19, SP: 0.60},
		{Spell: fireball}:           {SP: 0.50},
		{Spell: sunderHit}:          {AP: 0.20, SP: 0.25},
		{Spell: sunderGround}:       {AP: 0.12},
		{Spell: torpedoHit}:         {AP: 0.35},
		{Spell: assaultMain}:        {AP: 0.145},
		{Spell: assaultOff}:         {AP: 0.145},
		{Spell: immolation}:         {AP: 0.23, SP: 0.30},
		{Spell: felhoof, Index: 1}:  {AP: 0.285},
		{Spell: whirlingHit}:        {AP: 0.5614286},
		{Spell: ruin}:               {SP: 1.32},
		{Spell: felwrath}:           {SP: 0.40},
		{Spell: felwrathBurn}:       {SP: 0.10 / felwrathTicks},
		{Spell: chaosHit}:           {SP: 0.48},
		{Spell: felstrike}:          {SP: 0.05},
		{Spell: infernal, Index: 1}: {SP: 1.05},
		{Spell: sargeras, Index: 1}: {SP: 0.85},
		{Spell: tyrantsGaze}:        {AP: 0.35},
		{Spell: spilled}:            {AP: 0.10},
		{Spell: doomscar, Index: 1}: {AP: 0.30},
	}
	// Fel Fireball's ranks past its first few share a larger one.
	for rank := 501281; rank <= 501291; rank++ {
		out[classkit.Effect{Spell: rank}] = classkit.Coefficient{SP: 0.62}
	}
	return out
}

// felwrathTicks is how many ticks the server shares Felwrath's burn among.
const felwrathTicks = 6
