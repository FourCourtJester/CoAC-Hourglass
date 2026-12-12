package cultist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Dreadnought's spells and procs: what the tank deals. The sim's boss doesn't hit the character, so
// what it avoids, blocks and absorbs isn't played, nor what those proc.

type dreadnought struct {
	shieldtoss, dreadfall, form *core.Spell

	formUp *core.Aura
	// Eldritch Force: the crits counted toward it, and the next Gaze of C'Thun turned into it.
	forceStacks, forceUp *core.Aura
	force                *core.Spell
	// When Gaze of C'Thun's own cooldown ends, while Eldritch Force stands in for it.
	gazeReadyAt time.Duration

	slamHit       *core.Spell
	yshaarj       *core.Aura // The Tentacle of Y'shaarj that's out.
	manifestation *core.Spell
}

// dreadnoughtPassives are the stats the spec's talents give that the character data doesn't count.
func (c *Cultist) dreadnoughtPassives() {
	if c.has(malignantArmor) {
		// MOD_ATTACK_POWER_OF_ARMOR: a point of attack power for so much armor.
		c.g.AddStatDependency(stats.Armor, stats.AttackPower, 1/c.value(malignantArmor, 0))
	}
	if c.has(dreadful) {
		rating := c.gearRating("dodgeRating") + c.gearRating("parryRating")
		c.g.AddStats(stats.Stats{stats.MeleeCrit: rating, stats.SpellCrit: rating})
	}
}

// gearRating is the points of a rating on the character's gear.
func (c *Cultist) gearRating(key string) float64 {
	if c.g.Coac.GearTotals == nil {
		return 0
	}
	return c.g.Coac.GearTotals.Stats[key]
}

// voidStrikes is what Void Strikes adds to Blade of the Empire and Entropic Slam: the defense rating.
func (c *Cultist) voidStrikes() float64 {
	if !c.has(voidStrikes) {
		return 0
	}
	return c.gearRating("defenseRating")
}

func (c *Cultist) registerDreadnought() {
	c.buildEach(map[int]func(*coac.Ability){
		twilightShieldtoss: c.registerShieldtoss,
		dreadfall:          c.registerDreadfall,
		dreadnoughtForm:    c.registerDreadnoughtForm,
		tentacleOfYshaarj:  c.registerTentacleOfYshaarj,
	})
	if c.has(eldritchForce) {
		c.registerEldritchForce()
	}
	if c.has(eldritchEntities) {
		c.registerManifestation()
	}
}

// registerShieldtoss is Twilight Shieldtoss: a thrown shield that hits with ranged attacks' rolls,
// for 1% more for each point of Insanity. It bounces to more enemies with Bouncing Thoughts, and to
// none with Y'Shaarj's Enforcer. Without a shield it can't be thrown.
func (c *Cultist) registerShieldtoss(a *coac.Ability) {
	shield := c.g.OffHand().WeaponType == proto.WeaponType_WeaponTypeShield
	perInsanity := c.value(insanityAura, 0) / 100
	falloff := a.Effect(0).Multiplier
	config := c.hitSpell(a, a)
	gate := config.ExtraCastCondition
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return shield && (gate == nil || gate(sim, target))
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.hasten(sim, spell)
		if c.formUp != nil && c.formUp.IsActive() && c.has(voidAugmentation) {
			reduce(sim, spell, 3*time.Second)
		}
		targets := a.Targets(0)
		if c.has(bouncingThoughts) {
			targets += int(c.stacks()) / 20
		}
		mult := 1 + perInsanity*float64(c.stacks())
		for _, t := range c.enemies(target, max(targets, 1)) {
			with(spell, mult, func() {
				spell.CalcAndDealDamage(sim, t, damage(sim, spell, a, 0), spell.OutcomeRangedHitAndCrit)
			})
			mult *= falloff
		}
	}
	c.shieldtoss = c.g.RegisterSpell(config)
}

