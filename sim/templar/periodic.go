package templar

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Templar's damage over time: Condemn and Blade of Faith. A new cast doesn't start its period again
// (Aura::RefreshTimers): the tick that was coming keeps its time. So the sim's dot is only the spell's
// debuff, with its snapshot, and periodic deals the ticks.

// periodic is a spell's damage over time.
type periodic struct {
	t     *Templar
	a     *coac.Ability
	spell *core.Spell
	long  time.Duration
	// crits says whether the ticks can crit, with the melee crit chance the character had as it was cast.
	crits bool
	// most is how many times it stacks, and base what a tick deals with one, before modifiers.
	most int
	base func(sim *core.Simulation, spell *core.Spell) float64
	// onTick is what a tick does besides its damage; nil for nothing.
	onTick func(sim *core.Simulation, target *core.Unit)
	// The debuff on each target, by its index.
	on []ticks
}

// ticks is a debuff on one target: its next tick, nil when there's none to come, the time between them,
// when it ends and how many times it's stacked.
type ticks struct {
	next   *core.PendingAction
	every  time.Duration
	ends   time.Duration
	stacks int
	// empowered is what Condemn has the spells that grant Oaths deal more, and itself (271 on its third
	// effect), as a share for all its stacks.
	empowered float64
}

// newPeriodic is the spell's first effect as damage over time, stacking up to most times.
func (t *Templar) newPeriodic(a *coac.Ability, most int) *periodic {
	p := &periodic{
		t: t, a: a, long: length(a), most: most, on: make([]ticks, len(t.g.Env.AllUnits)),
		base: func(sim *core.Simulation, spell *core.Spell) float64 { return a.Roll(sim, 0) + t.power(a, spell) },
	}
	t.periodics = append(t.periodics, p)
	return p
}

// dot is the sim's dot for the spell's config: the debuff, with a snapshot of the caster as it's applied
// (AuraEffect::CalculateAmount). Its own tick at the end deals nothing. mult is what the moment multiplies
// the snapshot by, and flat what it adds after every modifier; nil for nothing.
func (p *periodic) dot(mult, flat func() float64) core.DotConfig {
	// The spell's multiplier holds the DAMAGE modifiers; ticks take the DOT ones.
	dots := p.a.DamageMultiplier(true) / p.a.DamageMultiplier(false)
	debuff := core.Aura{Label: fmt.Sprintf("%s (%d)", p.a.SpellName, p.a.ID)}
	if p.most > 1 {
		debuff.MaxStacks = int32(p.most)
	}
	return core.DotConfig{
		Aura:          debuff,
		NumberOfTicks: 1,
		TickLength:    time.Hour,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			table := p.t.g.AttackTables[target.UnitIndex]
			attacker := dot.Spell.AttackerDamageMultiplier(table)
			base := p.base(sim, dot.Spell) * float64(p.on[target.UnitIndex].stacks) * dots
			if flat != nil {
				base += flat() / attacker
			}
			if mult != nil {
				base *= mult()
			}
			dot.SnapshotBaseDamage = base
			dot.SnapshotAttackerMultiplier = attacker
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

// stacks is how many times the debuff is stacked on the target.
func (p *periodic) stacks(target *core.Unit) int {
	if !p.up(target) {
		return 0
	}
	return p.on[target.UnitIndex].stacks
}

// apply puts the debuff up, or up again with one more stack: a new snapshot, its full duration and the
// pace Might of Aggramar has its ticks come at.
func (p *periodic) apply(sim *core.Simulation, target *core.Unit) {
	p.applyStacks(sim, target, min(p.stacks(target)+1, p.most))
}

func (p *periodic) applyStacks(sim *core.Simulation, target *core.Unit, stacks int) {
	st := &p.on[target.UnitIndex]
	st.stacks = stacks
	st.every = p.pace()
	dot := p.spell.Dot(target)
	dot.ApplyOrRefresh(sim)
	p.last(sim, target)
	if p.most > 1 {
		dot.SetStacks(sim, int32(stacks))
	}
	if st.next == nil {
		p.schedule(sim, target)
	}
}

// pace is the time between ticks, with what Might of Aggramar leaves of it.
func (p *periodic) pace() time.Duration {
	return time.Duration(float64(p.a.Effect(0).Amplitude)*p.t.tickPace()) * time.Millisecond
}

// renew is Blessing of Aggramar on the debuff: its full duration, a new snapshot and the pace of ticks now,
// while the tick that was coming keeps its time (Aura::RefreshTimers(false), RecalculateAmountOfEffects).
func (p *periodic) renew(sim *core.Simulation, target *core.Unit) {
	p.on[target.UnitIndex].every = p.pace()
	p.spell.Dot(target).TakeSnapshot(sim, false)
	p.last(sim, target)
}

// last gives the debuff its full duration again.
func (p *periodic) last(sim *core.Simulation, target *core.Unit) {
	dot := p.spell.Dot(target)
	p.on[target.UnitIndex].ends = sim.CurrentTime + p.long
	// Refreshing it tells the sim's clock when it ends, which the dot's own hour would hide.
	dot.Aura.Duration = p.long
	dot.Aura.Refresh(sim)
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
		if p.onTick != nil {
			p.onTick(sim, target)
		}
	})
}

// deal is a tick, with what the target's debuffs and the Oaths' crit damage make of it now.
func (p *periodic) deal(sim *core.Simulation, target *core.Unit) {
	dot, spell := p.spell.Dot(target), p.spell
	outcome := dot.OutcomeTick
	if p.crits {
		outcome = dot.OutcomeSnapshotCrit
	}
	snapshot, crits := dot.SnapshotAttackerMultiplier, spell.CritMultiplier
	dot.SnapshotAttackerMultiplier *= p.t.moreDamage(sim, p.a, target)
	spell.CritMultiplier = 1 + (crits-1)*(1+p.t.critDamage(spell.SpellSchool))
	dot.CalcAndDealPeriodicSnapshotDamage(sim, target, outcome)
	dot.SnapshotAttackerMultiplier, spell.CritMultiplier = snapshot, crits
}

func (p *periodic) reset() {
	for i := range p.on {
		p.on[i] = ticks{}
	}
}

// lands rolls the hit of a spell that only puts up its debuff.
func lands(sim *core.Simulation, target *core.Unit, spell *core.Spell) bool {
	result := spell.CalcOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
	landed := result.Landed()
	spell.DealOutcome(sim, result)
	return landed
}

// afflict registers the spell as one of the rotation's that puts up its debuff, on the enemies it jumps to
// with Oath: Holy Cleave too.
func (t *Templar) afflict(p *periodic, dot core.DotConfig) *core.Spell {
	config := t.hitSpell(p.a)
	config.Dot = dot
	config.ExtraCastCondition = t.gate(strike{a: p.a})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		oaths := t.chain.GetStacks()
		for _, u := range t.enemies(target, t.chained(p.a)) {
			if lands(sim, u, spell) {
				p.apply(sim, u)
				t.landed(sim, p.a)
			}
		}
		t.cast(sim, target, p.a, oaths)
	}
	p.spell = t.register(config, strike{a: p.a})
	return p.spell
}
