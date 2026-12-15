package guardian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The class's own strikes.

// registerPulverize is Pulverize, which takes Peril off its target, or the Ballad of the Conqueror on the same
// button.
func (p *Guardian) registerPulverize(a *coac.Ability) *core.Spell {
	if p.Has(inspiringLeader) {
		return p.registerBallad(a, p.conquering())
	}
	base := p.Rolled(a, 0)
	if p.Has(footmansCall) {
		base = plus(base, func() float64 { return float64(int(footmansBase + p.blockValue()*footmansShare)) })
	}
	return p.Fire(classkit.Strike{A: a, Base: base, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.kingly(sim, hit)
		p.goring(sim, hit)
	}})
}

// Footman's Call adds so much damage to Pulverize, and this share of the character's block value.
const (
	footmansBase  = 15
	footmansShare = 0.3
)

// goring has a hit of Pulverize or the Ballad of the Conqueror take the target's Peril, for damage and a tenth of
// what's left of Glorious Arena's cooldown for each stack.
func (p *Guardian) goring(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 || !classkit.On(p.perilous, hit.Target) {
		return
	}
	debuff := p.perilous.Get(hit.Target)
	p.gored = classkit.Stacks(debuff)
	debuff.Deactivate(sim)
	p.gore.Cast(sim, hit.Target)
	if arena := p.Casts[glorious]; arena != nil {
		classkit.Sooner(sim, arena, time.Duration(float64(arena.CD.TimeToReady(sim))*min(1, p.gored/10)))
	}
}

// registerArena is Glorious Arena: Peril on the enemies near, every second. A raid boss can't be stunned, but five
// stacks still go.
func (p *Guardian) registerArena(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.Every(sim, time.Second, int(classkit.Length(a)/time.Second), false, func(sim *core.Simulation) {
			for _, t := range p.Enemies(target, 0) {
				debuff := p.perilous.Get(t)
				classkit.Stack(sim, debuff)
				if debuff.GetStacks() >= mostPeril {
					debuff.Deactivate(sim)
				}
			}
		})
	})
}

// registerRam is Ram, with the block value of the character's shield.
func (p *Guardian) registerRam(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: plus(p.Rolled(a, 0), p.blockValue), Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.kingly(sim, hit)
		if hit.Landed {
			classkit.Stack(sim, p.sundered.Get(hit.Target))
		}
		if hit.Crit && p.Has(valiantWarrior) && sim.Proc(p.Chance(valiantWarrior), "Valiant Warrior") {
			classkit.CopyHit(sim, p.again, hit.Target, hit.Dealt*p.Value(valiantWarrior, 0)/100)
		}
	}})
}

// registerSweep is Broad Sweep, or the Ballad of the Dragonslayer on the same button.
func (p *Guardian) registerSweep(a *coac.Ability) *core.Spell {
	if p.Has(inspiringLeader) {
		return p.registerBallad(a, p.slaying())
	}
	return p.Fire(classkit.Strike{
		A: a, Base: p.Weapon(a, false),
		Targets: func() int { return a.MaxAffectedTargets + int(classkit.Stacks(p.splitting)) },
		Before:  func(sim *core.Simulation, _ *core.Unit) { p.calculate(p.Casts[broadSweep]) },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			p.bleed(sim, hit)
			p.calculatedStrike(sim, hit)
		},
	})
}

// registerReprisal is Reprisal, once something has opened the target to it. It gives Energy. The server lets it be
// cast while the GCD runs (AscensionGlobalCooldown.h): it starts its own GCD then, but never shortens a longer one.
func (p *Guardian) registerReprisal(a *coac.Ability) *core.Spell {
	var gcd time.Duration
	spell := p.Fire(classkit.Strike{
		A: a, Base: p.Weapon(a, false),
		Before: func(sim *core.Simulation, _ *core.Unit) {
			if gcd > 0 {
				own := gcd
				if a.GCDHasted() {
					own = p.G.ApplyCastSpeed(own)
				}
				p.G.SetGCDTimer(sim, max(p.G.GCD.ReadyAt(), sim.CurrentTime+max(core.GCDMin, own)))
			}
			p.calculate(p.Casts[reprisal])
			p.answers.Use(sim)
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) { p.calculatedStrike(sim, hit) },
		Done: func(sim *core.Simulation, _ *core.Unit) {
			p.restore(sim, p.Value(reprisalEnergy, 0))
			p.opening.Deactivate(sim)
		},
	})
	spell.CD, p.answers.Spell = p.answers.Cooldown(p.Kit), spell
	gcd, spell.DefaultCast.GCD = spell.DefaultCast.GCD, 0
	return spell
}

