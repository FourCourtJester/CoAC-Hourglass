package suncleric

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats that the server's scripts add to the spells
// (SunClericCoefficients). Justice's takes Fire spell power for either hand.
func (p *SunCleric) coefficients() map[classkit.Effect]classkit.Coefficient {
	out := map[classkit.Effect]classkit.Coefficient{
		{Spell: sunflare}:               {SP: sunflareSP},
		{Spell: dawnsear}:               {SP: 1},
		{Spell: sunRay}:                 {SP: 1},
		{Spell: horusath}:               {SP: 1},
		{Spell: rapture}:                {SP: 2},
		{Spell: flame}:                  {SP: 0.206923},
		{Spell: solarFlare, Index: 1}:   {SP: 0.26},
		{Spell: sunDownHit}:             {SP: 1.30},
		{Spell: glare, Index: 1}:        {SP: 0.274099},
		{Spell: radianceHit, Index: 1}:  {SP: 0.40, AP: 0.15},
		{Spell: justiceMain, Index: 1}:  {SP: 0.20},
		{Spell: justiceOff, Index: 1}:   {SP: 0.20},
		{Spell: sunslamHit}:             {AP: 0.159426},
		{Spell: valkyrsLand}:            {SP: 0.225, AP: 1},
		{Spell: empowered}:              {SP: 0.23, AP: 0.10},
		{Spell: dawnbreak}:              {SP: 0.25, AP: 0.10},
		{Spell: hammerHit}:              {SP: 0.22, AP: 0.12},
		{Spell: solarNova}:              {SP: 0.50, AP: 0.050575},
		{Spell: eclipseBurst, Index: 1}: {SP: 0.125, AP: 0.10},
		{Spell: justicar}:               {SP: 0.55, AP: 0.25},
		{Spell: blessingAbs}:            {SP: 1.5},
		{Spell: bastionBuff, Index: 1}:  {SP: 0.15},
	}
	if p.Has(sunsGift) {
		out[classkit.Effect{Spell: horusath}] = classkit.Coefficient{SP: 1, AP: 0.25}
	}
	if p.Has(grace) {
		// Grace raises Dawnsear's share by a percent of it, and adds to Sunflare's (AscensionSunClericDevotion.cpp).
		out[classkit.Effect{Spell: dawnsear}] = classkit.Coefficient{SP: 1 + p.Value(grace, 0)/100}
		out[classkit.Effect{Spell: sunflare}] = classkit.Coefficient{SP: sunflareSP + p.Value(grace, 1)/100}
	}
	return out
}

// sunflareSP is Sunflare's share of spell power: its 2.5 second cast's of a 3.5 second one's.
const sunflareSP = 2.5 / 3.5
