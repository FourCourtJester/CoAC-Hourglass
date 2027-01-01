package reaper

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// What the character's damage brings (AscensionReaperTalentProcs.cpp and AscensionReaperSecondary.cpp). The hits that
// come from another hit bring no more.

// damageEvent is some damage of the character's: an ability's, or an auto attack's, which has none.
type damageEvent struct {
	a        *coac.Ability
	target   *core.Unit
	dealt    float64
	crit     bool
	periodic bool
	// offHand says whether an auto attack is the off hand's.
	offHand bool
}

// school is the mask of the damage's schools.
func (e damageEvent) school() int {
	if e.a == nil {
		return classkit.Physical
	}
	return e.a.SchoolMask
}

// melee says whether the damage is a melee attack's, a swing's or a spell's.
func (e damageEvent) melee() bool { return e.a == nil || e.a.DmgClass == coac.DmgClassMelee }

func (p *Reaper) registerEvents() {
	event := func(sim *core.Simulation, e damageEvent) {
		if e.dealt > 0 && !p.inProc {
			p.proc(func() { p.struck(sim, e) })
		}
	}
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Reaper",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if swing {
				a = nil
			}
			if swing || a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), p.is(a, rotting), spell.ProcMask.Matches(core.ProcMaskMeleeOHAuto)})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil {
				event(sim, damageEvent{a, result.Target, result.Damage, result.DidCrit(), true, false})
			}
		},
	}))
}

// struck is what any damage of the character's brings.
func (p *Reaper) struck(sim *core.Simulation, e damageEvent) {
	physical := e.school()&classkit.Physical != 0
	if physical {
		classkit.Stack(sim, p.thirst)
	}
	if e.periodic {
		// Ghostly Weapon has its share of Deathchaser's ticks too (reaper_ghostly_weapon_periodic).
		if p.is(e.a, deathchaser) {
			p.ghosting(sim, e.target, e.dealt)
		}
		return
	}
	p.rotting(sim, e)
	if physical && p.extinction != nil && sim.RandomFloat("Extinction") < extinctBase+extinctEach*float64(p.count()) {
		p.extinguish(sim)
	}
	if e.crit {
		if p.Has(redWake) {
			p.splits(sim, 1)
		}
		if classkit.Up(p.graved) {
			p.graves.Cast(sim, e.target)
		}
	}
	if p.Has(soulsight) && p.Rolls(sim, soulsight) {
		p.splits(sim, 1)
	}
	if !e.melee() {
		return
	}
	p.ghosting(sim, e.target, e.dealt)
	if p.calls != nil && !classkit.Above(sim, nearing) {
		p.calls.Cast(sim, e.target)
	}
	if e.a == nil {
		p.swung(sim, e)
	}
}

const (
	// What Backswing gives (706790): Runic Power, in tenths, for an auto attack, by its weapon, and more damage from a
	// Reap that starts below so much Runic Power.
	backswingTwoHand, backswingOneHand = 30, 10
	backswingBelow                     = 25
	backswingMore                      = 0.20
)

// swung is what an auto attack's damage brings.
func (p *Reaper) swung(sim *core.Simulation, e damageEvent) {
	if p.Has(backswing) {
		weapon := p.G.MainHand()
		if e.offHand {
			weapon = p.G.OffHand()
		}
		if weapon.HandType == proto.HandType_HandTypeTwoHand {
			p.empower(sim, backswingTwoHand)
		} else {
			p.empower(sim, backswingOneHand)
		}
	}
	if classkit.Up(p.slaughters) {
		resolved(sim, p.swingCopy, e.target, e.dealt*p.Value(slaughtering, 0)/100)
	}
	if p.unpaid != nil && p.G.HasOHWeapon() && p.Rolls(sim, p.Rank(soulforged2, soulforged1)) {
		p.Give(sim, p.unpaid)
	}
}