// hasten takes a quarter off the cooldown just started, over 60 Insanity with Wavering Hope.
func (c *Cultist) hasten(sim *core.Simulation, spell *core.Spell) {
	if c.stacks() <= highInsanity || !c.has(waveringHope) {
		return
	}
	cut := -c.value(waveringHopeBuff, 0) / 100
	reduce(sim, spell, time.Duration(cut*float64(max(spell.CD.Duration, spell.SharedCD.Duration))))
}

// registerDreadfall is Dreadfall's charge, which hits the enemies it passes through: in the sim, the
// target, once.
func (c *Cultist) registerDreadfall(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(dreadfallHit))
	config := c.hitSpell(a, hit)
	config.ProcMask |= core.ProcMaskSuppressedProc
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, damage(sim, spell, hit, 0), spell.OutcomeMagicHitAndCrit)
	}
	c.dreadfall = c.g.RegisterSpell(config)
}

// registerDreadnoughtForm is Dreadnought: for its 20 sec, 20% more damage with Blessing of Y'Shaarj,
// after which all the Insanity goes. Nothing wears its absorb down in the sim.
func (c *Cultist) registerDreadnoughtForm(a *coac.Ability) {
	mult := 1.0
	if c.has(blackEmpireForm) && c.has(blessingOfYshaarj) {
		mult += c.value(blackEmpireBuff, 1) / 100
	}
	c.formUp = c.g.RegisterAura(core.Aura{
		Label:    "Dreadnought",
		ActionID: a.ActionID(),
		Duration: c.duration(a.ID),
		OnGain:   func(*core.Aura, *core.Simulation) { c.g.PseudoStats.DamageDealtMultiplier *= mult },
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			c.g.PseudoStats.DamageDealtMultiplier /= mult
			c.g.Resource.Add(sim, -c.stacks())
		},
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.formUp.Activate(sim) }
	c.form = c.g.RegisterSpell(config)
}

// registerTentacleOfYshaarj is Tentacle of Y'shaarj, which slams when it comes and each time Gaze of
// C'Thun is cast, for the Cultist's Stamina in Physical damage.
func (c *Cultist) registerTentacleOfYshaarj(a *coac.Ability) {
	slam := c.ability(c.spells.Spell(tentacleSlam))
	config := c.tentacleSpell(slam)
	config.SpellSchool = core.SpellSchoolPhysical
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		amount := (slam.Roll(sim, 0) + c.g.GetStat(stats.Stamina)) * c.tentacleMultiplier()
		for _, t := range c.enemies(target, 0) {
			spell.CalcAndDealDamage(sim, t, c.fromSummon(t, amount), c.creatureStrike(spell))
			c.tentacleDealt(sim)
		}
	}
	c.slamHit = c.g.RegisterSpell(config)
	if c.command == nil && c.has(eldritchCommand) {
		c.registerCommand()
	}

	c.yshaarj = c.g.RegisterAura(core.Aura{
		Label:    "Tentacle of Y'shaarj",
		ActionID: core.ActionID{SpellID: int32(a.ID), Tag: 1},
		Duration: c.duration(a.ID),
	})
	cast := c.utility(a)
	cast.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !c.yshaarj.IsActive() }
	cast.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		if c.tentacle != nil {
			c.tentacle.Deactivate(sim)
		}
		c.yshaarj.Activate(sim)
		scheduled(sim, tentacleFirstHit, func(sim *core.Simulation) { c.slamHit.Cast(sim, target) })
	}
	c.g.RegisterSpell(cast)
}

