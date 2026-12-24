package barbarian

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Barbarian has, and what its hits bring whatever its spec. Each is registered when the
// character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// broken is Break: less armor for each stack, from the spell and To The Bone.
	broken   core.AuraArray
	offSmash *core.Spell
	offWhirl *core.Spell
	// When Whirling Assault can ready Barbaric Whirl again.
	whirlAgain time.Duration
	// rhythmAt is when Battle Rhythm last gave Energy, which it does at most once a moment.
	rhythmAt time.Duration
}

func (b *Barbarian) registerClass() {
	b.broken = b.armorCut("Break", breakDebuff)
}

func (b *Barbarian) resetClass(sim *core.Simulation) {
	b.whirlAgain = 0
	b.rhythmAt = -1
	if b.has(firstBlood) {
		// First Blood is for a target above 80% health: the first fifth of the fight.
		mult := 1 + b.value(firstBlood, 0)/100
		b.g.PseudoStats.DamageDealtMultiplier *= mult
		scheduled(sim, sim.Duration/5, func(*core.Simulation) { b.g.PseudoStats.DamageDealtMultiplier /= mult })
	}
}

// builders are how each spell is registered, by its first rank.
func (b *Barbarian) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		ancestralStrike: b.registerAncestralStrike,
		smash:           b.registerSmash,
		barbaricWhirl:   b.registerWhirl,
		whirlingAdvance: b.registerAdvance,
		headbutt:        b.registerHeadbutt,
		breakSpell:      b.registerBreak,
		hodirsWrath:     b.registerHodir,

		unbridledRage: b.registerUnbridledRage,
		onslaught:     b.registerOnslaught,
		battleVigor:   b.registerVigor,
		carnage:       b.registerCarnage,
		outrage:       b.registerOutrage,
		warband:       b.registerWarband,
		ancestralRoar: b.registerRoar,

		headhuntersSpear: b.registerHeadhuntersSpear,
		barbedSpear:      b.registerSpear,
		maimingSpear:     b.registerSpear,
		throwWeapon:      b.registerThrow,

		decapitate:   b.registerDecapitate,
		crush:        b.registerCrush,
		brutalSwing:  b.registerBrutalSwing,
		stormOfSteel: b.registerStorm,

		impalingSpear: b.registerImpaling,
		berserkerAxe:  b.registerAxe,
		gutspiller:    b.registerGutspiller,
		berserkerRush: b.registerRush,
		spite:         b.registerSpite,

		kegSmash:      b.registerKegSmash,
		breath:        b.registerBreath,
		ale:           b.registerAle,
		frozenTankard: b.registerTankard,
		ramhornRage:   b.registerRamhorn,
		warCry:        b.registerWarCry,

		spiritOfSavagery:  b.registerNothing,
		spiritOfTheHunt:   b.registerNothing,
		spiritOfConflict:  b.registerNothing,
		spiritOfWar:       b.registerNothing,
		spiritOfBloodshed: b.registerNothing,
		killingSpree:      b.registerNothing,
		ancestorsCall:     b.registerNothing,
		smashLock:         b.registerNothing,
		ancestralKeg:      b.registerNothing,
		grislyMeal:        b.registerNothing,

		brutalShout:   b.registerUpkeep,
		enduringShout: b.registerUpkeep,
		berserkerAura: b.registerUpkeep,
	}
}

// registerNothing is a spell the fight has no place for: the Spirits weaken the enemy's attacks, Killing
// Spree charges from out of melee reach, and the Honored Ancestor is there from the start.
func (b *Barbarian) registerNothing(a *coac.Ability) *core.Spell {
	config := b.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return false }
	config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
	return b.g.RegisterSpell(config)
}

// registerUpkeep is a buff the class keeps on itself, not cast again while it's up. One switched on in the
// planner is up from the start, and counted on the character sheet. Berserker Aura costs nothing to have up
// before the pull, so it is, but only the planner's counts.
func (b *Barbarian) registerUpkeep(a *coac.Ability) *core.Spell {
	kept := b.g.RegisterAura(core.Aura{Label: a.SpellName, ActionID: a.ActionID(), Duration: length(a)})
	if slices.ContainsFunc(b.g.Coac.ClassBuffs, func(buff *coac.ClassBuff) bool { return b.spells.FirstRank(buff.ID) == b.spells.FirstRank(a.ID) }) {
		core.MakePermanent(kept)
	} else {
		given := stats.Stats{}
		switch b.spells.FirstRank(a.ID) {
		case brutalShout:
			given[stats.Agility] = a.Value(0)
		case enduringShout:
			given[stats.Stamina] = a.Value(0)
		}
		kept.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { b.g.AddStatsDynamic(sim, given) })
		kept.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { b.g.AddStatsDynamic(sim, given.Multiply(-1)) })
		if b.spells.FirstRank(a.ID) == berserkerAura {
			power := stats.Stats{}
			share := a.Value(1) / 100
			kept.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
				power = stats.Stats{stats.AttackPower: b.ap() * share, stats.RangedAttackPower: b.rap() * share}
				b.g.AddStatsDynamic(sim, power)
			})
			kept.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { b.g.AddStatsDynamic(sim, power.Multiply(-1)) })
		}
	}
	config := b.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !kept.IsActive() }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { kept.Activate(sim) }
	return b.register(config, a)
}

