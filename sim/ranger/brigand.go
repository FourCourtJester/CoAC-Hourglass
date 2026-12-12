package ranger

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Brigand: the blade, with daggers or a polearm. Wild Strike, Flank, Ravage and Viper's Bite build
// Advantage for Skullpiercer, Assault, Quills and Dirty Blades (AscensionRangerAssault.cpp,
// AscensionRangerDirtyFighter.cpp, AscensionRangerTalents.cpp).
type brigand struct {
	dirty     *core.Aura
	dirtyHit  *core.Spell
	bounty    core.AuraArray
	highway   *core.Aura
	beatdown  *core.Aura
	sureCrits *core.Aura
	fighting  *core.Aura
	playing   *core.Aura
	punched   *core.Aura
	punch     *core.Spell
	// punchCost is Sucker Punch's Focus as a share of Assault's, whose button casts it.
	punchCost float64
	knuckles  *core.ResourceMetrics
	hookReady *core.Aura
	outUp     core.AuraArray
}

// brigandPassives has a Ranger that fights with its blades hold its bow too, which its shots roll, and
// counts Trueshot Lodge Training for the off hand.
func (r *Ranger) brigandPassives() {
	if !r.g.Coac.FightsAtRange() {
		crit := r.g.DefaultMeleeCritMultiplier()
		r.g.EnableAutoAttacks(r.g, core.AutoAttackOptions{
			MainHand: r.g.WeaponFromMainHand(crit), OffHand: r.g.WeaponFromOffHand(crit), Ranged: r.g.WeaponFromRanged(crit),
			AutoSwingMelee: true,
		})
	}
	if mult := r.offHandMultiplier(); mult != 1 && r.offHand {
		r.g.AutoAttacks.OHConfig().DamageMultiplier *= mult
	}
}

// offHandMultiplier is what Trueshot Lodge Training multiplies the off hand's damage by.
func (r *Ranger) offHandMultiplier() float64 {
	if id := r.rank(lodgeTraining2, lodgeTraining1); id != 0 {
		return 1 + r.value(id, 0)/100
	}
	return 1
}

func (r *Ranger) registerBrigand() {
	if r.has(bountyHunter) {
		r.bounty = r.targetAuras("Bounty", bountyDebuff, nil)
	}
	if r.has(highwayman) {
		r.highway = r.g.RegisterAura(core.Aura{
			Label: "Highwayman", ActionID: core.ActionID{SpellID: highwaymanBuff},
			Duration: r.duration(highwaymanBuff), MaxStacks: int32(max(1, r.spells.Spell(highwaymanBuff).ProcCharges)),
		})
		haste := 1 + r.value(highwaymanBuff, 0)/100
		r.highway.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { r.g.MultiplyAttackSpeed(sim, haste) })
		r.highway.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { r.g.MultiplyAttackSpeed(sim, 1/haste) })
	}
	if r.has(beatdownTalent) {
		r.beatdown = r.buff("Beatdown", beatdownReady)
	}
	if r.has(instinctual) {
		r.sureCrits = r.g.RegisterAura(core.Aura{
			Label: "Instinctual Combatant", ActionID: core.ActionID{SpellID: instinctualBuff},
			Duration: r.duration(instinctualBuff), MaxStacks: instinctualStrikes,
		})
	}
	if r.has(knuckleduster) {
		r.knuckles = r.g.NewEnergyMetrics(core.ActionID{SpellID: knucklesFocus})
	}
	if r.has(dirtyFighter) {
		r.registerDirtyFighter()
	}
	if r.has(barbedQuills) {
		p := r.newPeriodic(r.ability(barbedBleed), 0)
		p.bleeds = true
		base := p.base
		p.base = func(sim *core.Simulation, spell *core.Spell) float64 { return base(sim, spell) * r.bleedMult() }
		r.barbed = p.triggered()
	}
}

// instinctualStrikes is how many Skullpiercers and Assaults Instinct has crit for sure.
const instinctualStrikes = 3

// readyInstinct is Instinctual Combatant, as Instinct is cast.
func (r *Ranger) readyInstinct(sim *core.Simulation) {
	if r.sureCrits != nil {
		r.sureCrits.Activate(sim)
		r.sureCrits.SetStacks(sim, instinctualStrikes)
	}
}

// instinctCrit is the crit chance Instinctual Combatant gives the strike, which uses one up.
func (r *Ranger) instinctCrit(sim *core.Simulation) float64 {
	if !up(r.sureCrits) {
		return 0
	}
	drop(sim, r.sureCrits)
	return r.value(instinctualBuff, 1)
}

// ambush is what Ambuscade multiplies Skullpiercer and Flank by, more with a polearm.
func (r *Ranger) ambush() float64 {
	if !r.has(ambuscade) {
		return 1
	}
	// The first share is among the spells' modifiers.
	if r.polearm {
		return 1 + r.value(ambuscadePolearm, 0)/100
	}
	return 1
}

// beatdownChance is Beatdown's chance from an auto attack, 0 to 1, more with a polearm.
func (r *Ranger) beatdownChance() float64 {
	chance := r.chance(beatdownTalent)
	if r.polearm {
		chance += beatdownPolearm
	}
	return chance
}

