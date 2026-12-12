package suncleric

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Piety: Fire in Sunset and Holy in Sunrise, with the Solar Flares they launch.
type piety struct {
	// The buffs a cast uses up: Scorch Marks, Spears of Glory, Herald of Dawn, the Sun Ray in Sunflare's place, and
	// the stacks for a second Rapture and a second Horusath Blast.
	scorch, spear, crier, ready *core.Aura
	flames, suns                *core.Aura

	accord    *core.Aura
	scorching *core.Aura
	burnt     *core.Aura
	purging   core.AuraArray

	// What strikes again for a share.
	thrice, twice *core.Spell
	// other is the second Dawnsear of Herald of Dawn, and ray Sun Ray, for rayCost of Sunflare's mana.
	other, ray *core.Spell
	rayCost    float64
	// tick is a tick of Radiant Flame, of damage it has from the cast.
	tick *core.Spell
	fire float64
}

func (p *SunCleric) registerPiety() {
	p.scorch = p.Buff(scorchMarks)
	if p.Has(spears) {
		p.spear = p.Buff(speared)
	}
	if p.Has(herald) {
		p.crier = p.Buff(heralded)
	}
	if p.Has(burningHeat) {
		p.ready = p.Buff(sunRayReady)
		r := p.Ability(sunRay)
		p.ray = p.Turned(classkit.Strike{A: r, Base: p.Rolled(r, 0)})
	}
	if p.Has(duality) {
		p.flames, p.suns = p.Buff(twinFlames), p.Buff(sunPower)
	}
	p.thrice, p.twice = p.Copy(twinCopy), p.Copy(eclipseCopy)
	p.accord = p.Buff(concord)
	p.scorching = p.Buff(scorched)
	if p.Has(heretics) {
		p.burnt = p.Raised(p.Buff(hereticsBuff), classkit.MagicSchools, p.Value(hereticsBuff, 0))
	}
	p.purging = p.Debuffs(purged, nil)
}

// cycles is Day Cycles: every second a tenth off what's left of the cooldown of Horusath Blast in Sunrise, and of
// Rapture in Sunset.
func (p *SunCleric) cycles() {
	for id, aura := range map[int]*core.Aura{horusath: p.rise, rapture: p.set} {
		id := id
		var ticks *core.PendingAction
		aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			ticks = classkit.Every(sim, time.Second, 0, false, func(sim *core.Simulation) { p.lessen(sim, id, p.Value(cycleCut, 1)) })
		})
		aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { ticks.Cancel(sim) })
	}
}

// prayed is what Piety's talents bring for a cast, then the buffs it used up.
func (p *SunCleric) prayed(sim *core.Simulation, a *coac.Ability) {
	if p.is(a, dawnsear, sunflare) && p.Rolls(sim, searing) || p.is(a, sunRay) {
		p.Give(sim, p.scorch)
	}
	if p.is(a, sunflare) && p.ready != nil && p.Rolls(sim, burningHeat) || p.is(a, horusath) {
		p.Give(sim, p.ready)
	}
	if p.is(a, horusath, rapture) && p.Rolls(sim, triumph) {
		classkit.Ready(sim, p.Casts[p.First(a)])
	}
	switch {
	case p.is(a, rapture):
		p.UseUp(sim, p.flames)
		p.Give(sim, p.crier)
	case p.is(a, horusath):
		p.UseUp(sim, p.suns)
	case p.is(a, dawnsear):
		p.UseUp(sim, p.spear)
		p.UseUp(sim, p.crier)
	case p.is(a, sunRay):
		p.UseUp(sim, p.ready)
	case p.is(a, flame):
		if p.UseUp(sim, p.scorch) && p.burnt != nil {
			p.burnt.Activate(sim)
		}
	}
}

// registerDawnsear is Dawnsear, which strikes twice and launches a Solar Flare with Herald of Dawn, and harder with
// Spears of Glory.
func (p *SunCleric) registerDawnsear(a *coac.Ability) *core.Spell {
	base := p.Rolled(a, 0)
	p.other = p.Free(classkit.Strike{A: a, Base: base})
	return p.Fire(classkit.Strike{A: a, Base: base,
		Mult: func(*core.Simulation, *core.Unit) float64 {
			if classkit.Up(p.spear) {
				return 1 + p.Value(speared, 1)/100
			}
			return 1
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt > 0 && p.Seen(p.crier) {
				p.apart(func() { p.other.Cast(sim, hit.Target) })
				p.flare(sim, hit.Target)
			}
		},
	})
}

// registerSunflare is Sunflare, whose button is Sun Ray's while Burning Heat has it so.
func (p *SunCleric) registerSunflare(a *coac.Ability) *core.Spell {
	if p.ray != nil {
		p.rayCost = float64(p.Ability(sunRay).ManaCostPercentage) / float64(a.ManaCostPercentage)
	}
	button := p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0)})
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if classkit.Up(p.ready) {
			classkit.Becomes(sim, target, button, p.ray)
			return
		}
		plain(sim, target, spell)
	}
	return button
}

