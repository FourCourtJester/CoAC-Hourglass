package cultist

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Godblade's spells and procs, and the class's melee strikes, which Godblade plays.

const (
	// Blade of the Empire's charges, which the data has only in its description ("3 Charge, 6 sec
	// recharge").
	bladeCharges  = 3
	bladeRecharge = 6 * time.Second
	// Rift's copy (807083) hits its target and up to 8 enemies in the cone before the character: its
	// MaxAffectedTargets, besides the target.
	riftTargets = 9
)

type godblade struct {
	hammer, slam, netherstrike, rift, obelisk *core.Spell
	riftCopy, voidforged, thoughtseize        *core.Spell

	riftUp    *core.Aura
	seeker    *core.Aura // Voidseeker: the next Netherstrike at any health.
	shadow    *core.Aura // Shadow of the Void
	momentum  *core.Aura
	touched   core.AuraArray
	voidforge float64 // The share of an auto attack Voidforged Edge deals again.
	swinging  bool    // Shadow Strikes' extra attack is being swung.
	// Shadow of the Void's mana.
	shadowMana func(*core.Simulation)
}

func (c *Cultist) registerGodblade() {
	c.buildEach(map[int]func(*coac.Ability){
		netherstrike:    c.registerNetherstrike,
		rift:            c.registerRift,
		tentacleOfNzoth: c.registerTentacleOfNzoth,
		endTimes:        c.registerEndTimes,
		eldritchObelisk: c.registerObelisk,
		voidborne:       c.registerVoidborne,
	})
	if id := c.rank(voidforgedEdge3, voidforgedEdge2, voidforgedEdge1); id != 0 {
		c.voidforge = c.value(id, 0) / 100
		c.voidforged = c.copySpell(voidforgedHit)
	}
	if c.has(shadowOfTheVoid) {
		c.registerShadowOfTheVoid()
	}
	if c.has(hystericalMomentum) {
		c.registerMomentum()
	}
	if c.has(touchOfTheVoid) {
		mult := 1 + c.value(touchDebuff, 0)/100
		c.touched = c.targetAuras("Touch of the Void", touchDebuff, func(t *core.Unit, aura *core.Aura) {
			taken := &t.PseudoStats.SchoolDamageTakenMultiplier
			all := func(by float64) {
				for i := stats.SchoolIndexArcane; i <= stats.SchoolIndexShadow; i++ {
					taken[i] *= by
				}
			}
			aura.OnGain = func(*core.Aura, *core.Simulation) { all(mult) }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { all(1 / mult) }
		})
	}
}

// registerBlade is Blade of the Empire: 3 charges that come back one at a time every 6 sec. It takes
// twice the spell power while Presence of C'Thun is up.
func (c *Cultist) registerBlade(a *coac.Ability) {
	config := c.hitSpell(a, a)
	// The cooldown stands for the charges: ready while one is left, else when the next is back.
	config.Cast.CD = core.Cooldown{Timer: c.g.NewTimer(), Duration: bladeRecharge}
	config.Cast.SharedCD = core.Cooldown{}
	strikes := c.has(shadowStrikes)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.useBladeCharge(sim, spell)
		sp, ap := a.Coefficients(0, false)
		if c.presenceUp(presenceCthun) {
			sp = 0.30
		}
		amount := a.Roll(sim, 0) + c.voidStrikes() + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
		crit := c.bladeCrit()
		spell.BonusCritRating += crit
		result := spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeMeleeSpecialHitAndCrit)
		spell.BonusCritRating -= crit
		if result.Damage <= 0 {
			return
		}
		if c.momentum != nil {
			stack(sim, c.momentum)
		}
		if strikes && sim.Proc(c.chance(shadowStrikes), "Shadow Strikes") {
			c.extraAttack(sim, target)
		}
	}
	c.blade = c.g.RegisterSpell(config)
	c.g.RegisterResetEffect(func(*core.Simulation) { c.bladeCharges, c.bladeRecharge = bladeCharges, nil })
}

func (c *Cultist) useBladeCharge(sim *core.Simulation, spell *core.Spell) {
	if c.bladeCharges == bladeCharges {
		c.rechargeBlade(sim)
	}
	c.bladeCharges--
	if c.bladeCharges > 0 {
		spell.CD.Set(sim.CurrentTime)
	} else {
		spell.CD.Set(c.bladeReadyAt)
	}
}

