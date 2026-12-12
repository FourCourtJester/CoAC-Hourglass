package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Voodoo: puppets and their threads, and the Spirits they bring.
type voodoo struct {
	// The buffs a cast uses up: Hexfire Wrath in Malefic Wrath's place, and Overflowing Juju's shorter cooldown.
	hexfiring, overflows *core.Aura

	burst     *core.Aura
	possessed *core.Aura
	voiced    *core.Aura
	other     *core.Aura
	vigil     *core.Aura
	hollows   core.AuraArray
	curses    *classkit.Periodic

	// threaded is Puppeteer's Threads on each target, and stored the damage it holds.
	threaded core.AuraArray
	stored   map[*core.Unit]float64
	snaps    *core.Spell
	plucks   *core.Spell

	puppet *core.Spell
	spirit *core.Spell
}

func (p *WitchDoctor) registerVoodoo() {
	p.stored = map[*core.Unit]float64{}
	p.OnReset(func() { clear(p.stored) })
	if p.Has(adept) {
		p.hexfiring = p.Buff(adeptReady)
	}
	if p.Has(overflow) {
		p.overflows = p.Buff(overflowed)
	}
	if p.Has(hexplosion) {
		p.burst = p.Hasted(p.Buff(exploded), classkit.SpeedCasts, p.Value(exploded, 0))
	}
	if p.Has(golems) {
		p.vigil = p.Hasted(p.Buff(golemHaste), classkit.SpeedCasts, p.Value(golemHaste, 0))
	}
	if p.Has(otherSide) {
		p.other = p.Gives(p.Raised(p.Buff(otherSided), classkit.MagicSchools, p.Value(otherSided, 0)), classkit.CritChance(p.Value(otherSided, 1)))
	}
	if p.Has(hollow) {
		p.hollows = p.Debuffs(hollowed, nil)
	}
	if p.Has(threadsTalent) {
		p.snaps = p.Copy(threadsHit)
		p.threaded = p.Debuffs(threads, func(target *core.Unit, aura *core.Aura) {
			aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.snap(sim, target) })
		})
	}
	if p.Has(strings) {
		p.plucks = p.Copy(stringsHit)
	}
	h := magical(p.Ability(puppetHit))
	a := p.Ability(p.learned(puppets))
	p.puppet = p.Free(classkit.Strike{A: h, Targets: func() int { return 1 },
		Base: func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return a.Value(0) + p.Power(a, 0, false, spell)
		}})
	v := p.Ability(voiceHit)
	p.spirit = p.Free(classkit.Strike{A: v, Base: p.Rolled(v, 0), Targets: func() int { return 1 }})
}

// magical is the ability as a spell of the magic damage class, which the server makes of it as it loads it.
func magical(a *coac.Ability) *coac.Ability {
	spell, ability := *a.Spell, *a
	spell.DmgClass = coac.DmgClassMagic
	ability.Spell = &spell
	return &ability
}

// learned is the rank of the spell that the character casts.
func (p *WitchDoctor) learned(root int) int {
	for _, id := range p.G.Coac.LearnedSpells(p.Spells) {
		if p.Spells.FirstRank(id) == root {
			return id
		}
	}
	return root
}

// strung says whether the target has Puppeteer's Threads.
func (p *WitchDoctor) strung(target *core.Unit) bool { return classkit.On(p.threaded, target) }

// threadShare is what Puppeteer's Threads stores of the damage its target takes from the character.
const threadShare = 0.15

// thread has the target's Threads store some of the damage, or puts them up for a hit of the character's own.
func (p *WitchDoctor) thread(sim *core.Simulation, target *core.Unit, dealt float64, direct bool) {
	if p.threaded == nil {
		return
	}
	if !p.strung(target) {
		if !direct {
			return
		}
		p.stored[target] = 0
		p.threaded.Get(target).Activate(sim)
	}
	p.stored[target] += dealt * threadShare
}

// snap deals what the target's Threads have stored.
func (p *WitchDoctor) snap(sim *core.Simulation, target *core.Unit) {
	if sim.CurrentTime >= sim.Duration {
		return
	}
	dealt := classkit.CopyHit(sim, p.snaps, target, p.stored[target])
	p.stored[target] = 0
	if dealt > 0 {
		p.overflowsOn(sim)
	}
}

// overflowsOn is Overflowing Juju, from the damage of the puppets and of their threads.
func (p *WitchDoctor) overflowsOn(sim *core.Simulation) {
	if p.overflows != nil && p.Rolls(sim, overflow) {
		classkit.Ready(sim, p.Casts[juju])
		p.Give(sim, p.overflows)
	}
}

// hollowing is Hollow Spirit, from Shadowflare's hits and Hexfire's.
func (p *WitchDoctor) hollowing(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 && p.hollows != nil {
		p.hollows.Get(hit.Target).Activate(sim)
	}
}

// struckBy is how many enemies Bad Juju and Hexfire strike: two more with Dark Effigy.
func (p *WitchDoctor) struckBy() int {
	if p.Has(darkEffigy) {
		return 3
	}
	return 1
}

