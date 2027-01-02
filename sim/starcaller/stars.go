package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Scattered Stars: what most of the Starcaller's attacks put on a target, and what its Lunar spells
// consume, one every half second, for a hit, mana and shorter cooldowns (Stars, StartConsume and
// Consume in AscensionStarcaller.cpp).
type stars struct {
	starred core.AuraArray
	// The hit of a consumed star.
	star     *core.Spell
	starHit  *coac.Ability
	starMana *core.ResourceMetrics
	// The Consume Scattered Stars debuff on each target, by its index.
	consuming []consuming
	// What a consumed star takes off a cooldown, by the spell's first rank, in the server's order.
	cuts []cut

	moon *core.Spell
	// The stars consumed towards the next Second Moon and the next Cascade.
	moonStars, cascadeStars int
}

// consuming is one target's Consume Scattered Stars: its next tick, nil when it isn't up, and when it ends.
type consuming struct {
	next *core.PendingAction
	ends time.Duration
}

// cut is how much a consumed star takes off a spell's cooldown.
type cut struct {
	spell int
	by    time.Duration
}

// The helpers whose REDUCE_COOLDOWN effects the server reads for each consumed star, and that effect.
var cooldownHelpers = []int{804994, 504024, 706573}

const effectReduceCooldown = 165

// A consumed star gives this share of maximum mana.
const starManaShare = 0.08

func (c *Starcaller) registerStars() {
	s := c.spells.Spell(scatteredStars)
	mods := c.ability(s).Mods
	c.starred = c.g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		return t.RegisterAura(core.Aura{
			Label:     "Scattered Stars",
			ActionID:  core.ActionID{SpellID: scatteredStars},
			Duration:  c.duration(scatteredStars),
			MaxStacks: int32(mods.Apply(coac.SpellModMaxAuraStacks, float64(s.StackAmount))),
		})
	})
	c.consuming = make([]consuming, len(c.g.Env.AllUnits))
	c.starMana = c.g.NewManaMetrics(core.ActionID{SpellID: consumeStars})
	for _, id := range cooldownHelpers {
		for _, e := range c.spells.Spell(id).Effects() {
			if e.Type == effectReduceCooldown {
				c.cuts = append(c.cuts, cut{e.Misc, time.Duration(-e.Value()) * time.Millisecond})
			}
		}
	}

	c.starHit = c.ability(c.spells.Spell(scatteredStar))
	config := triggered(c.hitSpell(c.starHit, c.starHit))
	// The server has Pouch of Stardust raise the whole crit, not the crit's bonus (starDamage).
	config.CritMultiplier = c.g.SpellCritMultiplier(1, c.critBonus()-1)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		mult, critMult := c.starDamage(target)
		with(spell, mult, func() {
			hit(sim, spell, c.starHit, target, c.amount(sim, spell, c.starHit, 0), critMult)
		})
	}
	c.star = c.g.RegisterSpell(config)

	if c.has(secondMoon) {
		c.moon = c.registerSecondMoon()
	}
}

func (c *Starcaller) resetStars() {
	c.moonStars, c.cascadeStars = 0, 0
	for i := range c.consuming {
		c.consuming[i] = consuming{}
	}
}

// registerSecondMoon is Second Moon's hit: the target takes both its damage effects, and the enemies
// around it the second alone.
func (c *Starcaller) registerSecondMoon() *core.Spell {
	a := c.ability(c.spells.Spell(secondMoonHit))
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, a.MaxAffectedTargets) {
			damage := c.amount(sim, spell, a, 2)
			if t == target {
				damage += c.amount(sim, spell, a, 0)
			}
			hit(sim, spell, a, t, damage, 1)
		}
	}
	return c.g.RegisterSpell(config)
}

// splash is a triggered spell that hits the target and the enemies around it.
func (c *Starcaller) splash(id int) *core.Spell {
	a := c.ability(c.spells.Spell(id))
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, a.MaxAffectedTargets) {
			hit(sim, spell, a, t, c.amount(sim, spell, a, 0), 1)
		}
	}
	return c.g.RegisterSpell(config)
}

