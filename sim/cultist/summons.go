package cultist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Cultist's summons and Presences. A summon's damage uses the owner's spell power, attack power
// and spell modifiers, but what else it takes from the owner depends on its kind:
//
//   - The Old God tentacles are totems to the server (SummonProperties 63): they have the owner's
//     damage done (the tuning auras, Corrupting Whispers...) and spell hit, but 5% crit of their own.
//   - A void portal is a guardian: no damage done, hit or crit of the owner's.
//
// Neither is the character, so what it hits for procs nothing of the character's. Unrelenting Void,
// which raises the damage the target takes from the character, raises its spells' too (the
// summons the script tracks), but not a melee swing's.

// summonCrit is a creature's crit chance with spells.
const summonCrit = 0.05

// tentacleTuning is what the server multiplies the Tentacle of C'Thun's hits by, to match Ascension
// live's (ADR 0039 of live-2026-12-20).
const tentacleTuning = 2.0

// tentacleFirstHit is when a Tentacle of C'Thun first hits: it starts channeling Mental Assault 0.1
// sec after it comes, and that ticks every 1.5 sec.
const tentacleFirstHit = 100 * time.Millisecond

type summons struct {
	// The Tentacle of C'Thun's aura on the character while it's out, and its hits.
	tentacle       *core.Aura
	tentacleHit    *core.Spell
	tentacleAction *core.PendingAction
	tentacleCast   *core.Spell
	// A tentacle's Eldritch Command.
	command *core.Spell
	// Eldritch Obelisk's aura while it stands.
	obeliskUp *core.Aura

	portal *core.Spell
	// What each of the portal's three spells deals.
	portalHits []portalHit

	presences map[int]*core.Aura
	// The Presence switched on in the planner, which the fight starts in; 0 for none.
	startPresence int
	cthunHaste    *core.Aura
	yoggHit       *core.Spell
	ground        *core.Spell
}

type portalHit struct {
	after  time.Duration
	crit   float64
	mult   func() float64
	damage func(sim *core.Simulation, spell *core.Spell) float64
	// How many enemies it hits, 0 for all.
	targets int
}

func (c *Cultist) registerSummons() {
	c.registerPresences()
	if c.has(apocalypticSkies) || c.has(sundererOfRealities) || c.has(depthsOfMadness) || c.has(hourOfTwilight) {
		c.registerPortal()
	}
}

func (c *Cultist) resetSummons(sim *core.Simulation) {
	c.tentacleAction = nil
	if c.startPresence != 0 {
		c.presences[c.startPresence].Activate(sim)
	}
}

