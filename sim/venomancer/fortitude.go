package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// fortitude is Fortitude: a beetle with Rage, for a tank. Exposed Flesh only comes from Molt, for nothing attacks the
// character.
type fortitude struct {
	// bare is Exposed Flesh, and stung Deadly Sting.
	bare, stung *core.Aura
	catalyzed   *core.Aura
	swarming    *core.Aura
	// tips is Venomtip Poison on each target, and gifts Shadra's Gift.
	tips, gifts  core.AuraArray
	expels       *classkit.Periodic
	wickeds      *classkit.Periodic
	gush         *core.Spell
	locusts      *core.Spell
	crits        *core.Aura
	scarabs      *core.Spell
	slimes       *core.Spell
	rips         *core.Spell
	stuck        map[*core.Unit]time.Duration
	stuckFor     map[*core.Unit]time.Duration
	clearedFlesh int
}

const (
	// moltStacks is the Exposed Flesh of Molt.
	moltStacks = 15
	// fleshLonger is how much longer each stack of Exposed Flesh has Expulsion and Barbed Stinger last.
	fleshLonger = time.Second
	// A Barbed Stinger is worth ripping out once it has been in for stingerWait, and deals stingerEach more for every
	// second, stingerMost of them at most.
	stingerWait = 9 * time.Second
	stingerEach = 0.50
	stingerMost = 15
	stingerSoon = time.Second
	// autoScarab is the chance of a Scarab from a swing.
	autoScarab = 0.15
	// slimeTicks is how often Beetle Slime deals its damage, slimeEvery apart.
	slimeTicks = 4
	slimeEvery = 2 * time.Second
	// protoMost is how much Protogenesis it takes to shorten Expulsion's cooldown.
	protoMost = 10
)

func (p *Venomancer) registerFortitude() {
	p.stuck, p.stuckFor = map[*core.Unit]time.Duration{}, map[*core.Unit]time.Duration{}
	p.OnReset(func() { clear(p.stuck); clear(p.stuckFor); p.clearedFlesh = 0 })
	p.bare = p.Buff(exposed)
	p.bare.MaxStacks = max(p.bare.MaxStacks, moltStacks)
	if p.Has(deadlySting) {
		p.stung = p.Buff(deadly)
	}
	p.tips = p.Debuffs(tipped, nil)
	if p.Has(shadrasGift) {
		p.gifts = p.Debuffs(gifted, nil)
	}
	p.wickeds = p.NewPeriodic(p.Ability(wicked)).Triggered()
	if p.Has(toxic) {
		h := p.Ability(toxicHit)
		p.gush = p.Free(classkit.Strike{A: h, Targets: func() int { return h.MaxAffectedTargets },
			// The server doesn't have it grow with the character's level.
			Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 {
				low, _ := h.Effect(0).Range()
				return float64(low)
			}})
	}
	if p.Has(protogenesis) {
		p.crits = p.Buff(protoStacks)
	}
	p.scarabs = p.Creature(scarab, 1, core.SpellSchoolPhysical)
	if p.Has(slimyStingers) {
		h := p.Ability(slime)
		p.slimes = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets }})
	}
	if p.Has(poisonous) {
		p.MorePower = func(*coac.Ability, *core.Spell) float64 { return p.Value(poisonous, 0) / 100 * p.AP() }
	}
}

// clear takes the Exposed Flesh, for the spell that counts it.
func (p *Venomancer) clear(sim *core.Simulation) {
	p.clearedFlesh = int(classkit.Stacks(p.bare))
	p.bare.Deactivate(sim)
}

// flesh is how much longer the Exposed Flesh that the cast took has its debuff last.
func (p *Venomancer) flesh() time.Duration { return time.Duration(p.clearedFlesh) * fleshLonger }

// registerHivebreak is Hivebreak, which also has every Venom the character has active bring what it brings.
func (p *Venomancer) registerHivebreak(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		for _, v := range p.venoms {
			v.brings(sim, hit.Target)
		}
		p.wickedly(sim, hit, false)
		if tip := p.tips.Get(hit.Target); p.gush != nil && tip.IsActive() && tip.RemainingDuration(sim) >= toxicCost {
			classkit.Lengthen(sim, tip, -toxicCost, 0)
			p.gush.Cast(sim, hit.Target)
		}
	}})
}

// toxicCost is what Toxic Expulsion takes of Venomtip Poison's time.
const toxicCost = 2 * time.Second

// wickedly is Wicked Poison, from a crit, or from any hit if always.
func (p *Venomancer) wickedly(sim *core.Simulation, hit classkit.Blow, always bool) {
	if hit.Dealt > 0 && (always && p.Has(wickedBarbs) || hit.Crit && p.Has(wickedPoison)) {
		p.wickeds.Apply(sim, hit.Target)
	}
}

// registerCrash is Carapace Crash, on every enemy near, with a pool of slime under each.
func (p *Venomancer) registerCrash(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets }, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.wickedly(sim, hit, false)
		if hit.Dealt > 0 && p.slimes != nil {
			classkit.Every(sim, slimeEvery, slimeTicks, false, func(sim *core.Simulation) { p.slimes.Cast(sim, hit.Target) })
		}
	}})
}

