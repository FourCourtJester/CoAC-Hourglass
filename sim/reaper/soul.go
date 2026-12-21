package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// soulSpec is Soul: a weapon in each hand, Dirge and Deathchaser.
type soulSpec struct {
	chases *classkit.Periodic
	// chased is until when Chasing Death has Deathchaser go on, on each target.
	chased map[*core.Unit]time.Duration
	haunts *classkit.Charges
	ghosts *core.Aura
	frost  *core.Spell
	weaks  core.AuraArray
	// unpaid is Soulforged Weaponry, for a Murder that costs nothing.
	unpaid *core.Aura
	calls  *core.Spell
	ending *core.Aura
	graves *core.Spell
	graved *core.Aura
	// rots is Soulrot on each target: the stacks it has, and rotEnds the spell it ends with.
	rots    map[*core.Unit]int
	rotEnds *core.Spell
	// rotsMore is Weakened Souls' Soulrot, and rotPaid whether the cast being cast has dealt it.
	rotsMore *core.Spell
	rotPaid  bool
	// sung is whether the Dirge being cast has given the Runic Power of its crits.
	sung bool
}

const (
	// Ghostly Weapon's charges.
	ghostlyCharges = 2
	ghostlyReturns = 40 * time.Second
	// hiltMore is how many more enemies Ghastly Hilt has the melee spells strike during Ghostly Weapon.
	hiltMore = 2
	// daggerMore is what a dagger in either hand multiplies Dirge by (spell_ascension_reaper_dirge_dagger).
	daggerMore = 1.85
	// chaseLonger is how long Chasing Death has Deathchaser go on.
	chaseLonger = 5 * time.Second
	// mostRot is how often Soulrot stacks.
	mostRot = 20
	// The character's double casts every doubleEvery, for as long as it's there.
	doubleEvery = 1250 * time.Millisecond
	// daggerSubClass is a dagger's kind of weapon.
	daggerSubClass = 15
	// rotAP is the share of attack power each stack of Soulrot adds to what it ends with (SoulrotAttackPowerCoefficient).
	rotAP = 0.20
)

func (p *Reaper) registerSoul() {
	p.chased, p.rots = map[*core.Unit]time.Duration{}, map[*core.Unit]int{}
	p.OnReset(func() { clear(p.chased); clear(p.rots) })
	if p.Has(weakened) {
		p.weaks = p.Debuffs(weakenedSoul, nil)
		p.rotsMore = p.Copy(rotBonus)
	}
	if p.Has(soulforged1) || p.Has(soulforged2) {
		p.unpaid = p.Buff(freeMurder)
	}
	if p.Has(jailersCall) {
		h := p.Ability(jailersHit)
		p.calls = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one})
	}
	if p.Has(gravesite) {
		h := p.Ability(graveHit)
		p.graves = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one})
		p.graved = p.BuffNamed("Gravesite", gravesite)
		p.graved.Duration = p.Duration(endbringer)
	}
	if p.Has(soulrot) {
		h := p.Ability(rotting)
		p.rotEnds = p.Free(classkit.Strike{A: h, Targets: one, Base: func(_ *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			return (h.Value(1) + p.Power(h, 1, true, spell) + rotAP*p.AP()) * float64(p.rots[target])
		}})
	}
}

// hilted is how many enemies a melee spell reaches, with Ghastly Hilt's during Ghostly Weapon.
func (p *Reaper) hilted(reach func() int) func() int {
	if !p.Has(hilt) {
		return reach
	}
	return func() int {
		if classkit.Up(p.ghosts) {
			return reach() + hiltMore
		}
		return reach()
	}
}

// legion is what Lord of Death multiplies a melee spell by on the nth enemy, during Ghostly Weapon.
func (p *Reaper) legion(n int) float64 {
	mult := 1.0
	if p.Has(lordOfDeath) && classkit.Up(p.ghosts) {
		for ; n > 0; n-- {
			mult *= 1 + p.Value(lordOfDeath, 0)/100
		}
	}
	return mult
}

// dagger says whether the character has a dagger in either hand.
func (p *Reaper) dagger() bool {
	wielded := coac.WieldedIn(p.G.Coac.Gear)
	for _, item := range []*coac.ItemData{wielded.MainHand, wielded.OffHand} {
		if item != nil && item.Class == 2 && item.Subclass == daggerSubClass {
			return true
		}
	}
	return false
}

// registerDirge is Dirge: a strike with each hand, each of which splits off a Soul Fragment.
func (p *Reaper) registerDirge(a *coac.Ability) *core.Spell {
	h := p.Ability(dirgeHit)
	more := 1.0
	if p.dagger() {
		more = daggerMore
	}
	pct := func(i int) func(*core.Spell) float64 { return func(*core.Spell) float64 { return a.Value(i) * more } }
	brings := func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 {
			p.splits(sim, 1)
		}
		if hit.Crit && p.Has(generator) && !p.sung {
			p.sung = true
			p.empower(sim, 2*p.Value(power5, 0))
		}
	}
	main := p.Free(p.hits(classkit.Strike{A: h, Base: p.MainStrike(h, pct(0), nil), Targets: p.hilted(one), Nth: p.legion}, brings))
	off := p.Free(p.hits(classkit.Strike{A: h, Base: p.OffStrike(h, pct(1), nil), Targets: p.hilted(one), Nth: p.legion}, brings))
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.G.HasMHWeapon() && p.G.HasOHWeapon() }, func(sim *core.Simulation, target *core.Unit) {
		p.sung = false
		p.StrikeBoth(sim, target, main, off)
		if classkit.Up(p.ending) && p.landed {
			for i := 0; i < soulsFor; i++ {
				p.harvests(sim, 1)
			}
		}
	})
}