const (
	// Voodoo Strings plucks pluckTimes times, a second apart, for pluckShare of Bad Juju.
	pluckTimes = 3
	pluckShare = 0.10
)

// registerJuju is Bad Juju, with Voodoo Strings on a target that has Threads.
func (p *WitchDoctor) registerJuju(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: p.struckBy, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 || p.plucks == nil || !p.strung(hit.Target) {
			return
		}
		classkit.Every(sim, time.Second, pluckTimes, false, func(sim *core.Simulation) {
			classkit.CopyHit(sim, p.plucks, hit.Target, hit.Dealt*pluckShare)
		})
	}}
	if p.Has(unleashed) {
		s = p.echoed(s)
	}
	return p.Fire(s)
}

// registerHexfire is Hexfire, which takes no global cooldown, and snaps the target's Threads with Voodoo Spirits.
func (p *WitchDoctor) registerHexfire(a *coac.Ability) *core.Spell {
	base, less := p.Rolled(a, 0), 0.0
	if p.Has(ritual2) {
		// The data has the talent add to Hexfire's damage, and the server has its script do all of it instead.
		less = p.Value(ritual2, 0)
	}
	hit := func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return base(sim, spell, target) - less
	}
	return p.Fire(classkit.Strike{A: a, Base: hit, Targets: p.struckBy, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.hollowing(sim, hit)
		if hit.Dealt > 0 && p.Has(voodooSpirits) && p.strung(hit.Target) {
			p.threaded.Get(hit.Target).Deactivate(sim)
			p.collect(sim)
		}
	}})
}

// wrathEnemies is how many enemies Hexfire Wrath curses.
const wrathEnemies = 3

// registerHexfireWrath is Hexfire Wrath in Malefic Wrath's place, which leaves a curse and a Serpent Ward.
func (p *WitchDoctor) registerHexfireWrath() *core.Spell {
	if p.hexfiring == nil {
		return nil
	}
	a := p.Ability(hexfireWrath)
	p.curses = p.NewPeriodic(a).Triggered()
	p.curses.Crits = true
	return p.Turned(p.echoed(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return wrathEnemies },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed {
				p.curses.Apply(sim, hit.Target)
			}
		},
		Done: func(sim *core.Simulation, target *core.Unit) {
			p.UseUp(sim, p.hexfiring)
			p.ward(sim, target, wardEvery, massTime, nil, nil)
		}}))
}

// registerPuppets is Shadow Puppets: blows that start at once, each with a Spirit, faster and for longer for each Spirit
// the character had with Voodoo Mind. The character's haste speeds them.
func (p *WitchDoctor) registerPuppets(a *coac.Ability) *core.Spell {
	_, every, _ := a.Ticks(0)
	long := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		pace, lasts := every, long
		if p.Has(voodooMind) {
			more := 1 + p.Value(voodooMind, 1)/100*p.had
			pace, lasts = time.Duration(float64(every)/more), time.Duration(float64(long)*more)
		}
		classkit.Every(sim, p.G.ApplyCastSpeed(pace), 1+int(lasts/pace), true, func(sim *core.Simulation) {
			p.puppet.Cast(sim, target)
			p.collect(sim)
		})
	})
}

// registerVoice is Voice of Bwonsamdi: a blast for every tick of damage over time, and twice the Spirit with The Price
// of Power.
func (p *WitchDoctor) registerVoice(a *coac.Ability) *core.Spell {
	p.voiced = p.Buff(voice)
	if p.Has(price) {
		p.Grows(p.voiced, stats.Spirit, p.Value(price, 0))
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.voiced.Activate(sim) })
}

const (
	// Five clones give a stack of haste each every cloneEvery, four times, and then explode.
	clones     = 5
	cloneEvery = 2 * time.Second
	cloneTimes = 4
)

// registerMarionette is Soul Marionette: haste that builds, then a form in which Malefic Wrath and Bad Juju surely crit.
func (p *WitchDoctor) registerMarionette(a *coac.Ability) *core.Spell {
	haste := p.Hasted(p.Buff(marionettes), classkit.SpeedCasts, marionetteHaste)
	p.possessed = p.Buff(transformed)
	h := p.Ability(marionetteHit)
	blast := p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 0 }})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		times := 0
		classkit.Every(sim, cloneEvery, cloneTimes, false, func(sim *core.Simulation) {
			haste.Activate(sim)
			haste.SetStacks(sim, haste.GetStacks()+clones)
			if times++; times < cloneTimes {
				return
			}
			haste.Deactivate(sim)
			p.possessed.Activate(sim)
			for i := 0; i < clones; i++ {
				blast.Cast(sim, target)
			}
		})
	})
}

// marionetteHaste is the spell haste of a stack of Soul Marionette, in percent.
const marionetteHaste = 1

// registerGrasp is Puppeteer's Grasp: a Spirit every 2 sec.
func (p *WitchDoctor) registerGrasp(a *coac.Ability) *core.Spell {
	every := time.Duration(a.Effect(2).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) { p.collect(sim) })
	})
}
