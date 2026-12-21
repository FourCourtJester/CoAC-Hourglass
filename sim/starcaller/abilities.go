package starcaller

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The spells every Starcaller has. Each is registered when the character has it, so the generic player
// leaves it alone; its other spells (buffs, utility) stay the generic player's.
type abilities struct {
	lanceTicks *periodic
	starSear   *core.Aura
	blades     *core.Spell
	// Warden's Blade as Shadowsong's Mandate triggers it.
	freeBlade *core.Spell
	// wardenStrike is what Warden's Blade adds under Aspect of the Warden.
	wardenStrike *core.Spell
}

func (c *Starcaller) registerAbilities() {
	c.buildEach(map[int]func(*coac.Ability) *core.Spell{
		huntressShot:      c.registerHuntressShot,
		moonArrow:         c.registerMoonArrow,
		starsunder:        c.registerStarsunder,
		celestialStrike:   c.registerCelestialStrike,
		celestialCleave:   c.registerCelestialCleave,
		lunarLance:        c.registerLunarLance,
		wardensBlade:      c.registerWardensBlade,
		starfireShot:      c.registerStarfireShot,
		trueshot:          c.registerTrueshot,
		starcall:          c.registerStarcall,
		drawstring:        c.registerDrawstring,
		arrowOfTheGoddess: c.registerArrowOfTheGoddess,
		arrowsInTheNight:  c.registerArrowsInTheNight,
		fanOfKnives:       c.registerFanOfKnives,
		astralBlade:       c.registerAstralBlade,
		umbralBlade:       c.registerUmbralBlade,
		sentinelGlaive:    c.registerSentinelGlaive,
		bondsOfJustice:    c.registerBondsOfJustice,
		shadowsongs:       c.registerShadowsongs,
		avatar:            c.registerAvatar,
		shootingStar:      c.registerShootingStar,
		starburst:         c.registerStarburst,
		starsweep:         c.registerStarsweep,
		moonwell:          c.registerMoonwell,
	})
	c.registerUpkeep()
}

// burning says whether the target has a Fire spell ticking on it, Lunar Lance's Spellfire among them
// (Burning in AscensionStarcaller.cpp).
func (c *Starcaller) burning(target *core.Unit) bool {
	return c.lanceTicks.up(target) || c.burn.up(target)
}

// energize is how much mana the spell's ENERGIZE effects give the character.
func (c *Starcaller) energize(sim *core.Simulation, share, flat float64, metrics *core.ResourceMetrics) {
	c.g.AddMana(sim, share/100*c.g.MaxMana()+flat, metrics)
}

// registerMoonArrow is Moon Arrow, which gives mana. Ishnu-alah's share is of the arrow's own (the
// server moves the modifier there).
func (c *Starcaller) registerMoonArrow(a *coac.Ability) *core.Spell {
	share, flat := a.Value(1), a.Value(2)
	if c.has(ishnuAlah) {
		share += float64(c.spells.Spell(ishnuAlah).Effects()[0].Value())
	}
	metrics := c.g.NewManaMetrics(a.ActionID())
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		landed, _, _ := hit(sim, spell, a, target, c.amount(sim, spell, a, 0), 1)
		if !landed {
			return
		}
		c.energize(sim, share, flat, metrics)
		if c.drawn != nil {
			c.drawn.Get(target).Activate(sim)
		}
	}
	return c.g.RegisterSpell(config)
}

// registerStarsunder is Starsunder: a weapon strike and its Arcane damage, which puts up a star.
// Pulverizing raises the part of it that the weapon's percent covers.
func (c *Starcaller) registerStarsunder(a *coac.Ability) *core.Spell {
	weapon := a.Value(2) / 100
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		base := (c.blade(sim, spell)+a.Value(0)+c.pulverizingDamage())*weapon + c.amount(sim, spell, a, 1)
		var landed, crit bool
		with(spell, c.starsunderDamage(), func() { landed, crit, _ = hit(sim, spell, a, target, base, 1) })
		if !landed {
			return
		}
		c.addStars(sim, target, 1)
		if crit && c.has(wardenTraining) {
			c.addStars(sim, target, 1)
		}
		c.pulverize(sim)
	}
	return c.costsShare(config, a, 20, c.starsunderCost)
}

// registerCelestialStrike is Celestial Strike, which gives mana. Blade of the Moon has it be Moonblade,
// at the same energy.
func (c *Starcaller) registerCelestialStrike(a *coac.Ability) *core.Spell {
	weapon := a.Value(0) / 100
	mana := c.ability(c.spells.Spell(celestialStrikeMana))
	metrics := c.g.NewManaMetrics(a.ActionID())
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if up(c.bladeReady) {
			c.bladeReady.Deactivate(sim)
			c.moonblade.Cast(sim, target)
			return
		}
		if landed, _, _ := hit(sim, spell, a, target, c.blade(sim, spell)*weapon+a.Roll(sim, 1), 1); landed {
			c.energize(sim, mana.Value(0), mana.Value(1), metrics)
		}
	}
	return c.g.RegisterSpell(config)
}

