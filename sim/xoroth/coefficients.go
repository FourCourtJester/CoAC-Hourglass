package xoroth

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats that the server's scripts add to the spells
// (XorothCoefficients). Punisher raises Seeking Flame's by a quarter.
func (p *Knight) coefficients() map[classkit.Effect]classkit.Coefficient {
	seeking := classkit.Coefficient{SP: 0.336188, AP: 0.33}
	if p.Has(punisher) {
		seeking.SP, seeking.AP = seeking.SP*punished, seeking.AP*punished
	}
	return map[classkit.Effect]classkit.Coefficient{
		{Spell: fleshHook}:                   {AP: 0.37125},
		{Spell: chainwhip}:                   {SP: 0.25, AP: 0.45},
		{Spell: spikes}:                      {AP: 0.30},
		{Spell: seekingFlame}:                seeking,
		{Spell: hellmaw}:                     {SP: 0.143, AP: 0.14},
		{Spell: hellmaw, Index: 2}:           {SP: 0.18, AP: 0.10},
		{Spell: flames}:                      {SP: 0.45, AP: 0.15},
		{Spell: bladeFire, Index: 1}:         {AP: 0.325},
		{Spell: unleashDeath}:                {AP: 0.75},
		{Spell: unleashWar}:                  {SP: 0.20, AP: 0.16},
		{Spell: unleashApocalypse}:           {SP: 0.24},
		{Spell: unleashApocalypse, Index: 1}: {SP: 0.0725},
		{Spell: impUnleash}:                  {SP: 0.24},
		{Spell: impUnleash, Index: 1}:        {SP: 0.0725},
		{Spell: stormHit}:                    {SP: 0.25, AP: 0.08},
		{Spell: stormEmber}:                  {SP: 0.05, AP: 0.05},
		{Spell: raining}:                     {SP: 0.225},
		{Spell: infernoBurst}:                {SP: 0.10, AP: 0.05},
		{Spell: implosion, Index: 1}:         {SP: 0.50, AP: 0.10, Strength: 0.25},
		{Spell: bellows}:                     {SP: 0.40, AP: 0.27625},
		{Spell: torn}:                        {AP: 0.075},
		{Spell: shieldgore, Index: 1}:        {AP: 0.35},
		{Spell: curse}:                       {AP: 0.20},
		{Spell: abyssal, Index: 1}:           {SP: 1, AP: 1},
		{Spell: breathFire}:                  {AP: 0.20},
		{Spell: rebuked, Index: 1}:           {},
	}
}

// punished is what Punisher leaves of Seeking Flame's shares.
const punished = 1.25
