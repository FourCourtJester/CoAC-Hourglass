package guardian

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's swings and the hits of its casts bring (AscensionGuardianEvents.cpp). The hits of the spells
// those bring in turn bring nothing.

func (p *Guardian) registerEvents() {
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Guardian",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			swing := spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit)
			if !swing && !p.ByHand(spell) {
				return
			}
			if swing {
				p.swung(sim, result.Target)
			}
			if result.Damage > 0 {
				p.struck(sim, spell, result.Target, swing, result.DidCrit(), result.Damage)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && result.DidCrit() {
				p.favors(sim, result.Target, false, true)
			}
		},
	}))
}

// swung is what an auto attack brings, whether it lands or not.
func (p *Guardian) swung(sim *core.Simulation, target *core.Unit) {
	if !p.extra {
		if p.Has(upperHand) && sim.Proc(upperHandChance, "Upper Hand") {
			p.swing(sim, target, upperHandSwings)
		}
		if p.Has(valorous) && sim.Proc(valorousChance, "Valorous Strikes") {
			p.swing(sim, target, 1)
		}
	}
	if p.Has(valiantEffort) && sim.Proc(p.Chance(valiantEffort), "Valiant Effort") {
		p.opening.Activate(sim)
	}
}

const (
	// upperHandChance is how often a swing brings upperHandSwings more with Upper Hand, and valorousChance one more
	// with Valorous Strikes.
	upperHandChance = 0.20
	upperHandSwings = 2
	valorousChance  = 0.20
)

// struck is what a swing that lands, or a hit of a spell the character cast, brings.
func (p *Guardian) struck(sim *core.Simulation, spell *core.Spell, target *core.Unit, swing, crit bool, dealt float64) {
	a := p.Data(spell)
	melee := swing || a != nil && a.DmgClass == coac.DmgClassMelee

	p.favors(sim, target, swing, crit)
	if melee {
		if p.Has(momentum) && p.Casts[chivalry] != nil {
			classkit.Sooner(sim, p.Casts[chivalry], p.Cut(momentumCut, 0))
		}
		if classkit.Up(p.rung) {
			classkit.Spend(sim, p.rung)
			classkit.CopyHit(sim, p.ring, target, p.Value(reverberating, 0)+float64(int(p.AP()*ringingPower)))
		}
		if crit && p.Has(wreck) && p.Casts[hammer] != nil && sim.Proc(p.Chance(wreck), "Wreck Formation") {
			classkit.Ready(sim, p.Casts[hammer])
		}
		if crit && !swing && p.knighted != nil {
			p.knighted.Activate(sim)
		}
	}
	if crit && p.Has(warbringers) && p.Casts[herosMarch] != nil {
		classkit.Sooner(sim, p.Casts[herosMarch], p.Cut(warbringersCut, 0))
	}
	if classkit.Up(p.presence) {
		p.holy.Cast(sim, target)
	}
	if !swing {
		p.resound(sim, spell, target, dealt)
	}
	if swing && classkit.Up(p.marching) {
		p.sound(sim, target, false)
	}
	p.beat(sim, target)
}

// resound is Echoes of War: the hits of the first cast after a Sound of War echo.
func (p *Guardian) resound(sim *core.Simulation, spell *core.Spell, target *core.Unit, dealt float64) {
	if p.echo == nil {
		return
	}
	if classkit.Up(p.echoing) {
		p.echoing.Deactivate(sim)
		p.echoed, p.echoedAt = spell, sim.CurrentTime
	}
	if p.echoed == spell && p.echoedAt == sim.CurrentTime && dealt > 0 {
		classkit.ResolvedHit(sim, p.echo, target, dealt*p.Value(echoUp, 0)/100)
		p.echoed = nil
	}
}
