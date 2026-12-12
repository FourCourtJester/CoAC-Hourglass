package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// guardians are the Spectral Scythes, the Spectral Wardens and the character's double (reaper_spectral_guardian_stats).
type guardians struct {
	slashes, sweeps, wards *core.Spell
	sings, kills           *core.Spell
	// scythes is how many Spectral Scythes there are.
	scythes int
}

const (
	// guardianScale is what the server makes of a creature's damage for these, which each swing rolls up to half as much
	// again of, and guardianSwing how often they swing.
	guardianScale = 1.3
	guardianSwing = 2 * time.Second
	// sweepEvery is how long a Spectral Scythe takes for a Scythe Sweep, which strikes two enemies.
	sweepEvery   = 1300 * time.Millisecond
	sweepEnemies = 2
	// cullingTime is how long a scythe of Spirit Culling stays.
	cullingTime = 10 * time.Second
	// doubleAP is the share of its own attack power in the Murder of the character's double.
	doubleAP = 0.18
)

func (p *Reaper) registerGuardians() {
	p.OnReset(func() { p.scythes = 0 })
	p.slashes = p.Creature(scythe, 1, core.SpellSchoolPhysical)
	p.sweeps = p.Creature(scytheSweep, 1, core.SpellSchoolPhysical)
	p.wards = p.Creature(warden, 1, core.SpellSchoolPhysical)
	p.sings = p.Creature(doubleDirge, 1, core.SpellSchoolShadow)
	p.kills = p.Creature(doubleMurder, 1, core.SpellSchoolShadow)
}

// swing is what a guardian's swing deals.
func swing(sim *core.Simulation) float64 {
	return classkit.CreatureDamage*guardianScale*(1+0.5*sim.RandomFloat("Guardian's swing")) + classkit.CreatureAttackPower/14*guardianSwing.Seconds()
}

// conjure has so many Spectral Scythes fight the target for so long.
func (p *Reaper) conjure(sim *core.Simulation, target *core.Unit, n int, long time.Duration) {
	p.scythes += n
	classkit.After(sim, long, func(sim *core.Simulation) { p.scythes -= n })
	sweep := p.Ability(scytheSweep)
	for i := 0; i < n; i++ {
		classkit.Every(sim, guardianSwing, int(long/guardianSwing), false, func(sim *core.Simulation) {
			if classkit.CreatureHit(sim, p.slashes, target, swing(sim)) {
				p.lost(sim)
			}
		})
		classkit.Every(sim, sweepEvery, int(long/sweepEvery), false, func(sim *core.Simulation) {
			for _, enemy := range p.Enemies(target, sweepEnemies) {
				if classkit.CreatureHit(sim, p.sweeps, enemy, sweep.Roll(sim, 0)) {
					p.lost(sim)
				}
			}
		})
	}
}

// lost is Warden of the Lost, from the guardians' hits.
func (p *Reaper) lost(sim *core.Simulation) {
	if p.Has(wardenOfLost) {
		p.sooner(sim, warden, lostCut)
	}
}

// lostCut is what Warden of the Lost takes off Spectral Warden's cooldown.
const lostCut = 500 * time.Millisecond

// registerScythe is Spectral Scythe: one for each Reaped Soul it takes.
func (p *Reaper) registerScythe(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.conjure(sim, target, p.had, classkit.Length(a))
	})
}

// registerWarden is Spectral Warden: one, or three for less long with Spirit Army.
func (p *Reaper) registerWarden(a *coac.Ability) *core.Spell {
	n := int(a.Value(0))
	long := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for i := 0; i < n; i++ {
			classkit.Every(sim, guardianSwing, int(long/guardianSwing), false, func(sim *core.Simulation) {
				if classkit.CreatureHit(sim, p.wards, target, swing(sim)) {
					p.lost(sim)
				}
			})
		}
	})
}

// double has the character's double cast Dirge and Murder in turn until it's gone, with a creature's own strength.
func (p *Reaper) double(sim *core.Simulation, target *core.Unit) {
	kill := p.Spells.Spell(lastMurder)
	low, high := kill.Effects()[0].Range()
	n := 0
	classkit.Every(sim, doubleEvery, int(p.Duration(doubleCall)/doubleEvery), true, func(sim *core.Simulation) {
		if n++; n%2 == 1 {
			classkit.CreatureHit(sim, p.sings, target, swing(sim))
			return
		}
		dealt := float64(low) + float64(high-low)*sim.RandomFloat("Murder") + doubleAP*classkit.CreatureAttackPower
		classkit.CreatureHit(sim, p.kills, target, dealt)
	})
}

// lastMurder is Murder's rank at level 60, which the double casts as the character knows it.
const lastMurder = 504622
