package tinker

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// suit is Mechanics: the Scrap, the Mechsuit it runs on and the abilities that come with it.
type suit struct {
	// scraps is the Scrap, and worn the Mechsuit.
	scraps, worn *core.Aura
	// wears is which Mechsuit is on, for what ends with it.
	wears int
	// gatlingCost is what the Gatling Gun costs for each mana of a Scrap Shot.
	gatlingCost float64
	rounds      *core.Spell
	// offensive is Offensive Utility, for the next Gatling Gun, and starting Engine Augmentation.
	offensed, starting *core.Aura

	// loads are the Makeshift Dynamite's charges, and grinds Grinding Gears, for the next one.
	loads  *classkit.Charges
	grinds *core.Aura
	cogs   *core.Spell

	arms      *core.Aura
	overloads *core.Spell
	living    *classkit.Periodic
	// titans counts toward Blazewrought Titan, which is titanicUp.
	titans, titanicUp *core.Aura
	infusions         *core.Spell
	sunders           core.AuraArray
	arcs              core.AuraArray
	fires             *core.Spell
}

const (
	mostScrap = 100
	// The Scrap from a Scrap Shot, a Sticky Bomb, a round of the Gatling Gun or a gear, a hit with Engine Augmentation
	// or a crit with Cogmaster, and a hit of the devices' with Combat Crafter.
	shotScrap, stickyScrap, roundScrap, engineScrap, crafterScrap = 3, 10, 1, 3, 5
	// The suit takes one Scrap every so often.
	drainEvery = 200 * time.Millisecond
	// gatlingRounds is how many rounds a Gatling Gun fires, and gearTosses how many gears a Gear Grind throws.
	gatlingRounds = 4
	gearTosses    = 4
	gearEvery     = 500 * time.Millisecond
	// Makeshift Dynamite's charges.
	dynamiteCharges = 2
	dynamiteReturns = 8 * time.Second
	// overloadTimes is how often Overload strikes again.
	overloadTimes = 2
	// sunderReach is how many enemies Blazewrought Titan's fire reaches.
	sunderReach = 2
	// regenerates is how often Regeneration Enhancement comes in the suit.
	regenerates = 20 * time.Second
)

func (p *Tinker) registerSuit() {
	p.OnReset(func() { p.wears = 0 })
	if !p.Has(suitTalent) {
		return
	}
	p.scraps = p.Buff(scrap)
	p.scraps.MaxStacks, p.scraps.Duration = mostScrap, core.NeverExpires
	p.worn = p.Raised(p.Buff(mechsuit), classkit.AllSchools, p.Value(suited, 2))
	p.worn.Duration = core.NeverExpires

	shot, spray := p.Ability(p.known(scrapShot)), p.Ability(gatling)
	if shot.ManaCostPercentage > 0 {
		p.gatlingCost = float64(spray.ManaCostPercentage) / float64(shot.ManaCostPercentage)
	}
	h := p.Ability(gatlingHit)
	p.rounds = p.Free(classkit.Strike{A: h, Base: p.Weapon(h, true), Targets: one})
	if p.Has(offensive) {
		p.offensed = p.Buff(offense)
	}
	if p.Has(engine) {
		p.starting = p.Buff(engineOn)
	}
	if p.Has(gearGrind) {
		p.grinds = p.Buff(grinding)
		g := p.Ability(gear)
		// The server has the gears be ranged attacks, where the data has them be melee ones.
		p.cogs = p.Free(classkit.Strike{A: g, Base: p.base(g, 0), Targets: one})
	}
	if p.Has(overload) {
		p.overloads = p.Copy(overloadHit)
	}
	if p.Has(extender) {
		p.arms = p.Buff(arm)
	}
	if p.Has(flameJets) {
		p.living = p.NewPeriodic(p.Ability(livingFlame)).Triggered()
	}
	if p.Has(titan) {
		p.titans, p.titanicUp = p.Buff(titanStack), p.Buff(titanic)
		p.infusions, p.sunders = p.Copy(titanCopy), p.Debuffs(titanSunder, nil)
	}
	if p.Has(arclight) {
		p.arcs = p.Debuffs(arcMark, nil)
	}
	if p.Has(creator) {
		power := p.Value(creating, 0)
		p.created = p.Gives(p.Buff(creating), stats.Stats{stats.AttackPower: power, stats.RangedAttackPower: power, stats.SpellPower: p.Value(creating, 1)})
	}
}

