package venomancer

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats that the server's scripts add to the spells
// (VenomancerCoefficients), with what three talents make of them.
func (p *Venomancer) coefficients() map[classkit.Effect]classkit.Coefficient {
	serpent, wither := 1.30, 0.20
	if id := p.Rank(embrace2, embrace1); id != 0 {
		serpent *= 1 + p.Value(id, 1)/100
	}
	if p.Has(withered) {
		wither *= 1 + p.Value(withered, 0)/100
	}
	blighting := 0.18
	if p.Has(venomics) {
		blighting *= 1 + p.Value(venomics, 0)/100
	}
	return map[classkit.Effect]classkit.Coefficient{
		{Spell: bolt}:               {SP: 0.814},
		{Spell: fang}:               {SP: serpent},
		{Spell: wilt}:               {SP: 0.20},
		{Spell: spore}:              {SP: 0.20},
		{Spell: spore, Index: 1}:    {SP: 0.175},
		{Spell: mycosis}:            {SP: 0.65},
		{Spell: mushroom}:           {SP: 0.25},
		{Spell: coil, Index: 1}:     {SP: 0.12},
		{Spell: fungarianHit}:       {SP: 0.65},
		{Spell: mycelialRing}:       {},
		{Spell: spindle}:            {SP: 0.40},
		{Spell: spindles}:           {SP: 0.65},
		{Spell: blighted}:           {SP: blighting},
		{Spell: weakened, Index: 1}: {SP: 0.125},
		{Spell: weaponsJet}:         {SP: 0.10, AP: 0.10},

		{Spell: bite}:            {SP: 0.40},
		{Spell: kiss}:            {SP: 0.50, AP: 0.30},
		{Spell: withering}:       {SP: wither},
		{Spell: corrosiveHit}:    {SP: 0.725},
		{Spell: sting}:           {SP: 0.10},
		{Spell: sting, Index: 1}: {SP: 0.25},
		{Spell: widowmaker}:      {SP: 0.45},
		{Spell: rotfang}:         {SP: 0.22},
		{Spell: facemelter}:      {SP: 0.15},
		{Spell: contagious}:      {SP: 0.20},
		{Spell: miasma}:          {SP: 0.125},
		{Spell: broodTrapHit}:    {SP: 1.50},

		{Spell: hivebreak}:  {SP: 0.35, AP: 0.15},
		{Spell: crash}:      {SP: 0.20, AP: 0.140625},
		{Spell: rush}:       {SP: 0.50, AP: 0.140625},
		{Spell: claw}:       {},
		{Spell: venomtip}:   {SP: 0.11, AP: 0.10},
		{Spell: expulsion}:  {SP: 0.10, AP: 0.05},
		{Spell: stingerHit}: {},
		{Spell: locustHit}:  {SP: 0.10, AP: 0.03},
		{Spell: impale}:     {SP: 0.510714},
		{Spell: wicked}:     {SP: 0.0566667, AP: 0.032},
		{Spell: toxicHit}:   {},
		{Spell: slime}:      {},
	}
}