// registerDeathchaser is Deathchaser: four ticks in a second, which Chasing Death has go on against a dying enemy.
func (p *Reaper) registerDeathchaser(a *coac.Ability) *core.Spell {
	p.chases = p.NewPeriodic(a)
	// The server rolls its ticks for a crit with the melee crit chance it has when it's put up (OnAuraApply).
	p.chases.Crits = true
	p.chases.OnTick = func(sim *core.Simulation, target *core.Unit) {
		p.rot(sim, target)
		if p.Has(chasing) && !classkit.Above(sim, nearing) && sim.CurrentTime < p.chased[target] {
			p.chases.Extend(sim, target, millis(chaseStep))
		}
	}
	return p.Afflict(p.chases, p.hits(classkit.Strike{Targets: p.hilted(one), Nth: p.legion}, func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		p.chased[hit.Target] = sim.CurrentTime + chaseLonger
		if p.Has(soulbender) {
			p.empower(sim, p.Value(power10, 0))
		}
	}))
}

// chaseStep is how much each tick of Deathchaser has it go on with Chasing Death: as long as a tick takes.
const chaseStep = 250

// rot is Soulrot from a tick of Deathchaser: it ends after its time whatever is added to it.
func (p *Reaper) rot(sim *core.Simulation, target *core.Unit) {
	if p.rotEnds == nil {
		return
	}
	if p.rots[target] == 0 {
		classkit.After(sim, p.Duration(rotting), func(sim *core.Simulation) {
			p.apart(func() { p.rotEnds.Cast(sim, target) })
			p.rots[target] = 0
		})
	}
	p.rots[target] = min(mostRot, p.rots[target]+1)
}

// rotting is Weakened Souls' share of the damage of Murder, Wraithblade, Soulrend or Soulslam on an enemy with the
// character's Soulrot: once a cast, and with no Soul Fragment (AscensionReaperSecondary.cpp).
func (p *Reaper) rotting(sim *core.Simulation, e damageEvent) {
	if p.rotsMore == nil || p.rotPaid || p.rots[e.target] == 0 || !p.is(e.a, murder, wraithblade, soulrend, soulslam) {
		return
	}
	p.rotPaid = true
	resolved(sim, p.rotsMore, e.target, e.dealt*p.Value(weakened, 1)/100)
}

// registerGhostly is Ghostly Weapon: for a while, melee damage again as Frost damage, in part.
func (p *Reaper) registerGhostly(a *coac.Ability) *core.Spell {
	p.ghosts, p.frost = p.Buff(ghostly), p.Copy(ghostlyCopy)
	p.haunts = p.NewCharges(ghostlyCharges, ghostlyReturns)
	spell := p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.haunts.Left() > 0 && !p.ghosts.IsActive() }, func(sim *core.Simulation, _ *core.Unit) {
		p.haunts.Use(sim)
		p.ghosts.Activate(sim)
	})
	spell.CD, p.haunts.Spell = p.haunts.Cooldown(p.Kit), spell
	return spell
}

// registerEndbringer is Endbringer: a stronger Dirge with three Reaped Souls, and Gravesite under the enemies.
func (p *Reaper) registerEndbringer(a *coac.Ability) *core.Spell {
	p.ending = p.Buff(endbringer)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.ending.Activate(sim)
		if p.graved != nil {
			p.graved.Activate(sim)
		}
	})
}

// haunted is what Soul's talents bring for a cast, and the buffs it used up.
func (p *Reaper) haunted(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, murder) && classkit.Up(p.unpaid):
		p.unpaid.Deactivate(sim)
	case p.is(a, wraithblade) && p.Has(endIsNear):
		p.double(sim, target)
	case p.is(a, soulslam) && p.landed && p.Has(piercer):
		p.harvests(sim, soulsFor)
	}
}

// ghosting is Ghostly Weapon's share of a melee hit, or of a tick of Deathchaser.
func (p *Reaper) ghosting(sim *core.Simulation, target *core.Unit, dealt float64) {
	if classkit.Up(p.ghosts) {
		resolved(sim, p.frost, target, dealt*p.Value(ghostly, 0)/100)
	}
}

// resolved deals a share of what a hit dealt again with the copy. The server has the share hold the PvE Power the hit
// had, and gives the copy no more of it, no crit and nothing else of the character's (AscensionInheritsPowerScaling).
func resolved(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	classkit.CopyHit(sim, spell, target, amount/core.PvePowerDamageMultiplier(spell.Unit, target))
}
