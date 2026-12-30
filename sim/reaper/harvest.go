package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// harvest is Harvest: a two-handed scythe, Slaughter and Doomrend.
type harvest struct {
	harvesting *core.Aura
	// extinction is Extinction, for the next Slaughter, and slaughters Souls for the Slaughter on the swings.
	extinction, slaughters *core.Aura
	swingCopy, repeated    *core.Spell
	bleeds                 *classkit.Periodic
	ruins                  core.AuraArray
	ruining                *core.Aura
	thirst                 *core.Aura
	// threshes and shatter are what Redshade has Reap's button be, and shatters Shattered Blood.
	threshes, shatter, shatters *core.Aura
	frenzies, ends              *core.Spell
	// split is whether the cast being made has split off its Soul Fragments, and inBolt whether a Soul Bolt brought
	// the one being dealt.
	split, inBolt bool
	shudders      *core.Spell
	deadlier      *core.Aura
	// refunds is whether the Doomrend being cast crit, for Blood Knight.
	refunds bool
}

const (
	// extinctBase and extinctEach are the chance of Extinction, and what each Reaped Soul adds.
	extinctBase, extinctEach = 0.05, 0.10
	// shudderTimes is how often Shudder Scythe strikes, shudderEvery apart.
	shudderTimes = 5
	shudderEvery = 100 * time.Millisecond
	// frenzyEvery is the time between Blood Frenzy's hits.
	frenzyEvery = 750 * time.Millisecond
	// mostSplit is how many Soul Fragments Crow's Harvest splits off at most.
	mostSplit = 3
)

func (p *Reaper) registerHarvest() {
	p.OnReset(func() { p.split, p.inBolt = false, false })
	if p.Has(extinctTalent) {
		p.extinction = p.Buff(extinct)
	}
	if p.Has(forSlaughter) {
		p.slaughters = p.Buff(slaughtering)
		p.swingCopy = p.Copy(slaughterCopy)
	}
	if p.Has(darkrend) {
		p.bleeds = p.NewPeriodic(p.Ability(darkrendBleed)).Triggered()
	}
	if p.Has(ruin) {
		p.ruins = p.Debuffs(ruined, nil)
		p.ruining = p.Hasted(p.Buff(ruinous), classkit.SpeedMelee, p.Value(ruinous, 0))
	}
	if p.Has(crimsonThirst) {
		p.thirst = p.Buff(thirsty)
	}
	if p.Has(redshade) {
		p.threshes, p.shatter, p.shatters = p.Buff(threshing), p.Buff(shattering), p.Buff(shatteredBlood)
	}
	if p.Has(bloodFrenzy) {
		t, e := p.Ability(frenzyTick), p.Ability(frenzyEnd)
		p.frenzies = p.Free(classkit.Strike{A: t, Base: p.Rolled(t, 0), Targets: one})
		p.ends = p.Free(classkit.Strike{A: e, Base: p.Rolled(e, 0), Targets: one})
	}
	if p.Has(executioner) {
		p.deadlier = p.Gives(p.BuffNamed("Executioner", executioner), stats.Stats{stats.ArmorPenetration: p.Value(executioner, 0) * core.ArmorPenPerPercentArmor})
		p.deadlier.Duration = core.NeverExpires
	}
}

// executes has Executioner's armor penetration come as the target is dying.
func (p *Reaper) executes(sim *core.Simulation) { classkit.WhenBelow(sim, dying, p.deadlier.Activate) }

// extinguish gives Extinction.
func (p *Reaper) extinguish(sim *core.Simulation) {
	if p.extinction != nil {
		classkit.Stack(sim, p.extinction)
	}
}

// registerDoomrend is Doomrend.
func (p *Reaper) registerDoomrend(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.with(a, 0), Targets: one}, func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		p.bleed(sim, hit.Target)
		if classkit.On(p.ruins, hit.Target) {
			p.ruining.Activate(sim)
		}
		p.refunds = hit.Crit && p.Has(bloodKnight)
	}))
}

// bleed is Darkrend Scythe, whose stacks don't have it last any longer.
func (p *Reaper) bleed(sim *core.Simulation, target *core.Unit) {
	if p.bleeds == nil {
		return
	}
	left, _ := p.bleeds.Left(sim, target)
	p.bleeds.Apply(sim, target)
	if left > 0 {
		p.bleeds.LastFor(sim, target, left)
	}
}

// registerSlaughter is Slaughter, on a dying enemy or with Extinction, which comes again at times.
func (p *Reaper) registerSlaughter(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Weapon(a, false), Targets: one}
	brings := func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.harvests(sim, 1)
		}
		if hit.Crit && p.slaughters != nil {
			p.slaughters.Activate(sim)
		}
	}
	p.repeated = p.Free(p.hits(s, brings))
	s.When = func(sim *core.Simulation, _ *core.Unit) bool {
		return !classkit.Above(sim, dying) || classkit.Up(p.extinction)
	}
	return p.Fire(p.hits(s, func(sim *core.Simulation, hit classkit.Blow) {
		brings(sim, hit)
		if hit.Dealt > 0 && p.Has(crimsonDeath) && p.Rolls(sim, crimsonDeath) {
			p.repeated.Cast(sim, hit.Target)
		}
	}))
}