// bleeding says whether one of the character's bleeds is on the target.
func (b *Barbarian) bleeding(t *core.Unit) bool {
	return b.guts.up(t) || b.puncture.up(t) || b.headlopped.up(t) || b.shards.up(t)
}

// registerEvents has the character's damage bring what it brings. The server has the hits of triggered
// spells proc as much as those it casts (TRIGGERED_CAN_PROC in their spell_proc rows).
func (b *Barbarian) registerEvents() {
	core.MakePermanent(b.g.RegisterAura(core.Aura{
		Label: "Barbarian",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage <= 0 {
				return
			}
			// What follows reads these after the result is given back.
			t, crit := result.Target, result.DidCrit()
			b.direct(sim, spell, t, crit)
			if spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
				b.autoHit(sim)
			}
			if crit && spell.ProcMask.Matches(core.ProcMaskRangedAuto) {
				b.rangedCrit(sim)
			}
			if crit {
				b.crit(sim, spell)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage <= 0 {
				return
			}
			crit := result.DidCrit()
			b.bled(sim)
			if crit {
				b.crit(sim, spell)
			}
		},
	}))
}

// direct is what any direct hit can bring, an auto attack or a spell, cast or triggered.
func (b *Barbarian) direct(sim *core.Simulation, spell *core.Spell, t *core.Unit, crit bool) {
	if spell.SpellSchool == core.SpellSchoolPhysical {
		b.deepFury(sim)
		b.ancestralCombat(sim, t)
	}
	if spell.ProcMask.Matches(core.ProcMaskMelee) {
		b.sustain(sim)
		b.drink(sim)
	}
	if crit {
		b.cadence(sim)
		if spell.ActionID.SpellID != 0 && b.has(faceSmasher) {
			sooner(sim, b.vigorCast, time.Second)
		}
	}
}

// crit is what any crit brings, a tick's too.
func (b *Barbarian) crit(sim *core.Simulation, spell *core.Spell) {
	if b.has(angerIssues) {
		sooner(sim, b.carnageCast, time.Duration(-b.value(angerIssuesCut, 0))*time.Millisecond)
	}
	switch spell.SpellSchool {
	case core.SpellSchoolPhysical:
		b.extendOutrage()
	case core.SpellSchoolFrost:
		b.brewCold(sim)
	}
}

// registerAncestralStrike is Ancestral Strike, stronger the slower the main hand's weapon is: its damage is
// for one of 2.7 sec, and as it is with no weapon. Ancestral Trauma adds a share of Strength, and Sustaining Swings half as much again
// once.
func (b *Barbarian) registerAncestralStrike(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	slow := 1.0
	if mh := b.g.GetMHWeapon(); mh != nil {
		slow = mh.SwingSpeed / 2.7
	}
	s := strike{
		a: a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 {
			return a.Roll(sim, 0) + b.trauma() + ap*b.ap()
		},
		mult: func(*core.Simulation, *core.Unit) float64 {
			mult := slow
			if up(b.sustained) {
				mult *= 1 + b.value(sustainedStrike, 0)/100
			}
			return mult
		},
		each: func(sim *core.Simulation, _ *core.Unit, crit bool, _ float64) { b.relentless(sim, crit) },
		done: func(sim *core.Simulation, _ *core.Unit, _ int) {
			if up(b.sustained) {
				b.sustained.Deactivate(sim)
			}
		},
	}
	return b.fire(s)
}

// trauma is the share of Strength that Ancestral Trauma adds to Ancestral Strike and Crush.
func (b *Barbarian) trauma() float64 {
	if b.has(ancestralTrauma) {
		return 0.3 * b.g.GetStat(stats.Strength)
	}
	return 0
}

