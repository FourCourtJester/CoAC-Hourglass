package pyromancer

import (
	"math"
	"sort"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Incineration: burns of every kind, and Explode for how many there are.
type incineration struct {
	ignited, infernal *classkit.Periodic
	// scorch is Scorched, and pyroclastic what a Pyroclasm made of the burns it took.
	scorch, pyroclastic *classkit.Rolling

	fired   *core.Aura
	magma   *core.Aura
	erupter *core.Spell
	shards  *core.Aura

	flowingFlare, flowing *core.Aura
	melting, burning      core.AuraArray
	fumed                 core.AuraArray
	sulfur                *core.Spell
	// fumes is how many stacks of Sulfur Fumes the blast being cast burns.
	fumes float64
	// passed says whether this cast has spread the burns already.
	passed bool

	// longer is how much Stoke has lengthened each burn since it was cast.
	longer map[stoked]time.Duration

	blasted    *core.Spell
	extraFlare *core.Spell
}

func (p *Pyromancer) registerIncineration() {
	if p.Has(infernusTalent) {
		p.infernal = p.NewPeriodic(p.Ability(infernus))
		p.infernal.Crits = p.Has(lightingTheFuse)
		p.infernal.Triggered()
	}
	if p.Has(scorchedTalent) {
		p.scorch = p.NewRolling(scorched, scorchedShare)
	}
	if p.Has(flow) {
		p.flowingFlare = p.BuffNamed("Pyroclastic Flow: Flare Bolt", flowFlare)
		p.flowing = p.BuffNamed("Pyroclastic Flow: Explode", flowSpenders)
	}
	if p.Has(meltingPoint) {
		p.melting = p.Debuffs(meltingDebuff, nil)
	}
	if p.Has(burnedTalent) {
		p.burning = p.Debuffs(burned, nil)
	}
	if p.Has(magmatic) {
		p.magma = p.Buff(magmaticBuff)
	}
	if p.Has(ragnaros) {
		p.shards = p.G.RegisterAura(core.Aura{
			Label: "Legacy of Ragnaros", ActionID: core.ActionID{SpellID: ragnarosBuff},
			Duration: p.Duration(ragnarosBuff), MaxStacks: ragnarosShards,
		})
	}
	if p.Has(destroyersLegacy) {
		p.blasted = p.Copy(destroyersHit)
	}
	if p.Has(sulfuron) {
		p.fumed = p.Debuffs(fumes, nil)
		a := p.Ability(sulfuronBlast)
		p.sulfur = p.Free(classkit.Strike{A: a, Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 { return p.fumes * a.Value(0) }})
	}
	p.longer = map[stoked]time.Duration{}
	p.OnReset(func() {
		p.passed = false
		clear(p.longer)
	})
}

// scorchedShare is the share of a spender's crit that Scorched deals again, and ragnarosShards how many Lava
// Shards Legacy of Ragnaros is for.
const (
	scorchedShare  = 0.30
	ragnarosShards = 3
)

// registerIgnite is Ignite, whose ticks make Heat.
func (p *Pyromancer) registerIgnite(a *coac.Ability) *core.Spell {
	p.ignited = p.NewPeriodic(a)
	p.ignited.Crits = p.Has(lightingTheFuse)
	p.ignited.Pace = p.sulfurPace
	return p.Afflict(p.ignited, classkit.Strike{Before: func(_ *core.Simulation, target *core.Unit) {
		delete(p.longer, stoked{p.ignited, target})
	}})
}

// sulfurPace is what Sulfuron Harbinger leaves of the time between the ticks of Blaze and Ignite, by an aura the
// talent brings (807147).
func (p *Pyromancer) sulfurPace() float64 {
	if p.Has(sulfuron) {
		return 1 + p.Value(sulfuronPace, 0)/100
	}
	return 1
}

// registerFiredUp is Fired Up!: the spells that take an Ember are instant and often give it back, and every spell
// crits more.
func (p *Pyromancer) registerFiredUp(a *coac.Ability) *core.Spell {
	p.fired = p.Gives(p.Buff(a.ID), spellCrit(a.Value(2)))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.fired.Activate(sim) })
}