// creatureStrike is the outcome of a summon's melee hit on the boss: a level 60 creature's 8% miss
// and 6.5% dodge, and its own 5% crit for twice the damage.
func (c *Cultist) creatureStrike(spell *core.Spell) core.OutcomeApplier {
	const miss, dodge = 0.08, 0.065
	return func(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
		metrics := &spell.SpellMetrics[result.Target.UnitIndex]
		roll := sim.RandomFloat("Summon Strike")
		switch {
		case roll < miss:
			result.Outcome, result.Damage = core.OutcomeMiss, 0
			metrics.Misses++
		case roll < miss+dodge:
			result.Outcome, result.Damage = core.OutcomeDodge, 0
			metrics.Dodges++
		case roll < miss+dodge+summonCrit:
			result.Outcome = core.OutcomeCrit
			result.Damage *= 2
			metrics.Crits++
		default:
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}

// registerManifestation is Eldritch Entities' Manifestation of Y'shaarj: for 10 sec it swings every 2
// sec for 30% of the Cultist's main hand damage. It's a guardian: none of the Cultist's damage done,
// hit or crit. A creature's own attack power, which the data hasn't, is left out.
func (c *Cultist) registerManifestation() {
	const share, period = 0.3, 2 * time.Second
	swings := int(c.duration(manifestation) / period)
	config := core.SpellConfig{
		ActionID:         core.ActionID{SpellID: manifestation},
		SpellSchool:      core.SpellSchoolPhysical,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagMeleeMetrics | core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt | core.SpellFlagNoOnCastComplete,
		DamageMultiplier: 1,
		ThreatMultiplier: 0,
		CritMultiplier:   2,
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			scheduled(sim, tentacleFirstHit, func(sim *core.Simulation) {
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:          period,
					NumTicks:        swings,
					TickImmediately: true,
					OnAction: func(sim *core.Simulation) {
						amount := c.g.MHWeaponDamage(sim, c.g.GetStat(stats.AttackPower)) * share
						spell.CalcAndDealDamage(sim, target, c.fromSummon(target, amount), c.creatureStrike(spell))
					},
				})
			})
		},
	}
	c.manifestation = c.g.RegisterSpell(config)
}

// registerEldritchForce is Eldritch Force (680576): every fifth ability crit turns the next Gaze of
// C'Thun into it. It isn't Gaze's cooldown that it starts, or waits for.
func (c *Cultist) registerEldritchForce() {
	hit := c.ability(c.spells.Spell(eldritchForceHit))
	config := triggered(c.hitSpell(hit, hit))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, 0) {
			spell.CalcAndDealDamage(sim, t, damage(sim, spell, hit, 0), spell.OutcomeMagicHitAndCrit)
		}
		c.g.Resource.Add(sim, 30)
	}
	c.force = c.g.RegisterSpell(config)

	c.forceUp = c.g.RegisterAura(core.Aura{
		Label:    "Eldritch Force",
		ActionID: core.ActionID{SpellID: eldritchForceReady},
		Duration: c.duration(eldritchForceReady),
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			c.gazeReadyAt = c.gaze.SharedCD.ReadyAt()
			c.gaze.SharedCD.Set(sim.CurrentTime)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			c.gaze.SharedCD.Set(max(c.gazeReadyAt, sim.CurrentTime))
		},
	})
	c.forceStacks = c.g.RegisterAura(core.Aura{
		Label:     "Eldritch Force (stacks)",
		ActionID:  core.ActionID{SpellID: eldritchForceStacks},
		Duration:  c.duration(eldritchForceStacks),
		MaxStacks: int32(c.spells.Spell(eldritchForceStacks).StackAmount),
	})
}

// abilityCrit is a crit with a spell or strike, not an auto attack or a tick.
func (c *Cultist) abilityCrit(sim *core.Simulation, target *core.Unit) {
	if c.manifestation != nil {
		c.manifestation.Cast(sim, target)
	}
	if c.forceStacks != nil && c.gaze != nil {
		stack(sim, c.forceStacks)
		if c.forceStacks.GetStacks() >= c.forceStacks.MaxStacks && !c.forceUp.IsActive() {
			c.forceUp.Activate(sim)
		}
	}
}
