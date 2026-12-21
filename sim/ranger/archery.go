package ranger

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Archery: the bow. Quick Shot builds Advantage for Serrated Shot, Skullpiercer, Precision Shot and
// Incendiary Shot (AscensionRangerArchery.cpp).
type archery struct {
	skirmish    *core.Aura
	silent      *core.Aura
	corrosive   *core.Spell
	superb      *core.ResourceMetrics
	headshots   *core.Aura
	masterful   *core.Aura
	enchanted   *core.Aura
	piercedHit  *core.Spell
	blast       *core.Spell
	burning     *core.Aura
	huntMarks   core.AuraArray
	hawkeyeShot *core.Spell
	swift       core.AuraArray
}

// pierce is Pierced on one target: what its ticks deal, and how many are left.
type pierce struct {
	amount float64
	left   int
	next   *core.PendingAction
}

// Pierced bleeds for 35% of the crit that made it, over two ticks 2 sec apart (PIERCED_LINGERING_PCT),
// besides the talent's share at once.
const (
	piercedLinger = 0.35
	piercedTicks  = 2
	piercedEvery  = 2 * time.Second
)

func (r *Ranger) registerArchery() {
	n := len(r.g.Env.AllUnits)
	r.piercing = make([]pierce, n)
	if r.has(skirmish) {
		r.skirmish = r.statBuff("Skirmish", skirmish, critChance(r.value(skirmish, 1)))
	}
	if r.has(silentButDeadly) {
		r.silent = r.buff("Silent, But Deadly", silentBuff)
	}
	if r.has(superbShot) {
		r.superb = r.g.NewEnergyMetrics(core.ActionID{SpellID: superbFocus})
	}
	if r.has(corrosiveTalent) {
		a := r.ability(corrosiveShot)
		r.corrosive = r.free(shot{
			a: a,
			base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
				return r.bow(sim, spell, t) * a.Value(0) / 100
			},
			mult: func(_ *core.Simulation, t *core.Unit) float64 {
				// It's of the family Quills' Advantage is for, so it gets that too.
				mult := 1 + advantageDamage[quills]*r.spent()/100
				if r.poisoned(t) {
					mult *= 1 + r.value(corrosiveTalent, 0)/100
				}
				return mult
			},
		})
	}
	if r.has(headshotsOnly) {
		r.headshots = r.buff("Headshots Only", headshotsBuff)
	}
	if r.has(masterfulArchery) {
		r.masterful = r.buff("Masterful Archery", masterfulBuff)
	}
	if r.has(elvenEnchantments) {
		r.enchanted = r.buff("Elven Enchantments", elvenBuff)
	}
	if r.has(pierced) {
		r.piercedHit = r.copySpell(piercedBleed)
	}
	if r.has(incendiaryShot) {
		r.blast = r.copySpell(incendiaryBlast)
		r.burning = r.g.RegisterAura(core.Aura{
			Label: "Incendiary Arrows", ActionID: core.ActionID{SpellID: incendiaryArrows},
			Duration: r.duration(incendiaryArrows), MaxStacks: incendiaryCharges,
		})
	}
	if r.has(whereItHurts) {
		r.whereItHurts = r.targetAuras("Strike Where It Hurts", whereItHurtsDebuff, nil)
	}
	if r.has(swiftshot) {
		mult := 1 + r.value(swiftshotDebuff, 0)/100
		r.swift = r.targetAuras("Swiftshot", swiftshotDebuff, func(t *core.Unit, aura *core.Aura) {
			taken := &t.PseudoStats.SchoolDamageTakenMultiplier
			aura.OnGain = func(*core.Aura, *core.Simulation) { taken[stats.SchoolIndexPhysical] *= mult }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { taken[stats.SchoolIndexPhysical] /= mult }
		})
	}
	if r.has(hawkeye) {
		r.registerHawkeye()
	}
}

func (r *Ranger) resetArchery() {
	for i := range r.piercing {
		r.piercing[i] = pierce{}
	}
}

// incendiaryCharges is how many spells an Incendiary Shot has splash (INCENDIARY_ARROWS_CHARGES).
const incendiaryCharges = 3

// archeryHit is what a hit of a spell the character cast brings for Archery.
func (r *Ranger) archeryHit(sim *core.Simulation, a *coac.Ability, t *core.Unit, crit bool, dealt float64) {
	first := r.spells.FirstRank(a.ID)
	if crit && first == quickShot && r.has(archeryMaster) {
		r.gainAdvantage(sim, 1)
	}
	if up(r.burning) && spends(a) && first != incendiaryShot && dealt > 0 {
		drop(sim, r.burning)
		for _, near := range r.enemies(t, r.spells.Spell(incendiaryBlast).MaxAffectedTargets) {
			copyHit(sim, r.blast, near, dealt*r.value(incendiaryArrows, 0)/100)
		}
	}
}

