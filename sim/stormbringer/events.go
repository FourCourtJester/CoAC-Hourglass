package stormbringer

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings. A talent's spell_proc row says whose damage counts: most take only what the
// character casts itself, and a few any of it.

// damageEvent is some damage of one of the character's abilities.
type damageEvent struct {
	a      *coac.Ability
	target *core.Unit
	dealt  float64
	crit   bool
	// own says whether the character cast it itself, rather than another spell or a talent.
	own bool
}

func (p *Stormbringer) registerEvents() {
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Stormbringer",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil && result.Landed() && result.Damage > 0 {
				p.struck(sim, damageEvent{a: a, target: result.Target, dealt: result.Damage, crit: result.DidCrit(), own: p.ByHand(spell)})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil && result.Damage > 0 {
				p.ticked(sim, damageEvent{a: a, target: result.Target, dealt: result.Damage, crit: result.DidCrit(), own: p.ByHand(spell)})
			}
		},
	}))
}

// struck is what a direct hit brings.
func (p *Stormbringer) struck(sim *core.Simulation, e damageEvent) {
	p.comforts(sim)
	if classkit.Up(p.ascended) && sim.CurrentTime-p.ascendedAt >= ascendedEvery {
		p.ascendedAt = sim.CurrentTime
		p.gains(sim, tenStatic)
	}
	if p.is(e.a, electrocute) {
		p.sparkled(sim, classkit.Blow{Target: e.target, Dealt: e.dealt})
	}
	if !e.own {
		return
	}

	if p.is(e.a, electrocute) {
		// The second strike still has what Electrocutioner gives, which the cast then uses up.
		if p.Rolls(sim, strikesTwice) {
			p.electrocutes.Cast(sim, e.target)
		}
		classkit.Spend(sim, p.ready)
	}
	if p.ready != nil && p.staticRolls(sim, electrocutioner) {
		p.ready.Activate(sim)
		classkit.Ready(sim, p.Casts[electrocute])
	}
	if classkit.Up(p.caged) && p.Masks(lightningCage, 1, e.a) && once(sim, &p.cagedAt) {
		p.gains(sim, cageGain)
	}
	p.dealsBody(sim, e)
	if p.Rolls(sim, stormChaser) {
		classkit.Stack(sim, p.chasing)
	}
	if e.crit {
		p.critted(sim, e)
	} else if p.dark != nil {
		classkit.Stack(sim, p.dark)
	}
}

// critted is what a crit of the character's own brings.
func (p *Stormbringer) critted(sim *core.Simulation, e damageEvent) {
	if p.dark != nil {
		p.dark.Deactivate(sim)
	}
	if p.Has(criticalCircuit) && p.spends(e.a) && once(sim, &p.circuit) {
		p.refunds(sim, tenStatic)
	}
	if p.Has(eyeOfTheTornado) {
		p.refunds(sim, fiveStatic)
	}
	if classkit.Up(p.king) {
		p.fists.Cast(sim, e.target)
		classkit.Stack(sim, p.raging)
	}
	p.falls(sim)
}

// ticked is what damage over time brings.
func (p *Stormbringer) ticked(sim *core.Simulation, e damageEvent) {
	p.comforts(sim)
	if !e.own {
		return
	}
	p.dealsBody(sim, e)
	if e.crit {
		p.falls(sim)
	}
}

// dealsBody is Body of Lightning's hit.
func (p *Stormbringer) dealsBody(sim *core.Simulation, e damageEvent) {
	if p.body.IsActive() && sim.CurrentTime-p.bodyAt >= bodyEvery {
		p.bodyAt = sim.CurrentTime
		p.bodyHits.Cast(sim, e.target)
	}
}

// falls is Waterfall: time off every cooldown of the class's spells.
func (p *Stormbringer) falls(sim *core.Simulation) {
	if !p.Rolls(sim, waterfall) {
		return
	}
	for id, spell := range p.Casts {
		// Charges come back by themselves.
		if id != gale && id != updraft {
			classkit.Sooner(sim, spell, p.Cut(waterfalls, 0))
		}
	}
}
