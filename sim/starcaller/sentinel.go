package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Sentinel: the archer. Huntress Shot and Starcall put up stars, Starfire Shot, Trueshot and Lunar
// Lance consume them (AscensionStarcallerAbilities.cpp).
type sentinel struct {
	burn *periodic

	drawnString *core.Aura
	// Exemplary Draw's and On The Hunt's debuffs.
	drawn, hunted core.AuraArray
	cascade       *core.Aura
	sight         *core.Aura
	wisp          *core.Spell

	arrows    *core.Aura
	arrowHit  *core.Spell
	arrowsCut time.Duration

	// The Starfire Shots cast towards Starfire Barrage, and the Barrage that's ready.
	barrageStacks, barrageReady *core.Aura
	barrage                     *core.Spell
	barrageTicks                *periodic

	freeHuntressShot *core.Spell

	shots charges
}

// sentinelPassives puts right what the character sheet reads of Sentinel's passives. The server gives 8% of
// Intellect as haste rating for Huntress Training where the data has 10% (ApplyContracts). Explosive
// Moonlight and Astral Archer raise ranged hit and crit alone, which the sim has no stat for: an archer
// only shoots, so its melee stats, which shots use, get them.
func (c *Starcaller) sentinelPassives() {
	if c.has(explosiveMoonlight) {
		c.g.AddStatDependency(stats.Intellect, stats.MeleeHit, c.value(explosiveMoonlight, 1)/100)
	}
	if c.has(astralArcher) {
		c.g.AddStatDependency(stats.Intellect, stats.MeleeCrit, c.value(astralArcher, 0)/100)
	}
	if c.has(huntressTraining) {
		c.g.AddStatDependency(stats.Intellect, stats.MeleeHaste, huntressHaste)
		c.g.AddStatDependency(stats.Intellect, stats.SpellHaste, huntressHaste)
	}
	if c.far() {
		c.g.PseudoStats.DamageDealtMultiplier *= 1 + c.value(c.rank(huntressOfElune2, huntressOfElune1), 1)/100
	}
}

// huntressHaste is what the server's value of Huntress Training is off the data's.
const huntressHaste = (8.0 - 10.0) / 100

// far says whether the archer stands more than 30 yards from its target, where Huntress of Elune has
// it deal more. Its bow reaches 40.
func (c *Starcaller) far() bool {
	return c.spec == SpecSentinel && c.rank(huntressOfElune1, huntressOfElune2) != 0
}

func (c *Starcaller) registerSentinel() {
	if c.has(loshoAmplify) {
		c.burn = c.damageOverTime(loshoBurn, 0)
	}
	if c.has(drawstring) || c.has(starfirePower) {
		c.drawnString = c.buff("Drawstring of Elune", drawstring)
	}
	if c.has(exemplaryDraw) {
		mult := 1 + c.value(exemplaryDrawDebuff, 0)/100
		c.drawn = c.targetAuras("Exemplary Draw", exemplaryDrawDebuff, func(t *core.Unit, aura *core.Aura) {
			aura.OnGain = func(*core.Aura, *core.Simulation) { magicTaken(t, mult) }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { magicTaken(t, 1/mult) }
		})
	}
	if c.has(cascade) {
		c.cascade = c.buff("Cascade", cascadeBuff)
	}
	if c.has(huntersSight) {
		c.sight = c.buff("Hunter's Sight", huntersSightBuff)
	}
	if c.has(onTheHunt) {
		c.hunted = c.targetAuras("On The Hunt", onTheHuntDebuff, func(*core.Unit, *core.Aura) {})
	}
	if c.has(unleashedWisps) {
		c.wisp = c.splash(unleashedWisp)
	}
	if c.has(barrageTalent) {
		c.registerBarrage()
	}
}

func (c *Starcaller) resetSentinel() { c.shots.reset() }

// magicTaken multiplies the magic damage the target takes from everyone.
func magicTaken(t *core.Unit, mult float64) {
	for school := stats.SchoolIndexArcane; school < stats.SchoolLen; school++ {
		if school != stats.SchoolIndexPhysical {
			t.PseudoStats.SchoolDamageTakenMultiplier[school] *= mult
		}
	}
}

