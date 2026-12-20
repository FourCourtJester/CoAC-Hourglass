package witchhunter

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings (AscensionWitchHunterEvents.cpp). The hits that come from another hit bring no more.

// damageEvent is some damage of the character's: an ability's, or an auto attack's, which has none.
type damageEvent struct {
	a        *coac.Ability
	mask     core.ProcMask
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

func (p *WitchHunter) registerEvents() {
	event := func(sim *core.Simulation, e damageEvent) {
		if e.dealt > 0 && !p.inProc {
			p.proc(func() { p.struck(sim, e) })
		}
	}
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Witch Hunter",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if swing {
				a = nil
			}
			if swing || a != nil {
				event(sim, damageEvent{a, spell.ProcMask, result.Target, result.Damage, result.DidCrit(), false})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil {
				event(sim, damageEvent{a, 0, result.Target, result.Damage, result.DidCrit(), true})
			}
		},
	}))
}

const (
	// brimEvery is how often Brimming Hatred can come, and slingEvery Slinging Bolts.
	brimEvery  = 3 * time.Second
	slingEvery = 5 * time.Second
)

// struck is what any damage of the character's brings.
func (p *WitchHunter) struck(sim *core.Simulation, e damageEvent) {
	if e.crit && p.Has(brimming) && sim.CurrentTime >= p.brims {
		p.brims = sim.CurrentTime + brimEvery
		p.restore(sim, p.Value(brimmed, 0))
		p.enrage(sim, p.Value(brimmed, 1))
	}
	if e.school()&classkit.Shadow != 0 && p.worry != nil && p.Rolls(sim, anguish) {
		p.Give(sim, p.worry)
		if spell := p.Casts[flock]; spell != nil {
			classkit.Ready(sim, spell)
		}
	}
	if e.school()&classkit.Fire != 0 {
		p.kindle(sim)
	}
	if e.school()&classkit.Physical != 0 {
		classkit.Stack(sim, p.dusks)
		p.cycles(sim)
	}
	if e.periodic {
		return
	}
	if !p.is(e.a, torchlight) {
		p.lightsUp(sim, e.target)
	}
	if e.crit {
		if p.smells != nil {
			p.smells.Activate(sim)
		}
		if p.Has(foresight) && e.school()&classkit.Physical != 0 {
			p.replenish(sim)
		}
	}
	switch {
	case e.a != nil:
		p.used(sim, e)
	case e.mask.Matches(core.ProcMaskMelee):
		p.swung(sim, e)
	}
	if (e.a == nil && e.mask.Matches(core.ProcMaskRanged)) || (e.a != nil && e.a.DmgClass == coac.DmgClassRanged) {
		p.fired(sim, e)
	}
}

// used is what a spell's direct damage brings.
func (p *WitchHunter) used(sim *core.Simulation, e damageEvent) {
	if p.smites != nil && p.Rolls(sim, slayerDark) {
		p.smites.Cast(sim, e.target)
	}
	if e.crit && p.Casts[quickdraw] != nil {
		p.drawn.Activate(sim)
	}
	if p.Has(brandTalent) {
		p.brands.Apply(sim, e.target)
	}
	if p.witches != nil && !p.witched {
		p.witched = true
		classkit.Stack(sim, p.witches)
		for _, id := range tonicIDs {
			if p.Casts[id] != nil {
				p.sooner(sim, id, time.Second)
			}
		}
	}
}

// fired is what a ranged attack's damage brings, Auto Shot's too.
func (p *WitchHunter) fired(sim *core.Simulation, e damageEvent) {
	if p.extra != nil && p.Rolls(sim, boltslinger) {
		p.extra.Cast(sim, e.target)
		p.enrage(sim, p.Value(boltRage, 0))
	}
	if p.slung != nil && sim.CurrentTime >= p.slings && p.Rolls(sim, slinging) {
		p.slings = sim.CurrentTime + slingEvery
		p.Give(sim, p.slung)
	}
	if spell := p.Casts[call]; spell != nil && p.Rolls(sim, expulsion) {
		classkit.Ready(sim, spell)
	}
	if e.a != nil {
		if e.crit && p.Has(strafing) && p.torments != nil {
			p.strafe(sim, e.target)
		}
		return
	}
	// Auto Shot's damage gives Rage, as a swing's does but with no weapon speed in it (Unit::DealDamage).
	p.enrage(sim, 10*core.SwingRageMod(e.dealt, 0, false, e.crit, p.G.RageFromDamageDealt()))
	if p.Has(deadeye) {
		p.enrage(sim, p.quickened.Roll(sim, 0))
	}
	if classkit.Up(p.ragedSelf) {
		p.self.Cast(sim, e.target)
	}
	if e.crit && p.defended != nil {
		p.defended.Activate(sim)
	}
}

// swung is what a melee auto attack's damage brings.
func (p *WitchHunter) swung(sim *core.Simulation, e damageEvent) {
	off := e.mask.Matches(core.ProcMaskMeleeOH)
	p.sinning(sim, e.target, e.dealt)
	if p.pures != nil {
		marks := p.pures
		if off {
			marks = p.wickeds
		}
		classkit.Stack(sim, marks.Get(e.target))
	}
	if off && p.flurry != nil && p.Rolls(sim, p.Rank(brushHits()...)) {
		times := int(p.Value(brushOf[p.Rank(brushHits()...)], 0))
		for i := 0; i < times; i++ {
			p.flurry.Cast(sim, e.target)
		}
		p.replenish(sim)
	}
	if p.grasps != nil && !p.G.HasOHWeapon() && p.Rolls(sim, grasp) {
		p.grasps.Cast(sim, e.target)
	}
	if p.dawning != nil && p.Rolls(sim, dawnKnight) {
		p.Give(sim, p.dawning)
	}
}

// strafe puts the target's Tormentor on one more enemy.
func (p *WitchHunter) strafe(sim *core.Simulation, target *core.Unit) {
	for _, enemy := range p.Enemies(target, 0)[1:] {
		if p.torments.Up(target) && !p.torments.Up(enemy) {
			p.torments.CopyTo(sim, target, enemy)
			return
		}
	}
}