// autoShot is what a hit of Auto Shot brings.
func (r *Ranger) autoShot(sim *core.Simulation, t *core.Unit) {
	if r.superb != nil {
		r.gainFocus(sim, r.value(superbFocus, 0), r.superb)
	}
	if r.has(aQuickDemise) && sim.Proc(r.chance(aQuickDemise), "A Quick Demise") {
		r.serrated.extend(sim, t, 2*time.Second)
	}
	if r.corrosive != nil && sim.Proc(r.chance(corrosiveTalent), "Corrosive Shot") {
		r.corrosive.Cast(sim, t)
	}
}

// headshot is Headshots Only: a tick of Serrated Shot or Toxic Dart raises the next Precision Shot.
func (r *Ranger) headshot(sim *core.Simulation) {
	if r.headshots != nil {
		stack(sim, r.headshots)
	}
}

// enchant is Elven Enchantments: the Searing and Poison Quivers' damage readies Incendiary Shot.
func (r *Ranger) enchant(sim *core.Simulation) {
	if r.enchanted != nil {
		stack(sim, r.enchanted)
	}
}

// pierce is Pierced: a crit of Skullpiercer or Precision Shot bleeds for a share of it at once and more
// over 4 sec. A new one takes the last one's place. Both are shares of the crit as dealt, which no debuff
// raises again (AscensionInheritsResolvedAmount, live-2026-12-20).
func (r *Ranger) pierce(sim *core.Simulation, t *core.Unit, dealt float64) {
	if r.piercedHit == nil {
		return
	}
	p := &r.piercing[t.UnitIndex]
	if p.next != nil {
		p.next.Cancel(sim)
	}
	copyHit(sim, r.piercedHit, t, dealt*r.value(pierced, 0)/100)
	p.amount, p.left = dealt*piercedLinger/piercedTicks, piercedTicks
	r.stateChanged(t)
	r.schedulePierce(sim, t, p)
}

func (r *Ranger) schedulePierce(sim *core.Simulation, t *core.Unit, p *pierce) {
	p.next = scheduled(sim, piercedEvery, func(sim *core.Simulation) {
		p.next = nil
		p.left--
		copyHit(sim, r.piercedHit, t, p.amount)
		if p.left > 0 {
			r.schedulePierce(sim, t, p)
		} else {
			r.stateChanged(t)
		}
	})
}

// piercingOn says whether Pierced is on the target.
func (r *Ranger) piercingOn(t *core.Unit) bool {
	return r.piercing != nil && r.piercing[t.UnitIndex].left > 0
}

// registerPrecisionShot is Precision Shot, a long cast that what came before raises: Headshots Only,
// Masterful Archery and Light Arrows.
func (r *Ranger) registerPrecisionShot(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	return r.fire(shot{
		a:    a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.rap() },
		mult: func(*core.Simulation, *core.Unit) float64 {
			mult := 1.0
			if up(r.headshots) {
				mult *= 1 + r.value(headshotsBuff, 0)/100*float64(r.headshots.GetStacks())
			}
			if up(r.masterful) {
				mult *= 1 + r.value(masterfulBuff, 1)/100*float64(r.masterful.GetStacks())
			}
			// An archer stands as far as its bow reaches, which is past 40 yards.
			if r.has(lightArrows) {
				mult *= 1 + r.value(lightArrows, 0)/100
			}
			return mult
		},
		crit: func(sim *core.Simulation, _ *core.Unit) float64 {
			if r.has(opportunist) && healthy(sim) {
				return r.value(opportunist, 0)
			}
			return 0
		},
		each: func(sim *core.Simulation, t *core.Unit, crit bool, dealt float64) {
			if crit {
				r.pierce(sim, t, dealt)
			}
			if r.swift != nil {
				r.swift.Get(t).Activate(sim)
			}
		},
		done: func(sim *core.Simulation, _ *core.Unit) {
			for _, aura := range []*core.Aura{r.headshots, r.masterful} {
				if up(aura) {
					aura.Deactivate(sim)
				}
			}
		},
	})
}

// registerSkirmish is Skirmish: crit chance and cheaper spells, for longer the more Advantage it spends.
func (r *Ranger) registerSkirmish(a *coac.Ability) *core.Spell {
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		r.skirmish.Duration = r.lasts(a)
		// Its own Maximum Power finds no Skirmish to extend unless one was up.
		r.castDone(sim, target, a, true)
		r.skirmish.Activate(sim)
	}
	return r.focusSpell(config, a)
}

