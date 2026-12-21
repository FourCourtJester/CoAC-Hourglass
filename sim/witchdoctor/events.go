package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings (AscensionWitchDoctorEvents.cpp). The hits of the spells another triggers bring as
// much as those it casts, but for the copies, which deal a share of another hit.

// damageEvent is some damage of the character's: an ability's, or an auto attack's, which has none.
type damageEvent struct {
	a        *coac.Ability
	target   *core.Unit
	dealt    float64
	crit     bool
	periodic bool
}

func (p *WitchDoctor) registerEvents() {
	event := func(sim *core.Simulation, e damageEvent) {
		if e.dealt > 0 && !p.inProc {
			p.proc(func() { p.struck(sim, e) })
		}
	}
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Witch Doctor",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if swing || a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), p.tick || p.is(a, puppetHit)})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), true})
			}
		},
	}))
}

// ticking plays a blow that is a tick of damage over time.
func (p *WitchDoctor) ticking(do func()) {
	p.tick = true
	do()
	p.tick = false
}

// struck is what any damage of the character's brings.
func (p *WitchDoctor) struck(sim *core.Simulation, e damageEvent) {
	p.thread(sim, e.target, e.dealt, e.a != nil && !e.periodic)
	if id := p.Rank(loaSpirits2, loaSpirits1); id != 0 && p.Rolls(sim, id) {
		p.collect(sim)
	}
	if p.free != nil && p.Rolls(sim, mojoMadness) {
		p.Give(sim, p.free)
	}
	if e.crit {
		classkit.Stack(sim, p.marked)
		classkit.Stack(sim, p.burst)
	}
	if p.umbraling != nil && !p.is(e.a, umbral) && !e.periodic && (e.a == nil || e.a.DmgClass == coac.DmgClassRanged) &&
		sim.RandomFloat("Umbral Glaive") < umbralChance+p.critRating() {
		p.Give(sim, p.umbraling)
	}
	if e.periodic {
		p.ticked(sim, e)
	}
	if p.Has(malignant) && p.is(e.a, juju, hexfire) {
		p.spreadHex(sim, e.target)
	}
	// Hexfire Mass comes from Hex of Malice's hit as well as its ticks.
	if p.is(e.a, hex) && p.Has(mass) && sim.CurrentTime >= p.massed && p.Rolls(sim, mass) {
		p.massed = sim.CurrentTime + massEvery
		p.ward(sim, e.target, wardEvery, massTime, nil, nil)
	}
}

// umbralChance is the chance of Umbral Glaive from a ranged attack, before the character's crit rating.
const umbralChance = 0.10

// spreadHex puts the target's Hex of Malice on one more enemy.
func (p *WitchDoctor) spreadHex(sim *core.Simulation, target *core.Unit) {
	for _, enemy := range p.Enemies(target, 0)[1:] {
		if p.hexed.Up(target) && !p.hexed.Up(enemy) {
			p.hexed.CopyTo(sim, target, enemy)
			return
		}
	}
}

// massEvery is how often Hexfire Mass brings a ward at most.
const massEvery = 3 * time.Second

// ticked is what damage over time brings, a puppet's blows too.
func (p *WitchDoctor) ticked(sim *core.Simulation, e damageEvent) {
	if classkit.Up(p.voiced) {
		p.spirit.Cast(sim, e.target)
	}
	if p.Rolls(sim, berserking) {
		classkit.Stack(sim, p.frenzy)
	}
	if p.is(e.a, hex) {
		if p.Has(growing) {
			classkit.Stack(sim, p.grown.Get(e.target))
		}
		if p.Rolls(sim, traditional) {
			p.collect(sim)
		}
	}
	if p.is(e.a, hex, puppetHit) && p.Has(golems) {
		p.sooner(sim, golem, p.Cut(golemCut, 0))
	}
	if p.is(e.a, puppetHit) {
		p.overflowsOn(sim)
		if p.other != nil {
			if p.other.IsActive() {
				// More of them doesn't have it last any longer.
				p.other.AddStack(sim)
			} else {
				classkit.Stack(sim, p.other)
			}
		}
	}
}
