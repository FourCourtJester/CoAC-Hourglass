package tinker

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats in the spells, which the server's script has in one table
// (TinkerCoefficients), and for the augmentations in another place (GetAugmentationRangedCoefficient). The devices'
// spells count the character's own stats.
var coefficients = map[classkit.Effect]classkit.Coefficient{
	{Spell: rocketHit}:              {SP: 0.35, RAP: 0.35},
	{Spell: sticky, Index: 1}:       {SP: 0.407381, AP: 0.213},
	{Spell: lesserSticky, Index: 1}: {SP: 0.10, AP: 0.50},
	{Spell: lesserLoiter, Index: 1}: {SP: 0.05, AP: 0.025},
	{Spell: hyperblast}:             {SP: 0.55, RAP: 0.36},
	{Spell: hyperTurret}:            {SP: 0.55, RAP: 0.36},
	{Spell: firepotHit}:             {SP: 0.45, RAP: 0.175},
	{Spell: bombToss}:               {SP: 0.50, RAP: 0.30},
	{Spell: gear}:                   {RAP: 0.16},
	{Spell: arcHit}:                 {SP: 0.20, RAP: 0.20},
	{Spell: technicalBeam}:          {SP: 0.75, AP: 0.40},
	{Spell: sentryShot}:             {AP: 0.07},
	{Spell: grenade}:                {},
	{Spell: grenade, Index: 1}:      {SP: 0.05, AP: 0.085 / 3},
	{Spell: turretShock}:            {AP: 0.20},
	{Spell: flameHit}:               {SP: 0.40, RAP: 0.12},
	{Spell: barrageHit}:             {SP: 0.11, AP: 0.175},
	{Spell: spiderBlast}:            {SP: 0.18, RAP: 0.18},
	{Spell: heavyBlast}:             {RAP: 0.55},
	{Spell: zap}:                    {AP: 0.35},
	{Spell: deathballHit}:           {RAP: 0.35},
	{Spell: drillSmash}:             {AP: 0.09},
	{Spell: rustbite}:               {AP: 0.10},
	{Spell: crashSite}:              {SP: 0.11, AP: 0.10},
	{Spell: haymaker}:               {RAP: 0.15},
	{Spell: combusted}:              {RAP: 0.20},
	{Spell: piercingHit}:            {RAP: 0.11},
	{Spell: explosiveHit}:           {SP: 0.25, RAP: 0.10},
	{Spell: tracer, Index: 2}:       {SP: 0.15, RAP: 0.08},
	{Spell: gearToss}:               {SP: 0.45},
	{Spell: airBlast}:               {SP: 1.35, RAP: 0.50},
	{Spell: bombardHit}:             {SP: 0.55, RAP: 0.20},

	{Spell: smash}:       {},
	{Spell: missile}:     {},
	{Spell: livingFlame}: {},
	{Spell: scrapShot}:   {},
	{Spell: gatlingHit}:  {},
	{Spell: dynamite}:    {},
	{Spell: laser}:       {},
	{Spell: laserPet}:    {},
}

// levelShare is what the server's level curve leaves of the base damage of some devices' spells at level 60
// (AscensionTinkerContracts.cpp), and scaledDown are those spells.
const levelShare = 0.0267291844060354 + 0.0048541098014737*60 + 0.0001859597762293*60*60

var scaledDown = map[int]bool{
	firepotHit: true, sentryShot: true, turretShock: true,
	piercingHit: true, explosiveHit: true, aetherHit: true,
}
