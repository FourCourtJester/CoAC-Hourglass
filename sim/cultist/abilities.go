package cultist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The spells the rotation casts. Each is registered when the character has it, so the generic player
// leaves it alone; its other spells (buffs, utility) stay the generic player's.
type abilities struct {
	gaze, beam, horrorbolt, wrath, suppression, blade *core.Spell

	yawning     *core.Aura
	yawningDots []float64 // Yawning Decay's damage still to come, by target.
	yawningDot  *core.Spell
	sunderer    *core.Aura
	abyssal     *core.Aura
	// The target's damage taken while Psychic Suppression is channeled on it.
	suppressed core.AuraArray

	bladeCharges  int
	bladeReadyAt  time.Duration
	bladeRecharge *core.PendingAction
}

func (c *Cultist) registerAbilities() {
	c.buildEach(map[int]func(*coac.Ability){
		satiate:             c.registerSatiate,
		gazeOfCthun:         c.registerGaze,
		horrorbolt:          c.registerHorrorbolt,
		wrath:               c.registerWrath,
		eldritchShock:       c.registerShock,
		sanityTap:           c.registerSanityTap,
		restoreSanity:       c.registerRestoreSanity,
		bladeOfTheEmpire:    c.registerBlade,
		hammerOfTwilight:    c.registerHammer,
		entropicSlam:        c.registerSlam,
		voidShield:          c.registerVoidShield,
		visionOfDoom:        c.registerVisionOfDoom,
		tentacleOfCthun:     c.registerTentacleOfCthun,
		darkwither:          c.registerDarkwither,
		eldritchDevastation: c.registerDevastation,
		obliterationBeam:    c.registerBeam,
		psychicSuppression:  c.registerSuppression,
		ancientCurse:        c.registerAncientCurse,
		hourOfTwilight:      c.registerHourOfTwilight,
		corruptMind:         c.registerCorruptMind,
	})
	c.registerWhispers()
}

// registerGaze is Gaze of C'Thun: its value passed to 520332, whose coefficients, crits and family
// are the hit's, on its target and the enemies it jumps to. Its hits proc what a cast's would
// (SPELL_ATTR3_NOT_A_PROC, AscensionCultistContracts.cpp).
func (c *Cultist) registerGaze(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(gazeDamage))
	config := c.hitSpell(a, hit)
	var psychicCut time.Duration
	if c.has(misery) {
		psychicCut = c.cooldownCut(miseryCooldowns, 1)
	}
	command := c.has(eldritchCommand)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if c.forceUp != nil && c.forceUp.IsActive() {
			// Eldritch Force has taken its place.
			c.forceUp.Deactivate(sim)
			c.forceStacks.Deactivate(sim)
			c.force.Cast(sim, target)
		} else {
			c.hasten(sim, spell)
			c.gazeUpon(sim, target, spell, a, hit)
		}
		c.gazed(sim, target, psychicCut, command)
	}
	c.gaze = c.g.RegisterSpell(config)
}

// gazeUpon hits the target and the enemies the Gaze jumps to.
func (c *Cultist) gazeUpon(sim *core.Simulation, target *core.Unit, spell *core.Spell, a, hit *coac.Ability) {
	for _, t := range c.enemies(target, a.Targets(0)) {
		spell.CalcAndDealDamage(sim, t, c.gazeHit(sim, spell, a, hit)*c.madnessMultiplier(t), c.instill(sim, spell))
	}
}

// gazed is what casting Gaze of C'Thun, or Eldritch Force in its place, brings besides its damage
// (cultist_spells::OnSpellCast).
func (c *Cultist) gazed(sim *core.Simulation, target *core.Unit, psychicCut time.Duration, command bool) {
	if c.has(handOfNzoth) {
		c.restoreBlade(sim)
	}
	if c.has(servantOfCthun) && c.presenceUp(presenceCthun) {
		c.cthunHaste.Activate(sim)
	}
	if psychicCut > 0 {
		reduce(sim, c.suppression, psychicCut)
	}
	if c.yshaarj != nil && c.yshaarj.IsActive() {
		c.slamHit.Cast(sim, target)
	}
	if command && sim.Proc(c.chance(eldritchCommand), "Eldritch Command") {
		c.commandTentacle(sim, target)
	}
}