// sentinelProcs are what damage procs for Sentinel.
func (c *Starcaller) sentinelProcs(sim *core.Simulation, h dealtHit) {
	if c.sight != nil && !h.auto && h.spell.SpellSchool.Matches(core.SpellSchoolArcane) && sim.Proc(c.chance(huntersSight), "Hunter's Sight") {
		c.sight.Activate(sim)
	}
	if !h.star {
		return
	}
	if c.wisp != nil && sim.Proc(c.chance(unleashedWisps), "Unleashed Wisps") {
		c.launched(func() { c.wisp.Cast(sim, h.target) })
	}
	if c.has(starGuidedArrows) && sim.Proc(c.chance(starGuidedArrows), "Star-Guided Arrows") {
		c.shots.restore(sim)
	}
}

// huntCost is what the talents and Hunter's Sight leave of Huntress Shot's and Trueshot's cost, the
// server's modifiers added up.
func (c *Starcaller) huntCost(free *core.Aura) float64 {
	left := 1.0
	if r := c.rank(enduringHunt2, enduringHunt1); r != 0 {
		left -= c.value(r, 1) / 100
	}
	if up(free) {
		left--
	}
	return left
}

// huntDamage is what Enduring Hunt multiplies Huntress Shot's and Trueshot's damage by. The data has
// it on another spell's mask, which the server corrects (ApplyContracts).
func (c *Starcaller) huntDamage() float64 {
	if r := c.rank(enduringHunt2, enduringHunt1); r != 0 {
		return 1 + c.value(r, 1)/100
	}
	return 1
}

// registerHuntressShot is Huntress Shot, which puts up a star, two more with Moon Priest's Lunar
// effect and one with Drawstring of Elune. Arrows In The Night has it strike three more enemies, and
// explode on each. Sentinel's Focus fires it for free, with the modifiers but none of them used up.
func (c *Starcaller) registerHuntressShot(a *coac.Ability) *core.Spell {
	weapon := a.Value(2) / 100
	lunar := false
	shoot := func(sim *core.Simulation, target *core.Unit, spell *core.Spell, sight bool) {
		n := 1
		if up(c.arrows) {
			n += int(c.value(arrowsInTheNight, 0)) - 1
		}
		mult := c.huntDamage()
		if sight {
			mult *= 1 + c.value(huntersSightBuff, 1)/100
		}
		for _, t := range c.enemies(target, n) {
			on := mult
			if c.hunted != nil {
				on *= 1 + c.value(onTheHuntDebuff, 0)/100*float64(c.hunted.Get(t).GetStacks())
			}
			landed := false
			with(spell, on, func() {
				base := c.amount(sim, spell, a, 0) + (c.bow(sim, spell, t)+a.Value(1))*weapon
				landed, _, _ = hit(sim, spell, a, t, base, 1)
			})
			if !landed {
				continue
			}
			stars := 1
			if lunar {
				stars += 2
			}
			if up(c.drawnString) {
				stars++
			}
			c.addStars(sim, t, stars)
			if up(c.arrows) {
				c.nest(func() { c.arrowHit.Cast(sim, t) })
			}
		}
	}

	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		lunar = c.has(moonPriestPassive) && c.useEclipse(sim)
		// The shot it made free uses it up, not the one that the shot's own hit may bring.
		sight := up(c.sight)
		if sight {
			c.sight.Deactivate(sim)
		}
		shoot(sim, target, spell, sight)
		lunar = false
	}
	spell := c.costsShare(config, a, 20, func() float64 { return c.huntCost(c.sight) })

	if c.has(sentinelsFocus) {
		free := triggered(c.hitSpell(a, a))
		free.ActionID = free.ActionID.WithTag(1)
		free.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			shoot(sim, target, spell, up(c.sight))
		}
		c.freeHuntressShot = c.g.RegisterSpell(free)
	}
	return spell
}

