package xoroth

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Hellfire: Fire from the weapon, Hellmaw, and a Greater Imp.
type hellfire struct {
	maw *classkit.Periodic
	// burnt is what Hellmaw has dealt each target since it was last cast on it, for Into the Maw, whose explosion
	// gapes is.
	burnt map[*core.Unit]float64
	gapes *core.Spell

	formed  *core.Aura
	steeled *core.Aura
	// furies make Skulltaker's crits likelier, and furor the next Infernal Strike's sure.
	furies, furor *core.Aura
	partner       *core.Aura

	seethes core.AuraArray
	// scorched is Flames of Xoroth on each target, and blasts Unbound Inferno's.
	scorched core.AuraArray
	blasts   *core.Spell
	rains    *classkit.Periodic
	ember    *core.Spell
}

// blastEnemies is how many enemies Unbound Inferno blasts.
const blastEnemies = 10

func (p *Knight) registerHellfire() {
	p.burnt = map[*core.Unit]float64{}
	p.OnReset(func() { clear(p.burnt) })
	p.scorched = p.Debuffs(flames, nil)
	if p.Has(intoTheMaw) {
		p.gapes = p.Copy(mawBurst)
	}
	if p.Has(infernalSteel) {
		p.steeled = p.Buff(steeled)
	}
	if p.Has(fury) {
		p.furies, p.furor = p.Buff(furious), p.Buff(furiousRage)
	}
	if p.Has(partners) {
		p.partner = p.Raised(p.Buff(partnered), classkit.AllSchools, p.Value(partnered, 0))
	}
	if p.Has(seething) {
		p.seethes = p.Debuffs(seethed, nil)
	}
	if p.Has(unboundInferno) {
		h := p.Ability(infernoBurst)
		p.blasts = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return blastEnemies }})
	}
	if p.Has(rain) {
		p.rains = p.NewPeriodic(p.Ability(raining)).Triggered()
	}
}

// burns says whether the target has a Fire debuff that burns it. The sim knows only the character's own.
func (p *Knight) burns(target *core.Unit) bool {
	return p.maw.Up(target) || p.plague.Up(target) || p.rains.Up(target) || p.impBurns(target)
}

// seeks is what multiplies Seeking Flame's damage.
func (p *Knight) seeks() float64 {
	mult := 1.0
	if p.Has(grotesque) && classkit.Up(p.formed) {
		mult *= 1 + p.Value(grotesque, 1)/100
	}
	if p.Has(brimstoneFlames) && p.emanates(pestApocalypse) {
		mult *= 1 + (p.Value(brimstoneFlames, 0)+brimstoneEach*p.fires())/100
	}
	return mult
}

const (
	// brimstoneEach is what each Demonfire adds to Brimstone Flames, and splinterEach to the chance of Brimstone
	// Splinters, in percent.
	brimstoneEach = 10
	splinterEach  = 5
	// seekingFire is the Demonfire of Seeking Flame.
	seekingFire = 2
)

// registerSeeking is Seeking Flame, with no cooldown in Hellfire Form with Grotesque.
func (p *Knight) registerSeeking(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.gain(sim, seekingFire)
		}
		if hit.Dealt <= 0 {
			return
		}
		if p.Has(indiscriminate) {
			p.spread(sim, hit.Target)
		}
		if p.Has(splinters) && sim.RandomFloat("Brimstone Splinters") < p.Chance(splinters)+splinterEach*p.fires()/100 {
			p.gain(sim, 1)
		}
	}}))
}

// spread is Indiscriminate: three more enemies have the target's Hellmaw and Melt.
func (p *Knight) spread(sim *core.Simulation, target *core.Unit) {
	spread := 0
	for _, enemy := range p.Enemies(target, 0)[1:] {
		copied := false
		if p.maw.Up(target) && !p.maw.Up(enemy) {
			copied = p.maw.CopyTo(sim, target, enemy)
		}
		if from, to := p.melted.Get(target), p.melted.Get(enemy); from.IsActive() && !to.IsActive() {
			to.Activate(sim)
			to.UpdateExpires(from.ExpiresAt())
			copied = true
		}
		if copied {
			spread++
		}
		if spread == spreadEnemies {
			return
		}
	}
}

