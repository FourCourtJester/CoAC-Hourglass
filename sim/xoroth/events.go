package xoroth

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings (AscensionXorothEvents.cpp). The hits of the spells another triggers bring as much
// as those it casts, but for the copies, which deal a share of another hit.

func (p *Knight) registerEvents() {
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Knight of Xoroth",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit)
			if result.Damage > 0 && (swing || a != nil) && !p.inProc {
				p.proc(func() { p.struck(sim, a, result.Target, swing, result.DidCrit()) })
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a := p.Data(spell)
			if a == nil || result.Damage <= 0 {
				return
			}
			if p.is(a, hellmaw) {
				p.burnt[result.Target] += result.Damage
			}
			if !p.inProc {
				p.proc(func() { p.ticked(sim, a, result.Target, result.DidCrit()) })
			}
		},
	}))
}

// any is what any damage brings, a tick's too.
func (p *Knight) any(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool) {
	if p.dreads != nil && p.Rolls(sim, dread) {
		classkit.Stack(sim, p.dreads)
		if classkit.Stacks(p.dreads) >= dreadStacks {
			p.dreads.Deactivate(sim)
			p.annihilates.Activate(sim)
		}
	}
	if crit && p.maddens != nil {
		p.maddens.Activate(sim)
	}
	if crit && p.conquered != nil && (a == nil || a.SchoolMask&classkit.Physical != 0) {
		p.conquered.Get(target).Activate(sim)
	}
	if a != nil && a.SchoolMask&classkit.Fire != 0 && p.knighted != nil {
		p.knighted.Get(target).Activate(sim)
	}
}

// struck is what a direct hit brings: one of an ability's, or a swing's, which has none.
func (p *Knight) struck(sim *core.Simulation, a *coac.Ability, target *core.Unit, swing, crit bool) {
	p.any(sim, a, target, crit)
	melee, physical := swing || a.DmgClass == coac.DmgClassMelee, swing || a.SchoolMask&classkit.Physical != 0
	if melee {
		p.blade(sim, target, crit)
		if physical && p.Has(bloodiedBlade) {
			p.bleed(sim)
		}
		if crit && p.Has(domination) {
			p.sooner(sim, burningBlade, p.Cut(dominated, 0))
		}
	}
	if crit && p.Has(hellstriker) && p.riding.IsActive() {
		classkit.Lengthen(sim, p.riding, p.time(strikerTime), p.riding.Duration)
	}
	if physical {
		classkit.Stack(sim, p.hells)
	}
}

// blade is Burning Blade's fire, for a melee attack it's there for. Only a crit uses one of its charges.
func (p *Knight) blade(sim *core.Simulation, target *core.Unit, crit bool) {
	if !classkit.Up(p.blading) || !crit {
		return
	}
	p.line.Cast(sim, target)
	if p.attacks--; p.attacks <= 0 {
		p.blading.Deactivate(sim)
	}
}

// ticked is what a tick of damage over time brings.
func (p *Knight) ticked(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool) {
	p.any(sim, a, target, crit)
	if p.Rolls(sim, omen) {
		p.gain(sim, 1)
	}
	if p.Has(curseFromHell) && sim.RandomFloat("A Curse from Hell") < p.Chance(curseFromHell)+curseEach*p.fires()/100 {
		p.sooner(sim, curse, p.Cut(curseCut, 0))
	}
}

// curseEach is what each Demonfire adds to the chance of A Curse from Hell, in percent.
const curseEach = 2