// registerStarfireShot is Starfire Shot, the bow's big hit, which consumes the target's stars. Its
// every third cast makes the next one Starfire Barrage, which needs no star and consumes none.
func (c *Starcaller) registerStarfireShot(a *coac.Ability) *core.Spell {
	weapon := a.Value(1) / 100
	flat := c.ability(c.spells.Spell(starfireFlat))
	config := c.hitSpell(a, a)
	starred := config.ExtraCastCondition
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return up(c.barrageReady) || starred(sim, target)
	}
	config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) {
		if up(c.barrageReady) {
			cast.GCD = 0
			cast.CastTime = c.barrageCast()
		}
		// Lunar Eclipse has every spell of its mask cast at once, whether or not it uses the Eclipse up.
		if up(c.eclipse) {
			cast.CastTime = 0
		}
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if up(c.barrageReady) {
			c.barrageReady.Deactivate(sim)
			c.barrage.Cast(sim, target)
			return
		}
		if c.has(starfirePower) && !up(c.drawnString) && sim.Proc(c.chance(starfirePower), "Starfire Power") {
			c.drawnString.Duration = starfirePowerLasts
			c.drawnString.Activate(sim)
			c.drawnString.Duration = c.duration(drawstring)
		}
		lunar := c.has(loshoAmplify) && c.useEclipse(sim)
		crit, critMult := c.againstBurning(target)
		landed := false
		withCrit(spell, crit, func() {
			base := c.bow(sim, spell, target)*weapon + a.ModValue(0, flat.Value(0)+c.statTerms(spell, a, 0))
			landed, _, _ = hit(sim, spell, a, target, base, critMult)
		})
		if landed {
			if lunar {
				c.burn.spell.Cast(sim, target)
			}
			if c.hunted != nil {
				stack(sim, c.hunted.Get(target))
			}
			if c.freeHuntressShot != nil && sim.Proc(c.chance(sentinelsFocus), "Sentinel's Focus") {
				c.launched(func() { c.freeHuntressShot.Cast(sim, target) })
			}
			c.consume(sim, target)
		}
		if c.barrageStacks != nil {
			stack(sim, c.barrageStacks)
			if c.barrageStacks.GetStacks() >= barrageNeeds {
				c.barrageStacks.Deactivate(sim)
				c.barrageReady.Activate(sim)
			}
		}
	}
	return c.g.RegisterSpell(config)
}

// Starfire Power's Drawstring of Elune lasts this long, and this many Starfire Shots make the next one
// a Starfire Barrage.
const (
	starfirePowerLasts = 5 * time.Second
	barrageNeeds       = 3
)

// againstBurning is the crit chance and the share of a crit that Tyrande's Training gives Starfire
// Shot and Trueshot against a burning target (BurningBonus).
func (c *Starcaller) againstBurning(target *core.Unit) (crit, critMult float64) {
	if c.has(tyrandesTraining) && c.burning(target) {
		return 25, 1.25
	}
	return 0, 1
}

// barrageCast is Starfire Barrage's cast time, with its modifiers, before haste.
func (c *Starcaller) barrageCast() time.Duration {
	return c.ability(c.spells.Spell(starfireBarrage)).CastTime()
}

// registerBarrage is Starfire Barrage: a hit, and ticks that each put up a star.
func (c *Starcaller) registerBarrage() {
	c.barrageStacks = c.g.RegisterAura(core.Aura{
		Label: "Starfire Barrage", ActionID: core.ActionID{SpellID: barrageStacks},
		Duration: c.duration(barrageStacks), MaxStacks: barrageNeeds,
	})
	c.barrageReady = c.buff("Starfire Barrage ready", barrageReady)
	c.barrageTicks = c.damageOverTime(barrageTicks, 0)
	c.barrageTicks.onTick = func(sim *core.Simulation, target *core.Unit) { c.addStars(sim, target, 1) }

	a := c.ability(c.spells.Spell(starfireBarrage))
	weapon := a.Value(1) / 100
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		base := (c.bow(sim, spell, target) + c.amount(sim, spell, a, 0)) * weapon
		if landed, _, _ := hit(sim, spell, a, target, base, 1); landed {
			c.barrageTicks.spell.Cast(sim, target)
		}
	}
	c.barrage = c.g.RegisterSpell(config)
}

