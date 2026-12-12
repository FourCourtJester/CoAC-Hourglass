package chronomancer

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The spells every Chronomancer has. Each is registered when the character has it, so the generic
// player leaves it alone; its other spells (buffs, utility) stay the generic player's.
type abilities struct {
	unmake, discordance *core.Spell
	unmakeTicks         *periodic
	decompositionTicks  *periodic
	hastened            *core.Aura
	hastenCast          *core.Spell
	// Time Out!, in which the character can do nothing.
	stasis *core.Aura
	// What the family mask of Impeccable Timing covers; nil without the talent.
	crits *coac.SpellEffect
}

func (c *Chronomancer) registerAbilities() {
	c.buildEach(map[int]func(*coac.Ability){
		unmake:             c.registerUnmake,
		decomposition:      c.registerDecomposition,
		discordance:        c.registerDiscordance,
		gravityBomb:        c.registerGravityBomb,
		pastMistakes:       c.registerPastMistakes,
		hasten:             c.registerHasten,
		timeOut:            c.registerTimeOut,
		timerend:           c.registerTimerend,
		meltReality:        c.registerMeltReality,
		chromaticShard:     c.registerChromaticShard,
		incarnationOfChaos: c.registerIncarnation,
		wandOfTime:         c.registerWandOfTime,
		epoch:              c.registerEpoch,
		ripple:             c.registerRipple,
		aeonOfOblivion:     c.registerAeon,
		aeonOfRenewal:      c.registerAeon,
		aeonResilience:     c.registerAeon,
		aeonProtection:     c.registerAeon,
		artificersWand:     c.registerArtificersWand,
		shatterEcho:        c.registerShatterEcho,
		arcCollision:       c.registerArcCollision,
		singularityCore:    c.registerSingularityCore,
		paradoxCannon:      c.registerParadoxCannon,
		fluxEmitter:        func(a *coac.Ability) { c.registerContinuum(a, fluxEmitter, nil) },
		aetherCompression:  func(a *coac.Ability) { c.registerContinuum(a, aetherCompression, nil) },
	})
	c.registerUpkeep()
}

// periodicCrits says whether the spell's periodic damage can crit: with Impeccable Timing, for the
// spells its ABILITY_PERIODIC_CRIT masks.
func (c *Chronomancer) periodicCrits(s *coac.Spell) bool {
	return c.crits != nil && s.Affects(familyChronomancer, c.crits.ClassMask)
}

// castDamaging is what casting a damage spell does besides its damage: Infinite Power.
func (c *Chronomancer) castDamaging(sim *core.Simulation) {
	c.empower(sim)
}

// registerUnmake is Unmake: 7 ticks in 1.5 sec, the first as it lands. On a target with the caster's
// Timerend, Infinite Keeper has it erupt in a vortex.
func (c *Chronomancer) registerUnmake(a *coac.Ability) {
	p := c.newPeriodic(a)
	p.bursting(func() bool { return up(c.gift) })
	config := c.hitSpell(a, a)
	config.Dot = p.dot(nil)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if c.paradox != nil {
			c.paradox.Deactivate(sim)
		}
		c.castDamaging(sim)
		if !c.lands(sim, target, spell) {
			return
		}
		p.apply(sim, target)
		c.eruptKeeper(sim, target)
	}
	p.spell = c.g.RegisterSpell(config)
	c.unmake, c.unmakeTicks = p.spell, p
}

// lands rolls the hit of a spell that only puts up its debuff.
func (c *Chronomancer) lands(sim *core.Simulation, target *core.Unit, spell *core.Spell) bool {
	result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
	landed := result.Landed()
	spell.DealOutcome(sim, result)
	return landed
}

// registerDecomposition is Decomposition, which consumes the Echo Fragments there are to deal more, and
// which Magic Erosion has make its target easier to hit.
func (c *Chronomancer) registerDecomposition(a *coac.Ability) {
	p := c.newPeriodic(a)
	p.accelerating()
	config := c.hitSpell(a, a)
	config.Dot = p.dot(func() float64 { return 1 + c.value(echoFragment, 0)/100*c.consumed })
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.consumed = c.fragments()
		c.g.Resource.Add(sim, -int32(c.consumed))
		c.castDamaging(sim)
		if !c.lands(sim, target, spell) {
			return
		}
		p.apply(sim, target)
		if c.erosion != nil {
			c.erosion.Get(target).Activate(sim)
		}
	}
	p.spell = c.g.RegisterSpell(config)
	c.decompositionTicks = p
}

// registerDiscordance is Discordance, on its target and the enemies it jumps to. Chronological makes
// one instant, which Excruciating Discord has always crit.
func (c *Chronomancer) registerDiscordance(a *coac.Ability) {
	sure := c.has(excruciatingDiscord)
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if c.has(cavernsOfTime) {
			c.g.Resource.Add(sim, 1)
		}
		outcome := spell.OutcomeMagicHitAndCrit
		if up(c.chronological) {
			if sure {
				outcome = alwaysCrits(spell)
			}
			c.chronological.Deactivate(sim)
		}
		c.castDamaging(sim)
		for _, t := range c.enemies(target, a.Targets(0)) {
			spell.CalcAndDealDamage(sim, t, a.Damage(sim, spell, 0, false), outcome)
		}
	}
	c.discordance = c.g.RegisterSpell(config)
}