// gazeHit is the damage of one of the Gaze's hits.
func (c *Cultist) gazeHit(sim *core.Simulation, spell *core.Spell, a, hit *coac.Ability) float64 {
	sp, ap := hit.Coefficients(0, false)
	return a.Roll(sim, 0) + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
}

// registerBeam is Obliteration Beam: its value passed to 805573. It deals 20% more over 60
// Insanity, more for each stack of Abyssal Destruction, which it spends, and more for each stack of
// Madness on its target. Like Gaze of C'Thun's, its hits proc what a cast's would.
func (c *Cultist) registerBeam(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(beamDamage))
	config := c.hitSpell(a, hit)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		mult := c.beamMultiplier()
		if c.abyssal != nil {
			c.abyssal.Deactivate(sim)
		}
		with(spell, mult, func() {
			for _, t := range c.enemies(target, 0) {
				spell.CalcAndDealDamage(sim, t, c.beamHit(sim, spell, a, hit)*c.madnessMultiplier(t), spell.OutcomeMagicHitAndCrit)
			}
		})
	}
	c.beam = c.g.RegisterSpell(config)
}

func (c *Cultist) beamHit(sim *core.Simulation, spell *core.Spell, a, hit *coac.Ability) float64 {
	sp, ap := hit.Coefficients(0, false)
	return a.Roll(sim, 0) + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
}

// beamMultiplier is what the caster's auras multiply Obliteration Beam's damage by.
func (c *Cultist) beamMultiplier() float64 {
	mult := 1.0
	if c.stacks() > highInsanity {
		mult *= 1 + c.value(highInsanityHelper, 1)/100
	}
	if c.abyssal != nil {
		mult *= 1 + c.value(abyssalStacks, 0)/100*float64(c.abyssal.GetStacks())
	}
	return mult
}

// registerHorrorbolt is Horrorbolt. With Yawning Decay, three casts make the next that hits deal
// half its damage again over 3 sec, added to what's left of the last. That cast is the first of the
// next three.
func (c *Cultist) registerHorrorbolt(a *coac.Ability) {
	decay := c.has(yawningDecay)
	if decay {
		c.registerYawningDecay()
	}
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		ready := decay && c.yawning.GetStacks() >= c.yawning.MaxStacks
		result := spell.CalcDamage(sim, target, damage(sim, spell, a, 0), spell.OutcomeMagicHitAndCrit)
		if ready && result.Damage > 0 {
			c.yawning.Deactivate(sim)
			stack(sim, c.yawning)
			c.addYawningDecay(sim, target, result.Damage/2)
		} else if decay && !ready {
			stack(sim, c.yawning)
		}
		spell.DealDamage(sim, result)
	}
	c.horrorbolt = c.g.RegisterSpell(config)
}

func (c *Cultist) registerYawningDecay() {
	stacks := c.spells.Spell(yawningDecayStacks)
	c.yawning = c.g.RegisterAura(core.Aura{
		Label:     "Yawning Decay",
		ActionID:  core.ActionID{SpellID: yawningDecayStacks},
		Duration:  c.duration(yawningDecayStacks),
		MaxStacks: int32(stacks.StackAmount),
	})
	a := c.ability(c.spells.Spell(yawningDecayDot))
	n, period, _ := a.Ticks(0)
	c.yawningDots = make([]float64, len(c.g.Env.AllUnits))
	config := triggered(c.hitSpell(a, a))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Yawning Decay (damage)"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			left := &c.yawningDots[target.UnitIndex]
			tick := *left / float64(dot.MaxTicksRemaining()+1)
			*left -= tick
			dot.Spell.CalcAndDealPeriodicDamage(sim, target, resolved(dot.Spell, target, tick), dot.OutcomeTick)
		},
	}
	c.yawningDot = c.g.RegisterSpell(config)
}

