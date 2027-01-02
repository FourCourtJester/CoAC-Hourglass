package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Shadowhunting: a ranged weapon, Spirits for Spirit Eclipse, and Serpent Wards.
type hunter struct {
	// The buffs a cast uses up: Spirit Volley and Umbral Glaive in their buttons' places, Dambala's Lethality and A
	// Price To Pay.
	volleying, umbraling, lethal, paid *core.Aura

	marked    *core.Aura
	shadowed  *core.Aura
	lesser    *core.Aura
	madness   *core.Aura
	quickened *core.Aura

	again, explodes, eclipses, splash *core.Spell
	guiles                            *core.Spell
	// truly is what The True Spirit multiplies the Spirit Glaive or Spirit Eclipse being cast by.
	truly float64
	// spirited is how many Spirits Frenzied Spirits took.
	spirited float64
	// massed is when Hexfire Mass can next bring a ward.
	massed time.Duration
}

// wardenStats are the attributes Spirit Warden raises.
var wardenStats = [...]stats.Stat{stats.Spirit, stats.Agility}

func (p *WitchDoctor) registerHunter() {
	p.OnReset(func() { p.truly, p.spirited, p.massed = 1, 0, 0 })
	if p.Has(volleyTalent) || p.Has(gift) {
		p.volleying = p.Buff(volleyReady)
	}
	if p.Has(umbralTalent) {
		p.umbraling = p.Buff(umbralReady)
	}
	if p.Has(dambala) {
		p.lethal = p.Buff(dambalaReady)
	}
	if p.Has(priceToPay) {
		p.paid = p.Buff(priceReady)
	}
	if p.Has(kimbul) {
		p.marked = p.Gives(p.Raised(p.Buff(kimbulMark), classkit.AllSchools, p.Value(kimbulMark, 0)), classkit.CritChance(p.Value(kimbulMark, 1)))
	}
	if p.Has(residual) {
		p.lesser = p.Raised(p.Buff(residualForm), classkit.MagicSchools, p.Value(residualForm, 2))
	}
	if p.Has(gift) {
		p.quickened = p.Hasted(p.Buff(gift), classkit.SpeedAttacks, p.Value(gift, 0))
	}
	if p.Has(guile) {
		p.guiles = p.Copy(guileHit)
	}
}

// volleys says whether Reclamation's button is Spirit Volley: after a talent's luck, or while a Mimic Ward is there with
// Bwonsamdi's Gift.
func (p *WitchDoctor) volleys() bool {
	return classkit.Up(p.volleying) || classkit.Up(p.quickened)
}

// registerArrow is Malefic Arrow on Malefic Wrath's button: a shot that takes no time, with a cooldown of its own.
func (p *WitchDoctor) registerArrow(button *coac.Ability) *core.Spell {
	a := p.Ability(lastArrow)
	base := func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return a.Value(0) + p.Power(a, 0, false, spell) + p.Shot(sim, spell, target, false)*a.Value(2)/100
	}
	return p.Fire(p.echoed(classkit.Strike{A: a, Cast: button, CD: arrowEvery(a), Base: base, Targets: func() int { return 1 },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt > 0 && p.guiles != nil {
				classkit.Every(sim, time.Second, guileTimes, false, func(sim *core.Simulation) {
					classkit.CopyHit(sim, p.guiles, hit.Target, hit.Dealt*p.Value(guile, 1)/100)
				})
			}
		}}))
}

// arrowEvery is Malefic Arrow's cooldown, with its talent.
func arrowEvery(a *coac.Ability) time.Duration { return max(a.Cooldown(), a.CategoryCooldown()) }

const (
	// lastArrow is Malefic Arrow's rank at level 60. The server gives the rank of the Malefic Wrath it replaces.
	lastArrow = 570241
	// guileTimes is how often Serpent's Guile deals its share, a second apart.
	guileTimes = 4
)

// registerReclamation is Reclamation, or Spirit Volley in its place. Each collects a Spirit.
func (p *WitchDoctor) registerReclamation(a *coac.Ability) *core.Spell {
	base := p.Weapon(a, false)
	p.again = p.Free(classkit.Strike{A: a, Base: base, Targets: func() int { return 1 }})
	s := classkit.Strike{A: a, Base: base, Targets: func() int { return 1 }}
	if p.Has(shadowhunter) {
		s = p.echoed(s)
	}
	button := p.Fire(s)

	v := p.Ability(volley)
	// Spirit Volley strikes its target and as many others as the data says.
	shot := classkit.Strike{A: v, Base: p.Rolled(v, 0), Targets: func() int { return 1 + v.MaxAffectedTargets }}
	if p.Has(shadowhunter) {
		shot = p.echoed(shot)
	}
	p.turns(button, p.volleys, p.Turned(shot))
	return button
}