// beginSuit has the character start the fight with the Scrap it can search for before it.
func (p *Tinker) beginSuit(sim *core.Simulation) {
	if p.scraps != nil && p.Has(scrapper) {
		p.gather(sim, mostScrap)
	}
}

// gather gives the character so much Scrap, or takes it: the suit comes off as it runs out.
func (p *Tinker) gather(sim *core.Simulation, n int) {
	if p.scraps == nil {
		return
	}
	after := min(mostScrap, int(classkit.Stacks(p.scraps))+n)
	if after <= 0 {
		p.scraps.Deactivate(sim)
		p.worn.Deactivate(sim)
		return
	}
	p.scraps.Activate(sim)
	p.scraps.SetStacks(sim, int32(after))
}

// registerMechsuit is the Mechsuit, for as long as there's Scrap.
func (p *Tinker) registerMechsuit(a *coac.Ability) *core.Spell {
	when := func(*core.Simulation, *core.Unit) bool { return classkit.Up(p.scraps) && !classkit.Up(p.worn) }
	return p.Use(a, when, func(sim *core.Simulation, _ *core.Unit) {
		p.worn.Activate(sim)
		p.wears++
		mine := p.wears
		on := func() bool { return classkit.Up(p.worn) && p.wears == mine }
		if p.starting != nil {
			p.starting.Activate(sim)
		}

		var drain, refuel func(*core.Simulation)
		drain = func(sim *core.Simulation) {
			if on() {
				p.gather(sim, -1)
				classkit.After(sim, drainEvery, drain)
			}
		}
		classkit.After(sim, drainEvery, drain)
		refuel = func(sim *core.Simulation) {
			if on() {
				p.G.AddMana(sim, p.G.BaseMana*p.Value(regenerated, 0)/100, p.mana)
				classkit.After(sim, regenerates, refuel)
			}
		}
		if p.Has(regeneration) {
			refuel(sim)
		}
	})
}

// gatlingLong is how long the Gatling Gun fires, before haste.
func (p *Tinker) gatlingLong() time.Duration {
	long := float64(classkit.Length(p.Ability(gatling)))
	if classkit.Up(p.offensed) {
		long *= 1 + p.Value(offense, 1)/100
	}
	return time.Duration(long)
}

// spray is the Gatling Gun: its rounds share its time, and Auto Shot waits for them.
func (p *Tinker) spray(sim *core.Simulation, target *core.Unit) {
	a := p.Ability(gatling)
	p.Begin(sim, target, a)
	long := p.G.ApplyCastSpeed(p.gatlingLong())
	p.UseUp(sim, p.offensed)
	p.G.AutoAttacks.DelayRangedUntil(sim, sim.CurrentTime+long)
	mine := p.wears
	classkit.Every(sim, long/gatlingRounds, gatlingRounds, false, func(sim *core.Simulation) {
		if classkit.Up(p.worn) && p.wears == mine {
			p.shotTriggers(sim, target)
			classkit.Stack(sim, p.arms)
			p.rounds.Cast(sim, target)
			p.gather(sim, roundScrap)
		}
	})
}

// registerDynamite is Makeshift Dynamite with its two charges, or Gear Grind on its button.
func (p *Tinker) registerDynamite(a *coac.Ability) *core.Spell {
	p.loads = p.NewCharges(dynamiteCharges, dynamiteReturns)
	button := p.Fire(classkit.Strike{A: a, Base: p.Weapon(a, false), Targets: one, When: func(*core.Simulation, *core.Unit) bool {
		return p.loads.Left() > 0
	}})
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.loads.Use(sim)
		if classkit.Up(p.grinds) && p.grinds != nil && spell.CurCast.CastTime == 0 {
			p.grind(sim, target, a)
			return
		}
		plain(sim, target, spell)
	}
	button.CD, p.loads.Spell = p.loads.Cooldown(p.Kit), button
	return button
}

