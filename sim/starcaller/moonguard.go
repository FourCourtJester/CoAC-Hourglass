package starcaller

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Moon Guard: the tank. Starburst and Starsunder put up stars, Starsweep consumes them, and a consumed
// star can turn Celestial Strike into Moonblade. What its blocks, parries and dodges bring isn't
// counted: the sim's boss doesn't attack it.
type moonGuard struct {
	moonblade  *core.Spell
	bladeReady *core.Aura
	enduring   core.AuraArray
}

// screenDamage is Moonveil Screen's damage for Starsunder, in percent: the data has it as points, which
// the server puts right (ApplyContracts).
const screenDamage = 20.0

// moonGuardPassives are those the character sheet doesn't read: energy regeneration, spell damage from
// attack power and the share of block value.
func (c *Starcaller) moonGuardPassives() {
	if c.has(starburstInvigoration) {
		c.g.EnergyTickMultiplier *= 1 + c.value(starburstInvigoration, 0)/100
	}
	if c.has(crystalShield) {
		c.g.AddStatDependency(stats.AttackPower, stats.SpellPower, c.value(crystalShield, 1)/100)
	}
	if r := c.rank(moonstoneHilt2, moonstoneHilt1); r != 0 {
		c.g.MultiplyStat(stats.BlockValue, 1+c.value(r, 1)/100)
	}
}

func (c *Starcaller) registerMoonGuard() {
	if c.has(bladeOfTheMoon) {
		c.registerMoonblade()
	}
	if c.has(enduringMoon) {
		mult := 1 + c.value(enduringMoonDebuff, 0)/100
		c.enduring = c.targetAuras("Enduring Moon", enduringMoonDebuff, func(t *core.Unit, aura *core.Aura) {
			aura.OnGain = func(*core.Aura, *core.Simulation) { magicTaken(t, mult) }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { magicTaken(t, 1/mult) }
		})
	}
}

// moonGuardProcs are what damage procs for Moon Guard.
func (c *Starcaller) moonGuardProcs(sim *core.Simulation, h dealtHit) {
	if !h.crit {
		return
	}
	if c.enduring != nil {
		c.enduring.Get(h.target).Activate(sim)
	}
	if h.melee && c.has(vengefulInspiration) {
		c.addStars(sim, h.target, 1)
	}
}

// consumedByGuard is Blade of the Moon: a consumed star can ready a Moonblade.
func (c *Starcaller) consumedByGuard(sim *core.Simulation) {
	if c.bladeReady != nil && sim.Proc(c.chance(bladeOfTheMoon), "Blade of the Moon") {
		c.bladeReady.Activate(sim)
	}
}

// starsunderCost is the share of its cost Starsunder keeps with Mooncharged Blades.
func (c *Starcaller) starsunderCost() float64 {
	if c.has(moonchargedBlades) {
		return 1 - 0.30
	}
	return 1
}

// starsunderDamage is what Moonveil Screen multiplies Starsunder's damage by.
func (c *Starcaller) starsunderDamage() float64 {
	if c.has(moonveilScreen) {
		return 1 + screenDamage/100
	}
	return 1
}

// registerMoonblade is Moonblade, which Celestial Strike's button casts while Blade of the Moon has it
// ready. It gives back a share of the mana that's missing.
func (c *Starcaller) registerMoonblade() {
	c.bladeReady = c.buff("Blade of the Moon", bladeOfTheMoonBuff)
	a := c.ability(c.spells.Spell(moonblade))
	weapon := a.Value(1) / 100
	metrics := c.g.NewManaMetrics(a.ActionID())
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		landed, _, _ := hit(sim, spell, a, target, c.blade(sim, spell)*weapon+c.amount(sim, spell, a, 0), 1)
		if landed {
			c.g.AddMana(sim, (c.g.MaxMana()-c.g.CurrentMana())*moonbladeMana, metrics)
		}
	}
	c.moonblade = c.g.RegisterSpell(config)
}

// moonbladeMana is the share of the missing mana Moonblade gives (570184 in spell_ascension_starcaller_ability).
const moonbladeMana = 0.15

// registerStarburst is Starburst, on the enemies near the character, which puts a star on each. Half of
// the shield's block value is in its damage.
func (c *Starcaller) registerStarburst(a *coac.Ability) *core.Spell {
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, c.targets(a)) {
			base := c.amount(sim, spell, a, 0) + c.g.GetStat(stats.BlockValue)/2
			if landed, _, _ := hit(sim, spell, a, t, base, 1); landed {
				c.addStars(sim, t, 1)
			}
		}
	}
	return c.g.RegisterSpell(config)
}

// registerStarsweep is Starsweep, which consumes the stars on the target and the enemies near it.
func (c *Starcaller) registerStarsweep(a *coac.Ability) *core.Spell {
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		struck := c.enemies(target, c.targets(a))
		for _, t := range struck {
			hit(sim, spell, a, t, c.amount(sim, spell, a, 0), 1)
		}
		for _, t := range struck {
			c.consume(sim, t)
		}
	}
	return c.g.RegisterSpell(config)
}
