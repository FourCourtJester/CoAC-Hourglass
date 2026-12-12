package xoroth

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// pestilence is the Pestilences, one of which the character emanates at a time, and what each unleashes.
type pestilence struct {
	emanating map[int]*core.Aura
	// unleashes is what each does as it's unleashed on an enemy.
	unleashes map[int]func(sim *core.Simulation, target *core.Unit)
	// strength is how much of its effect what's being unleashed has.
	strength float64
	plague   *classkit.Periodic
	// again is when Unleash Pestilence can next come with no cooldown, for Knight of the Apocalypse.
	again time.Duration
}

var everyPestilence = [...]int{pestDeath, pestApocalypse, pestWar, conquest, famine}

// unleashedEnemies is how many enemies an unleashed Pestilence reaches.
const unleashedEnemies = 10

func (p *Knight) registerPestilences() {
	p.emanating = map[int]*core.Aura{}
	p.OnReset(func() { p.strength, p.again = 1, 0 })
	for _, id := range everyPestilence {
		if _, known := p.knows(id); !known {
			continue
		}
		aura := p.Buff(id)
		aura.Duration = core.NeverExpires
		p.emanating[id] = aura
	}
	if aura := p.emanating[pestDeath]; aura != nil {
		p.HarderWith(aura, classkit.AllSchools, p.Value(pestDeath, 1))
	}

	with := func(id, i int) func(*core.Simulation, *core.Unit) {
		a := p.Ability(id)
		roll := p.Rolled(a, i)
		if id == unleashDeath {
			// The data has Boundless Fury twice, for the effect's value and for the damage, and the server once.
			roll = p.plain(a, i)
		}
		blast := p.Free(classkit.Strike{A: a, Targets: func() int { return 1 },
			Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
				return roll(sim, spell, target) * p.strength
			}})
		return func(sim *core.Simulation, target *core.Unit) { blast.Cast(sim, target) }
	}
	p.unleashes = map[int]func(*core.Simulation, *core.Unit){pestDeath: with(unleashDeath, 0), pestWar: with(unleashWar, 0)}

	a := p.Ability(unleashApocalypse)
	blast := with(unleashApocalypse, 0)
	p.plague = p.NewPeriodic(a).Triggered()
	p.plague.Mult = func(*core.Simulation, *core.Unit) float64 { return p.strength }
	p.unleashes[pestApocalypse] = func(sim *core.Simulation, target *core.Unit) {
		blast(sim, target)
		p.plague.Apply(sim, target)
	}
}

// plain is what the spell's effect deals with the character's stats, but none of the modifiers of its value.
func (p *Knight) plain(a *coac.Ability, i int) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	e := a.Effect(i)
	lo, hi := e.Range()
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.RollAt(e, a.Level, sim.Roll(float64(lo), float64(hi))) + p.Power(a, i, false, spell)
	}
}

// knows says whether the character can cast the spell.
func (p *Knight) knows(root int) (id int, known bool) {
	for _, id := range p.G.Coac.LearnedSpells(p.Spells) {
		if p.Spells.FirstRank(id) == root {
			return id, true
		}
	}
	return 0, false
}

// firstPestilence is the one the fight begins with: the one switched on in the planner, else the best the character has.
func (p *Knight) firstPestilence() int {
	for _, id := range everyPestilence {
		if p.Kept(id) {
			return id
		}
	}
	for _, id := range everyPestilence {
		if p.emanating[id] != nil {
			return id
		}
	}
	return 0
}

// emanate has the character emanate the Pestilence, for any other.
func (p *Knight) emanate(sim *core.Simulation, id int) {
	for other, aura := range p.emanating {
		if other != id {
			aura.Deactivate(sim)
		}
	}
	if aura := p.emanating[id]; aura != nil {
		aura.Activate(sim)
	}
}

// emanates says whether the character emanates the Pestilence.
func (p *Knight) emanates(id int) bool { return classkit.Up(p.emanating[id]) }

func (p *Knight) registerPestilence(a *coac.Ability) *core.Spell {
	id := p.First(a)
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !p.emanates(id) },
		func(sim *core.Simulation, _ *core.Unit) { p.emanate(sim, id) })
}

// unleashed has the Pestilence the character emanates strike the enemies near, for a share of its effect
// (AscensionXoroth::Unleash). Conquest's and Famine's only hinder.
func (p *Knight) unleashed(sim *core.Simulation, strength float64) {
	for id, strike := range p.unleashes {
		if !p.emanates(id) {
			continue
		}
		was := p.strength
		p.strength = strength
		for _, enemy := range p.Enemies(p.G.CurrentTarget, unleashedEnemies) {
			strike(sim, enemy)
		}
		p.strength = was
		return
	}
}

// registerUnleash is Unleash Pestilence. With Knight of the Apocalypse one every 30 sec has no cooldown, and with Evil
// Duo the Greater Imp unleashes its own.
func (p *Knight) registerUnleash(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.unleashed(sim, 1)
		if p.Has(evilDuo) && p.emanates(pestApocalypse) {
			p.impUnleashes(sim)
		}
		if p.Has(apocalypseKnight) && sim.CurrentTime >= p.again {
			p.again = sim.CurrentTime + apocalypseEvery
			classkit.Ready(sim, p.Casts[unleash])
		}
	})
}

// apocalypseEvery is how often Knight of the Apocalypse does away with a cooldown.
const apocalypseEvery = 30 * time.Second