// summonOutcome is the outcome of a summon's hit: its own crit chance, for 1.5 times the damage, and
// the owner's spell hit for a tentacle only.
func (c *Cultist) summonOutcome(spell *core.Spell, crit float64, ownersHit bool) core.OutcomeApplier {
	critBonus := 0.5
	if ownersHit && c.has(eyeOfNzoth) {
		crit += c.value(eyeOfNzoth, 0) / 100
		critBonus *= 1 + c.value(eyeOfNzoth, 1)/100
	}
	return func(sim *core.Simulation, result *core.SpellResult, table *core.AttackTable) {
		miss := table.BaseSpellMissChance
		if ownersHit {
			miss = spell.SpellChanceToMiss(table)
		}
		metrics := &spell.SpellMetrics[result.Target.UnitIndex]
		switch {
		case sim.RandomFloat("Summon Hit") < miss:
			result.Outcome = core.OutcomeMiss
			result.Damage = 0
			metrics.Misses++
		case sim.RandomFloat("Summon Crit") < crit:
			result.Outcome = core.OutcomeCrit
			result.Damage *= 1 + critBonus
			metrics.Crits++
		default:
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}

// fromSummon is a summon's melee damage with what the target takes more from the character
// (Unrelenting Void) taken back out: the summon isn't the character, and the script raises only its
// spells.
func (c *Cultist) fromSummon(target *core.Unit, amount float64) float64 {
	return amount / c.g.AttackTables[target.UnitIndex].DamageTakenMultiplier
}

// tentacleMultiplier is what Corruptor's Gaze and Eldritch Obelisk multiply a tentacle's damage by.
func (c *Cultist) tentacleMultiplier() float64 {
	mult := 1.0
	if c.has(corruptorsGaze) {
		mult *= 1 + c.value(corruptorsGaze, 0)/100
	}
	return mult * c.obeliskMultiplier()
}

// tentacleSpell is the config of a spell a tentacle hits with.
func (c *Cultist) tentacleSpell(a *coac.Ability) core.SpellConfig {
	config := triggered(c.hitSpell(a, a))
	config.Flags |= core.SpellFlagNoOnDamageDealt
	return config
}

// registerTentacleOfCthun is Tentacle of C'Thun: a tentacle that hits every 1.5 sec while it's out,
// for free over 60 Insanity. A new one takes the last one's place.
func (c *Cultist) registerTentacleOfCthun(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(tentacleDamage))
	// Its base value is scaled to the owner's level (cultist_scaling's CthunDamage).
	level := float64(c.g.Coac.Level)
	scale := 0.0267291844060354 + 0.0048541098014737*level + 0.0001859597762293*level*level

	config := c.tentacleSpell(hit)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		sp, ap := hit.Coefficients(0, false)
		amount := (hit.Roll(sim, 0)*scale + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()) * tentacleTuning * c.tentacleMultiplier()
		spell.CalcAndDealDamage(sim, target, amount, c.summonOutcome(spell, summonCrit, true))
		c.tentacleDealt(sim)
	}
	c.tentacleHit = c.g.RegisterSpell(config)
	if c.has(eldritchCommand) {
		c.registerCommand()
	}

	length := c.duration(a.ID)
	const period = 1500 * time.Millisecond
	c.tentacle = c.g.RegisterAura(core.Aura{
		Label:    "Tentacle of C'Thun",
		ActionID: core.ActionID{SpellID: int32(a.ID), Tag: 1},
		Duration: length,
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			if c.tentacleAction != nil {
				c.tentacleAction.Cancel(sim)
				c.tentacleAction = nil
			}
		},
	})
	cast := c.utility(a)
	// Over 60 Insanity it costs nothing (SpellInfo::CalcPowerCost).
	free := false
	gate := cast.ExtraCastCondition
	cast.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		if over := c.stacks() > highInsanity; over != free {
			free = over
			// Beside whatever else changes its cost (Deep Secrets).
			if free {
				c.tentacleCast.CostMultiplier--
			} else {
				c.tentacleCast.CostMultiplier++
			}
		}
		return !c.tentacle.IsActive() && !c.thoughtseizing() && (gate == nil || gate(sim, target))
	}
	c.g.RegisterResetEffect(func(*core.Simulation) { free = false })
	cast.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.tentacle.Deactivate(sim)
		if c.yshaarj != nil {
			c.yshaarj.Deactivate(sim)
		}
		c.tentacle.Activate(sim)
		scheduled(sim, tentacleFirstHit, func(sim *core.Simulation) {
			c.tentacleAction = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				NumTicks: int((length - tentacleFirstHit) / period),
				OnAction: func(sim *core.Simulation) { c.tentacleHit.Cast(sim, c.g.CurrentTarget) },
			})
		})
	}
	c.tentacleCast = c.g.RegisterSpell(cast)
}

// registerCommand is Eldritch Command: the tentacle that's out blasts the Gaze's target.
func (c *Cultist) registerCommand() {
	a := c.ability(c.spells.Spell(commandDamage))
	config := c.tentacleSpell(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		amount := damage(sim, spell, a, 0) * c.tentacleMultiplier()
		spell.CalcAndDealDamage(sim, target, amount, c.summonOutcome(spell, summonCrit, true))
		c.tentacleDealt(sim)
	}
	c.command = c.g.RegisterSpell(config)
}

func (c *Cultist) commandTentacle(sim *core.Simulation, target *core.Unit) {
	if c.command != nil && c.tentacleOut() {
		c.command.Cast(sim, target)
	}
}

// tentacleOut says whether an Old God tentacle is out, of C'Thun, N'Zoth or Y'shaarj.
func (c *Cultist) tentacleOut() bool {
	return c.tentacle != nil && c.tentacle.IsActive() || c.yshaarj != nil && c.yshaarj.IsActive() || c.thoughtseizing()
}

