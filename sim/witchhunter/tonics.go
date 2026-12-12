package witchhunter

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// tonics are the Tonics: one at a time, each with a long cooldown, and what the talents have them bring.
type tonics struct {
	surged, pyroed, hallowed *core.Aura
	// surgedBy is the rank of Surging Tonic the character has.
	surgedBy int
	// turned is Secret of Raven Hill, and turns the spell it has Dawn Blade's button be.
	turned *core.Aura
	turns  int
}

// tonicIDs are the Tonics.
var tonicIDs = []int{darkTonic, surgingTonic, witchblood, vampiric, holyWater, pyro}

// drink is what any Tonic brings.
func (p *WitchHunter) drink(sim *core.Simulation, a *coac.Ability) {
	for _, aura := range []*core.Aura{p.surged, p.pyroed, p.hallowed} {
		if aura != nil {
			aura.Deactivate(sim)
		}
	}
	if p.Has(sip) {
		p.restore(sim, p.Value(sipped, 0))
	}
	if p.Has(elixirs) {
		p.enrage(sim, p.Value(elixirRage, 0))
	}
	if p.Has(supply) {
		for _, id := range tonicIDs {
			if id != p.First(a) && p.Casts[id] != nil {
				p.sooner(sim, id, tonicSupply)
			}
		}
	}
	if p.turned != nil && !p.is(a, holyWater) {
		p.turns = p.becomes(a)
		p.turned.Activate(sim)
	}
}

// tonicSupply is what Tonic Supply takes off the other Tonics' cooldowns.
const tonicSupply = 10 * time.Second

// becomes is the spell that the Tonic has Dawn Blade's button be.
func (p *WitchHunter) becomes(a *coac.Ability) int {
	switch {
	case p.is(a, vampiric):
		return rage
	case p.is(a, witchblood):
		return fever
	case p.is(a, darkTonic):
		return peril
	}
	return surgingBlade
}

// turnedTo is the spell in Dawn Blade's place, 0 for none.
func (p *WitchHunter) turnedTo() int {
	if !classkit.Up(p.turned) {
		return 0
	}
	return p.turns
}

// registerTonic is a Tonic that heals or guards: it only counts for what the talents have it bring.
func (p *WitchHunter) registerTonic(a *coac.Ability) *core.Spell {
	if !p.Has(sip) && !p.Has(elixirs) && !p.Has(raven) {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.drink(sim, a) })
}

// registerSurging is Surging Tonic: haste, and cheaper spells.
func (p *WitchHunter) registerSurging(a *coac.Ability) *core.Spell {
	p.surgedBy = a.ID
	p.surged = p.Hasted(p.Buff(a.ID), classkit.SpeedAttacks, p.Value(a.ID, 1))
	p.surged.Duration = classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.drink(sim, a)
		p.surged.Activate(sim)
	})
}

// registerHolyWater is Holy Water Tonic: more damage to undead and demons, which have to be there.
func (p *WitchHunter) registerHolyWater(a *coac.Ability) *core.Spell {
	p.hallowed = p.Buff(holyWaterBuff)
	p.hallowed.Duration = p.Duration(holyWaterBuff)
	scale := func(by float64) {
		for _, target := range p.G.Env.Encounter.TargetUnits {
			if target.MobType == proto.MobType_MobTypeUndead || target.MobType == proto.MobType_MobTypeDemon {
				p.G.AttackTables[target.UnitIndex].DamageDealtMultiplier *= by
			}
		}
	}
	more := 1 + p.Value(holyWaterBuff, 0)/100
	p.hallowed.ApplyOnGain(func(*core.Aura, *core.Simulation) { scale(more) })
	p.hallowed.ApplyOnExpire(func(*core.Aura, *core.Simulation) { scale(1 / more) })
	return p.Use(a, func(_ *core.Simulation, target *core.Unit) bool { return unholy(target) },
		func(sim *core.Simulation, _ *core.Unit) {
			p.drink(sim, a)
			p.hallowed.Activate(sim)
		})
}
