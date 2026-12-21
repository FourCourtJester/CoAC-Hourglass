package tinker

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings (AscensionTinkerEvents.cpp). The hits that come from another hit bring no more,
// but for the gun's augmentation, which goes off by itself.

// damageEvent is some damage of the character's: an ability's, or an Auto Shot's, which has none.
type damageEvent struct {
	a        *coac.Ability
	target   *core.Unit
	dealt    float64
	crit     bool
	periodic bool
}

// fire says whether the damage is Fire damage.
func (e damageEvent) fire() bool { return e.a != nil && e.a.SchoolMask&classkit.Fire != 0 }

func (p *Tinker) registerEvents() {
	event := func(sim *core.Simulation, e damageEvent) {
		if e.dealt > 0 && !p.inProc {
			p.proc(func() { p.struck(sim, e) })
		}
	}
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Tinker",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if swing {
				a = nil
			}
			if swing || a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), false})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a := p.Data(spell)
			switch {
			case a == nil:
			case a.ID != grenade:
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), true})
			case result.Damage > 0:
				// The turret's embers are its own Fire, which rolls for Sparked and Ready! (DeviceEvent).
				p.sparkle(sim)
			}
		},
	}))
}

// struck is what any damage of the character's brings.
func (p *Tinker) struck(sim *core.Simulation, e damageEvent) {
	if e.fire() {
		p.sparkle(sim)
		if e.crit && p.Has(rocketPack) {
			classkit.Sooner(sim, p.Casts[rockadier], p.Cut(rocketPackCut, 0))
		}
	}
	if p.is(e.a, explosiveHit, tracer) && p.Has(warCrimes) && p.Rolls(sim, warCrimes) {
		p.burns(sim, e.target)
	}
	if classkit.Up(p.starting) {
		p.gather(sim, engineScrap)
	}
	if e.periodic {
		p.flares(sim, e)
		return
	}
	if !p.is(e.a, piercingHit, aetherHit, explosiveHit) {
		p.attacks(sim)
	}
	if e.fire() {
		p.burns(sim, e.target)
	}
	if e.crit && e.a != nil {
		if p.Has(expert) {
			p.restores(sim, p.Value(energizedMana, 0))
		}
		if p.Has(engineering) && p.marks != nil && p.marks.Up(e.target) {
			p.mark(sim, e.target)
		}
	}
	p.mechanized(sim, e)
	if isShot(e.a) || p.is(e.a, gear) {
		p.augmented(sim, e.target)
	}
}

// flares is what a tick of Living Flame brings: Blazewrought Titan, at its last stack.
func (p *Tinker) flares(sim *core.Simulation, e damageEvent) {
	if p.titans == nil || !p.is(e.a, livingFlame) || !classkit.Up(p.worn) {
		return
	}
	classkit.Stack(sim, p.titans)
	if p.titans.GetStacks() >= p.titans.MaxStacks {
		p.titanicUp.Activate(sim)
	}
}

// mechanized is what Mechanics' talents make of a direct hit.
func (p *Tinker) mechanized(sim *core.Simulation, e damageEvent) {
	shot, toss := p.is(e.a, scrapShot, gatlingHit), p.is(e.a, dynamite, gear)
	ranged := isShot(e.a) || p.is(e.a, gear)
	if ranged {
		if p.loads != nil && p.Has(engineer) && p.Rolls(sim, engineer) {
			p.loads.Give(sim)
		}
		if e.a != nil && p.Has(guardianTalent) && p.Rolls(sim, guardianTalent) {
			p.guard(sim)
		}
		if e.crit && !p.is(e.a, gear) && p.Has(cogmaster) && p.Rolls(sim, cogmaster) {
			p.gather(sim, engineScrap)
		}
	}
	if shot && p.grinds != nil && p.loads != nil && p.Rolls(sim, gearGrind) {
		p.loads.Give(sim)
		p.grinds.Activate(sim)
	}
	if e.a != nil && classkit.Up(p.titanicUp) {
		for _, enemy := range p.Enemies(e.target, sunderReach) {
			classkit.CopyHit(sim, p.infusions, enemy, e.dealt*p.Value(titanic, 1)/100)
			classkit.Stack(sim, p.sunders.Get(enemy))
		}
	}
	if toss && p.arcs != nil {
		p.arcs.Get(e.target).Activate(sim)
	}
	if p.living != nil && classkit.Up(p.worn) && (shot || toss) {
		p.living.Apply(sim, e.target)
	}
}
