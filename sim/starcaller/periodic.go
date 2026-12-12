package starcaller

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Starcaller's damage over time spells tick at their own pace, which haste doesn't change, and a
// new cast doesn't start their period again (Aura::RefreshTimers): the tick that was coming keeps its
// time. So the sim's dot is only the spell's debuff, with its snapshot, and periodic deals the ticks.

// periodic is a spell's damage over time, its effect i.
type periodic struct {
	c     *Starcaller
	a     *coac.Ability
	i     int
	spell *core.Spell
	// The time between ticks and how long the debuff lasts, with the modifiers.
	every, long time.Duration
	// onTick is what a tick does besides its damage, nil for nothing.
	onTick func(*core.Simulation, *core.Unit)
	// The debuff's ticks on each target, by its index.
	on []ticks
}

// ticks is the next tick of a debuff on one target, nil when there's none to come, and when it ends.
type ticks struct {
	next *core.PendingAction
	ends time.Duration
}

func (c *Starcaller) newPeriodic(a *coac.Ability, i int) *periodic {
	p := &periodic{
		c: c, a: a, i: i,
		every: time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(i).Amplitude))) * time.Millisecond,
		long:  length(a),
		on:    make([]ticks, len(c.g.Env.AllUnits)),
	}
	c.periodics = append(c.periodics, p)
	return p
}

// dot is the sim's dot for the spell's config: the debuff, with a snapshot of the caster as it's
// applied (AuraEffect::CalculateAmount). Its own tick at the end deals nothing.
func (p *periodic) dot() core.DotConfig {
	// The spell's multiplier holds the DAMAGE modifiers; ticks take the DOT ones.
	mult := p.a.DamageMultiplier(true) / p.a.DamageMultiplier(false)
	return core.DotConfig{
		Aura:          core.Aura{Label: fmt.Sprintf("%s (%d)", p.a.SpellName, p.a.ID)},
		NumberOfTicks: 1,
		TickLength:    p.long,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			dot.SnapshotBaseDamage = p.c.amount(sim, dot.Spell, p.a, p.i) * mult
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(p.c.g.AttackTables[target.UnitIndex])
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
	p.spell.Dot(target).ApplyOrRefresh(sim)
	st.ends = sim.CurrentTime + p.long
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
		dot := p.spell.Dot(target)
		dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
		if p.onTick != nil {
			p.onTick(sim, target)
		}
	})
}

func (p *periodic) reset() {
	for i := range p.on {
		p.on[i] = ticks{}
	}
}

// damageOverTime is a triggered spell whose only effect is its ticks: a cast puts them up.
func (c *Starcaller) damageOverTime(id, i int) *periodic {
	a := c.ability(c.spells.Spell(id))
	p := c.newPeriodic(a, i)
	config := triggered(c.hitSpell(a, a))
	config.Dot = p.dot()
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		landed := result.Landed()
		spell.DealOutcome(sim, result)
		if landed {
			p.apply(sim, target)
		}
	}
	p.spell = c.g.RegisterSpell(config)
	return p
}