// addStars puts n Scattered Stars on the target.
func (c *Starcaller) addStars(sim *core.Simulation, target *core.Unit, n int) {
	for i := 0; i < n; i++ {
		stack(sim, c.starred.Get(target))
	}
}

// consume starts the target's stars being consumed, for 6 sec: one each half second until there's none
// left. Started again while it runs, it lasts longer but its ticks keep their time.
func (c *Starcaller) consume(sim *core.Simulation, target *core.Unit) {
	if !up(c.starred.Get(target)) {
		return
	}
	st := &c.consuming[target.UnitIndex]
	st.ends = sim.CurrentTime + c.duration(consumeStars)
	if st.next == nil {
		c.scheduleConsume(sim, target, st)
	}
}

func (c *Starcaller) scheduleConsume(sim *core.Simulation, target *core.Unit, st *consuming) {
	every := time.Duration(c.spells.Spell(consumeStars).Effects()[0].Amplitude) * time.Millisecond
	st.next = scheduled(sim, every, func(sim *core.Simulation) {
		st.next = nil
		if sim.CurrentTime > st.ends || !c.consumeStar(sim, target) {
			return
		}
		c.scheduleConsume(sim, target, st)
	})
}

// consumeStar consumes one star: its hit, then the mana, the cooldowns and the talents that count
// stars. It says whether there was one.
func (c *Starcaller) consumeStar(sim *core.Simulation, target *core.Unit) bool {
	aura := c.starred.Get(target)
	if !up(aura) {
		return false
	}
	aura.RemoveStack(sim)
	if aura.GetStacks() == 0 {
		aura.Deactivate(sim)
	}
	c.star.Cast(sim, target)

	effect := c.starEffectiveness()
	pool := 1.0
	if c.aspectUp(aspectMoonwell) {
		pool += c.value(aspectMoonwell, 1) / 100
	}
	c.g.AddMana(sim, c.g.MaxMana()*starManaShare*effect*pool, c.starMana)
	for _, cut := range c.cuts {
		by := time.Duration(float64(cut.by) * effect)
		cooldowns(sim, c.casts[cut.spell], func(left time.Duration) time.Duration { return left - by })
	}
	if c.moon != nil {
		if c.moonStars++; c.moonStars == 10 {
			c.moonStars = 0
			c.moon.Cast(sim, target)
		}
	}
	if c.cascade != nil {
		if c.cascadeStars++; c.cascadeStars == 8 {
			c.cascadeStars = 0
			c.cascade.Activate(sim)
		}
	}
	c.consumedByGuard(sim)
	return true
}

// starEffectiveness is how much more a consumed star gives back, in mana and cooldowns.
func (c *Starcaller) starEffectiveness() float64 {
	mult := c.starFactor()
	if c.has(celestialShot) {
		mult *= 1 + c.value(celestialShot, 1)/100
	}
	return mult
}

// starFactor is what the specs' passives multiply a consumed star by.
func (c *Starcaller) starFactor() float64 {
	mult := 1.0
	if c.has(dancingInTheMoonlight) {
		mult *= 1.5
	}
	if c.has(celestialGlaives) {
		mult *= 1.5
	}
	return mult
}

// starDamage is what a consumed star's hit on the target is multiplied by, and what its crit is on
// top. Celestial Shot's share is among the modifiers of the hit's value.
func (c *Starcaller) starDamage(target *core.Unit) (mult, critMult float64) {
	mult, critMult = c.starFactor(), 1
	if c.aspectUp(aspectMoonwell) {
		mult *= 1 + c.value(aspectMoonwell, 0)/100
	}
	if c.combatant != nil && up(c.combatant.Get(target)) {
		mult *= 1 + c.value(combatantDebuff, 0)/100
	}
	if c.has(pouchOfStardust) {
		critMult = 1.1
	}
	return mult, critMult
}

// critBonus is what the auras on the character multiply an Arcane crit's bonus by.
func (c *Starcaller) critBonus() float64 {
	if c.has(wrathOfTheMoon) {
		return 1 + c.value(wrathOfTheMoon, 0)/100
	}
	return 1
}
