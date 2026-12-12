package witchhunter

import "github.com/wowsims/wotlk/sim/coac/classkit"

// coefficients are the shares of the character's stats that the server's scripts add to the spells
// (WitchCoefficients), and those its data has for the spells the scripts leave alone.
func (p *WitchHunter) coefficients() map[classkit.Effect]classkit.Coefficient {
	return map[classkit.Effect]classkit.Coefficient{
		{Spell: dawn}:                   {AP: 0.15, SP: 0.15},
		{Spell: dawn, Index: 1}:         {},
		{Spell: bola, Index: 1}:         {AP: 0.30},
		{Spell: purifiedBola, Index: 1}: {AP: 0.40},
		{Spell: burrow}:                 {AP: 0.25},
		{Spell: caltropHit}:             {RAP: 0.25},
		{Spell: shadowTrapped}:          {AP: 0.34},
		{Spell: deathTrapHit}:           {AP: 1},
		{Spell: scourgeHit}:             {AP: 1, SP: 2},
		{Spell: brandBlast}:             {AP: 1, SP: 1},

		{Spell: boltExtra}:           {RAP: 0.20},
		{Spell: witchbane}:           {RAP: 0.15},
		{Spell: tormentor}:           {RAP: 0.295},
		{Spell: tormentor, Index: 2}: {SP: 0.175},
		{Spell: heartseeking}:        {RAP: 0.50, SP: 0.30},
		{Spell: bountyHit}:           {RAP: 0.30, SP: 0.45},
		{Spell: frenzyShot}:          {RAP: 0.10, SP: 0.20},

		{Spell: quickdraw, Index: 1}:  {RAP: 0.20},
		{Spell: sixfoldHit, Index: 1}: {RAP: 0.25},
		{Spell: flock}:                {AP: 0.35, SP: 1.0625},
		{Spell: crows}:                {RAP: 0.10, SP: 0.175},

		{Spell: dusk}:                 {SP: 0.15},
		{Spell: dusk, Index: 1}:       {SP: 0.15},
		{Spell: lantern}:              {AP: 0.15},
		{Spell: judgement}:            {AP: 0.40, SP: 1 + p.ashes()},
		{Spell: edgeMain}:             {SP: p.ashes()},
		{Spell: edgeOff}:              {SP: p.ashes()},
		{Spell: torchlight, Index: 1}: {AP: 0.30, SP: 0.45},
		{Spell: stake}:                {AP: 0.675},
		{Spell: flourishPulse}:        {AP: 1},
		{Spell: pureFlame}:            {AP: 0.45, SP: 0.25},

		{Spell: witchblight}:         {AP: 0.20, SP: 0.50},
		{Spell: sealCurse}:           {AP: 0.146, SP: 0.192},
		{Spell: chainsHit, Index: 1}: {AP: 0.15, SP: 0.55},
		{Spell: graspHit}:            {AP: 0.10, SP: 0.15},
		{Spell: stormHit}:            {AP: 0.08, SP: 0.24},
		{Spell: fever}:               {AP: 0.12},
		{Spell: peril, Index: 1}:     {AP: 0.24},
		{Spell: rage}:                {AP: 0.28},
	}
}

// ashes is what Cinder and Ashes adds to the share of spell power in Purifier's Edge and Fiery Judgement.
func (p *WitchHunter) ashes() float64 {
	if !p.Has(cinder) {
		return 0
	}
	return p.Value(cinder, 0) / 100
}

const cinder = 707317