// addYawningDecay is AscensionCultist::Accumulate: the damage joins what the target's dot has left,
// and the dot starts over.
func (c *Cultist) addYawningDecay(sim *core.Simulation, target *core.Unit, amount float64) {
	dot := c.yawningDot.Dot(target)
	if !dot.IsActive() {
		c.yawningDots[target.UnitIndex] = 0
	}
	c.yawningDots[target.UnitIndex] += amount
	dot.ApplyOrRefresh(sim)
}

// registerWrath is Wrath of the Black Empire: 20 Insanity. Each cast opens a void portal with
// Apocalyptic Skies, or after the first with Sunderer of Realities, which also has each Wrath
// within 15 sec of the last deal 15% more than it did.
func (c *Cultist) registerWrath(a *coac.Ability) {
	config := c.hitSpell(a, a)
	perStack := 0.0
	if c.has(sundererOfRealities) {
		s := c.spells.Spell(sundererStacks)
		perStack = c.value(sundererStacks, 1) / 100
		c.sunderer = c.g.RegisterAura(core.Aura{
			Label:     "Sunderer of Realities",
			ActionID:  core.ActionID{SpellID: sundererStacks},
			Duration:  c.duration(sundererStacks),
			MaxStacks: int32(s.StackAmount),
		})
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.spend(sim, 20)
		mult := 1.0
		portal := c.has(apocalypticSkies)
		if c.sunderer != nil && c.sunderer.IsActive() {
			mult += perStack * float64(c.sunderer.GetStacks())
			portal = true
		}
		with(spell, mult, func() {
			spell.CalcAndDealDamage(sim, target, damage(sim, spell, a, 0), spell.OutcomeMagicHitAndCrit)
		})
		if portal {
			c.openPortal(sim, target)
		}
		if c.sunderer != nil {
			stack(sim, c.sunderer)
		}
	}
	c.wrath = c.g.RegisterSpell(config)
}

// registerShock is Eldritch Shock on an enemy: its hit is 808045, always a crit at 60 Insanity with
// Twilight Horror, which also takes its cooldown off.
func (c *Cultist) registerShock(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(shockDamage))
	config := c.hitSpell(a, hit)
	config.ProcMask |= core.ProcMaskSuppressedProc
	horror := c.has(twilightHorror)
	targets := 1
	if c.has(voidAugmentation) {
		targets = 3
	}
	if horror {
		config.Cast.CD, config.Cast.SharedCD = core.Cooldown{}, core.Cooldown{}
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		outcome := c.instill(sim, spell)
		if horror && c.stacks() >= highInsanity {
			outcome = c.guaranteedCrit(spell, spell.OutcomeMagicHitAndCrit)
		}
		c.spend(sim, 20)
		for _, t := range c.enemies(target, targets) {
			spell.CalcAndDealDamage(sim, t, damage(sim, spell, hit, 0), outcome)
		}
	}
	c.g.RegisterSpell(config)
}

// guaranteedCrit is the outcome with a crit for every hit that lands.
func (c *Cultist) guaranteedCrit(spell *core.Spell, outcome core.OutcomeApplier) core.OutcomeApplier {
	return func(sim *core.Simulation, result *core.SpellResult, table *core.AttackTable) {
		const sure = 1000 * core.CritRatingPerCritChance
		spell.BonusCritRating += sure
		outcome(sim, result, table)
		spell.BonusCritRating -= sure
	}
}

// registerSanityTap is Sanity Tap: 20 Insanity for a share of the missing mana.
func (c *Cultist) registerSanityTap(a *coac.Ability) {
	config := c.utility(a)
	metrics := c.g.NewManaMetrics(a.ActionID())
	share := a.Value(1) / 100
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.spend(sim, 20)
		c.g.AddMana(sim, share*(c.g.MaxMana()-c.g.CurrentMana()), metrics)
	}
	c.g.RegisterSpell(config)
}