// rechargeBlade starts the next charge coming back.
func (c *Cultist) rechargeBlade(sim *core.Simulation) {
	c.bladeReadyAt = sim.CurrentTime + bladeRecharge
	c.bladeRecharge = core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: c.bladeReadyAt, OnAction: func(sim *core.Simulation) {
		c.bladeCharges++
		c.bladeRecharge = nil
		if c.bladeCharges < bladeCharges {
			c.rechargeBlade(sim)
		}
	}})
}

// restoreBlade gives a charge back at once (RestoreSpellCharge). The one coming back keeps coming,
// unless they're all back.
func (c *Cultist) restoreBlade(sim *core.Simulation) {
	if c.blade == nil || c.bladeCharges >= bladeCharges {
		return
	}
	c.bladeCharges++
	c.blade.CD.Set(sim.CurrentTime)
	if c.bladeCharges == bladeCharges && c.bladeRecharge != nil {
		c.bladeRecharge.Cancel(sim)
		c.bladeRecharge = nil
	}
}

// extraAttack is an extra main hand auto attack, which brings no other.
func (c *Cultist) extraAttack(sim *core.Simulation, target *core.Unit) {
	swing := c.g.AutoAttacks.MHAuto()
	if swing == nil || c.swinging {
		return
	}
	c.swinging = true
	swing.Cast(sim, target)
	c.swinging = false
}

// registerHammer is Hammer of Twilight: 40 Insanity. Under Rift it deals a share of its damage
// again and, with God Blade, always crits.
func (c *Cultist) registerHammer(a *coac.Ability) {
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.spend(sim, 40)
		rifted := c.riftUp != nil && c.riftUp.IsActive()
		outcome := core.OutcomeApplier(spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		if rifted && c.has(godBlade) {
			outcome = c.guaranteedCrit(spell, outcome)
		}
		result := spell.CalcAndDealDamage(sim, target, c.strike(sim, spell, a), outcome)
		// A Hammer that misses keeps Rift for the next. The copy cleaves the enemies in front.
		if rifted && result.Damage > 0 {
			c.riftUp.Deactivate(sim)
			for _, t := range c.enemies(target, riftTargets) {
				copyHit(sim, c.riftCopy, t, result.Damage*c.value(rift, 0)/100)
			}
		}
		if c.touched != nil && result.Damage > 0 {
			c.touched.Get(target).Activate(sim)
		}
		if c.has(handOfNzoth) {
			c.restoreBlade(sim)
		}
	}
	c.hammer = c.g.RegisterSpell(config)
}

// registerSlam is Entropic Slam: 40 Insanity, at 60 or more, on the enemies in front.
func (c *Cultist) registerSlam(a *coac.Ability) {
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.spend(sim, 40)
		for _, t := range c.enemies(target, 0) {
			spell.CalcAndDealDamage(sim, t, c.strike(sim, spell, a), spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		}
		if c.has(handOfNzoth) {
			c.restoreBlade(sim)
		}
	}
	c.slam = c.g.RegisterSpell(config)
}

// registerNetherstrike is Netherstrike, on a target below 35% health, or on any while Voidseeker is
// up, which it uses. Each point of Insanity makes its crits deal 1% more bonus damage with Who Needs
// Sanity?
func (c *Cultist) registerNetherstrike(a *coac.Ability) {
	config := c.hitSpell(a, a)
	gate := config.ExtraCastCondition
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return (sim.IsExecutePhase35() || c.seeker != nil && c.seeker.IsActive()) && (gate == nil || gate(sim, target))
	}
	if c.has(voidseeker) {
		c.seeker = c.g.RegisterAura(core.Aura{
			Label:    "Voidseeker",
			ActionID: core.ActionID{SpellID: voidseekerBuff},
			Duration: c.duration(voidseekerBuff),
		})
	}
	bonus := a.Mods.Multiplier(coac.SpellModCritDamageBonus) - 1
	perStack := 0.0
	if c.has(whoNeedsSanity) {
		perStack = c.value(whoNeedsSanity, 0) / 100
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		// The modifiers of the crit bonus add up before they multiply it.
		plain := spell.CritMultiplier
		spell.CritMultiplier = 1 + (plain-1)*(1+bonus+perStack*float64(c.stacks()))/(1+bonus)
		spell.CalcAndDealDamage(sim, target, c.strike(sim, spell, a), c.instillMelee(spell))
		spell.CritMultiplier = plain
		if c.seeker != nil {
			c.seeker.Deactivate(sim)
		}
	}
	c.netherstrike = c.g.RegisterSpell(config)
}

// instill is the magic outcome of a spell Instilling Fear gives 10% crit over 60 Insanity.
func (c *Cultist) instill(_ *core.Simulation, spell *core.Spell) core.OutcomeApplier {
	return c.instilled(spell, spell.OutcomeMagicHitAndCrit)
}