// registerPillar is Pillar of Flame: both its effects' damage summed into one hit on the target, and the second's
// to everyone near it (ADR 0057).
func (p *Pyromancer) registerPillar(a *coac.Ability) *core.Spell {
	var under *core.Unit
	primary, around := p.Rolled(a, 0), p.Rolled(a, 1)
	s := classkit.Strike{
		A: a, Targets: func() int { return 0 },
		Before: func(_ *core.Simulation, target *core.Unit) { under = target },
		Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			if target == under {
				return primary(sim, spell, target) + around(sim, spell, target)
			}
			return around(sim, spell, target)
		},
	}
	p.erupter = p.Free(s)
	return p.Fire(s)
}

// registerPyroclasm is Pyroclasm: it takes the character's burns off the target, and burns it for twice their full
// damage and a little more, over 10 sec. A burn's full damage is a tick's times the ticks of all its time as it
// lasts now, its extensions in it, and a pool's what it held when it was last added to (FullDamage, since
// live-2026-12-19.2).
func (p *Pyromancer) registerPyroclasm(a *coac.Ability) *core.Spell {
	p.pyroclastic = p.NewRolling(pyroclasmBurn, 1)
	burn := p.Ability(pyroclasmBurn)
	p.pyroclastic.OnTick = func(sim *core.Simulation, target *core.Unit) { p.ticked(sim, burn, target, false) }
	if p.Has(lightingTheFuse) {
		// The burn crits with Lighting the Fuse, Pyromaniac's chance and Arsonist's damage in it
		// (ApplyContracts, IsAffectedBySpellMod, since live-2026-12-20).
		p.pyroclastic.Crit = func(sim *core.Simulation, spell *core.Spell, target *core.Unit) (float64, float64) {
			return spell.SpellCritChance(target) + p.moreCrit(sim, burn, target)/100, p.CritMultiplier(burn, target, spell.CritMultiplier)
		}
	}
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		total := 0.0
		for _, dot := range []*classkit.Periodic{p.blaze, p.ignited, p.infernal, p.erupting} {
			total += dot.Full(target)
			dot.End(sim, target)
		}
		for _, dot := range []*classkit.Rolling{p.scorch, p.pyroclastic} {
			total += dot.Full(target)
			dot.End(sim, target)
		}
		p.pyroclastic.Add(sim, target, pyroclasmTimes*total+float64(p.G.Level)*sim.Roll(pyroclasmLow, pyroclasmHigh))
	})
}

// Pyroclasm deals pyroclasmTimes the burns' full damage, and between pyroclasmLow and pyroclasmHigh for each of
// the character's levels.
const (
	pyroclasmTimes = 2
	pyroclasmLow   = 35
	pyroclasmHigh  = 37
)

// incinerated is what a cast brings an Incineration.
func (p *Pyromancer) incinerated(sim *core.Simulation, a *coac.Ability) {
	p.passed = false
	switch {
	case p.is(a, flareBolt):
		classkit.Stack(sim, p.flowingFlare)
	case p.is(a, explode, neltharion):
		classkit.Stack(sim, p.flowing)
	case p.is(a, pillar) && p.magma != nil:
		p.magma.Activate(sim)
	case p.is(a, pyroclasm):
		if p.shards != nil {
			p.shards.Activate(sim)
			p.shards.SetStacks(sim, ragnarosShards)
		}
	case p.is(a, lavaShard) && classkit.Up(p.shards):
		p.shards.RemoveStack(sim)
		classkit.Ready(sim, p.Casts[lavaShard])
	}
}