// registerHuntingShot is Hunting Shot, which jumps between enemies and gives Advantage for each. Hawkeye
// then shoots those it hit.
func (r *Ranger) registerHuntingShot(a *coac.Ability) *core.Spell {
	const jumps = 3
	fall := a.EffectDamageMultiplier[0]
	if r.has(huntingPrecision) {
		fall *= 1 + r.value(huntingPrecision, 0)/100
	}
	reach := func() int { return jumps }
	return r.fire(shot{
		a:       a,
		targets: reach,
		falloff: fall,
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return r.bow(sim, spell, t) + a.Roll(sim, 0)
		},
		before: func(sim *core.Simulation, t *core.Unit) {
			r.gainAdvantage(sim, len(r.enemies(t, jumps)))
		},
		each: func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) {
			if r.huntMarks != nil {
				r.huntMarks.Get(t).Activate(sim)
			}
		},
	})
}

// registerHawkeye is Hawkeye: an arrow every 3 sec at each enemy a Hunting Shot hit in the last 10.
func (r *Ranger) registerHawkeye() {
	a := r.ability(hawkeyeArrow)
	r.huntMarks = r.g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		return t.RegisterAura(core.Aura{Label: "Hunting Shot", ActionID: core.ActionID{SpellID: huntingShot}, Duration: r.duration(huntingShot) + 10*time.Second})
	})
	r.hawkeyeShot = r.free(shot{a: a, base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
		// The percent comes first in its data, so it leaves the flat damage alone (Spell::EffectWeaponDmg).
		return r.bow(sim, spell, t)*a.Value(0)/100 + a.Value(1)
	}})
	every := time.Duration(r.spells.Spell(hawkeye).Effects()[0].Amplitude) * time.Millisecond
	r.g.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: every, OnAction: func(sim *core.Simulation) {
			for _, t := range r.g.Env.Encounter.TargetUnits {
				if on(r.huntMarks, t) {
					r.hawkeyeShot.Cast(sim, t)
				}
			}
		}})
	})
}

// registerDeadshot is Deadshot, on an enemy below 20% health, or any with Silent, But Deadly.
func (r *Ranger) registerDeadshot(a *coac.Ability) *core.Spell {
	weapon := a.Value(1) / 100
	return r.fire(shot{
		a: a,
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return (r.bow(sim, spell, t) + a.Value(0)) * weapon
		},
		when: func(sim *core.Simulation, _ *core.Unit) bool { return sim.IsExecutePhase20() || up(r.silent) },
	})
}

// registerNeurotoxin is Neurotoxin Arrow, whose silence a raid boss doesn't feel.
func (r *Ranger) registerNeurotoxin(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	return r.fire(shot{a: a, base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.rap() }})
}

// registerIncendiaryShot is Incendiary Shot, on the target and five enemies near it, which has the next
// three spells that spend Advantage splash.
func (r *Ranger) registerIncendiaryShot(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	enchanted := func() float64 {
		if !up(r.enchanted) {
			return 0
		}
		return float64(r.enchanted.GetStacks())
	}
	return r.fire(shot{
		a:       a,
		targets: func() int { return 1 + a.MaxAffectedTargets },
		base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.rap() },
		crit:    func(*core.Simulation, *core.Unit) float64 { return 10 * enchanted() },
		done: func(sim *core.Simulation, _ *core.Unit) {
			if up(r.enchanted) {
				r.enchanted.Deactivate(sim)
			}
			r.burning.Activate(sim)
			r.burning.SetStacks(sim, incendiaryCharges)
		},
		cast: func(config *core.SpellConfig) {
			config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) {
				cast.CastTime = time.Duration(float64(cast.CastTime) * max(0, 1-0.1*enchanted()))
			}
		},
	})
}

// registerBrutalShot is Brutal Shot, which ignores armor, hits everyone in its line, and always crits
// while Skirmish is up.
func (r *Ranger) registerBrutalShot(a *coac.Ability) *core.Spell {
	weapon := a.Value(1) / 100
	return r.fire(shot{
		a:       a,
		targets: func() int { return len(r.g.Env.Encounter.TargetUnits) },
		pierces: 1,
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return (r.bow(sim, spell, t) + a.Value(0)) * weapon
		},
		crit: func(*core.Simulation, *core.Unit) float64 {
			if up(r.skirmish) {
				return 100
			}
			return 0
		},
	})
}
