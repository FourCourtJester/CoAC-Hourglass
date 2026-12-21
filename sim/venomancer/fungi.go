package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// fungi are the Mushrooms and the Fungarians (AscensionVenomancerSummons.cpp).
type fungi struct {
	// The Mushrooms burst as the character's spell: the plain ones, and those with half the share of its spell power.
	bursts, lesser *core.Spell
	// assaults is Fungal Assailant's own hit, the character's; swings are a Fungarian's blows, and rotting the ticks
	// of its Cloud of Rot.
	assaults, swings, rotting *core.Spell
	enragedFungi              *core.Aura
	rings                     *core.Spell
}

const (
	// mushroomTime is how long a Mushroom takes to burst.
	mushroomTime = 2 * time.Second
	// lesserShare is the share of spell power in the Mushrooms of Blightfang and Suffocating Coils.
	lesserShare = 0.125
	// fungarianEvery is how often a Fungarian swings, and cloudEvery how often its Cloud of Rot ticks.
	fungarianEvery, cloudEvery = 2 * time.Second, 2 * time.Second
	// fungarianFloor is a Fungarian's weapon damage before level scaling, and fungarianLow and fungarianHigh the shares
	// of spell power in its least and its most.
	fungarianFloor, fungarianLow, fungarianHigh = 35.0, 0.11, 0.14
	// cloudDamage is a tick of Cloud of Rot before level scaling, and cloudTargets how many enemies it reaches.
	cloudDamage, cloudTargets = 572.1924, 5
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
	p.assaults = p.Free(classkit.Strike{A: f, Base: p.Rolled(f, 0), Targets: one})
	p.swings = p.Creature(assailant, 1, core.SpellSchoolPhysical)
	p.rotting = p.Creature(cloudOfRot, 1, core.SpellSchoolNature)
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

// registerAssailant is Fungal Assailant: the character's own hit on the target, Mushrooms with Sporelord, and a
// Fungarian, or three, which swing at it and keep a Cloud of Rot about them.
func (p *Venomancer) registerAssailant(a *coac.Ability) *core.Spell {
	long := classkit.Length(a)
	count, mushrooms := 1, 0
	if p.Has(allies) {
		count += int(p.Value(allies, 0))
	}
	if p.Has(sporelord) {
		mushrooms = 3
	}
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.assaults.Cast(sim, target)
		for i := 0; i < mushrooms; i++ {
			p.sprout(sim, target, p.bursts)
		}
		// A Fungarian's weapon is set as it comes, from the character's level and spell power.
		low, high := blows(p.G.Coac.Level, p.Stat(stats.SpellPower))
		for i := 0; i < count; i++ {
			p.fungarian(sim, target, low, high, sim.CurrentTime+long)
		}
	})
}

// fungarian has a Fungarian swing at the target until it's gone, and keep its Cloud of Rot on the enemies near: both
// harder in Locust Swarm with Spider Lord, and harder still, its swings faster too, with Venoxis Rage.
func (p *Venomancer) fungarian(sim *core.Simulation, target *core.Unit, low, high float64, ends time.Duration) {
	var swing func(*core.Simulation)
	swing = func(sim *core.Simulation) {
		if sim.CurrentTime > ends {
			return
		}
		dealt, every := low+(high-low)*sim.RandomFloat("Fungarian"), fungarianEvery
		if more := p.swarm(); more > 0 {
			dealt *= 1 + more
			every = scaled(every, 1/(1+more))
		}
		if classkit.Up(p.enragedFungi) {
			dealt *= 1 + p.Value(venoxisRage, 0)/100
			every = scaled(every, 1/(1+venoxisHaste))
		}
		classkit.CreatureHit(sim, p.swings, target, dealt)
		classkit.After(sim, every, swing)
	}
	classkit.After(sim, 200*time.Millisecond, swing)
	tick := cloudDamage * summonScale(p.G.Coac.Level)
	classkit.After(sim, 200*time.Millisecond, func(sim *core.Simulation) {
		classkit.Every(sim, cloudEvery, int((ends-sim.CurrentTime)/cloudEvery), false, func(sim *core.Simulation) {
			dealt := tick * (1 + p.swarm())
			if classkit.Up(p.enragedFungi) {
				dealt *= 1 + p.Value(venoxisRage, 0)/100
			}
			for _, enemy := range p.Enemies(target, cloudTargets) {
				// Nothing of the character's but Lethargy raises it: not its damage done, Fungal Growth or Venom
				// Saturation.
				on := dealt
				if classkit.On(p.lethargies, enemy) {
					on *= 1 + p.Value(lethargic, 2)/100
				}
				p.rotting.SpellMetrics[enemy.UnitIndex].Casts++
				p.rotting.CalcAndDealDamage(sim, enemy, on, p.rotting.OutcomeAlwaysHit)
			}
		})
	})
}

// blows is the least and the most a Fungarian's blow deals, for the character's level and spell power.
func blows(level int, sp float64) (low, high float64) {
	floor, power := fungarianFloor*summonScale(level), max(0, sp)
	return max(1, floor+fungarianLow*power), max(2, floor*1.25+fungarianHigh*power)
}

// swarm is what Spider Lord adds to the damage and speed of the character's creatures in Locust Swarm, as a share.
func (p *Venomancer) swarm() float64 {
	if classkit.Up(p.swarming) && p.Has(spiderLord) {
		return p.Value(spiderLord, 0) / 100
	}
	return 0
}

// summonScale is what the server scales a creature of the character's by, for its level (SummonLevelScale).
func summonScale(level int) float64 {
	l := float64(level)
	return .0267291844060354 + .0048541098014737*l + .0001859597762293*l*l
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