// registerGravityBomb is Gravity Bomb: 6 sec after it lands, or 3 with Chaos Omen, it explodes on
// every enemy near its target.
func (c *Chronomancer) registerGravityBomb(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(gravityBombHit))
	sp, rap := hit.Coefficients(0, false)
	explosion := triggered(c.hitSpell(hit, hit))
	explosion.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, hit.Targets(0)) {
			base := hit.Roll(sim, 0) + sp*spell.SpellPower() + rap*spell.RangedAttackPower(t)
			spell.CalcAndDealDamage(sim, t, base, spell.OutcomeMagicHitAndCrit)
		}
	}
	bomb := c.g.RegisterSpell(explosion)

	fuse := length(a)
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if c.lands(sim, target, spell) {
			scheduled(sim, fuse, func(sim *core.Simulation) { bomb.Cast(sim, target) })
		}
	}
	c.g.RegisterSpell(config)
}

// registerPastMistakes is Past Mistakes: the target takes 20% more magic damage from the character.
func (c *Chronomancer) registerPastMistakes(a *coac.Ability) {
	auras := c.targetAuras("Past Mistakes", a.ID, func(t *core.Unit, aura *core.Aura) { c.damageTaken(t, aura, a.Value(0)) })
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) { auras.Get(target).Activate(sim) }
	c.g.RegisterSpell(config)
}

// registerHasten is Hasten, cast on the character itself.
func (c *Chronomancer) registerHasten(a *coac.Ability) {
	c.hastened = c.hasteBuff("Hasten", a.ID, a.Value(2), true)
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.hastened.Activate(sim) }
	c.hastenCast = c.g.RegisterSpell(config)
}

// registerTimeOut is Time Out!: a stasis that gives a share of maximum mana at once and more every
// half second, in which the character does nothing else.
func (c *Chronomancer) registerTimeOut(a *coac.Ability) {
	every := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(1).Amplitude))) * time.Millisecond
	atOnce, each := a.Value(2)/100, a.Value(1)/100
	if c.has(nozdormusGaze) {
		// The server has the talent take from each tick, not from the stasis (ApplyAscensionChronomancerTalentContracts).
		atOnce += c.value(nozdormusMana, 0) / 100
		each += c.value(nozdormusGaze, 0) / 100
	}
	metrics := c.g.NewManaMetrics(a.ActionID())
	c.stasis = c.buff("Time Out!", a.ID)
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.stasis.Activate(sim)
		c.g.AddMana(sim, atOnce*c.g.MaxMana(), metrics)
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period:   every,
			NumTicks: int(c.stasis.Duration / every),
			OnAction: func(sim *core.Simulation) { c.g.AddMana(sim, each*c.g.MaxMana(), metrics) },
		})
	}
	c.g.RegisterSpell(config)
}

// registerLocks has the character cast nothing in a stasis, and nothing but Chromatic Shard in a Time
// Loop.
func (c *Chronomancer) registerLocks() {
	c.g.OnSpellRegistered(func(spell *core.Spell) {
		if !spell.Flags.Matches(core.SpellFlagAPL) {
			return
		}
		shard := c.isShard(spell.ActionID)
		cond := spell.ExtraCastCondition
		spell.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
			if up(c.stasis) || c.loop != nil && up(c.loop.aura) && !shard {
				return false
			}
			return cond == nil || cond(sim, target)
		}
	})
}

// registerUpkeep are the buffs the character puts on its allies. The sim has none, so a cast is only
// its mana and its GCD, and none is cast while one of its kind is up: a Wisdom, Accelerate or
// Decelerate, and Infinite Shield, which no hit wears down. A Wisdom switched on in the planner is up
// from the start, and counted on the character sheet.
func (c *Chronomancer) registerUpkeep() {
	for _, kind := range []struct {
		label string
		ids   []int
	}{
		{"Wisdom", []int{chromiesWisdom, nozdormusWisdom, greaterChromiesWisdom, greaterNozdormusWisdom}},
		{"Accelerate/Decelerate", []int{accelerate, decelerate}},
		{"Infinite Shield", []int{infiniteShield}},
	} {
		ids := kind.ids
		lasts := c.duration(ids[0])
		kept := c.g.RegisterAura(core.Aura{Label: kind.label, Duration: lasts})
		for _, b := range c.g.Coac.ClassBuffs {
			if slices.Contains(ids, b.ID) {
				core.MakePermanent(kept)
			}
		}
		for _, id := range c.g.Coac.LearnedSpells(c.spells) {
			if !slices.Contains(ids, c.spells.FirstRank(id)) {
				continue
			}
			config := c.utility(c.ability(c.spells.Spell(id)))
			config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !kept.IsActive() }
			config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { kept.Activate(sim) }
			c.g.RegisterSpell(config)
		}
	}
}
