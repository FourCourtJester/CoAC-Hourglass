package tinker

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// demolition is Demolition: bombs, rockets and the Napalm they leave.
type demolition struct {
	napalms, oils, armor core.AuraArray
	// sparks is Sparked and Ready!, and sparking whether the rocket being fired has it.
	sparks   *core.Aura
	sparking bool
	// bombs is Bombastic, for the next Bomb Toss.
	bombs *core.Aura
	// drones are the Firepot Drone's charges.
	drones *classkit.Charges
	// loaded is Rockadier, whose stacks are the shots it's left with, and copies what they deal again.
	loaded   *core.Aura
	copies   *core.Spell
	barrages *core.Spell
	// building is the Spider Bomb Factory.
	building *core.Aura
}

const (
	// The Firepot Drone's charges.
	firepotCharges = 3
	firepotReturns = 10 * time.Second
	// What flies or runs to the target takes about this long.
	droneIn  = 2 * time.Second
	spiderIn = 2 * time.Second
	heavyIn  = 4 * time.Second
	// factoryBombs is how many Spider Bombs a Factory sends for a bomb or a rocket.
	factoryBombs = 3
	// refillAt is how much Napalm gives a charge of the Firepot Drone back with Grenadier.
	refillAt = 5
	// barrageAt is how many marks bring a Rocket Barrage, and barrageIn how long that takes.
	barrageAt = 10
	barrageIn = 5 * time.Second
	// The shots that Rockadier loads, and with Rocket Barrage.
	rockadierShots, rockadierMore = 6, 10
	rockadierReach                = 10
	// hyperIn is how long the turret's own Hyperblast Barrage takes.
	hyperIn = 3 * time.Second
	// boomAt is how many Scrap Shots bring Boomshot.
	boomAt = 4
)

func (p *Tinker) registerDemolition() {
	p.OnReset(func() { p.sparking = false })
	if p.Has(napalmTalent) {
		p.napalms = p.Debuffs(napalm, nil)
	}
	if p.Has(bombToss) {
		p.armor = p.ArmorCut(tossed, p.Value(tossed, 0))
	}
	if p.Has(oilPylon) {
		p.oils = p.Debuffs(oiled, nil)
	}
	if p.Has(sparkTalent) {
		p.sparks = p.Buff(sparked)
	}
	if p.Has(bombastic) {
		p.bombs = p.Buff(bombasted)
	}
	if p.Has(aftermath) {
		p.aftershots = p.Buff(aftershot)
		p.aftershots.MaxStacks = 2
	}
	if p.Has(boomshot) {
		p.booms, p.boomCounts = p.Buff(boom), p.Buff(boomCount)
	}
	if p.Has(rockadier) {
		p.copies = p.Copy(rockadierHit)
		p.loaded = p.Buff(rockadier)
		p.loaded.MaxStacks = rockadierMore
	}
	if p.Has(barrage) {
		h := p.Ability(barrageHit)
		p.barrages = p.Free(classkit.Strike{A: h, Base: p.base(h, 0), Targets: func() int { return h.MaxAffectedTargets }})
	}
	if p.Has(factory) {
		p.building = p.Buff(factory)
	}
}

// burns leaves Napalm on the target, whose fifth stack brings a Firepot Drone back with Grenadier.
func (p *Tinker) burns(sim *core.Simulation, target *core.Unit) {
	if p.napalms == nil {
		return
	}
	aura := p.napalms.Get(target)
	before := classkit.Stacks(aura)
	classkit.Stack(sim, aura)
	if p.Has(refill) && p.drones != nil && before < refillAt && classkit.Stacks(aura) >= refillAt {
		p.drones.Give(sim)
	}
}

// registerBombToss is Bomb Toss, which takes armor, and has the turret breathe fire with Flamethrowing.
func (p *Tinker) registerBombToss(a *coac.Ability) *core.Spell {
	flame := p.Ability(flameHit)
	return p.Fire(classkit.Strike{A: a, Base: p.base(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		classkit.Stack(sim, p.armor.Get(hit.Target))
		if hit.Dealt > 0 && p.barrages != nil && p.marks != nil && p.marks.Stacks(hit.Target) >= barrageAt {
			classkit.After(sim, barrageIn, func(sim *core.Simulation) { p.barrages.Cast(sim, hit.Target) })
		}
		if p.Has(flames) {
			p.area(sim, turret, flame, hit.Target, flame.MaxAffectedTargets, 0, 1)
		}
	}})
}

// registerRocket is the Rocket Launcher, which the turret fires too with Rocket Turrets.
func (p *Tinker) registerRocket(a *coac.Ability) *core.Spell {
	h := p.Ability(rocketHit)
	base := func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0) + p.Power(h, 0, false, spell)
	}
	return p.Fire(classkit.Strike{A: h, Cast: a, Base: base, Targets: one, Before: func(sim *core.Simulation, _ *core.Unit) {
		p.sparking = p.Seen(p.sparks)
		p.UseUp(sim, p.sparks)
	}, Each: p.rockets, Done: func(sim *core.Simulation, target *core.Unit) {
		p.sparking = false
		if p.Has(rocketTurrets) {
			p.deviceFor(sim, turret, h, target, a.Roll(sim, 0)+p.Power(h, 0, false, p.spells[deviceSpell{rocketHit, turret}]), 1)
		}
	}})
}