// beatdownPolearm is what a polearm adds to Beatdown's chance (706586).
const beatdownPolearm = 0.15

// brigandHit is what a hit of a spell the character cast brings for Brigand.
func (r *Ranger) brigandHit(sim *core.Simulation, a *coac.Ability, t *core.Unit, _ bool, dealt float64) {
	if r.barbed == nil || dealt <= 0 {
		return
	}
	first := r.spells.FirstRank(a.ID)
	if first == wildStrike || first == flank || first == quills {
		r.barbed.spell.Cast(sim, t)
	}
	if first == quills {
		r.extendDots(sim, t)
	}
}

// extendDots is Barbed Quills' other half: Quills has what ticks on its target last 2 sec more. What it
// spreads to the enemies around isn't counted.
func (r *Ranger) extendDots(sim *core.Simulation, t *core.Unit) {
	for _, p := range []*periodic{r.ravaged, r.toxic, r.barbed, r.serrated, r.poison} {
		p.extend(sim, t, 2*time.Second)
	}
}

// brigandTick is Knuckleduster: Focus from each tick of damage over time.
func (r *Ranger) brigandTick(sim *core.Simulation) {
	if r.knuckles != nil {
		r.gainFocus(sim, r.value(knucklesFocus, 0), r.knuckles)
	}
}

// markBounty is Bounty Hunter: Flank's and Rusty Shiv's damage has what spends Advantage hit harder.
func (r *Ranger) markBounty(sim *core.Simulation, t *core.Unit) {
	if r.bounty != nil {
		r.bounty.Get(t).Activate(sim)
	}
}

// bountied is what Bounty multiplies the spell's damage to the target by, its ticks' too.
func (r *Ranger) bountied(t *core.Unit, a *coac.Ability) float64 {
	if on(r.bounty, t) && r.masks(bountyDebuff, 0, a) {
		return 1 + r.value(bountyDebuff, 0)/100
	}
	return 1
}

// registerRavage is Ravage, a bleed.
func (r *Ranger) registerRavage(a *coac.Ability) *core.Spell {
	p := r.newPeriodic(a, 0)
	p.bleeds = true
	p.crits = r.has(lacerations)
	base := p.base
	p.base = func(sim *core.Simulation, spell *core.Spell) float64 { return base(sim, spell) * r.bleedMult() }
	r.ravaged = p
	// Its Advantage is in the resource's tables.
	return r.overTime(p, 0)
}

// registerAssault is Assault, on an enemy below 20% health, stronger with a dagger. Dirty Fighter has it
// be Sucker Punch now and then, whatever the enemy's health.
func (r *Ranger) registerAssault(a *coac.Ability) *core.Spell {
	weapon := a.Value(2) / 100
	if r.dagger {
		weapon *= 1.75
	}
	_, ap := a.Coefficients(0, false)
	punched := func() float64 {
		if up(r.punched) {
			return r.value(suckerPunched, 0)
		}
		return 0
	}
	s := shot{
		a: a,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return r.mainHand(sim, spell)*weapon + a.Roll(sim, 0) + ap*r.ap()
		},
		crit: func(sim *core.Simulation, _ *core.Unit) float64 { return r.instinctCrit(sim) + punched() },
		when: func(sim *core.Simulation, _ *core.Unit) bool { return sim.IsExecutePhase20() },
		each: func(sim *core.Simulation, _ *core.Unit, crit bool, _ float64) {
			if crit {
				r.fightDirty(sim)
			}
		},
	}
	// The button is Sucker Punch while Playing Dirty is up, for its own Focus and no Advantage.
	r.punchCost = r.ability(suckerPunch).Energy() / a.Energy()
	s.cast = func(config *core.SpellConfig) {
		strike, free := config.ApplyEffects, config.ExtraCastCondition
		config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool { return up(r.playing) || free(sim, target) }
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if up(r.playing) {
				r.playing.Deactivate(sim)
				r.leaveElude(sim)
				r.punch.Cast(sim, target)
				return
			}
			strike(sim, target, spell)
		}
	}
	return r.fire(s)
}

// registerDirtyFighter is Dirty Fighter: every second crit of Skullpiercer or Assault readies a Sucker
// Punch, which gives all the Advantage there is.
func (r *Ranger) registerDirtyFighter() {
	a := r.ability(suckerPunch)
	_, ap := a.Coefficients(0, false)
	r.fighting = r.g.RegisterAura(core.Aura{Label: "Fighting Dirty", ActionID: core.ActionID{SpellID: fightingDirty}, Duration: r.duration(fightingDirty), MaxStacks: 2})
	r.playing = r.buff("Playing Dirty", playingDirty)
	r.punched = r.buff("Sucker Punch", suckerPunched)
	r.punch = r.free(shot{
		a:    a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.ap() },
		done: func(sim *core.Simulation, _ *core.Unit) {
			r.gainAdvantage(sim, mostAdvantage)
			r.punched.Activate(sim)
		},
	})
}

