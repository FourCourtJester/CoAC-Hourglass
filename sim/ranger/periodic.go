package ranger

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Ranger's damage over time. A spell's duration can depend on the Advantage spent on it, its pace on
// ranged haste as it's cast, and talents extend what's already ticking. A new cast doesn't start its
// period again (Aura::RefreshTimers): the tick that was coming keeps its time. So the sim's dot is only
// the spell's debuff, with its snapshot, and periodic deals the ticks.

// periodic is a spell's damage over time.
type periodic struct {
	r     *Ranger
	a     *coac.Ability
	i     int
	spell *core.Spell
	// What the ticks are to the talents that ask: a bleed, a poison.
	bleeds, poisons bool
	// atOnce has the first tick come as it's applied (SPELL_ATTR5_EXTRA_INITIAL_PERIOD).
	atOnce bool
	// crits says whether the ticks can crit, with the character's ranged or melee crit chance.
	crits bool
	// The time between ticks, how long it lasts now and what a tick deals before modifiers.
	every func() time.Duration
	long  func() time.Duration
	base  func(sim *core.Simulation, spell *core.Spell) float64
	// onTick is what a tick does besides its damage, nil for nothing.
	onTick func(*core.Simulation, *core.Unit)
	// The debuff on each target, by its index.
	on []ticks
}

// ticks is a debuff on one target: its next tick, nil when there's none to come, its pace, when it ends
// and its stacks.
type ticks struct {
	next   *core.PendingAction
	every  time.Duration
	ends   time.Duration
	stacks float64
}

// newPeriodic is effect i of the spell as damage over time, with the data's period, duration and
// coefficient.
func (r *Ranger) newPeriodic(a *coac.Ability, i int) *periodic {
	every := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(i).Amplitude))) * time.Millisecond
	long := length(a)
	p := &periodic{
		r: r, a: a, i: i,
		atOnce: a.AttributesEx5&coac.SpellAttr5StartPeriodicAtApply != 0,
		every:  func() time.Duration { return every },
		long:   func() time.Duration { return long },
		on:     make([]ticks, len(r.g.Env.AllUnits)),
	}
	_, ap := a.Coefficients(i, true)
	p.base = func(sim *core.Simulation, _ *core.Spell) float64 { return a.Roll(sim, i) + ap*r.powerOf(a) }
	r.periodics = append(r.periodics, p)
	return p
}

// powerOf is the attack power a spell's coefficient is of: ranged for a spell of the ranged class, and
// for those the server gives it (ranger_secondary_contracts::OnLoadSpellCustomAttr).
func (r *Ranger) powerOf(a *coac.Ability) float64 {
	switch a.ID {
	case enchantedFlare, queldoreiPoison, poisonArrow, barbedBleed:
		return r.rap()
	}
	if a.DmgClass == coac.DmgClassRanged {
		return r.rap()
	}
	return r.ap()
}

// debuff is the sim's dot for the spell's config: the debuff, with a snapshot of the caster as it's
// applied (AuraEffect::CalculateAmount). Its own tick at the end deals nothing.
func (p *periodic) debuff() core.DotConfig {
	// The spell's multiplier holds the DAMAGE modifiers; ticks take the DOT ones.
	mult := p.a.DamageMultiplier(true) / p.a.DamageMultiplier(false)
	changed := func(aura *core.Aura, _ *core.Simulation) { p.r.stateChanged(aura.Unit) }
	return core.DotConfig{
		Aura:          core.Aura{Label: fmt.Sprintf("%s (%d)", p.a.SpellName, p.a.ID), OnGain: changed, OnExpire: changed},
		NumberOfTicks: 1,
		TickLength:    time.Hour,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			st := &p.on[target.UnitIndex]
			dot.SnapshotBaseDamage = p.base(sim, dot.Spell) * mult * max(1, st.stacks)
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(p.r.g.AttackTables[target.UnitIndex])
			if p.crits {
				dot.SnapshotCritChance = dot.Spell.PhysicalCritChance(p.r.g.AttackTables[target.UnitIndex])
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

// apply puts the debuff up, or up again: a new snapshot, a new stack for one that stacks, its full
// duration, and its pace as of now.
func (p *periodic) apply(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	dot := p.spell.Dot(target)
	if !dot.IsActive() {
		st.stacks = 0
	}
	if most := float64(p.a.StackAmount); most > 1 {
		st.stacks = min(most, st.stacks+1)
	}
	dot.ApplyOrRefresh(sim)
	st.every = p.every()
	p.endAt(sim, target, sim.CurrentTime+p.long())
	if p.atOnce {
		p.deal(sim, target)
	}
	if st.next == nil {
		p.schedule(sim, target)
	}
}

// endAt has the debuff end then. Refreshing it tells the sim's clock, which would miss an end that's
// sooner than the one it knew.
func (p *periodic) endAt(sim *core.Simulation, target *core.Unit, at time.Duration) {
	p.on[target.UnitIndex].ends = at
	aura := p.spell.Dot(target).Aura
	aura.Duration = at - sim.CurrentTime
	aura.Refresh(sim)
}

// extend has the debuff last longer, if it's up.
func (p *periodic) extend(sim *core.Simulation, target *core.Unit, by time.Duration) {
	if p.up(target) {
		p.endAt(sim, target, p.on[target.UnitIndex].ends+by)
	}
}

// schedule has the target's next tick come, if the debuff is still up then. A tick at its very end
// counts, as on the server.
func (p *periodic) schedule(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	st.next = scheduled(sim, st.every, func(sim *core.Simulation) {
		st.next = nil
		if sim.CurrentTime > st.ends {
			return
		}
		p.schedule(sim, target)
		p.deal(sim, target)
	})
}

// deal is a tick.
func (p *periodic) deal(sim *core.Simulation, target *core.Unit) {
	dot := p.spell.Dot(target)
	outcome := dot.OutcomeTick
	if p.crits {
		outcome = dot.OutcomeTickPhysicalCrit
	}
	mult := p.r.bountied(target, p.a)
	if p.bleeds {
		mult *= p.r.bleedTaken(target)
	}
	dot.SnapshotAttackerMultiplier *= mult
	result := dot.CalcSnapshotDamage(sim, target, outcome)
	dot.SnapshotAttackerMultiplier /= mult
	p.spell.DealPeriodicDamage(sim, result)
	if p.onTick != nil {
		p.onTick(sim, target)
	}
}

func (p *periodic) reset() {
	for i := range p.on {
		p.on[i] = ticks{}
	}
}

// triggered registers the damage over time as a spell of its own, which a cast puts up.
func (p *periodic) triggered() *periodic {
	config := triggered(p.r.hitSpell(p.a))
	config.Dot = p.debuff()
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if p.r.lands(sim, target, spell, p.a) {
			p.apply(sim, target)
		}
	}
	p.spell = p.r.g.RegisterSpell(config)
	return p
}

// lands rolls the hit of a spell that only puts up its debuff.
func (r *Ranger) lands(sim *core.Simulation, target *core.Unit, spell *core.Spell, a *coac.Ability) bool {
	outcome := spell.OutcomeMagicHit
	switch a.DmgClass {
	case coac.DmgClassMelee:
		outcome = spell.OutcomeMeleeSpecialHit
	case coac.DmgClassRanged:
		outcome = spell.OutcomeRangedHit
	}
	result := spell.CalcOutcome(sim, target, outcome)
	landed := result.Landed()
	spell.DealOutcome(sim, result)
	return landed
}