// registerCorruptMind is Corrupt Mind with Eldritch Screams, which puts Mind Rot on the target and the enemies near it. Without
// the talent it does nothing to a raid boss, which can't be feared.
func (c *Cultist) registerCorruptMind(a *coac.Ability) {
	if !c.has(eldritchScreams) {
		return
	}
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		for _, enemy := range c.enemies(target, 0) {
			c.mindRots.Get(enemy).Activate(sim)
		}
	}
	c.g.RegisterSpell(config)
}

// registerSatiate is Satiate: a 6 sec channel that gives a share of maximum mana and 5 Insanity every
// half second.
func (c *Cultist) registerSatiate(a *coac.Ability) {
	n, period, _ := a.Ticks(0)
	share := c.value(satiateTick, 0) / 100
	insanity := int32(c.spells.Spell(satiateInsanity).Effects()[0].Misc)
	metrics := c.g.NewManaMetrics(a.ActionID())
	config := c.utility(a)
	config.Flags |= core.SpellFlagChanneled
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Satiate"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, _ *core.Unit, _ *core.Dot) {
			c.g.AddMana(sim, share*c.g.MaxMana(), metrics)
			c.g.Resource.Add(sim, insanity)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) { spell.Dot(target).Apply(sim) }
	c.g.RegisterSpell(config)
}

// registerRestoreSanity is Restore Sanity, which ends Total Madness and takes all the Insanity. It
// can only be cast on a Cultist in Total Madness (its TargetAuraSpell).
func (c *Cultist) registerRestoreSanity(a *coac.Ability) {
	config := c.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return c.madness.IsActive() }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.madness.Deactivate(sim)
	}
	c.g.RegisterSpell(config)
}

// utility is the config of a spell that deals no damage: its cast, cost and gate.
func (c *Cultist) utility(a *coac.Ability) core.SpellConfig {
	config := c.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = c.gate(a.Spell, c.g.Resource.Gate(int32(a.ID), nil))
	if !c.g.HasManaBar() {
		config.ManaCost = core.ManaCostOptions{}
	}
	return config
}

// registerVoidShield is Void Shield on the Cultist: nothing hits it in the sim, so it's only its
// cost, its GCD and the 15 sec of Wracked Mind before another.
func (c *Cultist) registerVoidShield(a *coac.Ability) {
	wracked := c.g.RegisterAura(core.Aura{
		Label:    "Wracked Mind",
		ActionID: core.ActionID{SpellID: wrackedMind},
		Duration: c.duration(wrackedMind),
	})
	config := c.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !wracked.IsActive() }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { wracked.Activate(sim) }
	c.g.RegisterSpell(config)
}

// registerWhispers are the class's 30 min buffs, of which an ally holds one from each Cultist. What
// they give is counted before the fight, from the class buffs switched on (coac.ClassBuff), so a
// cast here is only its cost and GCD, and none is cast while one is up.
func (c *Cultist) registerWhispers() {
	up := c.g.RegisterAura(core.Aura{Label: "Whispers", Duration: 30 * time.Minute})
	for _, b := range c.g.Coac.ClassBuffs {
		if c.isWhisper(b.Spell) {
			core.MakePermanent(up)
		}
	}
	for _, id := range c.g.Coac.LearnedSpells(c.spells) {
		if !c.isWhisper(id) {
			continue
		}
		config := c.utility(c.ability(c.spells.Spell(id)))
		config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !up.IsActive() }
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { up.Activate(sim) }
		c.g.RegisterSpell(config)
	}
}

// isWhisper says whether the spell is a Whispers buff, by the family flag Shadow Words changes.
func (c *Cultist) isWhisper(id int) bool {
	s := c.spells.Spell(id)
	return s != nil && s.SpellFamilyName == familyCultist && s.SpellFamilyFlags[2]&0x10 != 0
}