func (c *Cultist) instillMelee(spell *core.Spell) core.OutcomeApplier {
	return c.instilled(spell, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
}

func (c *Cultist) instilled(spell *core.Spell, outcome core.OutcomeApplier) core.OutcomeApplier {
	if c.stacks() <= highInsanity || !c.has(instillingFear) {
		return outcome
	}
	crit := c.value(instillingFearBuff, 0) * core.CritRatingPerCritChance
	return func(sim *core.Simulation, result *core.SpellResult, table *core.AttackTable) {
		spell.BonusCritRating += crit
		outcome(sim, result, table)
		spell.BonusCritRating -= crit
	}
}

// registerRift is Rift's boon on the next Hammer of Twilight. The ground it leaves only takes away
// healing.
func (c *Cultist) registerRift(a *coac.Ability) {
	c.riftCopy = c.copySpell(riftHit)
	c.riftUp = c.g.RegisterAura(core.Aura{
		Label:    "Rift",
		ActionID: a.ActionID(),
		Duration: c.duration(a.ID),
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.riftUp.Activate(sim) }
	c.rift = c.g.RegisterSpell(config)
}

// registerTentacleOfNzoth is Tentacle of N'Zoth, whose Thoughtseize (806596) the character casts:
// its ticks are the character's, raised by what raises the tentacles'.
func (c *Cultist) registerTentacleOfNzoth(a *coac.Ability) {
	seize := c.ability(c.spells.Spell(thoughtseize))
	config := triggered(c.hitSpell(seize, seize))
	config.Dot = c.dot(seize, 1, false)
	tick := config.Dot.OnTick
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		plain := dot.SnapshotAttackerMultiplier
		dot.SnapshotAttackerMultiplier *= c.obeliskMultiplier()
		tick(sim, target, dot)
		dot.SnapshotAttackerMultiplier = plain
		c.tentacleDealt(sim)
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) { spell.Dot(target).Apply(sim) }
	c.godblade.thoughtseize = c.g.RegisterSpell(config)
	if c.command == nil && c.has(eldritchCommand) {
		c.registerCommand()
	}

	cast := c.utility(a)
	cast.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		if c.tentacle != nil {
			c.tentacle.Deactivate(sim)
		}
		c.godblade.thoughtseize.Cast(sim, target)
	}
	c.g.RegisterSpell(cast)
}

// thoughtseizing says whether a Tentacle of N'Zoth is out.
func (c *Cultist) thoughtseizing() bool {
	if c.godblade.thoughtseize == nil {
		return false
	}
	for _, t := range c.g.Env.Encounter.TargetUnits {
		if c.godblade.thoughtseize.Dot(t).IsActive() {
			return true
		}
	}
	return false
}

// tentacleDealt is a tentacle's hit: Twilight Domination takes 2 sec off Eldritch Obelisk.
func (c *Cultist) tentacleDealt(sim *core.Simulation) {
	if c.obelisk != nil && c.has(twilightDomination) {
		reduce(sim, c.obelisk, c.cooldownCut(dominationCooldown, 0))
	}
}

