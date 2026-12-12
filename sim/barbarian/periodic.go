package barbarian

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Barbarian's damage over time. A new cast doesn't start its period again (Aura::RefreshTimers): the
// tick that was coming keeps its time. So the sim's dot is only the spell's debuff, with its snapshot, and
// periodic deals the ticks.

// periodic is a spell's damage over time.
type periodic struct {
	b     *Barbarian
	a     *coac.Ability
	spell *core.Spell
	every time.Duration
	long  time.Duration
	// crits says whether the ticks can crit, with the character's ranged crit chance.
	crits bool
	// base is what a tick deals before modifiers.
	base func(sim *core.Simulation) float64
	// onTick is what the nth tick of a debuff does besides its damage, from 1; nil for nothing.
	onTick func(sim *core.Simulation, t *core.Unit, n int)
	// The debuff on each target, by its index.
	on []ticks
}

// ticks is a debuff on one target: its next tick, nil when there's none to come, when it ends and how many
// ticks it has had.
type ticks struct {
	next *core.PendingAction
	ends time.Duration
	n    int
}

// newPeriodic is effect i of the spell as damage over time, with ranged attack power's share of each tick.
func (b *Barbarian) newPeriodic(a *coac.Ability, i int, rap float64) *periodic {
	p := &periodic{
		b: b, a: a,
		every: time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(i).Amplitude))) * time.Millisecond,
		long:  length(a),
		base:  func(sim *core.Simulation) float64 { return a.Roll(sim, i) + rap*b.rap() },
		on:    make([]ticks, len(b.g.Env.AllUnits)),
	}
	b.periodics = append(b.periodics, p)
	return p
}

// debuff is the sim's dot for the spell's config: the debuff, with a snapshot of the caster as it's
// applied (AuraEffect::CalculateAmount). Its own tick at the end deals nothing.
func (p *periodic) debuff() core.DotConfig {
	// The spell's multiplier holds the DAMAGE modifiers; ticks take the DOT ones.
	mult := p.a.DamageMultiplier(true) / p.a.DamageMultiplier(false)
	return core.DotConfig{
		Aura:          core.Aura{Label: fmt.Sprintf("%s (%d)", p.a.SpellName, p.a.ID)},
		NumberOfTicks: 1,
		TickLength:    time.Hour,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			table := p.b.g.AttackTables[target.UnitIndex]
			dot.SnapshotBaseDamage = p.base(sim) * mult
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(table)
			if p.crits {
				dot.SnapshotCritChance = dot.Spell.PhysicalCritChance(table)
			}
		},
		OnTick: func(*core.Simulation, *core.Unit, *core.Dot) {},
	}
}

// up says whether the debuff is on the target. The nil periodic of a spell the character doesn't have
// never is.
func (p *periodic) up(target *core.Unit) bool {
	return p != nil && p.spell != nil && p.spell.Dot(target).IsActive()
}

// apply puts the debuff up, or up again: a new snapshot and its full duration.
func (p *periodic) apply(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	dot := p.spell.Dot(target)
	dot.ApplyOrRefresh(sim)
	st.ends, st.n = sim.CurrentTime+p.long, 0
	// Refreshing it tells the sim's clock when it ends, which the dot's own hour would hide.
	dot.Aura.Duration = p.long
	dot.Aura.Refresh(sim)
	if st.next == nil {
		p.schedule(sim, target)
	}
}

// schedule has the target's next tick come, if the debuff is still up then. A tick at its very end
// counts, as on the server.
func (p *periodic) schedule(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	st.next = scheduled(sim, p.every, func(sim *core.Simulation) {
		st.next = nil
		if sim.CurrentTime > st.ends {
			return
		}
		p.schedule(sim, target)
		p.deal(sim, target)
		st.n++
		if p.onTick != nil {
			p.onTick(sim, target, st.n)
		}
	})
}

// deal is a tick.
func (p *periodic) deal(sim *core.Simulation, target *core.Unit) {
	dot := p.spell.Dot(target)
	outcome := dot.OutcomeTick
	if p.crits {
		outcome = dot.OutcomeTickPhysicalCrit
	}
	dot.CalcAndDealPeriodicSnapshotDamage(sim, target, outcome)
}

func (p *periodic) reset() {
	for i := range p.on {
		p.on[i] = ticks{}
	}
}

// triggered registers the damage over time as a spell of its own, which another one puts up.
func (p *periodic) triggered() *periodic {
	config := triggered(p.b.hitSpell(p.a))
	config.Dot = p.debuff()
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) { p.apply(sim, target) }
	p.spell = p.b.g.RegisterSpell(config)
	return p
}

// lands rolls the hit of a ranged spell that only puts up its debuff.
func lands(sim *core.Simulation, target *core.Unit, spell *core.Spell) bool {
	result := spell.CalcOutcome(sim, target, spell.OutcomeRangedHit)
	landed := result.Landed()
	spell.DealOutcome(sim, result)
	return landed
}

// rolling is a debuff that deals a share of the hit that made it again, over its ticks: Headlopper,
// Spear Shards and Frostbite (Bleed in AscensionBarbarianEvents.cpp). A new one starts its ticks again,
// with what the last one had left shared among them.
type rolling struct {
	b     *Barbarian
	spell *core.Spell
	share float64
	count int
	every time.Duration
	// bleeds says whether it's a bleed, for the talents that ask.
	bleeds bool
	on     []rollingTicks
}

// rollingTicks is what one target's debuff still deals.
type rollingTicks struct {
	each float64
	left int
	next *core.PendingAction
}

// newRolling is the talent's debuff, the share of the hit it deals in all.
func (b *Barbarian) newRolling(id int, share float64, bleeds bool) *rolling {
	a := b.ability(id)
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	r := &rolling{
		b: b, spell: b.copySpell(id), share: share, every: every, bleeds: bleeds,
		count: int(length(a) / every), on: make([]rollingTicks, len(b.g.Env.AllUnits)),
	}
	b.rolling = append(b.rolling, r)
	return r
}

// add puts the debuff up for a hit of that much.
func (r *rolling) add(sim *core.Simulation, t *core.Unit, dealt float64) {
	if r == nil || dealt <= 0 {
		return
	}
	st := &r.on[t.UnitIndex]
	if st.next != nil {
		st.next.Cancel(sim)
	}
	st.each = (dealt*r.share + st.each*float64(st.left)) / float64(r.count)
	st.left = r.count
	r.schedule(sim, t, st)
}

func (r *rolling) schedule(sim *core.Simulation, t *core.Unit, st *rollingTicks) {
	st.next = scheduled(sim, r.every, func(sim *core.Simulation) {
		st.next = nil
		st.left--
		copyHit(sim, r.spell, t, st.each)
		if r.bleeds {
			r.b.bled(sim)
		}
		if st.left > 0 {
			r.schedule(sim, t, st)
		}
	})
}

// up says whether the debuff is on the target.
func (r *rolling) up(t *core.Unit) bool { return r != nil && r.on[t.UnitIndex].left > 0 }

func (r *rolling) reset() {
	for i := range r.on {
		r.on[i] = rollingTicks{}
	}
}