// flameTicks is how often Radiant Flame ticks and how many times, the first at once. Scorch Marks has it tick as many
// in half the time, and the character's haste shortens both.
func (p *SunCleric) flameTicks(a *coac.Ability) (every time.Duration, times int) {
	every = time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	times = 1 + int(classkit.Length(a)/every)
	if classkit.Up(p.scorch) {
		every /= 2
	}
	return every, times
}

// registerFlame is Radiant Flame, a channel whose ticks are hits of their own, each with its charge of Dawn.
func (p *SunCleric) registerFlame(a *coac.Ability) *core.Spell {
	h := p.Ability(flameHit)
	p.tick = p.Free(classkit.Strike{A: h, Targets: func() int { return 1 }, Each: p.kindled,
		Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 { return p.fire }})
	roll := p.Rolled(a, 0)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		every, times := p.flameTicks(a)
		p.fire = roll(sim, p.tick, target)
		classkit.Every(sim, p.G.ApplyCastSpeed(every), times, true, func(sim *core.Simulation) {
			was := p.moment
			p.spend(sim, a)
			p.tick.Cast(sim, target)
			p.moment = was
		})
	})
}

// kindled is what Radiant Flame's damage brings.
func (p *SunCleric) kindled(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 {
		return
	}
	if p.Rolls(sim, heavensFire) {
		p.flare(sim, hit.Target)
	}
	if p.spear != nil && p.Rolls(sim, spears) {
		p.Give(sim, p.spear)
	}
	if p.Has(purgation) {
		classkit.Stack(sim, p.purging.Get(hit.Target))
	}
	if p.Has(cityOfLight) {
		p.restoreMissing(sim, p.Value(cityShare, 1))
	}
	if p.Has(comingDawn) && (p.up.IsActive() || p.moment.spent) {
		for _, id := range []int{dawnfall, concord} {
			p.sooner(sim, id, p.Cut(comingCut, 0))
		}
	}
}

// registerRapture is Rapture, a little less for each enemy it strikes.
func (p *SunCleric) registerRapture(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return 0 }, Nth: raptured,
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt <= 0 {
				return
			}
			p.restrike(sim, hit, p.flames, p.thrice)
			if classkit.Up(p.accord) && classkit.Up(p.set) {
				p.flare(sim, hit.Target)
			}
		}})
}

// raptured is what the nth enemy Rapture strikes takes of it.
func raptured(n int) float64 {
	share := 1.0
	for ; n > 0; n-- {
		share *= rapturedEach
	}
	return share
}

const rapturedEach = 0.85

// restrike has the hit strike again for the share that the stacks it uses up give it.
func (p *SunCleric) restrike(sim *core.Simulation, hit classkit.Blow, stacked *core.Aura, copied *core.Spell) {
	if p.Seen(stacked) {
		classkit.CopyHit(sim, copied, hit.Target, hit.Dealt*dualShare*classkit.Stacks(stacked))
	}
}

// dualShare is what each stack of Twin Flames and Sun Power strikes again for.
const dualShare = 0.08

// registerConcord is Solar Concord: Horusath Blast is ready in Sunrise, and Rapture in Sunset, and they launch Solar
// Flares for a while.
func (p *SunCleric) registerConcord(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.accord.Activate(sim)
		if classkit.Up(p.rise) {
			classkit.Ready(sim, p.Casts[horusath])
		}
		if classkit.Up(p.set) {
			classkit.Ready(sim, p.Casts[rapture])
		}
	})
}

const (
	// sunFalls is how long Sun Down takes to strike.
	sunFalls = 1900 * time.Millisecond
	// sunScorches is how often the ground it leaves launches Solar Flares.
	sunScorches = 3 * time.Second
)

// registerSunDown is Sun Down, and the ground it scorches.
func (p *SunCleric) registerSunDown(a *coac.Ability) *core.Spell {
	h, ground := p.Ability(sunDownHit), p.Ability(scorched)
	strike := p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0)})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, sunFalls, func(sim *core.Simulation) {
			p.apart(func() { strike.Cast(sim, target) })
			p.scorching.Activate(sim)
			classkit.Every(sim, sunScorches, int(classkit.Length(ground)/sunScorches), false, func(sim *core.Simulation) {
				p.flaresAround(sim, target, ground.MaxAffectedTargets)
			})
		})
	})
}

// dual is Duality of Light: a Holy hit in Sunset is worth Twin Flames, and a Fire hit in Sunrise Sun Power.
func (p *SunCleric) dual(sim *core.Simulation, a *coac.Ability) {
	if p.flames == nil {
		return
	}
	switch {
	case classkit.Up(p.set) && a.SchoolMask&classkit.Holy != 0:
		p.suns.Deactivate(sim)
		p.Give(sim, p.flames)
	case classkit.Up(p.rise) && a.SchoolMask&classkit.Fire != 0:
		p.flames.Deactivate(sim)
		p.Give(sim, p.suns)
	}
}