// grind is Gear Grind: four gears, and the devices deal more for a while.
func (p *Tinker) grind(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	p.Begin(sim, target, a)
	p.grinds.Deactivate(sim)
	p.geared.Activate(sim)
	p.G.AutoAttacks.DelayRangedUntil(sim, sim.CurrentTime+p.Duration(gears))
	classkit.Every(sim, gearEvery, gearTosses, true, func(sim *core.Simulation) {
		p.cogs.Cast(sim, target)
		p.gather(sim, roundScrap)
	})
	p.afterCast(sim, target, a)
}

// inSuit is what the suit's own abilities ask.
func (p *Tinker) inSuit(*core.Simulation, *core.Unit) bool { return classkit.Up(p.worn) }

// registerLaser is the Laser Beam, for which the pet charges too.
func (p *Tinker) registerLaser(a *coac.Ability) *core.Spell {
	h := p.Ability(laserPet)
	return p.Fire(classkit.Strike{A: a, Base: p.Weapon(a, false), Targets: one, When: p.inSuit, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.device(sim, pet, h, hit.Target, h.Value(1)+p.petSwing(sim), 1)
		p.overloaded(sim, hit)
	}})
}

// registerCombustion is Combustion, on every enemy near.
func (p *Tinker) registerCombustion(a *coac.Ability) *core.Spell {
	h := p.Ability(combusted)
	base := func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0) + p.Power(h, 0, false, spell)
	}
	return p.Fire(classkit.Strike{A: h, Cast: a, Base: base, Targets: all, When: p.inSuit, Each: p.overloaded})
}

// overloaded is Overload, from the damage of one of the suit's abilities: the more Mechanical Arms, the more often.
func (p *Tinker) overloaded(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 {
		return
	}
	if p.lesserBlasts != nil {
		p.sticks(sim, hit.Target, p.Ability(lesserLoiter), p.lesserBlasts)
	}
	if p.overloads == nil || sim.RandomFloat("Overload") >= p.Chance(overload)+p.Value(arm, 0)/100*classkit.Stacks(p.arms) {
		return
	}
	if p.arms != nil {
		p.arms.Deactivate(sim)
	}
	for i := 0; i < overloadTimes; i++ {
		classkit.CopyHit(sim, p.overloads, hit.Target, hit.Dealt*p.Value(overload, 1)/100)
	}
}

// suitedUp is what Mechanics' talents bring for a cast, and the buffs it used up.
func (p *Tinker) suitedUp(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	shot := p.is(a, scrapShot)
	mech := p.is(a, laser, combusted)
	switch {
	case shot:
		// The Gatling Gun brings no scrap of its own (Scrapper): its rounds do.
		if !classkit.Up(p.worn) {
			p.gather(sim, shotScrap)
		}
		p.shotTriggers(sim, target)
	case p.is(a, sticky):
		p.gather(sim, stickyScrap)
		if classkit.Up(p.worn) {
			p.Give(sim, p.offensed)
		}
	case p.is(a, dynamite) && p.Has(sprocket):
		classkit.Ready(sim, p.Casts[laser])
		classkit.Ready(sim, p.Casts[combustion])
	}
	if mech && p.haywires != nil {
		p.haywires.Activate(sim)
	}
	if shot || mech {
		classkit.Stack(sim, p.arms)
	}
	if mech {
		p.technical(sim, target)
	}
}

// shotTriggers is what a Scrap Shot, the Gatling Gun and each of its rounds bring the devices
// (ApplyShotSummonTriggers): Machine Synergy, Junker's tune-up and Master Technician.
func (p *Tinker) shotTriggers(sim *core.Simulation, target *core.Unit) {
	if p.Has(synergy) {
		classkit.Stack(sim, p.synced)
	}
	if p.Has(junker) {
		classkit.Stack(sim, p.tuned)
	}
	p.technical(sim, target)
}