// registerEndTimes is End Times: Blade of the Empire, Netherstrike and Hammer of Twilight cost half
// the mana for 15 sec.
func (c *Cultist) registerEndTimes(a *coac.Ability) {
	cut := -a.Value(1) / 100
	mask := a.Effect(1).ClassMask
	change := func(by float64) {
		for _, spell := range c.registered {
			if s := c.spells.Spell(int(spell.ActionID.SpellID)); s != nil && s.Affects(familyCultist, mask) {
				spell.CostMultiplier += by
			}
		}
	}
	aura := c.g.RegisterAura(core.Aura{
		Label:    "End Times",
		ActionID: a.ActionID(),
		Duration: c.duration(a.ID),
		OnGain:   func(*core.Aura, *core.Simulation) { change(-cut) },
		OnExpire: func(*core.Aura, *core.Simulation) { change(cut) },
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
	c.g.RegisterSpell(config)
}

// registerObelisk is Eldritch Obelisk, which doubles the tentacles' damage for 20 sec. The character
// and the tentacles are taken to stay beside it.
func (c *Cultist) registerObelisk(a *coac.Ability) {
	c.obeliskUp = c.g.RegisterAura(core.Aura{
		Label:    "Eldritch Obelisk",
		ActionID: core.ActionID{SpellID: obeliskBuff},
		Duration: c.duration(obeliskBuff),
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.obeliskUp.Activate(sim) }
	c.obelisk = c.g.RegisterSpell(config)
}

// obeliskMultiplier is what Eldritch Obelisk multiplies a tentacle's damage by.
func (c *Cultist) obeliskMultiplier() float64 {
	if c.obeliskUp == nil || !c.obeliskUp.IsActive() {
		return 1
	}
	return 1 + c.value(obeliskBuff, 0)/100
}

// registerVoidborne is Voidborne: more damage and crit chance, and Insanity every half second.
func (c *Cultist) registerVoidborne(a *coac.Ability) {
	mult := 1 + a.Value(0)/100
	points := a.Value(1) * core.CritRatingPerCritChance
	crit := stats.Stats{stats.MeleeCrit: points, stats.SpellCrit: points}
	period := time.Duration(a.Effect(2).Amplitude) * time.Millisecond
	var ticks *core.PendingAction
	aura := c.g.RegisterAura(core.Aura{
		Label:    "Voidborne",
		ActionID: a.ActionID(),
		Duration: c.duration(a.ID),
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			c.g.PseudoStats.DamageDealtMultiplier *= mult
			c.g.AddStatsDynamic(sim, crit)
			ticks = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				NumTicks: int(aura.Duration / period),
				OnAction: func(sim *core.Simulation) { c.g.Resource.Add(sim, 1) },
			})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			c.g.PseudoStats.DamageDealtMultiplier /= mult
			c.g.AddStatsDynamic(sim, crit.Multiply(-1))
			ticks.Cancel(sim)
		},
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
	c.g.RegisterSpell(config)
}

// registerShadowOfTheVoid is Shadow of the Void's buff: more Shadow damage, and with Nutcase more
// critical damage, for each stack.
func (c *Cultist) registerShadowOfTheVoid() {
	per := c.value(shadowBuff, 0) / 100
	school := &c.g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexShadow]
	critical := 0.0
	if c.has(nutcase) {
		critical = c.value(nutcase, 0) / 100
	}
	c.shadow = c.g.RegisterAura(core.Aura{
		Label:     "Shadow of the Void",
		ActionID:  core.ActionID{SpellID: shadowBuff},
		Duration:  c.duration(shadowBuff),
		MaxStacks: c.maxStacks(c.spells.Spell(shadowBuff)),
		OnStacksChange: func(_ *core.Aura, _ *core.Simulation, before, after int32) {
			*school *= (1 + per*float64(after)) / (1 + per*float64(before))
			if critical == 0 {
				return
			}
			ratio := (1 + critical*float64(after)) / (1 + critical*float64(before))
			for _, spell := range c.registered {
				if spell.CritMultiplier > 1 {
					spell.CritMultiplier = 1 + (spell.CritMultiplier-1)*ratio
				}
			}
		},
	})
	mana := c.g.NewManaMetrics(core.ActionID{SpellID: shadowBuff})
	share := c.value(shadowBuff, 1) / 100
	c.shadowMana = func(sim *core.Simulation) { c.g.AddMana(sim, share*c.g.MaxMana(), mana) }
}

// registerMomentum is Hysterical Momentum: melee haste for each stack.
func (c *Cultist) registerMomentum() {
	per := c.value(momentumBuff, 0) / 100
	c.momentum = c.g.RegisterAura(core.Aura{
		Label:     "Hysterical Momentum",
		ActionID:  core.ActionID{SpellID: momentumBuff},
		Duration:  c.duration(momentumBuff),
		MaxStacks: c.maxStacks(c.spells.Spell(momentumBuff)),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, before, after int32) {
			c.g.MultiplyMeleeSpeed(sim, (1+per*float64(after))/(1+per*float64(before)))
		},
	})
}

// meleeProcs are what the character's melee hits, auto attacks and strikes, proc.
func (c *Cultist) meleeProcs(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64, crit bool) {
	if c.voidforged != nil && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
		copyHit(sim, c.voidforged, target, math.Floor(amount*c.voidforge))
	}
	if crit && c.has(encroachingPresence) {
		reduce(sim, c.rift, c.cooldownCut(encroachingCooldown, 0))
		reduce(sim, c.gaze, c.cooldownCut(encroachingCooldown, 1))
	}
	if c.seeker != nil && sim.Proc(c.chance(voidseeker), "Voidseeker") {
		reduce(sim, c.netherstrike, -1)
		c.seeker.Activate(sim)
	}
	if c.shadow != nil && c.stacks() > 40 {
		stack(sim, c.shadow)
		c.shadowMana(sim)
	}
	c.hereticMelee(sim, spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit), crit)
}