const (
	// echoEach is the chance for each Spirit that Reclamation comes again, huntEach that Malefic Arrow collects one more,
	// and volleyChance that either turns the next Reclamation into Spirit Volley.
	echoEach     = 0.05
	huntEach     = 0.15
	volleyChance = 0.30
)

// hunted is what Shadowhunting's talents bring for a cast, and the buffs it used up.
func (p *WitchDoctor) hunted(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, reclamation):
		p.collect(sim)
		if p.Has(echo) && sim.RandomFloat("Loa Spirits") < echoEach*p.had {
			p.apart(func() { p.again.Cast(sim, target) })
		}
	case p.is(a, volley):
		p.collect(sim)
		p.sooner(sim, glaive, p.Cut(volleyCut, 0))
		p.UseUp(sim, p.volleying)
	case p.is(a, arrow):
		if p.hunger != nil {
			p.hunger.Deactivate(sim)
		}
		if p.Has(hunting) && sim.RandomFloat("Spirit Hunting") < huntEach*p.had {
			p.collect(sim)
		}
	}
	if p.is(a, reclamation, arrow) && p.Has(volleyTalent) && sim.RandomFloat("Spirit Volley") < volleyChance {
		p.Give(sim, p.volleying)
	}
}

// tell sets what The True Spirit gives the Spirit Glaive or Spirit Eclipse being cast, and uses it up.
func (p *WitchDoctor) tell(sim *core.Simulation) {
	p.truly = 1 + p.Value(trueSpirits, 0)/100*classkit.Stacks(p.truth)
	p.UseUp(sim, p.truth)
}

// godslays is how long Spirit Glaive stays on its targets before Godslayer.
const godslays = 5 * time.Second

// registerGlaive is Spirit Glaive, through every enemy in its way, which Godslayer has burst after 5 sec.
func (p *WitchDoctor) registerGlaive(a *coac.Ability) *core.Spell {
	if p.Has(godslayer) {
		h := p.Ability(godslayHit)
		p.explodes = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 1 }})
	}
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return 0 },
		Before: func(sim *core.Simulation, _ *core.Unit) { p.tell(sim) },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed && p.explodes != nil {
				classkit.After(sim, godslays, func(sim *core.Simulation) { p.explodes.Cast(sim, hit.Target) })
			}
		},
		Done: func(sim *core.Simulation, _ *core.Unit) {
			p.truly = 1
			if p.UseUp(sim, p.paid) {
				p.sooner(sim, shadowstalker, p.Cut(priceCut, 0))
			}
		}})
}

// eclipseEvery is the time between the Spirits that Spirit Eclipse sends.
const eclipseEvery = 250 * time.Millisecond

// registerEclipse is Spirit Eclipse: a blow for each Spirit, which it doesn't take, and a blast on its target and
// others near.
func (p *WitchDoctor) registerEclipse(a *coac.Ability) *core.Spell {
	h, w := p.Ability(eclipseHit), p.Ability(eclipseWide)
	p.splash = p.Free(classkit.Strike{A: w, Base: p.Rolled(w, 0), Targets: func() int { return 1 }})
	p.eclipses = p.Free(classkit.Strike{A: h, Base: p.Rolled(a, 0), Targets: func() int { return 1 }, Each: func(sim *core.Simulation, hit classkit.Blow) {
		// The blast strikes the target and others near it: five at most.
		for _, enemy := range p.Enemies(hit.Target, w.MaxAffectedTargets) {
			p.splash.Cast(sim, enemy)
		}
	}})
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.about.IsActive() }, func(sim *core.Simulation, target *core.Unit) {
		p.tell(sim)
		truly := p.truly
		p.truly = 1
		classkit.Every(sim, eclipseEvery, int(p.had), false, func(sim *core.Simulation) {
			p.truly = truly
			p.eclipses.Cast(sim, target)
			p.truly = 1
		})
		if p.had == float64(p.about.MaxStacks) && p.paid != nil {
			classkit.Ready(sim, p.Casts[glaive])
			p.Give(sim, p.paid)
		}
		p.Give(sim, p.lethal)
	})
}

