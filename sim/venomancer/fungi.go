package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// fungi are the Mushrooms and the Fungarians (AscensionVenomancerSummons.cpp).
type fungi struct {
	// The Mushrooms burst as the character's spell: the plain ones, and those with half the share of its spell power.
	bursts, lesser *core.Spell
	strikes        *core.Spell
	enragedFungi   *core.Aura
	rings          *core.Spell
}

const (
	// mushroomTime is how long a Mushroom takes to burst.
	mushroomTime = 2 * time.Second
	// lesserShare is the share of spell power in the Mushrooms of Blightfang and Suffocating Coils.
	lesserShare = 0.125
	// fungarianEvery is how often a Fungarian strikes, and fungarianTime how long it stays.
	fungarianEvery = 2 * time.Second
	// ringMushrooms is how many Mushrooms Mycelial Ring grows.
	ringMushrooms = 12
)

func (p *Venomancer) registerFungi() {
	a := p.Ability(mushroom)
	p.bursts = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all})
	p.lesser = p.Free(classkit.Strike{A: a, Targets: all, Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0) + lesserShare*p.SpellPower(a, spell)
	}})
	f := p.Ability(fungarianHit)
	p.strikes = p.Creature(f.ID, 1, core.SpellSchoolNature)
	if p.Has(venoxis) {
		p.enragedFungi = p.Buff(venoxisRage)
	}
}

// sprout grows a Mushroom under the target, which bursts on every enemy near.
func (p *Venomancer) sprout(sim *core.Simulation, target *core.Unit, burst *core.Spell) {
	if p.Has(prophetic) {
		p.sooner(sim, decay, time.Second)
	}
	classkit.After(sim, mushroomTime, func(sim *core.Simulation) { p.apart(func() { burst.Cast(sim, target) }) })
}

// registerAssailant is Fungal Assailant: a Fungarian, or three, which strikes every two seconds, and Mushrooms with
// Sporelord.
func (p *Venomancer) registerAssailant(a *coac.Ability) *core.Spell {
	f := p.Ability(fungarianHit)
	base := p.Rolled(f, 0)
	long := classkit.Length(a)
	count, mushrooms := 1, 0
	if p.Has(allies) {
		count += int(p.Value(allies, 0))
	}
	if p.Has(sporelord) {
		mushrooms = 3
	}
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for i := 0; i < mushrooms; i++ {
			p.sprout(sim, target, p.bursts)
		}
		for i := 0; i < count; i++ {
			p.fungarian(sim, target, base, sim.CurrentTime+long)
		}
	})
}

// fungarian has a Fungarian strike the target until it's gone, faster and harder with Venoxis Rage.
func (p *Venomancer) fungarian(sim *core.Simulation, target *core.Unit, base func(*core.Simulation, *core.Spell, *core.Unit) float64, ends time.Duration) {
	var strike func(*core.Simulation)
	strike = func(sim *core.Simulation) {
		if sim.CurrentTime > ends {
			return
		}
		dealt, every := base(sim, p.strikes, target), fungarianEvery
		if classkit.Up(p.enragedFungi) {
			dealt *= 1 + p.Value(venoxisRage, 0)/100
			every = scaled(every, 1/(1+venoxisHaste))
		}
		classkit.CreatureHit(sim, p.strikes, target, dealt)
		classkit.After(sim, every, strike)
	}
	classkit.After(sim, 200*time.Millisecond, strike)
}

// venoxisHaste is what the server leaves of Venoxis Rage's haste, as a share.
const venoxisHaste = 0.30

// registerMycelial is Mycelial Ring: twelve Mushrooms, and damage to the enemies inside for ten seconds.
func (p *Venomancer) registerMycelial(a *coac.Ability) *core.Spell {
	r := p.Ability(mycelialRing)
	p.rings = p.Free(classkit.Strike{A: r, Base: p.Rolled(r, 0), Targets: all})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for i := 0; i < ringMushrooms; i++ {
			p.sprout(sim, target, p.bursts)
		}
		classkit.Every(sim, time.Second, int(classkit.Length(r)/time.Second), false, func(sim *core.Simulation) { p.rings.Cast(sim, target) })
	})
}
