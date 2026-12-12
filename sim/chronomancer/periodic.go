package chronomancer

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Chronomancer's damage over time spells tick by rules of their own (chronomancer_hasted_periods
// in AscensionChronomancerSecondary.cpp): haste shortens Timerend's and Melt Reality's period but not
// their duration, and Decomposition's period shrinks as it runs. So the sim's dot is only the spell's
// debuff, with its snapshot, and periodic deals the ticks.

// periodic is a spell's damage over time.
type periodic struct {
	c     *Chronomancer
	a     *coac.Ability
	spell *core.Spell
	// The time between ticks, with the modifiers (Crown of Power's), before haste.
	period time.Duration
	// length is how long the debuff lasts when it's applied now.
	length func() time.Duration
	// start is the wait until the first tick after the debuff is applied, or applied again while it's
	// running.
	start func(st *ticks, now time.Duration, running bool) time.Duration
	// next is the wait until the tick after one at now.
	next func(st *ticks, now time.Duration) time.Duration
	// The debuff's ticks on each target, by its index.
	on []ticks
}

// ticks is where a debuff is on one target.
type ticks struct {
	// The next tick, nil when there's none to come, and when it's due.
	action *core.PendingAction
	due    time.Duration
	// When the debuff was put up and when it ends.
	began, ends time.Duration
	// The time between ticks now; for Decomposition the first one, and how much each takes off it.
	period, first, step time.Duration
}

// newPeriodic is effect 0 of the spell as damage over time. The caller gives it start and next.
func (c *Chronomancer) newPeriodic(a *coac.Ability) *periodic {
	long := length(a)
	p := &periodic{
		c: c, a: a,
		period: time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(0).Amplitude))) * time.Millisecond,
		length: func() time.Duration { return long },
		on:     make([]ticks, len(c.g.Env.AllUnits)),
	}
	c.periodics = append(c.periodics, p)
	return p
}

// dot is the sim's dot for the spell's config: the debuff, with a snapshot of the caster as it's
// applied (AuraEffect::CalculateAmount), times more on top. Its own tick at the end deals nothing.
func (p *periodic) dot(more func() float64) core.DotConfig {
	// The spell's multiplier holds the DAMAGE modifiers; ticks take the DOT ones.
	mult := p.a.DamageMultiplier(true) / p.a.DamageMultiplier(false)
	return core.DotConfig{
		Aura:          core.Aura{Label: fmt.Sprintf("%s (%d)", p.a.SpellName, p.a.ID)},
		NumberOfTicks: 1,
		TickLength:    p.length(),
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			dot.SnapshotBaseDamage = p.a.Damage(sim, dot.Spell, 0, true) * mult
			if more != nil {
				dot.SnapshotBaseDamage *= more()
			}
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(p.c.g.AttackTables[target.UnitIndex])
			dot.SnapshotCritChance = dot.Spell.SpellCritChance(target)
		},
		OnTick: func(*core.Simulation, *core.Unit, *core.Dot) {},
	}
}

// apply puts the debuff up, or up again: a new snapshot and its full duration.
func (p *periodic) apply(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	dot := p.spell.Dot(target)
	running := dot.IsActive()
	dot.TickLength = p.length()
	dot.ApplyOrRefresh(sim)
	st.began, st.ends = sim.CurrentTime, sim.CurrentTime+dot.TickLength
	p.schedule(sim, target, sim.CurrentTime+p.start(st, sim.CurrentTime, running))
}

// schedule has the target's next tick at at, if the debuff is still up then. A tick at its very end
// counts, as on the server.
func (p *periodic) schedule(sim *core.Simulation, target *core.Unit, at time.Duration) {
	st := &p.on[target.UnitIndex]
	if st.action != nil {
		st.action.Cancel(sim)
		st.action = nil
	}
	st.due = at
	if at > st.ends {
		return
	}
	st.action = core.StartDelayedAction(sim, core.DelayedActionOptions{
		DoAt: at, Priority: core.ActionPriorityDOT, OnAction: func(sim *core.Simulation) { p.tick(sim, target) },
	})
}

func (p *periodic) tick(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	st.action = nil
	p.schedule(sim, target, sim.CurrentTime+p.next(st, sim.CurrentTime))

	dot := p.spell.Dot(target)
	outcome := dot.OutcomeTick
	if p.c.periodicCrits(p.a.Spell) {
		outcome = dot.OutcomeSnapshotCrit
	}
	p.c.dealPeriodic(sim, p.spell, target, func() *core.SpellResult { return dot.CalcSnapshotDamage(sim, target, outcome) })
}

func (p *periodic) reset() {
	for i := range p.on {
		p.on[i] = ticks{}
	}
}

// hasted is d at the caster's cast speed, in whole milliseconds as the server counts.
func (c *Chronomancer) hasted(d time.Duration) time.Duration {
	return max(time.Millisecond, c.g.ApplyCastSpeed(d).Truncate(time.Millisecond))
}

// steady has the spell tick at one pace, hasted as it's applied, whatever its duration: Timerend and
// Melt Reality. Applied again, the tick that was coming keeps its time unless the new pace is faster.
func (p *periodic) steady() {
	p.start = func(st *ticks, now time.Duration, running bool) time.Duration {
		st.period = p.c.hasted(p.period)
		if running && st.action != nil {
			return min(st.due-now, st.period)
		}
		return st.period
	}
	p.next = func(st *ticks, _ time.Duration) time.Duration { return st.period }
}

// accelerating has the spell tick faster as it runs: Decomposition. Its period falls by an equal step
// at each tick of its first half, holds for a quarter, then is a third of the first.
func (p *periodic) accelerating() {
	p.start = func(st *ticks, _ time.Duration, _ bool) time.Duration {
		st.first = p.c.hasted(p.period)
		steps := max(1, (p.length()+st.first/2)/st.first)
		st.step = max(time.Millisecond, (st.first / steps).Truncate(time.Millisecond))
		st.period = st.first
		return st.first
	}
	p.next = func(st *ticks, now time.Duration) time.Duration {
		elapsed, long := now-st.began, st.ends-st.began
		switch {
		case elapsed*4 >= long*3:
			st.period = (st.first / 3).Truncate(time.Millisecond)
		case elapsed*2 < long:
			st.period = max(time.Millisecond, st.period-st.step)
		}
		return st.period
	}
}

// bursting has the spell tick at once and then at its pace: Unmake. Haste changes neither the pace
// nor the duration unless hastened says so (Gift of the Timeways), and then it shortens both. Applied
// again, its ticks go on as they were.
func (p *periodic) bursting(hastened func() bool) {
	long := p.length()
	at := func(d time.Duration) time.Duration {
		if hastened() {
			return p.c.hasted(d)
		}
		return d
	}
	p.length = func() time.Duration { return at(long) }
	p.start = func(st *ticks, now time.Duration, running bool) time.Duration {
		st.period = at(p.period)
		if running {
			return max(0, st.due-now)
		}
		return 0
	}
	p.next = func(st *ticks, _ time.Duration) time.Duration { return st.period }
}