// registerDarkwither is Darkwither, whose ticks can crit with Blessing of C'Thun.
func (c *Cultist) registerDarkwither(a *coac.Ability) {
	config := c.hitSpell(a, a)
	config.Dot = c.dot(a, 0, c.has(blessingOfCthun))
	config.ApplyEffects = applyDot(nil)
	c.g.RegisterSpell(config)
}

// registerDevastation is Eldritch Devastation, a channel on its target that chains to four others.
// Its ticks can crit with Corrupting Whispers or Blessing of C'Thun, whose ABILITY_PERIODIC_CRIT
// masks both cover it.
func (c *Cultist) registerDevastation(a *coac.Ability) {
	config := c.hitSpell(a, a)
	config.Flags |= core.SpellFlagChanneled
	config.Dot = c.dot(a, 0, c.has(corruptingWhispers) || c.has(blessingOfCthun))
	tick := config.Dot.OnTick
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		for _, t := range c.enemies(target, a.Targets(0)) {
			tick(sim, t, dot)
		}
	}
	config.ApplyEffects = applyDot(nil)
	c.g.RegisterSpell(config)
}

// registerSuppression is Psychic Suppression, a channel that has its target take 15% more damage
// from everyone for 5 sec.
func (c *Cultist) registerSuppression(a *coac.Ability) {
	mult := 1 + c.value(suppressionDebuff, 0)/100
	c.suppressed = c.targetAuras("Psychic Suppression", suppressionDebuff, func(t *core.Unit, aura *core.Aura) {
		aura.OnGain = func(*core.Aura, *core.Simulation) { t.PseudoStats.DamageTakenMultiplier *= mult }
		aura.OnExpire = func(*core.Aura, *core.Simulation) { t.PseudoStats.DamageTakenMultiplier /= mult }
	})
	config := c.hitSpell(a, a)
	config.Flags |= core.SpellFlagChanneled
	config.Dot = c.dot(a, 0, false)
	config.Dot.Aura.OnExpire = func(aura *core.Aura, sim *core.Simulation) {
		c.suppressed.Get(aura.Unit).Deactivate(sim)
	}
	config.ApplyEffects = applyDot(func(sim *core.Simulation, target *core.Unit) {
		c.suppressed.Get(target).Activate(sim)
	})
	c.suppression = c.g.RegisterSpell(config)
}

// registerAncientCurse is Ancient Curse: a hit now and a bigger one (354191) 4.9 sec later.
func (c *Cultist) registerAncientCurse(a *coac.Ability) {
	later := c.ability(c.spells.Spell(curseDelayed))
	delayed := triggered(c.hitSpell(later, later))
	delayed.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, damage(sim, spell, later, 0), spell.OutcomeMagicHitAndCrit)
	}
	second := c.g.RegisterSpell(delayed)

	after := time.Duration(a.Effect(2).Value()) * time.Millisecond
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealDamage(sim, target, damage(sim, spell, a, 0), spell.OutcomeMagicHitAndCrit)
		if result.Landed() {
			scheduled(sim, after, func(sim *core.Simulation) { second.Cast(sim, target) })
		}
	}
	c.g.RegisterSpell(config)
}

// registerHourOfTwilight is Hour of Twilight: a channel that opens a void portal at once and every
// 1.5 sec.
func (c *Cultist) registerHourOfTwilight(a *coac.Ability) {
	n, period, atStart := a.Ticks(2)
	config := c.utility(a)
	config.Flags |= core.SpellFlagChanneled
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Hour of Twilight"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick:        func(sim *core.Simulation, target *core.Unit, _ *core.Dot) { c.openPortal(sim, target) },
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.Dot(target).Apply(sim)
		if atStart {
			c.openPortal(sim, target)
		}
	}
	c.g.RegisterSpell(config)
}