// umbralEnemies is how many enemies Umbral Glaive curses.
const umbralEnemies = 3

// registerUmbral is Umbral Glaive in Hex of Malice's place: a leech, and Hex of Malice for its whole time again.
func (p *WitchDoctor) registerUmbral() *core.Spell {
	if p.umbraling == nil {
		return nil
	}
	// Completion::OnLoadSpellCustomAttr removes Umbral's extra initial period.
	// Copy the spell data so the exported record isn't changed for other characters.
	a := *p.Ability(umbral)
	spell := *a.Spell
	spell.AttributesEx5 &^= coac.SpellAttr5StartPeriodicAtApply
	a.Spell = &spell
	// Register the leech first under its actual target spell ID, without an APL cast
	// action. The Hex button remains the only way to cast the replacement.
	leech := p.NewPeriodic(&a).Triggered()
	return p.Turned(classkit.Strike{A: &a, Targets: func() int { return umbralEnemies },
		Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 { return 0 },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if !hit.Landed {
				return
			}
			if p.hexed.Up(hit.Target) {
				p.hexed.Last(sim, hit.Target)
			}
			// The server's non-triggered, nonstacking aura refresh restarts its periodic
			// timer (Spell::DoAllEffectOnTarget, AuraEffect::CalculatePeriodic).
			// Resolve the hit once, then deal periodic leech ticks until it expires.
			leech.Restart(sim, hit.Target)
		},
		Done: func(sim *core.Simulation, _ *core.Unit) { p.UseUp(sim, p.umbraling) }})
}

// voljinShare is what Vol'jin's Blessing takes of what's left of Spirit Glaive's cooldown each second.
const voljinShare = 0.20

// registerAvatar is Shadow Avatar: haste, and what its talents give with it and after it.
func (p *WitchDoctor) registerAvatar(a *coac.Ability) *core.Spell {
	p.shadowed = p.Hasted(p.Buff(avatar), classkit.SpeedAll, p.Value(avatar, 1))
	if p.lesser != nil {
		p.shadowed.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			if sim.CurrentTime < sim.Duration {
				p.lesser.Activate(sim)
			}
		})
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.shadowed.Activate(sim)
		if p.Has(voljin) {
			classkit.Every(sim, time.Second, int(classkit.Length(a)/time.Second), false, func(sim *core.Simulation) {
				if spell := p.Casts[glaive]; spell != nil {
					classkit.Sooner(sim, spell, time.Duration(float64(classkit.CooldownLeft(sim, spell))*voljinShare))
				}
			})
		}
	})
}

const (
	// Frenzied Spirits lasts frenzyTime for each Spirit it takes, with frenzyRating crit rating and frenzyCrits percent
	// more crit damage for each.
	frenzyTime   = 4 * time.Second
	frenzyRating = 10
	frenzyCrits  = 5
)

// registerFrenzied is Frenzied Spirits, which takes the Spirits and collects one every second.
func (p *WitchDoctor) registerFrenzied(a *coac.Ability) *core.Spell {
	p.madness = p.GivesNow(p.Buff(frenzied), func() stats.Stats { return stats.Stats{stats.MeleeCrit: frenzyRating * p.spirited} })
	p.Harder(classkit.AllSchools, frenzyCrits, func() bool { return p.madness.IsActive() })
	p.harderEach()
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.about.IsActive() }, func(sim *core.Simulation, _ *core.Unit) {
		p.madness.Deactivate(sim)
		p.spirited = p.had
		p.about.Deactivate(sim)
		p.madness.Duration = time.Duration(p.spirited) * frenzyTime
		p.madness.Activate(sim)
		classkit.Every(sim, time.Second, int(p.madness.Duration/time.Second), false, func(sim *core.Simulation) { p.collect(sim) })
	})
}

// harderEach has Frenzied Spirits' crit damage count for each Spirit it took past the first.
func (p *WitchDoctor) harderEach() {
	for n := 2; n <= int(p.about.MaxStacks); n++ {
		n := float64(n)
		p.Harder(classkit.AllSchools, frenzyCrits, func() bool { return p.madness.IsActive() && p.spirited >= n })
	}
	p.madness.ApplyOnGain(func(*core.Aura, *core.Simulation) { p.Sharpen() })
	p.madness.ApplyOnExpire(func(*core.Aura, *core.Simulation) { p.Sharpen() })
}