// registerSmash is Smash, with both weapons, for an Enraged Barbarian. Reckful has it not cool down now and
// then, and Thirst for Battle has it give Energy.
func (b *Barbarian) registerSmash(a *coac.Ability) *core.Spell {
	if b.g.HasOHWeapon() {
		// The rank's own off hand strike, whose roll and flat damage are both halved.
		o := b.ability(a.Effect(1).Trigger)
		b.offSmash = b.offHanded(strike{a: o, base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(o, b.offHand(sim, spell), 0, 0.5)
		}})
	}
	var spell *core.Spell
	spell = b.fire(strike{
		a: a,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(a, b.mainHand(sim, spell), 0, 1)
		},
		each: func(sim *core.Simulation, _ *core.Unit, _ bool, _ float64) {
			if b.has(thirstForBattle) {
				b.gainEnergy(sim, b.value(thirstEnergy, 0)/100*b.maxEnergy)
			}
		},
		done: func(sim *core.Simulation, t *core.Unit, _ int) {
			if b.offSmash != nil {
				b.offSmash.Cast(sim, t)
			}
			if chance := map[int]float64{reckful1: 0.30, reckful2: 0.60}[b.rank(reckful2, reckful1)]; chance > 0 && sim.Proc(chance, "Reckful") {
				ready(sim, spell)
			}
		},
	})
	return spell
}

// offHanded registers the strike as the off hand's part of another.
func (b *Barbarian) offHanded(s strike) *core.Spell {
	spell := b.free(s)
	spell.ProcMask = core.ProcMaskMeleeOHSpecial
	return spell
}

// registerWhirl is Barbaric Whirl, on up to five enemies with both weapons. Whirling Assault has it ready
// again when it hits three, and Steelslinger twice as strong on a target below 35% health.
func (b *Barbarian) registerWhirl(a *coac.Ability) *core.Spell {
	execute := func(sim *core.Simulation, _ *core.Unit) float64 {
		if b.has(steelslinger) && sim.IsExecutePhase35() {
			return 2
		}
		return 1
	}
	if b.g.HasOHWeapon() {
		o := b.ability(whirlOffHand)
		b.offWhirl = b.offHanded(strike{a: o, mult: execute, base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return b.offHand(sim, spell) * a.Value(0) / 100
		}})
	}
	var spell *core.Spell
	spell = b.fire(strike{
		a:       a,
		targets: func() int { return a.MaxAffectedTargets },
		mult:    execute,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(a, b.mainHand(sim, spell), 0, 1)
		},
		each: func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) {
			if b.offWhirl != nil {
				b.offWhirl.Cast(sim, t)
			}
		},
		done: func(sim *core.Simulation, t *core.Unit, landed int) {
			if landed >= 3 && b.has(whirlingAssault) && sim.CurrentTime >= b.whirlAgain {
				b.whirlAgain = readyAt(spell)
				ready(sim, spell)
			}
			b.mimic(sim, t)
		},
	})
	return spell
}

// registerAdvance is Whirling Advance, a dash through every enemy in front.
func (b *Barbarian) registerAdvance(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	return b.fire(strike{
		a:       a,
		targets: func() int { return 0 },
		base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*b.ap() },
		done: func(sim *core.Simulation, t *core.Unit, landed int) {
			if landed > 0 && b.has(dauntless) {
				b.gainEnergy(sim, b.value(dauntlessEnergy, 0))
			}
			b.mimic(sim, t)
		},
	})
}

// registerHeadbutt is Headbutt, whose stun a raid boss doesn't feel.
func (b *Barbarian) registerHeadbutt(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(1, false)
	return b.fire(strike{a: a, base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 1) + ap*b.ap() }})
}

// registerBreak is Break: a share less armor for each of up to five.
func (b *Barbarian) registerBreak(a *coac.Ability) *core.Spell {
	config := b.utility(a)
	config.ProcMask = core.ProcMaskMeleeMHSpecial
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMeleeSpecialHit)
		if result.Landed() {
			stack(sim, b.broken.Get(target))
		}
		spell.DealOutcome(sim, result)
	}
	return b.register(config, a)
}

// registerHodir is Hodir's Wrath: Frost damage around the character, and all its Energy back.
func (b *Barbarian) registerHodir(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(1, false)
	return b.fire(strike{
		a:       a,
		targets: func() int { return a.MaxAffectedTargets },
		before:  func(sim *core.Simulation, _ *core.Unit) { b.gainEnergy(sim, a.Value(0)/100*b.maxEnergy) },
		base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 1) + ap*b.ap() },
	})
}

// registerRoar is Ancestral Roar, a heal that also fills the Tankard a little.
func (b *Barbarian) registerRoar(a *coac.Ability) *core.Spell {
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { b.fill(sim, 1) }
	return b.register(config, a)
}