// registerTrueshot is Trueshot: two charges of a shot at the target and the enemies near it, which
// consumes the stars on each.
func (c *Starcaller) registerTrueshot(a *coac.Ability) *core.Spell {
	a2 := c.ability(c.spells.Spell(a.Effect(0).Trigger))
	config := c.hitSpell(a, a2)
	config.Cast.CD = core.Cooldown{Timer: c.g.NewTimer(), Duration: time.Millisecond}
	starred := config.ExtraCastCondition
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return starred(sim, target) && c.starsLast(target, c.g.ApplyCastSpeed(a.CastTime()))
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.shots.use(sim)
		for _, t := range c.enemies(target, c.targets(a2)) {
			crit, critMult := c.againstBurning(t)
			landed := false
			with(spell, c.huntDamage(), func() {
				withCrit(spell, crit, func() {
					base := c.amount(sim, spell, a2, 0) + c.bow(sim, spell, t) + c.amount(sim, spell, a2, 1)
					landed, _, _ = hit(sim, spell, a2, t, base, critMult)
				})
			})
			if landed {
				c.consume(sim, t)
			}
		}
	}
	spell := c.costsShare(config, a, 20, func() float64 { return c.huntCost(nil) })
	recharge := time.Duration(a.Mods.Apply(coac.SpellModCooldown, float64(trueshotRecharge/time.Millisecond))) * time.Millisecond
	c.shots = charges{spell: spell, max: trueshotCharges, recharge: recharge}
	c.shots.reset()
	return spell
}

// Trueshot's charges and how long one takes to come back, from its text: the server reads them from
// the client's SpellCharges.dbc, which the sim's data doesn't have.
const (
	trueshotCharges  = 2
	trueshotRecharge = 18 * time.Second
)

// registerStarcall is Starcall, which puts a star on each enemy it hits, two with Drawstring of Elune.
// Cascade raises the next one.
func (c *Starcaller) registerStarcall(a *coac.Ability) *core.Spell {
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		mult := 1.0
		if up(c.cascade) {
			mult += c.value(cascadeBuff, 0) / 100
			c.cascade.Deactivate(sim)
		}
		with(spell, mult, func() {
			for _, t := range c.enemies(target, c.targets(a)) {
				if landed, _, _ := hit(sim, spell, a, t, c.amount(sim, spell, a, 0), 1); !landed {
					continue
				}
				c.addStars(sim, t, 1)
				if up(c.drawnString) {
					c.addStars(sim, t, 1)
				}
				cooldowns(sim, c.casts[arrowsInTheNight], func(left time.Duration) time.Duration { return left - 2*time.Second })
			}
		})
	}
	return c.g.RegisterSpell(config)
}

// registerDrawstring is Drawstring of Elune.
func (c *Starcaller) registerDrawstring(a *coac.Ability) *core.Spell {
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.drawnString.Activate(sim) }
	return c.g.RegisterSpell(config)
}

// registerArrowOfTheGoddess is Arrow of the Goddess, through every enemy in its line.
func (c *Starcaller) registerArrowOfTheGoddess(a *coac.Ability) *core.Spell {
	weapon := a.Value(2) / 100
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, c.targets(a)) {
			base := c.amount(sim, spell, a, 0) + (c.bow(sim, spell, t)+a.Value(1))*weapon
			if landed, _, _ := hit(sim, spell, a, t, base, 1); landed {
				c.addStars(sim, t, 1)
			}
		}
	}
	return c.g.RegisterSpell(config)
}

// registerArrowsInTheNight is Arrows In The Night, whose explosions Huntress Shot brings.
func (c *Starcaller) registerArrowsInTheNight(a *coac.Ability) *core.Spell {
	c.arrows = c.buff("Arrows In The Night", a.ID)
	explosion := c.ability(c.spells.Spell(arrowsInTheNightHit))
	burst := triggered(c.hitSpell(explosion, explosion))
	burst.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		hit(sim, spell, explosion, target, c.amount(sim, spell, explosion, 0), 1)
	}
	c.arrowHit = c.g.RegisterSpell(burst)
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.arrows.Activate(sim) }
	return c.g.RegisterSpell(config)
}