const spreadEnemies = 3

// registerHellmaw is Hellmaw: a blow, and a burn that Demonfire makes stronger.
func (p *Knight) registerHellmaw(a *coac.Ability) *core.Spell {
	p.maw = p.NewPeriodic(a)
	p.maw.Mult = func(*core.Simulation, *core.Unit) float64 { return 1 + p.perFire(a)*float64(p.spent) }
	p.maw.Pace = func() float64 {
		if classkit.Up(p.steeled) {
			return 1 + p.Value(steeled, 0)/100
		}
		return 1
	}
	if p.gapes != nil {
		p.maw.OnEnd = func(sim *core.Simulation, target *core.Unit) {
			for _, enemy := range p.Enemies(target, 0) {
				classkit.ResolvedHit(sim, p.gapes, enemy, p.burnt[target]*p.Value(intoTheMaw, 0)/100)
			}
			p.burnt[target] = 0
		}
	}
	return p.Afflict(p.maw, p.hits(classkit.Strike{Base: p.Rolled(a, 2), Each: func(_ *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.burnt[hit.Target] = 0
		}
	}}))
}

// registerFlames is Flames of Xoroth, on every enemy in front.
func (p *Knight) registerFlames(a *coac.Ability) *core.Spell {
	if p.Has(bellowsTalent) || p.Has(becomesWarbringer) {
		// The talent's spell has its button.
		return p.Nothing(a)
	}
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return 0 },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed {
				p.scorched.Get(hit.Target).Activate(sim)
			}
		}}))
}

// registerForm is Hellfire Form: more Fire damage, and crits.
func (p *Knight) registerForm(a *coac.Ability) *core.Spell {
	p.formed = p.Raised(p.Buff(hellfireForm), classkit.Fire, p.Value(hellfireForm, 0))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.formed.Activate(sim) })
}

// registerStorm is Hellstorm: a blast, then embers every second for longer the more Demonfire it takes.
func (p *Knight) registerStorm(a *coac.Ability) *core.Spell {
	h, e := p.Ability(stormHit), p.Ability(stormEmber)
	p.ember = p.Free(classkit.Strike{A: e, Base: p.Rolled(e, 0), Targets: func() int { return e.MaxAffectedTargets }})
	long := p.Duration(stormEmbers)
	return p.Fire(p.hits(classkit.Strike{A: h, Cast: a, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets },
		Done: func(sim *core.Simulation, target *core.Unit) {
			times := int(long/time.Second) * (1 + int(p.spent))
			classkit.Every(sim, time.Second, times, false, func(sim *core.Simulation) { p.ember.Cast(sim, target) })
		}}))
}

// skulled is what Skulltaker's hits bring.
func (p *Knight) skulled(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 {
		return
	}
	p.stokes(sim, hit)
	p.impFollows(sim, hit)
}

// burned is what Hellfire's talents bring for a cast, and the buffs it used up.
func (p *Knight) burned(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, flames) && p.rains != nil && p.spent == mostFire:
		for _, enemy := range p.Enemies(target, 0) {
			p.rains.Apply(sim, enemy)
		}
	case p.is(a, skulltaker):
		p.UseUp(sim, p.furies)
		if p.spent != mostFire {
			return
		}
		p.Give(sim, p.furor)
		p.Give(sim, p.steeled)
		if p.Has(ascended) {
			p.sooner(sim, doom, p.Cut(ascendedCut, 0))
		}
	case p.is(a, infernalStrike, shieldgore):
		p.UseUp(sim, p.furor)
	case p.is(a, hellmaw):
		p.UseUp(sim, p.steeled)
	case p.is(a, seekingFlame) && p.Has(grotesque) && classkit.Up(p.formed):
		classkit.Ready(sim, p.Casts[seekingFlame])
	}
}
