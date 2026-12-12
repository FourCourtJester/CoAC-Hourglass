package xoroth

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Defiance: Fire from the shield, and Hellfire Imps.
type defiance struct {
	tears     *classkit.Periodic
	rebukes   *core.Spell
	erupts    *core.Spell
	stokeFire *core.Spell
	knighted  core.AuraArray
	cursed    *classkit.Periodic
	behind    *core.Spell
}

func (p *Knight) registerDefiance() {
	if p.Has(bulwark) {
		p.tears = p.NewPeriodic(p.Ability(torn)).Triggered()
	}
	if p.Has(rebuke) {
		a := p.Ability(rebuked)
		p.rebukes = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: func() int { return a.MaxAffectedTargets }})
	}
	if p.Has(breath) {
		a := p.Ability(breathFire)
		p.erupts = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets }})
	}
	if p.Has(stoke) {
		p.stokeFire = p.Copy(stoked)
	}
	if p.Has(brimKnight) {
		more := 1 + p.Value(knightMark, 0)/100
		p.knighted = p.Debuffs(knightMark, func(target *core.Unit, aura *core.Aura) {
			scale := func(by float64) {
				for school := range target.PseudoStats.SchoolDamageTakenMultiplier {
					if stats.SchoolIndex(school) != stats.SchoolIndexPhysical {
						target.PseudoStats.SchoolDamageTakenMultiplier[school] *= by
					}
				}
			}
			aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { scale(more) })
			aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { scale(1 / more) })
		})
	}
}

// tear is Torn Flesh, from Shieldgore's hits and Meatsaw's.
func (p *Knight) tear(sim *core.Simulation, target *core.Unit) {
	if p.tears != nil {
		p.tears.Apply(sim, target)
	}
}

// registerShieldgore is Shieldgore in Infernal Strike's place, with the character's block value.
func (p *Knight) registerShieldgore(a *coac.Ability) *core.Spell {
	roll := p.Rolled(a, 1)
	config := p.hits(classkit.Strike{A: a, Targets: func() int { return 1 },
		Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			return roll(sim, spell, target) + p.Stat(stats.BlockValue)*p.G.PseudoStats.BlockValueMultiplier
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt <= 0 {
				return
			}
			p.tear(sim, hit.Target)
			if hit.Crit && p.erupts != nil {
				p.erupts.Cast(sim, hit.Target)
				p.gain(sim, 1)
			}
			p.infernal(sim, hit)
		}})
	return p.Fire(config)
}

// stokes is Stoke the Flames: a Skulltaker with six Demonfire deals some of it again as Fire.
func (p *Knight) stokes(sim *core.Simulation, hit classkit.Blow) {
	if p.stokeFire == nil || p.spent != mostFire {
		return
	}
	classkit.CopyHit(sim, p.stokeFire, hit.Target, hit.Dealt*p.Value(stoke, 0)/100)
	if p.Has(striker) {
		p.sooner(sim, sever, p.Cut(strikerCut, 0))
	}
}

// registerBellows is Hellfire Bellows in Flames of Xoroth's place, in front of the character and behind it. Each
// Demonfire takes 3 sec off its cooldown. The server gives it its Rage and its cooldown as it loads it.
func (p *Knight) registerBellows(a *coac.Ability) *core.Spell {
	config := classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets },
		When:   func(*core.Simulation, *core.Unit) bool { return p.G.CurrentRage() >= bellowsRage },
		Before: func(sim *core.Simulation, _ *core.Unit) { p.G.SpendRage(sim, bellowsRage, p.rage) },
		Done: func(sim *core.Simulation, _ *core.Unit) {
			if p.landed {
				p.sooner(sim, bellows, time.Duration(p.spent)*p.Cut(bellowsCut, 2))
			}
		}}
	spell := p.Fire(p.hits(config))
	spell.CD = core.Cooldown{Timer: p.G.NewTimer(), Duration: bellowsEvery}
	return spell
}

const (
	bellowsEvery = 15 * time.Second
	bellowsRage  = 20
)

// registerImplosion is Implosion: a blast, Rage, and a Hellfire Imp for each Demonfire and one more.
func (p *Knight) registerImplosion(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: func() int { return 0 },
		Done: func(sim *core.Simulation, target *core.Unit) {
			p.enrage(sim, a.Value(2))
			p.beckon(sim, target, 1+int(p.spent), classkit.Length(a))
		}}))
}

// registerImp is Call: Hellfire Imp, which gives Rage and Demonfire. The resource's rules give one of the two.
func (p *Knight) registerImp(a *coac.Ability) *core.Spell {
	if p.Has(impcaller) {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.beckon(sim, target, int(a.Value(0)), p.Duration(impSummon))
		p.enrage(sim, a.Value(2))
		p.gain(sim, 1)
	})
}

// registerCurse is Curse of Xoroth: Shadowflame over 15 sec.
func (p *Knight) registerCurse(a *coac.Ability) *core.Spell {
	p.cursed = p.NewPeriodic(a)
	return p.Afflict(p.cursed, classkit.Strike{})
}

// registerAbyssal is Call: Hellfire Abyssal: the blow as it lands, and an abyssal that fights on.
func (p *Knight) registerAbyssal(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: func() int { return 0 },
		Done: func(sim *core.Simulation, target *core.Unit) { p.crash(sim, target) }}))
}

// registerPresence is Legion's Presence: more damage, and stronger Firebolts from the imps.
func (p *Knight) registerPresence(a *coac.Ability) *core.Spell {
	p.present = p.Raised(p.Buff(presence), classkit.AllSchools, p.Value(presence, 0))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.present.Activate(sim) })
}