// registerCrows is Crow's Harvest, on every enemy in front, with a Soul Fragment for each, three at most.
func (p *Reaper) registerCrows(a *coac.Ability) *core.Spell {
	n := 0
	s := p.hits(classkit.Strike{A: a, Base: p.afterPercent(a), Targets: all}, func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		p.bleed(sim, hit.Target)
		if n < mostSplit {
			n++
			p.splits(sim, 1)
		}
	})
	s.Before = func(*core.Simulation, *core.Unit) { n = 0 }
	return p.Fire(s)
}

// registerHarvestTime is Harvest Time: damage and crit chance, Soul Infusion that sometimes stays, and Blood Frenzy.
func (p *Reaper) registerHarvestTime(a *coac.Ability) *core.Spell {
	p.harvesting = p.Gives(p.Raised(p.Buff(harvestTime), classkit.AllSchools, p.Value(harvestTime, 2)), classkit.CritChance(p.Value(harvestTime, 0)))
	p.harvesting.Duration = p.twice(classkit.Length(a))
	frenzy := p.twice(p.Duration(bloodFrenzied))
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.harvesting.Activate(sim)
		if p.frenzies != nil {
			classkit.Every(sim, frenzyEvery, int(frenzy/frenzyEvery), false, func(sim *core.Simulation) { p.frenzies.Cast(sim, target) })
			classkit.After(sim, frenzy, func(sim *core.Simulation) { p.ends.Cast(sim, target) })
		}
	})
}

// twice is the time that Deathbringer makes of one that the data doesn't say it's for.
func (p *Reaper) twice(long time.Duration) time.Duration {
	if !p.Has(deathbringer) || p.Masks(deathbringer, 0, p.Ability(harvestTime)) {
		return long
	}
	return 2 * long
}

// registerShudder is Shudder Scythe on Murder's button: five strikes, each with a Soul Fragment.
func (p *Reaper) registerShudder(button *coac.Ability) *core.Spell {
	h := p.Ability(shudderHit)
	p.shudders = p.Free(classkit.Strike{A: h, Base: p.Weapon(h, false), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.murders(sim, hit)
		if hit.Landed {
			p.splits(sim, 1)
		}
	}})
	return p.Use(button, nil, func(sim *core.Simulation, target *core.Unit) {
		p.landed = true
		classkit.Every(sim, shudderEvery, shudderTimes, true, func(sim *core.Simulation) { p.shudders.Cast(sim, target) })
	})
}

// reapIs is the spell that Reap's button is now, 0 for itself (ReapReplacement).
func (p *Reaper) reapIs() int {
	switch {
	case classkit.Up(p.shatter):
		return bloodshatter
	case classkit.Up(p.threshes):
		return thresh
	case p.counts != nil && classkit.Stacks(p.counts) >= decimateAfter:
		return decimate
	}
	return 0
}

// reapBlades are the spells that Reap's button can be.
func (p *Reaper) reapBlades() map[int]*core.Spell {
	blades := map[int]*core.Spell{}
	if p.threshes != nil {
		t, b := p.Ability(thresh), p.Ability(bloodshatter)
		blades[thresh] = p.Turned(p.hits(classkit.Strike{A: t, Base: p.Weapon(t, false), Targets: func() int { return t.MaxAffectedTargets }}, p.fragmented()))
		blades[bloodshatter] = p.Turned(p.hits(classkit.Strike{A: b, Base: p.Rolled(b, 0), Targets: all}, p.fragmented()))
	}
	if p.Has(decimation) {
		d := p.Ability(decimate)
		split := p.fragmented()
		blades[decimate] = p.Turned(p.hits(classkit.Strike{A: d, Base: p.Weapon(d, false), Targets: func() int { return d.MaxAffectedTargets }}, func(sim *core.Simulation, hit classkit.Blow) {
			// A Reaped Soul too, since live-2026-12-29.
			if hit.Dealt > 0 && !p.split {
				p.harvests(sim, 1)
			}
			split(sim, hit)
			if hit.Dealt > 0 {
				p.empower(sim, p.Value(power5, 0))
			}
		}))
	}
	return blades
}

// slain is what Harvest's talents bring for a cast, and the buffs it used up.
func (p *Reaper) slain(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	p.split = false
	switch {
	case p.is(a, slaughter):
		classkit.Spend(sim, p.extinction)
	case p.is(a, doomrend) && p.refunds:
		p.refunds = false
		p.harvests(sim, 1)
	case p.is(a, wraithblade) && p.Has(mortalsEnd):
		p.extinguish(sim)
	case p.is(a, murder) && !p.Has(shudder) && classkit.Up(p.thirst):
		p.thirst.Deactivate(sim)
	case p.is(a, reap):
		if p.threshes != nil {
			p.threshes.Activate(sim)
		}
		classkit.Stack(sim, p.counts)
	case p.is(a, thresh):
		p.threshes.Deactivate(sim)
		p.shatter.Activate(sim)
	case p.is(a, bloodshatter):
		p.shatter.Deactivate(sim)
		p.shatters.Activate(sim)
	case p.is(a, decimate):
		p.counts.Deactivate(sim)
	}
}
