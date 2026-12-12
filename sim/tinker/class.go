package tinker

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// class is what every Tinker has: Scrap Shot, the Sticky Bomb, the Air Strike and the Deathballs.
type class struct {
	// stuck is the Sticky Bomb on each target, and blasts and lesserBlasts what it and the lesser ones explode with.
	stuck                core.AuraArray
	blasts, lesserBlasts *core.Spell
	// burst is the damage the bomb that's going off was thrown with, and alone whether it struck one enemy only.
	burst   float64
	strikes *core.Spell
	crash   *core.Spell
	// aftershots, booms and boomCounts are Aftermath, Boomshot and the shots that count toward it.
	aftershots, booms, boomCounts *core.Aura
	// recharging is the Nanobot Recharger on the character.
	recharging *core.Aura
}

const (
	// deathballs is how many of them there are, deathballRange how far the target is, and deathballFar the distance
	// that doubles what they deal.
	deathballs     = 3
	deathballRange = 25.0
	deathballFar   = 40.0
	deathballIn    = 2 * time.Second
	// The charges that the Beacons share, and the time between a Replenishment Beacon's pulses.
	beaconCharges = 3
	beaconReturns = 15 * time.Second
	beaconEvery   = 2500 * time.Millisecond
	// buildCut is what a Build spell takes off Deathball's cooldown.
	buildCut = 2 * time.Second
	// stuckFor is how long a lesser Sticky Bomb takes to go off.
	stuckFor = 3 * time.Second
)

func (p *Tinker) registerClass() {
	p.stuck = p.Debuffs(p.known(sticky), nil)
	p.blasts = p.blast(stickyBlast, p.acquires)
	if p.Has(loiter) {
		p.lesserBlasts = p.blast(lesserBlast, nil)
	}
	h := p.Ability(airBlast)
	p.strikes = p.Free(classkit.Strike{A: h, Base: p.base(h, 0), Targets: func() int { return p.Ability(airStrike).MaxAffectedTargets }})
	if p.Has(depravity) {
		c := p.Ability(crashSite)
		p.crash = p.Free(classkit.Strike{A: c, Base: p.base(c, 0), Targets: func() int { return c.MaxAffectedTargets }})
	}
}

// known is the rank the character has of the spell, or its first for a spell it hasn't.
func (p *Tinker) known(root int) int {
	for _, id := range p.G.Coac.LearnedSpells(p.Spells) {
		if p.Spells.FirstRank(id) == root {
			return id
		}
	}
	return root
}

// blast is the explosion of a kind of Sticky Bomb, whose damage was rolled as it was thrown (burst).
func (p *Tinker) blast(id int, mult func(*core.Simulation, *core.Unit) float64) *core.Spell {
	h := p.Ability(id)
	return p.Free(classkit.Strike{A: h, Mult: mult, Targets: func() int { return h.MaxAffectedTargets }, Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 {
		return p.burst
	}})
}

// acquires is what Target Acquired has an explosion deal when it strikes one enemy only.
func (p *Tinker) acquires(_ *core.Simulation, target *core.Unit) float64 {
	if p.Has(acquired) && len(p.Enemies(target, 2)) == 1 {
		return 1 + p.Value(acquired, 0)/100
	}
	return 1
}

// builders are how each spell is registered, by its first rank.
func (p *Tinker) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		scrapShot: p.registerScrapShot,
		sticky:    p.registerSticky,
		airStrike: p.registerAirStrike,
		deathball: p.registerDeathball,
		recharger: p.registerRecharger,
		beacon:    p.registerBeacon,

		aetherAugment:   p.registerAether,
		nanobots:        p.registerNanobots,
		combatSymbiosis: p.registerSymbiosis,

		bombToss:   p.registerBombToss,
		rocket:     p.registerRocket,
		spiderBomb: p.registerSpiderBomb,
		firepot:    p.registerFirepot,
		oilPylon:   p.registerOilPylon,
		rockadier:  p.registerRockadier,
		factory:    p.registerFactory,
		hyperblast: p.registerHyperblast,

		dynamite:    p.registerDynamite,
		mechsuit:    p.registerMechsuit,
		laser:       p.registerLaser,
		combustion:  p.registerCombustion,
		upgrade:     p.registerUpgrade,
		overclocked: p.registerOverclocked,

		// The turret and the mechanical pet are there from the start of the fight, and last. The turret's button takes
		// down the one there is.
		kinetic: p.Nothing, rusthound: p.Nothing, scrapmaw: p.Nothing, ziggi: p.Nothing,
		803405: p.Nothing, 803436: p.Nothing,
		// The gun is augmented before the fight, and the modules and bionics are the raid's buffs.
		653234: p.Nothing, 653236: p.Nothing, 653239: p.Nothing, 653242: p.Nothing, 653245: p.Nothing,
		706742: p.Nothing, 680315: p.Nothing, 803658: p.Nothing, 803665: p.Nothing, 541493: p.Nothing, 510176: p.Nothing,
		// These heal, guard, carry, hinder, or need an ally, or melee reach.
		500241: p.Nothing, 801809: p.Nothing, 707104: p.Nothing, 800347: p.Nothing, 806224: p.Nothing, 706904: p.Nothing,
		560754: p.Nothing, 520445: p.Nothing, 805351: p.Nothing, 801707: p.Nothing, 807197: p.Nothing, 802175: p.Nothing,
		804707: p.Nothing, 801799: p.Nothing, 804154: p.Nothing, 804690: p.Nothing, 802684: p.Nothing,
		807846: p.Nothing, 675204: p.Nothing, 806157: p.Nothing, 504060: p.Nothing, 504519: p.Nothing,
		534480: p.Nothing, 804673: p.Nothing, 801718: p.Nothing, scrapper: p.Nothing, 801389: p.Nothing,
		801801: p.Nothing, 680196: p.Nothing, 805308: p.Nothing, 807723: p.Nothing, 502537: p.Nothing,
		560744: p.Nothing, 524835: p.Nothing,
	}
}