// rockets is Rockadier, for a Scrap Shot or a rocket that hits: the same damage again on every enemy near.
func (p *Tinker) rockets(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 || !classkit.Up(p.loaded) {
		return
	}
	for _, enemy := range p.Enemies(hit.Target, rockadierReach) {
		classkit.CopyHit(sim, p.copies, enemy, hit.Dealt*p.Value(rockadier, 0)/100)
		p.burns(sim, enemy)
		p.sparkle(sim)
	}
	classkit.Spend(sim, p.loaded)
}

// sparkle rolls for Sparked and Ready!, from Fire damage.
func (p *Tinker) sparkle(sim *core.Simulation) {
	if p.sparks != nil && p.Rolls(sim, sparkTalent) {
		p.Give(sim, p.sparks)
	}
}

// registerSpiderBomb is the Spider Bomb, one more with Duobombers.
func (p *Tinker) registerSpiderBomb(a *coac.Ability) *core.Spell {
	n := max(1, int(a.Value(1)))
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) { p.crawl(sim, target, n) })
}

// crawl sends so many Spider Bombs to the target.
func (p *Tinker) crawl(sim *core.Simulation, target *core.Unit, n int) {
	h := p.Ability(spiderBlast)
	classkit.After(sim, spiderIn, func(sim *core.Simulation) {
		for i := 0; i < n; i++ {
			p.area(sim, bomb, h, target, h.MaxAffectedTargets, 0, p.acquires(sim, target))
		}
	})
}

// registerFirepot is the Firepot Drone, with its three charges: what it drops on the way falls short of the target.
func (p *Tinker) registerFirepot(a *coac.Ability) *core.Spell {
	h := p.Ability(firepotHit)
	p.drones = p.NewCharges(firepotCharges, firepotReturns)
	spell := p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.drones.Left() > 0 }, func(sim *core.Simulation, target *core.Unit) {
		p.drones.Use(sim)
		classkit.After(sim, droneIn, func(sim *core.Simulation) { p.area(sim, bomb, h, target, h.MaxAffectedTargets, 0, 1) })
	})
	spell.CD, p.drones.Spell = p.drones.Cooldown(p.Kit), spell
	return spell
}

// registerOilPylon is the Oil-Spill Pylon, under every enemy.
func (p *Tinker) registerOilPylon(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for _, enemy := range p.Enemies(target, 0) {
			p.oils.Get(enemy).Activate(sim)
		}
	})
}

// registerRockadier is Rockadier.
func (p *Tinker) registerRockadier(a *coac.Ability) *core.Spell {
	shots := int32(rockadierShots)
	if p.Has(barrage) {
		shots = rockadierMore
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.loaded.Activate(sim)
		p.loaded.SetStacks(sim, shots)
	})
}

// registerFactory is the Spider Bomb Factory, with a Heavy Spider Bomb for Explosive Inventor.
func (p *Tinker) registerFactory(a *coac.Ability) *core.Spell {
	h := p.Ability(heavyBlast)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.building.Activate(sim)
		if p.Has(inventor) {
			classkit.After(sim, heavyIn, func(sim *core.Simulation) {
				p.area(sim, bomb, h, target, h.MaxAffectedTargets, 0, p.acquires(sim, target))
			})
		}
	})
}

// registerHyperblast is the Hyperblast Barrage: a lesser Sticky Bomb on each enemy, and the turret's own after a while.
func (p *Tinker) registerHyperblast(a *coac.Ability) *core.Spell {
	s, h := p.Ability(lesserSticky), p.Ability(hyperTurret)
	return p.Fire(classkit.Strike{A: a, Base: p.base(a, 0), Targets: func() int { return a.MaxAffectedTargets }, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.sticks(sim, hit.Target, s, p.blasts)
		}
	}, Done: func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, hyperIn, func(sim *core.Simulation) {
			for _, enemy := range p.Enemies(target, h.MaxAffectedTargets) {
				if landed, _ := p.device(sim, turret, h, enemy, 0, 1); landed {
					p.sticks(sim, enemy, s, p.blasts)
				}
			}
		})
	}})
}

// demolished is what Demolition's talents bring for a cast, and the buffs it used up.
func (p *Tinker) demolished(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, scrapShot):
		// The Gatling Gun counts towards Boomshot too.
		if !classkit.Up(p.worn) {
			classkit.Spend(sim, p.aftershots)
			p.UseUp(sim, p.booms)
		}
		if p.boomCounts != nil {
			classkit.Stack(sim, p.boomCounts)
			if classkit.Stacks(p.boomCounts) >= boomAt {
				p.boomCounts.Deactivate(sim)
				p.Give(sim, p.booms)
			}
		}
	case p.is(a, sticky):
		if p.aftershots != nil {
			p.aftershots.Activate(sim)
			p.aftershots.SetStacks(sim, 2)
		}
		p.bombarding = p.Has(bombardment)
	case p.is(a, spiderBomb) && p.bombs != nil:
		classkit.Ready(sim, p.Casts[bombToss])
		p.bombs.Activate(sim)
	case p.is(a, bombToss):
		if classkit.Up(p.bombs) {
			p.bombs.Deactivate(sim)
			classkit.Ready(sim, p.Casts[bombToss])
			if p.Has(bomberMan) {
				classkit.Sooner(sim, p.Casts[sticky], p.Cut(bomberCut, 0))
			}
		}
		p.factoryBuilds(sim, target)
	case p.is(a, rocketHit):
		p.factoryBuilds(sim, target)
	}
}

// factoryBuilds is what a Spider Bomb Factory sends for a bomb or a rocket.
func (p *Tinker) factoryBuilds(sim *core.Simulation, target *core.Unit) {
	if classkit.Up(p.building) {
		p.crawl(sim, target, factoryBombs)
	}
}