// registerCelestialCleave is Celestial Cleave, which gives 2% of maximum mana for each enemy struck.
func (c *Starcaller) registerCelestialCleave(a *coac.Ability) *core.Spell {
	weapon := a.Value(0) / 100
	metrics := c.g.NewManaMetrics(a.ActionID())
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, c.targets(a)) {
			if landed, _, _ := hit(sim, spell, a, t, c.blade(sim, spell)*weapon+a.Value(1), 1); landed {
				c.energize(sim, 2, 0, metrics)
			}
		}
	}
	return c.g.RegisterSpell(config)
}

// targets is how many enemies an area spell strikes, with its modifiers (0 for all).
func (c *Starcaller) targets(a *coac.Ability) int {
	if a.MaxAffectedTargets == 0 {
		return 0
	}
	return int(a.Mods.Apply(coac.SpellModMaxTargets, float64(a.MaxAffectedTargets)))
}

// registerLunarLance is Lunar Lance, on one more enemy with Omnipresent Moon. Moonlit Lancer gives it
// its burn. On a burning target, its own burn included, Lunar Splinters has it always crit, for more.
func (c *Starcaller) registerLunarLance(a *coac.Ability) *core.Spell {
	burns := c.has(moonlitLancer)
	config := c.hitSpell(a, a)
	// The burn is there for a rotation to ask about, whether or not it can ever be up.
	c.lanceTicks = c.newPeriodic(a, 1)
	config.Dot = c.lanceTicks.dot()
	n := 1
	if c.has(omnipresentMoon) {
		n++
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		mult := 1.0
		if up(c.starSear) {
			mult += c.value(starSear, 0) / 100
		}
		for _, t := range c.enemies(target, n) {
			crit, critMult := 0.0, 1.0
			if c.has(lunarSplinters) && c.burning(t) {
				crit, critMult = sureCrit, 1.25
			}
			landed := false
			with(spell, mult, func() {
				withCrit(spell, crit, func() {
					landed, _, _ = hit(sim, spell, a, t, c.amount(sim, spell, a, 0), critMult)
				})
			})
			if !landed {
				continue
			}
			if burns {
				c.lanceTicks.apply(sim, t)
			}
			c.consume(sim, t)
			if c.combatant != nil {
				c.combatant.Get(t).Activate(sim)
			}
		}
	}
	c.lanceTicks.spell = c.g.RegisterSpell(config)
	return c.lanceTicks.spell
}

// wardenStrikeWeapon is the effect of Warden's Strike that's the weapon's damage.
const wardenStrikeWeapon = 2

// registerWardensBlade is Warden's Blade: a weapon strike, and what the Aspect that's up adds to it.
func (c *Starcaller) registerWardensBlade(a *coac.Ability) *core.Spell {
	if c.aspect[aspectStarsRank1] != nil {
		c.starSear = c.buff("Star Sear", starSear)
	}
	if c.aspect[aspectWarden] != nil {
		// Warden's Strike, a strike of the weapon's normalized damage (Warden()).
		hitA := c.ability(c.spells.Spell(wardenStrike))
		strike := triggered(c.hitSpell(hitA, hitA))
		strike.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			hit(sim, spell, hitA, target, c.blade(sim, spell)+hitA.Value(wardenStrikeWeapon), 1)
		}
		c.wardenStrike = c.g.RegisterSpell(strike)
	}
	renewal := c.g.NewManaMetrics(core.ActionID{SpellID: cosmicRenewal})
	weapon := a.Value(1) / 100
	strike := func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.castWardensBlade(sim, target)
		landed, _, _ := hit(sim, spell, a, target, (c.blade(sim, spell)+a.Value(0))*weapon, 1)
		switch {
		case !landed:
		case c.wardenStrike != nil && c.aspectUp(aspectWarden):
			c.wardenStrike.Cast(sim, target)
		case c.starSear != nil && c.aspectUp(aspectStarsRank1):
			c.starSear.Activate(sim)
		case c.aspectUp(aspectMoonwell):
			c.energize(sim, c.value(cosmicRenewal, 0), 0, renewal)
		}
	}
	config := c.hitSpell(a, a)
	config.ApplyEffects = strike
	blade := c.g.RegisterSpell(config)
	if c.has(shadowsongs) {
		free := triggered(c.hitSpell(a, a))
		free.ActionID = free.ActionID.WithTag(1)
		free.ApplyEffects = strike
		c.freeBlade = c.g.RegisterSpell(free)
	}
	return blade
}

// upkeep are the buffs the class casts on its allies and itself, by the first rank of each that the
// others of a line replace. The sim has no allies, so a cast is only its cost and its GCD.
var upkeep = []struct {
	label string
	ids   []int
}{
	{"Celestial Mind", []int{celestialMind, 301225}},
	{"Arcane Protection", []int{573343, 573348}},
}

// registerUpkeep has none of the class's lasting buffs cast while one of its kind is up. One switched
// on in the planner is up from the start, and counted on the character sheet.
func (c *Starcaller) registerUpkeep() {
	for _, kind := range upkeep {
		ids := kind.ids
		kept := c.g.RegisterAura(core.Aura{Label: kind.label, Duration: max(time.Minute, c.duration(ids[0]))})
		for _, b := range c.g.Coac.ClassBuffs {
			if slices.Contains(ids, c.spells.FirstRank(b.ID)) {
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
