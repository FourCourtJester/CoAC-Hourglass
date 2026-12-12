package bloodmage

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats in the spells that the server's scripts add themselves
// (AscensionBloodmage*.cpp). The others have theirs in its spell_bonus_data rows, which the data has.
var coefficients = map[classkit.Effect]classkit.Coefficient{
	{Spell: heartbreak}:      {SP: 0.50, Spirit: 1},
	{Spell: bloodStrike}:     {SP: 0.40, AP: 0.15},
	{Spell: batBite}:         {SP: 0.40, AP: 0.20},
	{Spell: shadowForce}:     {Stamina: 0.25, Agility: 0.25, AP: 0.10},
	{Spell: enragedWound}:    {Stamina: 0.30},
	{Spell: shard}:           {SP: 0.10, AP: 0.05},
	{Spell: crimsonMaw}:      {},
	{Spell: mawBite}:         {},
	{Spell: kiss}:            {},
	{Spell: groundBleed}:     {},
	{Spell: reave}:           {},
	{Spell: reave, Index: 1}: {},
	{Spell: lunge, Index: 1}: {},
}