// registerRush is Chitin Rush.
func (p *Venomancer) registerRush(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets },
		Each: func(sim *core.Simulation, hit classkit.Blow) { p.wickedly(sim, hit, true) }})
}

// clawRage is the Rage of Claw Strike.
const clawRage = 20

// registerClaw is Claw Strike, which gives Rage.
func (p *Venomancer) registerClaw(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Done: func(sim *core.Simulation, _ *core.Unit) { p.enrage(sim, clawRage) }})
}

// registerVenomtip is Venomtip Poison.
func (p *Venomancer) registerVenomtip(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets }, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.tips.Get(hit.Target).Activate(sim)
		}
	}})
}

// registerExpulsion is Expulsion, which takes the Exposed Flesh to last longer.
func (p *Venomancer) registerExpulsion(a *coac.Ability) *core.Spell {
	p.expels = p.NewPeriodic(a)
	p.expels.Crits, p.expels.Longer = p.Has(poisonous), p.flesh
	return p.Afflict(p.expels, classkit.Strike{Targets: all, Before: func(sim *core.Simulation, _ *core.Unit) { p.clear(sim) }})
}

// registerStinger is Barbed Stinger: thrown into the target, and ripped out with the next cast, stronger for each second
// it's been there. The sim waits until it's worth the most.
func (p *Venomancer) registerStinger(a *coac.Ability) *core.Spell {
	h := p.Ability(stingerHit)
	p.rips = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one,
		Mult: func(sim *core.Simulation, target *core.Unit) float64 {
			return 1 + stingerEach*min(stingerMost, float64((sim.CurrentTime-p.stuck[target])/time.Second))
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			p.wickedly(sim, hit, true)
			if hit.Dealt > 0 && p.gifts != nil {
				p.gifts.Get(hit.Target).Activate(sim)
			}
		}})
	in := func(sim *core.Simulation, target *core.Unit) bool { return sim.CurrentTime < p.stuckFor[target] }
	var spell *core.Spell
	spell = p.Use(a, func(sim *core.Simulation, target *core.Unit) bool {
		return !in(sim, target) || sim.CurrentTime >= p.stuck[target]+stingerWait
	}, func(sim *core.Simulation, target *core.Unit) {
		p.clear(sim)
		if in(sim, target) {
			p.rips.Cast(sim, target)
		} else {
			classkit.Sooner(sim, spell, a.Cooldown()-stingerSoon)
		}
		p.stuck[target], p.stuckFor[target] = sim.CurrentTime, sim.CurrentTime+p.Duration(stingerIn)+p.flesh()
	})
	return spell
}

const stingerIn = 803206

// registerLocust is Locust Swarm: a leech on every enemy near every two seconds.
func (p *Venomancer) registerLocust(a *coac.Ability) *core.Spell {
	h := p.Ability(locustHit)
	p.locusts = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets }})
	p.swarming = p.Buff(locust)
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.swarming.Activate(sim)
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) { p.locusts.Cast(sim, target) })
	})
}

// registerImpale is Impale, on every enemy in its line.
func (p *Venomancer) registerImpale(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all})
}

const (
	// catalystRage is the Rage of Catalyst at once, and catalystEach that of each second.
	catalystRage = 15
	catalystEach = 5
)

// registerCatalyst is Catalyst: Rage, and cheaper spells.
func (p *Venomancer) registerCatalyst(a *coac.Ability) *core.Spell {
	p.catalyzed = p.Buff(catalyst)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.catalyzed.Activate(sim)
		p.enrage(sim, catalystRage)
		classkit.Every(sim, time.Second, int(classkit.Length(a)/time.Second), false, func(sim *core.Simulation) { p.enrage(sim, catalystEach) })
	})
}

// registerMolt is Molt: fifteen stacks of Exposed Flesh at once.
func (p *Venomancer) registerMolt(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.bare.Activate(sim)
		p.bare.SetStacks(sim, moltStacks)
	})
}

// shelled is what Fortitude's talents bring for a cast, and the buffs it used up.
func (p *Venomancer) shelled(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	p.clearedFlesh = 0
	if p.is(a, hivebreak) {
		p.UseUp(sim, p.stung)
	}
	if p.is(a, hivebreak, crash) && p.Has(spiderLord) && p.Rolls(sim, spiderLord) {
		p.scuttle(sim, target)
	}
}

// scuttle has a Scarab bite the target.
func (p *Venomancer) scuttle(sim *core.Simulation, target *core.Unit) {
	p.hatch(sim, target, p.scarabs, 1, p.Duration(scarab), nil)
}

// beetled is what any damage brings with Fortitude's talents.
func (p *Venomancer) beetled(sim *core.Simulation, e damageEvent) {
	if e.periodic && p.stung != nil && p.Rolls(sim, deadlySting) {
		p.Give(sim, p.stung)
	}
	if e.crit && !e.periodic && p.crits != nil {
		classkit.Stack(sim, p.crits)
		if classkit.Stacks(p.crits) >= protoMost {
			p.crits.Deactivate(sim)
			p.sooner(sim, expulsion, p.Cut(protoCut, 0))
		}
	}
	if e.a == nil && p.Has(spiderLord) && sim.Proc(autoScarab, "Scarab") {
		p.scuttle(sim, e.target)
	}
}