// fightDirty counts a crit of Skullpiercer or Assault.
func (r *Ranger) fightDirty(sim *core.Simulation) {
	if r.fighting == nil {
		return
	}
	stack(sim, r.fighting)
	if r.fighting.GetStacks() >= 2 {
		r.fighting.Deactivate(sim)
		r.playing.Activate(sim)
	}
}

// registerDirtyBlades is Dirty Blades: auto attacks deal most of their damage again, for longer the more
// Advantage it spends.
func (r *Ranger) registerDirtyBlades(a *coac.Ability) *core.Spell {
	r.dirty = r.buff("Dirty Blades", a.ID)
	r.dirtyHit = r.copySpell(dirtyBladesHit)
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		r.dirty.Duration = r.lasts(a)
		r.castDone(sim, target, a, true)
		r.dirty.Activate(sim)
	}
	return r.focusSpell(config, a)
}

// registerHookshot is Hookshot. On a bleeding enemy it can be cast again, as Hooked: a heavy strike.
func (r *Ranger) registerHookshot(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	r.hookReady = r.buff("Hookshot ready", hookReady)
	b := r.ability(hooked)
	r.fire(shot{
		a: b,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return r.mainHand(sim, spell) * b.Value(0) / 100
		},
		when: func(*core.Simulation, *core.Unit) bool { return up(r.hookReady) },
		done: func(sim *core.Simulation, _ *core.Unit) { r.hookReady.Deactivate(sim) },
	})
	return r.fire(shot{
		a:    a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.ap() },
		each: func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) {
			if r.bleeding(t) {
				r.hookReady.Activate(sim)
			}
		},
	})
}

// registerQuills is Quills, on one more enemy for each Advantage.
func (r *Ranger) registerQuills(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	return r.fire(shot{
		a:       a,
		targets: func() int { return a.MaxAffectedTargets + int(r.spent()) },
		base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.ap() },
	})
}

// registerOutmaneuver is Outmaneuver: it marks the target for 8 sec, each melee hit on it adds to the
// mark, and Decoy Strike then hits for as much more.
func (r *Ranger) registerOutmaneuver(a *coac.Ability) *core.Spell {
	r.outUp = r.targetAuras("Outmaneuver", a.ID, nil)
	core.MakePermanent(r.g.RegisterAura(core.Aura{
		Label: "Outmaneuver (hits)",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && spell.ProcMask.Matches(core.ProcMaskMelee) && on(r.outUp, result.Target) {
				r.outUp.Get(result.Target).AddStack(sim)
			}
		},
	}))
	b := r.ability(decoyStrike)
	_, ap := b.Coefficients(0, false)
	r.fire(shot{
		a:    b,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return b.Roll(sim, 0) + ap*r.ap() },
		mult: func(_ *core.Simulation, t *core.Unit) float64 {
			return 1 + r.value(outmaneuver, 2)/100*float64(r.outUp.Get(t).GetStacks())
		},
		when: func(_ *core.Simulation, t *core.Unit) bool { return on(r.outUp, t) },
		done: func(sim *core.Simulation, t *core.Unit) { r.outUp.Get(t).Deactivate(sim) },
	})
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		aura := r.outUp.Get(target)
		aura.Activate(sim)
		aura.SetStacks(sim, 1)
	}
	return r.focusSpell(config, a)
}

// registerSkewer is Skewer, with a polearm, on every enemy in front.
func (r *Ranger) registerSkewer(a *coac.Ability) *core.Spell {
	return r.fire(shot{
		a:       a,
		targets: func() int { return len(r.g.Env.Encounter.TargetUnits) },
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return (r.mainHand(sim, spell) + a.Value(2)) * a.Value(0) / 100
		},
		when: func(*core.Simulation, *core.Unit) bool { return r.polearm },
	})
}

// registerVipersBite is Viper's Bite: four strikes in a second, each with another on a bleeding enemy,
// and Nature damage on a poisoned one.
func (r *Ranger) registerVipersBite(a *coac.Ability) *core.Spell {
	b, c := r.ability(vipersStrike), r.ability(vipersVenom)
	_, ap := c.Coefficients(0, false)
	venom := r.free(shot{a: c, base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return c.Roll(sim, 0) + ap*r.ap() }})
	bite := func(tag int32, school core.SpellSchool) *core.Spell {
		spell := r.free(shot{
			a: b,
			base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
				return r.mainHand(sim, spell) * b.Value(0) / 100
			},
			each: func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) {
				if r.bleeding(t) {
					venom.Cast(sim, t)
				}
			},
		})
		spell.ActionID = spell.ActionID.WithTag(tag)
		spell.SpellSchool = school
		return spell
	}
	physical, nature := bite(0, core.SpellSchoolPhysical), bite(1, core.SpellSchoolNature)
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	config := r.hitSpell(a)
	config.ExtraCastCondition = r.gate(shot{a: a})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		r.leaveElude(sim)
		if !r.lands(sim, target, spell, a) {
			return
		}
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: every, NumTicks: 4, OnAction: func(sim *core.Simulation) {
			if r.poisoned(target) {
				nature.Cast(sim, target)
			} else {
				physical.Cast(sim, target)
			}
		}})
	}
	return r.focusSpell(config, a)
}