// detonate has a Flare Bolt, Explode or Flames of Neltharion burn the target's Sulfur Fumes: a blast for each
// stack, and a second more of Blaze.
func (p *Pyromancer) detonate(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 || p.fumed == nil {
		return
	}
	aura := p.fumed.Get(hit.Target)
	p.fumes = classkit.Stacks(aura)
	if p.fumes == 0 {
		return
	}
	aura.Deactivate(sim)
	p.proc(func() { p.sulfur.Cast(sim, hit.Target) })
	p.blaze.Extend(sim, hit.Target, time.Duration(p.Value(sulfuronBlast, 1))*time.Millisecond)
}

// passOn is Fiery Passion: while Fired Up!, a crit spreads the target's burns to one other enemy, once a cast. As
// the server's SpreadFieryPassion has it, that's an enemy with none of them first, then the one whose burn runs out
// soonest, and the next one along if none of the burns would take there.
func (p *Pyromancer) passOn(sim *core.Simulation, from *core.Unit) {
	if p.passed || !p.Has(fieryPassion) || !classkit.Up(p.fired) {
		return
	}
	p.passed = true
	var burns []*classkit.Periodic
	for _, dot := range []*classkit.Periodic{p.blaze, p.ignited, p.infernal} {
		if dot != nil && dot.Up(from) {
			burns = append(burns, dot)
		}
	}
	type need struct {
		carries bool
		least   time.Duration
	}
	others := p.Enemies(from, 0)[1:]
	needs := make(map[*core.Unit]need, len(others))
	for _, to := range others {
		n := need{least: time.Duration(math.MaxInt64)}
		for _, dot := range burns {
			left, _ := dot.Left(sim, to)
			n.carries = n.carries || dot.Up(to)
			n.least = min(n.least, left)
		}
		needs[to] = n
	}
	sort.SliceStable(others, func(i, j int) bool {
		a, b := needs[others[i]], needs[others[j]]
		return !a.carries && b.carries || a.carries == b.carries && a.least < b.least
	})
	for _, to := range others {
		went := false
		for _, dot := range burns {
			if dot.CopyTo(sim, from, to) {
				went = true
			}
		}
		if went {
			return
		}
	}
}

// blastAround is Destroyer's Legacy: a Lava Shard on an enemy with Blaze hits those near for half as much.
func (p *Pyromancer) blastAround(sim *core.Simulation, hit classkit.Blow) {
	if p.blasted == nil || !p.blaze.Up(hit.Target) {
		return
	}
	for _, other := range p.Enemies(hit.Target, 0)[1:] {
		classkit.CopyHit(sim, p.blasted, other, hit.Dealt*p.Value(destroyersLegacy, 0)/100)
	}
}

// sizzle is Sizzle: as Flamecasting runs out, a Flare Bolt on every enemy that burns.
func (p *Pyromancer) sizzle(sim *core.Simulation) {
	if !p.Has(sizzleTalent) || p.extraFlare == nil {
		return
	}
	for _, t := range p.G.Env.Encounter.TargetUnits {
		if p.burns(t) > 0 {
			p.extraFlare.Cast(sim, t)
		}
	}
}

// stoke is Stoke: a crit of Ignite or Infernus has it last longer, up to so much more since it was cast.
func (p *Pyromancer) stoke(sim *core.Simulation, dot *classkit.Periodic, target *core.Unit) {
	key := stoked{dot, target}
	if p.longer[key] < stokeMost {
		p.longer[key] += stokeTime
		dot.Extend(sim, target, stokeTime)
	}
}

// stoked is a debuff on a target, for how much Stoke has lengthened it.
type stoked struct {
	dot    *classkit.Periodic
	target *core.Unit
}

// stokeTime is what each crit adds with Stoke, and stokeMost all they can.
const (
	stokeTime = 3 * time.Second
	stokeMost = 12 * time.Second
)

// eruptionsTime is how long Flames of the Firelord has Eruption last.
func (p *Pyromancer) eruptionsTime() time.Duration {
	return time.Duration(p.Value(firelordTime, 0)) * time.Millisecond
}
