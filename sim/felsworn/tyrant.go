package felsworn

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Tyrant: the tank, with a two-hander in each hand and Carve. What follows a dodge or a hit taken isn't here, as
// nothing attacks the character.
type tyrant struct {
	carved    *core.Aura
	condition *core.Aura
	hatred    *core.Aura
	whipped   *core.Aura

	exposing core.AuraArray
	doom     core.AuraArray

	spill     *core.Spell
	leech     *core.Spell
	siphon    *core.Spell
	scar      *core.Spell
	explosion *core.Spell
	extraCut  *core.Spell
}

func (p *Felsworn) registerTyrant() {
	if p.Has(hellfireCarver) {
		p.carved = p.BuffNamed("Hellfire Carver", carvedBuff)
	}
	if p.Has(conditioning) {
		p.condition = p.flowing(p.Buff(conditioned), p.Value(conditioned, 0))
	}
	if p.Has(expose) {
		more := p.Value(exposed, 1) * core.CritRatingPerCritChance
		p.exposing = p.Debuffs(exposed, func(t *core.Unit, aura *core.Aura) {
			aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusCritRatingTaken += more })
			aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusCritRatingTaken -= more })
		})
		p.exposeSwings()
	}
	if p.Has(felspill) {
		a := p.Ability(spilled)
		p.spill = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets },
			Each: func(sim *core.Simulation, hit classkit.Blow) {
				if hit.Dealt > 0 && p.exposing != nil {
					p.exposing.Get(hit.Target).Activate(sim)
				}
			}})
	}
	if p.Has(straight) {
		p.leech = p.Copy(straightHit)
	}
	if p.Has(doomscarring) {
		a := p.Ability(doomscar)
		p.doom = p.weakened(doomscar)
		p.scar = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 1), Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed {
				p.doom.Get(hit.Target).Activate(sim)
			}
		}})
	}
	if p.Has(pureHatred) {
		a := p.Ability(explosion)
		p.explosion = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return 0 }})
	}
}

// exposeSwings has the swings deal more to an exposed enemy, as the class's spells do (moreDamage).
func (p *Felsworn) exposeSwings() {
	for _, swing := range []*core.SpellConfig{p.G.AutoAttacks.MHConfig(), p.G.AutoAttacks.OHConfig()} {
		play := swing.ApplyEffects
		if play == nil {
			continue
		}
		swing.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if !classkit.On(p.exposing, target) {
				play(sim, target, spell)
				return
			}
			was := spell.DamageMultiplier
			spell.DamageMultiplier *= 1 + p.Value(exposed, 0)/100
			play(sim, target, spell)
			spell.DamageMultiplier = was
		}
	}
}

// explode is Pure Hatred: two Fel Explosions after a Sunder.
func (p *Felsworn) explode(sim *core.Simulation, target *core.Unit) {
	if p.explosion != nil {
		classkit.Every(sim, 2*time.Second, 2, false, func(sim *core.Simulation) { p.explosion.Cast(sim, target) })
	}
}

// registerCarve is Carve: 2.5 sec without a swing or another cast, then both weapons on every enemy in front, split
// among them (coac.TargetSplit), its percent of their damage rounded.
func (p *Felsworn) registerCarve(a *coac.Ability) *core.Spell {
	h := p.Ability(carveHit)
	split := 1.0
	pct := func() float64 {
		return math.Round((carveBase + carveSteps*(carvePerStep+carvePerLevel*float64(p.G.Level))) * split)
	}
	reach := func() int { return 0 }
	main := p.Free(classkit.Strike{A: h, Base: p.main1(h, pct, nil), Targets: reach})
	off := p.Free(classkit.Strike{A: h, Base: p.offPct(h, pct, nil), Targets: reach})

	config := p.Utility(a)
	config.Cast.DefaultCast.GCD = classkit.Length(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		p.begin(a)
		crit := p.spenderCrit
		p.G.AutoAttacks.StopMeleeUntil(sim, sim.CurrentTime+classkit.Length(a), false)
		classkit.After(sim, classkit.Length(a), func(sim *core.Simulation) {
			p.spenderCrit = crit
			split = coac.TargetSplit(len(p.Enemies(target, 0)))
			main.Cast(sim, target)
			if p.G.HasOHWeapon() {
				off.Cast(sim, target)
			}
			if p.Has(rituals) {
				p.gain(sim, 1)
			}
			if p.carved != nil {
				p.grant(sim, p.carved)
			}
		})
		p.AfterCast(sim, target, a)
	}
	return p.Register(config, classkit.Strike{A: a})
}

const (
	// A whole Carve deals carveBase percent of each weapon's damage, and for each of carveSteps steps carvePerStep
	// more, and carvePerLevel for each of the character's levels.
	carveBase     = 20
	carveSteps    = 10
	carvePerStep  = 15
	carvePerLevel = 0.265306
	// carvedBuff is the buff on the next Fel Fireball.
	carvedBuff = 807424
)

// registerFelrend is Felrend, both weapons on every enemy near.
func (p *Felsworn) registerFelrend(a *coac.Ability) *core.Spell {
	offHit := p.Ability(felrendOff)
	off := p.Free(classkit.Strike{A: offHit, Base: p.off1(offHit, func() float64 { return a.Value(1) }),
		Targets: func() int { return a.MaxAffectedTargets }})
	return p.Fire(classkit.Strike{A: a, Base: p.main1(a, nil, func() float64 { return a.Value(0) }), Before: p.begins(a),
		Done: func(sim *core.Simulation, target *core.Unit) {
			if p.G.HasOHWeapon() {
				off.Cast(sim, target)
			}
		}})
}

// registerWill is Demonic Will, for its Felfury.
func (p *Felsworn) registerWill(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(*core.Simulation, *core.Unit) {})
}

// registerHatred is Burning Hatred: six Felfury, and half of melee damage again for 15 sec.
func (p *Felsworn) registerHatred(a *coac.Ability) *core.Spell {
	p.hatred = p.Buff(a.ID)
	p.siphon = p.Copy(hatredHit)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.hatred.Activate(sim)
		p.gain(sim, mostFury)
	})
}

// registerGaze is Tyrant's Gaze, on a weak target and those near it, worth a Felfury.
func (p *Felsworn) registerGaze(a *coac.Ability) *core.Spell {
	landed := false
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0),
		Before: func(*core.Simulation, *core.Unit) { p.begin(a); landed = false },
		Each:   func(_ *core.Simulation, hit classkit.Blow) { landed = landed || hit.Dealt > 0 },
		Done: func(sim *core.Simulation, _ *core.Unit) {
			if landed {
				p.gain(sim, 1)
			}
		}})
}

// registerWhipcrack is Infernal Whipcrack, for its haste.
func (p *Felsworn) registerWhipcrack(a *coac.Ability) *core.Spell {
	p.whipped = p.Hasted(p.Buff(a.ID), classkit.SpeedAll, a.Value(1))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.whipped.Activate(sim) })
}
