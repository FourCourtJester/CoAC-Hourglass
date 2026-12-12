package witchhunter

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// knight is Dawn Blade, which every spec has, and Black Knight's own: Shadow Brand, a two-handed weapon, and what the
// Tonics turn Dawn Blade into.
type knight struct {
	brands  *classkit.Periodic
	grasps  *core.Spell
	storm   *core.Spell
	ruins   *classkit.Rolling
	witches *core.Aura
	// dawning is Dawn Knight, for the next Dawn Blade.
	dawning  *core.Aura
	surging  *core.Aura
	fevers   *classkit.Periodic
	fevered  core.AuraArray
	sealings *classkit.Periodic
}

// destroyTicks is how often Destroyer of Evil deals its share.
const destroyTicks = 3

func (p *WitchHunter) registerKnight() {
	if p.Has(brandTalent) || p.Has(destroyer) {
		p.brands = p.NewPeriodic(p.Ability(brand)).Triggered()
	}
	if p.Has(grasp) {
		h := p.Ability(graspHit)
		p.grasps = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0)})
	}
	if p.Has(shadowstorm) {
		h := p.Ability(stormHit)
		p.storm = p.Free(classkit.Strike{A: h, Targets: func() int { return h.MaxAffectedTargets },
			Base: func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
				return h.Value(0) - stormLess + p.Power(h, 0, false, spell)
			}})
	}
	if p.Has(destroyer) {
		p.ruins = p.NewRolling(destroyed, destroyTicks*p.Value(destroyer, 1)/100)
	}
	if p.Has(witchKnight) {
		p.witches = p.Hasted(p.Buff(witching), classkit.SpeedMelee, p.Value(witching, 1))
	}
	if p.Has(dawnKnight) {
		p.dawning = p.Buff(dawnReady)
	}
	if p.Has(raven) {
		p.turned = p.Buff(raven + ravenBuff)
		p.surging = p.Hasted(p.Buff(surgingBlade), classkit.SpeedAttacks, p.Value(surgingBlade, 1))
		p.fevers = p.NewPeriodic(p.Ability(fever)).Triggered()
		p.fevered = p.Debuffs(feverMark, nil)
	}
}

const (
	// stormLess is what the server takes off Shadowstorm's damage as it loads it.
	stormLess = 70
	// ravenBuff is how far Secret of Raven Hill's buff is from it.
	ravenBuff = 681499 - raven
)

// registerDawn is Dawn Blade, or the spell that a Tonic has its button be.
func (p *WitchHunter) registerDawn(a *coac.Ability) *core.Spell {
	button := p.Fire(classkit.Strike{A: a, Base: p.with(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 {
			p.questions.Add(sim, hit.Target, hit.Dealt)
			p.destroys(sim, hit)
		}
	}})
	if p.turned == nil {
		return button
	}
	others := p.ravenBlades()
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if id := p.turnedTo(); id != 0 {
			classkit.Becomes(sim, target, button, others[id])
			return
		}
		plain(sim, target, spell)
	}
	return button
}

// destroys is Destroyer of Evil, which copies more of Dawn Blade's damage and brands its target.
func (p *WitchHunter) destroys(sim *core.Simulation, hit classkit.Blow) {
	if p.ruins != nil && hit.Dealt > 0 {
		p.brands.Apply(sim, hit.Target)
		p.ruins.Add(sim, hit.Target, hit.Dealt)
	}
}

// ravenBlades are the spells Secret of Raven Hill has for Dawn Blade's button.
func (p *WitchHunter) ravenBlades() map[int]*core.Spell {
	surge, feverish, dark, vampire := p.Ability(surgingBlade), p.Ability(fever), p.Ability(peril), p.Ability(rage)
	return map[int]*core.Spell{
		surgingBlade: p.Turned(classkit.Strike{A: surge, Base: p.Weapon(surge, false), Targets: one, Each: p.destroys,
			Done: func(sim *core.Simulation, _ *core.Unit) { p.surging.Activate(sim) }}),
		fever: p.Turned(classkit.Strike{A: feverish, Targets: func() int { return feverish.MaxAffectedTargets },
			Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 { return 0 },
			Each: func(sim *core.Simulation, hit classkit.Blow) {
				if hit.Landed {
					p.fevers.Apply(sim, hit.Target)
					p.fevered.Get(hit.Target).Activate(sim)
				}
			}}),
		peril: p.Turned(classkit.Strike{A: dark, Base: p.Rolled(dark, 1), Targets: all, Each: p.destroys}),
		rage:  p.Turned(classkit.Strike{A: vampire, Base: p.Rolled(vampire, 0), Targets: func() int { return vampire.MaxAffectedTargets }, Each: p.destroys}),
	}
}

// registerNoctis is Noctis Blade: the weapon's damage, and as much more as the character has parry rating. With Night
// King it uses up Shadow Brand.
func (p *WitchHunter) registerNoctis(a *coac.Ability) *core.Spell {
	weapon := p.Weapon(a, false)
	low, high := a.Effect(0).Range()
	return p.Fire(classkit.Strike{A: a, Targets: one,
		Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			// The server doesn't have it grow with the character's level.
			own := float64(low) + float64(high-low)*sim.RandomFloat("Noctis Blade")
			return weapon(sim, spell, target) + own + p.Stat(stats.Parry)
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt > 0 && p.Has(nightKing) && p.brands != nil {
				p.brands.End(sim, hit.Target)
			}
		}})
}

// marchRage is the Rage of each of March of the Black King's waves, in tenths.
const marchRage = 50

// registerMarch is March of the Black King: a wave at once and every two seconds, with Rage for each.
func (p *WitchHunter) registerMarch(a *coac.Ability) *core.Spell {
	h := p.Ability(marchHit)
	base := p.Rolled(a, 0)
	share := a.DamageMultiplier(true) / h.DamageMultiplier(false)
	wave := p.Free(classkit.Strike{A: h, Targets: func() int { return h.MaxAffectedTargets },
		Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			return base(sim, spell, target) * share
		}})
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		times := int(classkit.Length(a) / every)
		classkit.Every(sim, every, times+1, true, func(sim *core.Simulation) { wave.Cast(sim, target) })
		classkit.Every(sim, every, times, false, func(sim *core.Simulation) { p.enrage(sim, marchRage) })
	})
}

// registerWitchblight is Witchblight, on ten enemies near.
func (p *WitchHunter) registerWitchblight(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets }})
}

// registerSeal is Knight's Seal, for its curse.
func (p *WitchHunter) registerSeal(a *coac.Ability) *core.Spell {
	p.sealings = p.NewPeriodic(p.Ability(sealCurse)).Triggered()
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) { p.sealings.Apply(sim, target) })
}

// registerChains is Chains of Darkness, whose pull a raid boss shrugs off.
func (p *WitchHunter) registerChains(a *coac.Ability) *core.Spell {
	h := p.Ability(chainsHit)
	drag := p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 1), Targets: func() int { return a.MaxAffectedTargets }})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) { drag.Cast(sim, target) })
}