// builds says whether the spell builds something, for Deathball's cooldown.
func (p *Tinker) builds(a *coac.Ability) bool {
	return p.is(a, spiderBomb, firepot, oilPylon, factory, mechsuit, beacon)
}

// costShare is what the buffs on the character, and what a button has become, leave of a spell's cost.
func (p *Tinker) costShare(a *coac.Ability) float64 {
	switch {
	case p.is(a, bombToss) && classkit.Up(p.bombs):
		return 0
	case p.is(a, scrapShot) && classkit.Up(p.worn):
		return p.gatlingCost
	}
	return 1
}

// modify is what the buffs on the character, and what a button has become, make of a spell's cast.
func (p *Tinker) modify(a *coac.Ability, cast *core.Cast) {
	switch {
	case p.is(a, scrapShot) && classkit.Up(p.worn):
		cast.CastTime, cast.GCD = 0, p.gatlingLong()
	case p.is(a, scrapShot) && classkit.Up(p.aftershots):
		cast.CastTime = time.Duration(float64(cast.CastTime) * (1 + p.Value(aftershot, 0)/100))
	case p.is(a, rocket) && classkit.Up(p.sparks):
		cast.CastTime = 0
	case p.is(a, bombToss) && classkit.Up(p.bombs):
		cast.GCD = 0
	case p.is(a, dynamite) && classkit.Up(p.grinds):
		cast.CastTime = 0
	}
}

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by (tinker_scaling::ModifySpellDamageTaken, and the auras' own).
func (p *Tinker) moreDamage(_ *core.Simulation, a *coac.Ability, target *core.Unit, _ bool) float64 {
	mult := p.oil(a, target) * p.droneStriker(a, target)
	if a.SchoolMask&classkit.Fire != 0 {
		mult *= 1 + p.Value(napalm, 0)/100*p.burning(target)
		if p.sunders != nil {
			mult *= 1 + p.Value(titanSunder, 0)/100*classkit.Stacks(p.sunders.Get(target))
		}
	}
	switch {
	case p.is(a, scrapShot):
		if p.Seen(p.brilliant) {
			mult *= 1 + p.Value(brilliance, 1)/100
		}
		if p.Seen(p.booms) {
			mult *= 1 + p.Value(boom, 0)/100
		}
		if classkit.Up(p.aftershots) {
			mult *= 1 + p.Value(aftershot, 1)/100
		}
	case p.is(a, rocketHit) && p.sparking:
		mult *= 1 + p.Value(sparked, 2)/100
	case p.is(a, combusted) && p.living != nil:
		mult *= 1 + p.Value(livingFlame, 1)/100*float64(p.living.Stacks(target))
	}
	return mult
}

// oil is what an Oil-Spill Pylon has the target take more of, from the character and its devices.
func (p *Tinker) oil(a *coac.Ability, target *core.Unit) float64 {
	mult := 1.0
	if !classkit.On(p.oils, target) {
		return mult
	}
	if a.SchoolMask&classkit.Fire != 0 {
		mult *= 1 + p.Value(oiled, 1)/100
	}
	if p.is(a, stickyBlast, lesserBlast, firepotHit) {
		mult *= 1 + p.Value(oiled, 2)/100
	}
	return mult
}

// burning is how much Napalm the target has.
func (p *Tinker) burning(target *core.Unit) float64 {
	if p.napalms == nil {
		return 0
	}
	return classkit.Stacks(p.napalms.Get(target))
}

// droneStriker is Drone Striker, from the Napalm on the target.
func (p *Tinker) droneStriker(a *coac.Ability, target *core.Unit) float64 {
	if !p.Has(striker) || !p.is(a, scrapShot, gatlingHit, firepotHit) {
		return 1
	}
	return 1 + p.Value(striker, 0)/100*p.burning(target)
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *Tinker) moreCrit(_ *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	switch {
	case p.is(a, airBlast):
		return 100
	case p.is(a, rocketHit):
		crit := 0.0
		if p.Has(surprise) && classkit.On(p.stuck, target) {
			crit += 100
		}
		if p.sparking && p.Has(shortFuse) {
			crit += p.Value(shortFuse, 0)
		}
		return crit
	}
	return 0
}

// armorLeft is Tank Buster, for a shot at a target that burns.
func (p *Tinker) armorLeft(a *coac.Ability, target *core.Unit) float64 {
	if p.Has(tankBuster) && p.is(a, scrapShot, gatlingHit) && p.alight(target) {
		return 1 - p.Value(tankBuster, 0)/100
	}
	return 1
}

// alight says whether the target has some Fire damage over time of the character's.
func (p *Tinker) alight(target *core.Unit) bool {
	return p.marks != nil && p.marks.Up(target) || p.living != nil && p.living.Up(target)
}

// afterCast is what a cast of the character's brings once its hits are dealt.
func (p *Tinker) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.builds(a) {
		classkit.Sooner(sim, p.Casts[deathball], buildCut)
	}
	if p.is(a, scrapShot) {
		p.shines(sim)
	}
	p.demolished(sim, target, a)
	p.suitedUp(sim, target, a)
}

