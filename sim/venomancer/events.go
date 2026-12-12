package venomancer

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings (AscensionVenomancerEvents.cpp). The hits that come from another hit bring no more,
// and the copies, which deal a share of one, never do.

// damageEvent is some damage of the character's: an ability's, or an auto attack's, which has none.
type damageEvent struct {
	a        *coac.Ability
	target   *core.Unit
	dealt    float64
	crit     bool
	periodic bool
}

// school is the mask of the damage's schools.
func (e damageEvent) school() int {
	if e.a == nil {
		return classkit.Physical
	}
	return e.a.SchoolMask
}

func (p *Venomancer) registerEvents() {
	event := func(sim *core.Simulation, e damageEvent) {
		if e.dealt > 0 && !p.inProc {
			p.proc(func() { p.struck(sim, e) })
		}
	}
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Venomancer",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if swing {
				a = nil
			}
			if swing || a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), p.is(a, mycelialRing)})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), true})
			}
		},
	}))
}

// struck is what any damage of the character's brings.
func (p *Venomancer) struck(sim *core.Simulation, e damageEvent) {
	if p.free != nil && p.Rolls(sim, tome) {
		p.Give(sim, p.free)
	}
	if p.curses != nil {
		curse := p.curses.Get(e.target)
		if curse.IsActive() && !e.periodic && p.is(e.a, fang, bite, kiss, claw) {
			classkit.CopyHit(sim, p.copied, e.target, e.dealt*curseShare)
		}
		if p.Rolls(sim, avatar) {
			curse.Activate(sim)
		}
	}
	if p.jets != nil && p.Rolls(sim, weapons) {
		p.jets.Cast(sim, e.target)
	}
	if e.periodic {
		p.festered(sim, e)
	}
	p.decayed(sim, e)
	p.stalked(sim, e)
	p.beetled(sim, e)
}

// curseShare is the share of a hit that Curse of Shadra deals again.
const curseShare = 0.25