// registerPortal is the void portal (Apocalyptic Skies): it casts one of Gaze of C'Thun, Horrorbolt
// and Obliteration Beam, at random, once. The three are one line in the results.
func (c *Cultist) registerPortal() {
	gaze, gazeHit := c.g.Ability(gazeOfCthun), c.ability(c.spells.Spell(gazeDamage))
	bolt := c.ability(c.g.Ability(horrorbolt).Spell)
	beam, beamHit := c.g.Ability(obliterationBeam), c.ability(c.spells.Spell(beamDamage))
	crit := func(a *coac.Ability) float64 {
		return summonCrit + a.Mods.Apply(coac.SpellModCriticalChance, 0)/100
	}
	one := func() float64 { return 1 }
	c.portalHits = []portalHit{
		{after: tentacleFirstHit, crit: crit(gazeHit), mult: one, targets: gaze.Targets(0), damage: func(sim *core.Simulation, spell *core.Spell) float64 {
			return c.gazeHit(sim, spell, gaze, gazeHit) * gazeHit.DamageMultiplier(false)
		}},
		{after: tentacleFirstHit + bolt.CastTime(), crit: crit(bolt), mult: one, targets: 1, damage: func(sim *core.Simulation, spell *core.Spell) float64 {
			return damage(sim, spell, bolt, 0) * bolt.DamageMultiplier(false)
		}},
		{after: tentacleFirstHit, crit: crit(beamHit), mult: c.beamMultiplier, damage: func(sim *core.Simulation, spell *core.Spell) float64 {
			return c.beamHit(sim, spell, beam, beamHit) * beamHit.DamageMultiplier(false)
		}},
	}

	config := triggered(c.hitSpell(bolt, bolt))
	config.ActionID = core.ActionID{SpellID: apocalypticSkiesHit}
	config.DamageMultiplier = 1
	config.BonusCritRating = 0
	config.Flags |= core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
	c.portal = c.g.RegisterSpell(config)
}

// openPortal summons a void portal at the target.
func (c *Cultist) openPortal(sim *core.Simulation, target *core.Unit) {
	c.portal.Cast(sim, target)
	hit := &c.portalHits[int(sim.RandomFloat("Void Portal")*float64(len(c.portalHits)))]
	scheduled(sim, hit.after, func(sim *core.Simulation) {
		spell := c.portal
		for _, t := range c.enemies(target, hit.targets) {
			amount := hit.damage(sim, spell) * hit.mult()
			spell.CalcAndDealDamage(sim, t, amount, c.summonOutcome(spell, hit.crit, false))
		}
	})
}

// registerPresences are the Presences, of which one is up at a time. Each procs from the damage the
// character deals (procs.go).
func (c *Cultist) registerPresences() {
	c.presences = map[int]*core.Aura{}
	for _, id := range []int{presenceCthun, presenceYogg, presenceYshaarj, presenceNzoth} {
		if !c.has(id) {
			continue
		}
		s := c.spells.Spell(id)
		aura := c.g.RegisterAura(core.Aura{
			Label:    s.SpellName,
			ActionID: core.ActionID{SpellID: int32(id)},
			Duration: core.NeverExpires,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, other := range c.presences {
					if other != aura {
						other.Deactivate(sim)
					}
				}
			},
		})
		c.presences[id] = aura
		config := c.utility(c.ability(s))
		config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !aura.IsActive() }
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
		c.g.RegisterSpell(config)
	}
	for _, b := range c.g.Coac.ClassBuffs {
		if c.presences[c.spells.FirstRank(b.ID)] != nil {
			c.startPresence = c.spells.FirstRank(b.ID)
		}
	}

	haste := 1 + c.value(presenceCthunHaste, 0)/100
	c.cthunHaste = c.g.RegisterAura(core.Aura{
		Label:    "Presence of C'Thun (haste)",
		ActionID: core.ActionID{SpellID: presenceCthunHaste},
		Duration: c.duration(presenceCthunHaste),
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			c.g.MultiplyCastSpeed(haste)
			c.g.MultiplyAttackSpeed(sim, haste)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			c.g.MultiplyCastSpeed(1 / haste)
			c.g.MultiplyAttackSpeed(sim, 1/haste)
		},
	})

	yogg := c.ability(c.spells.Spell(presenceYoggDamage))
	config := triggered(c.hitSpell(yogg, yogg))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, damage(sim, spell, yogg, 1), spell.OutcomeMagicHitAndCrit)
	}
	c.yoggHit = c.g.RegisterSpell(config)

	// Despoiled Ground ticks on a 3 sec beat. A new patch over the last keeps the beat and lasts its own
	// 12 sec. Its numbers are those of Presence of Y'Shaarj's curse (807632), which the server sets the
	// ground's to (ApplyContracts) and takes its length from.
	curse := c.ability(c.spells.Spell(despoiledCurse))
	config = triggered(c.hitSpell(curse, curse))
	config.ActionID = core.ActionID{SpellID: despoiledGround}
	config.Dot = c.dot(curse, 0, false)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.Dot(target).ApplyOrRefresh(sim)
	}
	c.ground = c.g.RegisterSpell(config)
}

func (c *Cultist) presenceUp(id int) bool {
	aura := c.presences[id]
	return aura != nil && aura.IsActive()
}