// registerScrapShot is Scrap Shot, or the Gatling Gun on its button in the Mechsuit.
func (p *Tinker) registerScrapShot(a *coac.Ability) *core.Spell {
	base := p.Weapon(a, false)
	button := p.Fire(classkit.Strike{A: a, Base: base, Targets: one, Each: p.rockets})
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if classkit.Up(p.worn) {
			p.spray(sim, target)
			return
		}
		plain(sim, target, spell)
	}
	return button
}

// registerSticky is the Sticky Bomb, which goes off after a while for what it was thrown with.
func (p *Tinker) registerSticky(a *coac.Ability) *core.Spell {
	in := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(1).Amplitude))) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		burst := a.Roll(sim, 1) + p.Power(a, 1, false, p.blasts)
		p.stuck.Get(target).Activate(sim)
		p.goesOff(sim, target, p.blasts, burst, in)
	})
}

// goesOff has a kind of Sticky Bomb explode on the target after a while.
func (p *Tinker) goesOff(sim *core.Simulation, target *core.Unit, blast *core.Spell, burst float64, in time.Duration) {
	classkit.After(sim, in, func(sim *core.Simulation) {
		p.burst = burst
		blast.Cast(sim, target)
		if blast == p.blasts {
			p.lays(sim)
		}
	})
}

// sticks puts a lesser Sticky Bomb on the target, whose explosion is blast.
func (p *Tinker) sticks(sim *core.Simulation, target *core.Unit, a *coac.Ability, blast *core.Spell) {
	p.goesOff(sim, target, blast, a.Roll(sim, 0)+p.Power(a, 1, false, blast), stuckFor)
}

// registerAirStrike is the Air Strike, which lands after its time and burns the ground with Goblin Depravity.
func (p *Tinker) registerAirStrike(a *coac.Ability) *core.Spell {
	in := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, in, func(sim *core.Simulation) {
			p.strikes.Cast(sim, target)
			if p.crash != nil {
				every := time.Duration(p.Ability(crashSite).Effect(0).Amplitude) * time.Millisecond
				classkit.Every(sim, every, int(p.Duration(crashSite)/every), false, func(sim *core.Simulation) { p.crash.Cast(sim, target) })
			}
		})
	})
}

// registerDeathball is the three Deathballs, which deal more the further the target is.
func (p *Tinker) registerDeathball(a *coac.Ability) *core.Spell {
	h := p.Ability(deathballHit)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, deathballIn, func(sim *core.Simulation) {
			for i := 0; i < deathballs; i++ {
				p.device(sim, bomb, h, target, 0, 1+deathballRange/deathballFar)
			}
		})
	})
}

// registerRecharger is the Nanobot Recharger, which the character sends to itself: mana every five seconds.
func (p *Tinker) registerRecharger(a *coac.Ability) *core.Spell {
	p.recharging = p.Buff(a.ID)
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	when := func(*core.Simulation, *core.Unit) bool { return !classkit.Up(p.recharging) }
	return p.Use(a, when, func(sim *core.Simulation, _ *core.Unit) {
		p.recharging.Activate(sim)
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) { p.G.AddMana(sim, a.Value(0), p.mana) })
	})
}

// registerBeacon is the Replenishment Beacon, for the mana of its pulses.
func (p *Tinker) registerBeacon(a *coac.Ability) *core.Spell {
	charges := p.NewCharges(beaconCharges, beaconReturns)
	spell := p.Use(a, func(*core.Simulation, *core.Unit) bool { return charges.Left() > 0 }, func(sim *core.Simulation, _ *core.Unit) {
		charges.Use(sim)
		classkit.Every(sim, beaconEvery, int(classkit.Length(a)/beaconEvery), false, func(sim *core.Simulation) {
			p.G.AddMana(sim, p.G.BaseMana*p.Value(beaconMana, 0)/100, p.mana)
		})
	})
	spell.CD, charges.Spell = charges.Cooldown(p.Kit), spell
	return spell
}