// registerEntrance is Grand Entrance: the character lands on its target two seconds later, with all its weapon's
// weight and a bleed, which armor does nothing for.
func (p *Guardian) registerEntrance(a *coac.Ability) *core.Spell {
	h := p.Ability(landing)
	burst := p.Free(classkit.Strike{A: h, Base: p.Weapon(h, false), Targets: func() int { return 0 }})
	burst.Flags |= core.SpellFlagIgnoreResists
	after := p.NewPeriodic(h).Triggered()
	after.Spell.Flags |= core.SpellFlagIgnoreResists
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, classkit.Length(a), func(sim *core.Simulation) {
			burst.Cast(sim, target)
			for _, t := range p.Enemies(target, 0) {
				after.Apply(sim, t)
			}
		})
	})
}

// registerPress is Press the Attack: ten strikes in five seconds, each for 10 Energy, in which the character swings
// but casts nothing else.
func (p *Guardian) registerPress(a *coac.Ability) *core.Spell {
	h := p.Ability(pressHit)
	strike := p.Free(classkit.Strike{A: h, Base: p.Weapon(h, false), Targets: func() int { return h.MaxAffectedTargets }})
	config := p.Utility(a)
	config.Cast.DefaultCast.GCD = classkit.Length(a)
	const every, drain = 500 * time.Millisecond, 10
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) {
			strike.Cast(sim, target)
			p.G.SpendEnergy(sim, min(drain, p.G.CurrentEnergy()), p.energy)
		})
	}
	return p.Register(config, classkit.Strike{A: a})
}

func (p *Guardian) registerChivalry(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.valor.Activate(sim) })
}

// registerRaise is Raise Shield. With nothing attacking, it's for High Guard alone.
func (p *Guardian) registerRaise(a *coac.Ability) *core.Spell {
	if !p.Has(highGuard) {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.ready.Activate(sim) })
}

// registerCalling is Knight's Calling, for the Energy it gives at once and twice more.
func (p *Guardian) registerCalling(a *coac.Ability) *core.Spell {
	every := time.Duration(a.Effect(1).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) {
			p.restore(sim, p.Value(knightsCalling, 1)/100*p.G.MaxEnergy())
		})
	})
}

// The Reinforcements are enchants on the shield, one at a time, for an hour: the fight has time to cast one.

func (p *Guardian) reinforce(a *coac.Ability, aura *core.Aura) *core.Spell {
	aura.Duration = core.NeverExpires
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.enchant == nil }, func(sim *core.Simulation, _ *core.Unit) {
		p.enchant = aura
		aura.Activate(sim)
	})
}

func (p *Guardian) registerJagged(a *coac.Ability) *core.Spell {
	return p.reinforce(a, p.HarderWith(p.Buff(jagged), classkit.AllSchools, p.Value(jaggedCrits, 1)))
}

// registerWeighted is Weighted Reinforcement: more attack power, and slower swings.
func (p *Guardian) registerWeighted(a *coac.Ability) *core.Spell {
	const power, slower = 10, 10
	aura := p.Grows(p.Buff(weighted), stats.AttackPower, power)
	return p.reinforce(a, p.Hasted(aura, classkit.SpeedMelee, 100/(1+slower/100.0)-100))
}

// fill gives the aura all its stacks.
func fill(sim *core.Simulation, aura *core.Aura) {
	if aura != nil {
		aura.Activate(sim)
		aura.SetStacks(sim, aura.MaxStacks)
	}
}

// sword says whether the main hand holds a sword, which Centurion Strike swings three times more with.
func (p *Guardian) sword() bool { return p.wields(proto.WeaponType_WeaponTypeSword) }
