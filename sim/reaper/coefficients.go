package reaper

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats in the spells, which the server has in its spell_bonus_data rows
// and, for a few, its scripts.
var coefficients = map[classkit.Effect]classkit.Coefficient{
	{Spell: murder}:                {AP: 0.18},
	{Spell: wraithblade, Index: 1}: {SP: 0.625, AP: 0.18},
	{Spell: soulrend}:              {SP: 0.297, AP: 0.36},
	{Spell: soulslam, Index: 1}:    {AP: 0.342},
	{Spell: soulBolt}:              {AP: 0.40},
	{Spell: siphon, Index: 1}:      {AP: 0.310294},
	{Spell: screechHit}:            {AP: 0.25},
	{Spell: harvestHit}:            {SP: 0.10, AP: 0.05},
	{Spell: doomrend}:              {AP: 0.35},
	{Spell: frenzyTick}:            {AP: 0.36},
	{Spell: frenzyEnd}:             {AP: 0.45},
	{Spell: darkrendBleed}:         {AP: 0.085},
	{Spell: bloodshatter}:          {AP: 0.20},
	{Spell: deathchaser}:           {AP: 0.08},
	{Spell: jailersHit}:            {AP: 0.18},
	{Spell: graveHit}:              {AP: 0.36},
	{Spell: requiem}:               {AP: 0.40},
	{Spell: splinter}:              {AP: 0.05, Stamina: 0.035},
	{Spell: rotting, Index: 1}:     {},
	{Spell: crows}:                 {},
	{Spell: reap}:                  {},
	{Spell: reap, Index: 1}:        {},
	{Spell: soulStrike}:            {},
	{Spell: soulStrike, Index: 1}:  {},
	{Spell: slaughter}:             {},
	{Spell: dreadwake}:             {},
	{Spell: decimate}:              {},
	{Spell: thresh}:                {},
	{Spell: shudderHit}:            {},
	{Spell: dirgeHit}:              {},
	{Spell: doomrend, Index: 1}:    {},
	{Spell: wraithblade}:           {},
	{Spell: wraithblade, Index: 2}: {},
}
