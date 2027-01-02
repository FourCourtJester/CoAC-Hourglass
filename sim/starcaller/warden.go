package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Warden: the blade. Starsunder and Fan of Knives put up stars, Umbral Blade and Lunar Lance consume
// them, and Aspect of the Warden has an auto attack strike three times more
// (AscensionStarcallerAbilities.cpp).
type warden struct {
	combatant  core.AuraArray
	vengeance  core.AuraArray
	maiev      *core.Spell
	amplified  *core.Aura
	scattering *core.Aura
	precision  *core.Spell
	// The blades Warden's Precision still has to launch at each target, by its index.
	precisionLeft []int

	// The Starsunders Pulverizing Blade has left, and what each has added to the next.
	pulverizing, pulverized *core.Aura

	mandate *core.Aura
	// fromMandate is a Warden's Blade of Shadowsong's Mandate's being cast.
	fromMandate bool

	// The Shooting Star that charged, and the hit its next attack brings.
	charged *core.Aura
	charge  *core.Spell
}

// wardenPassives has Lunar Combatant put Arcane spell power into every roll of the weapons' damage
// (Player::CalculateMinMaxDamage).
func (c *Starcaller) wardenPassives() {
	if !c.has(lunarCombatant) {
		return
	}
	mh, oh := c.g.AutoAttacks.MHConfig(), c.g.AutoAttacks.OHConfig()
	mh.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		base := spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower()) + c.combatantDamage(spell) + spell.BonusWeaponDamage()
		spell.CalcAndDealDamage(sim, target, base, spell.OutcomeMeleeWhite)
	}
	oh.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		// The off hand deals half of all of it.
		base := spell.Unit.OHWeaponDamage(sim, spell.MeleeAttackPower()) + c.combatantDamage(spell)/2 + spell.BonusWeaponDamage()
		spell.CalcAndDealDamage(sim, target, base, spell.OutcomeMeleeWhite)
	}
}

// combatantDamage is what Lunar Combatant adds to a roll of the weapon's damage.
func (c *Starcaller) combatantDamage(spell *core.Spell) float64 {
	if !c.has(lunarCombatant) {
		return 0
	}
	return max(0, spell.SpellPower())
}

func (c *Starcaller) registerWarden() {
	if c.has(astralCombatant) {
		c.combatant = c.targetAuras("Astral Combatant", combatantDebuff, func(*core.Unit, *core.Aura) {})
	}
	if c.has(spiritOfVengeance) {
		c.vengeance = c.targetAuras("Vengeance", vengeanceDebuff, func(*core.Unit, *core.Aura) {})
	}
	if c.has(maievsGuard) {
		c.maiev = c.copySpell(maievsStrike)
	}
	if c.has(stellarAmplify) {
		c.amplified = c.buff("Stellar Amplification", stellarAmplifyBuff)
	}
	if c.has(scatteringBlades) {
		c.scattering = c.buff("Scattering Blades", scatteringBuff)
	}
	if c.has(wardensPrecision) {
		a := c.ability(c.spells.Spell(precisionBlade))
		config := triggered(c.hitSpell(a, a))
		// It's physical and Arcane at once, which armor doesn't reduce and the bonuses to Arcane damage raise.
		config.SpellSchool = core.SpellSchoolArcane
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			hit(sim, spell, a, target, c.amount(sim, spell, a, 0)+c.blade(sim, spell)+a.Value(1), 1)
		}
		c.precision = c.g.RegisterSpell(config)
		c.precisionLeft = make([]int, len(c.g.Env.AllUnits))
	}
	if c.has(pulverizingTalent) {
		c.pulverizing = c.g.RegisterAura(core.Aura{
			Label: "Pulverizing Blade", ActionID: core.ActionID{SpellID: pulverizingUses},
			Duration: c.duration(pulverizingUses), MaxStacks: pulverizingStrikes,
		})
		c.pulverized = c.g.RegisterAura(core.Aura{
			Label: "Pulverizing", ActionID: core.ActionID{SpellID: pulverizingPower},
			Duration: c.duration(pulverizingPower), MaxStacks: pulverizingStrikes,
		})
		c.pulverizing.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.pulverized.Deactivate(sim) })
	}
	if c.has(lunarCharge) {
		a := c.ability(c.spells.Spell(lunarChargeHit))
		config := triggered(c.hitSpell(a, a))
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			hit(sim, spell, a, target, c.amount(sim, spell, a, 0), 1)
		}
		c.charge = c.g.RegisterSpell(config)
		c.charged = c.g.RegisterAura(core.Aura{
			Label: "Lunar Charge", ActionID: core.ActionID{SpellID: lunarCharge}, Duration: core.NeverExpires,
		})
	}
}

// pulverizingStrikes is how many Starsunders Pulverizing Blade is for.
const pulverizingStrikes = 5

func (c *Starcaller) resetWarden() {
	c.fromMandate = false
	for i := range c.precisionLeft {
		c.precisionLeft[i] = 0
	}
}

// wardenProcs are what damage procs for Warden.
func (c *Starcaller) wardenProcs(sim *core.Simulation, h dealtHit) {
	if h.star && c.amplified != nil && sim.Proc(c.chance(stellarAmplify), "Stellar Amplification") {
		resetCooldown(sim, c.casts[astralBlade])
		c.amplified.Activate(sim)
	}
	if h.crit && c.has(astralBlessing) {
		cooldowns(sim, c.casts[wardensBlade], func(left time.Duration) time.Duration { return left - time.Second })
	}
	// What the Mandate's Warden's Blade brings can't proc it again (State.mandate). The blade flies, so
	// its hit, and the Warden's Strike that comes with it, proc the rest.
	if h.crit && up(c.mandate) && !c.fromMandate && c.freeBlade != nil && sim.Proc(c.chance(shadowsongs), "Shadowsong's Mandate") {
		c.fromMandate = true
		c.launched(func() { c.freeBlade.Cast(sim, h.target) })
		c.fromMandate = false
	}
	if up(c.charged) && (h.auto || h.spell == c.casts[celestialStrike] || h.spell == c.casts[starsunder]) {
		c.charged.Deactivate(sim)
		c.charge.Cast(sim, h.target)
	}
}

// scatteringChance is what Scattering Blades adds to Aspect of the Warden's chance, 0 to 1.
func (c *Starcaller) scatteringChance() float64 {
	if !up(c.scattering) {
		return 0
	}
	return c.value(scatteringBuff, 0) / 100
}

// castWardensBlade is what casting Warden's Blade does besides its strike: two more blades half a
// second apart, Pulverizing Blade and Scattering Blades. The blades come from a debuff on the target
// that ticks twice: another cast while it's up has it tick twice more, from the tick it was waiting
// for (aura_ascension_starcaller_lifecycle and OnSpellCast keep the debuff's timer).
func (c *Starcaller) castWardensBlade(sim *core.Simulation, target *core.Unit) {
	if c.precision != nil {
		left := &c.precisionLeft[target.UnitIndex]
		if *left == 0 {
			c.launchBlade(sim, target)
		}
		*left = 2
	}
	if c.pulverizing != nil {
		c.pulverized.Deactivate(sim)
		c.pulverizing.Activate(sim)
		c.pulverizing.SetStacks(sim, pulverizingStrikes)
	}
	if c.scattering != nil {
		c.scattering.Activate(sim)
	}
}

// launchBlade has Warden's Precision launch a blade at the target when it next ticks, and keep
// ticking while it has blades left.
func (c *Starcaller) launchBlade(sim *core.Simulation, target *core.Unit) {
	scheduled(sim, precisionEvery, func(sim *core.Simulation) {
		left := &c.precisionLeft[target.UnitIndex]
		*left--
		if *left > 0 {
			c.launchBlade(sim, target)
		}
		c.precision.Cast(sim, target)
	})
}

// precisionEvery is the period the server gives Warden's Precision.
const precisionEvery = 499 * time.Millisecond

// pulverizingDamage is what the Starsunders since Warden's Blade add to this one: a tenth of
// Intellect each.
func (c *Starcaller) pulverizingDamage() float64 {
	if !up(c.pulverized) {
		return 0
	}
	a := c.ability(c.spells.Spell(pulverizingPower))
	return (a.Value(0) + c.g.GetStat(stats.Intellect)/10) * float64(c.pulverized.GetStacks())
}

// pulverize has a Starsunder that landed add to the next one, while Pulverizing Blade has any left.
func (c *Starcaller) pulverize(sim *core.Simulation) {
	if !up(c.pulverizing) {
		return
	}
	stack(sim, c.pulverized)
	if c.pulverizing.GetStacks() > 1 {
		c.pulverizing.RemoveStack(sim)
	} else {
		c.pulverizing.Deactivate(sim)
	}
}

// registerFanOfKnives is Fan of Knives, which puts a star on each enemy near the character, two with
// Pierce The Night, and marks it with Vengeance.
func (c *Starcaller) registerFanOfKnives(a *coac.Ability) *core.Spell {
	stars := 1
	if c.has(pierceTheNight) {
		stars++
	}
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, c.targets(a)) {
			if landed, _, _ := hit(sim, spell, a, t, c.amount(sim, spell, a, 0), 1); !landed {
				continue
			}
			c.addStars(sim, t, stars)
			if c.vengeance != nil {
				c.vengeance.Get(t).Activate(sim)
			}
		}
	}
	return c.g.RegisterSpell(config)
}

// registerAstralBlade is Astral Blade: a strike that has the target take more from the character for a
// while. A crit strikes twice more for a share of it, and a hit can make the blade ready again and give
// its mana back.
func (c *Starcaller) registerAstralBlade(a *coac.Ability) *core.Spell {
	debuffs := c.targetAuras("Astral Blade", a.ID, func(t *core.Unit, aura *core.Aura) { c.damageTaken(t, aura, astralBladeTaken) })
	refund := c.g.NewManaMetrics(core.ActionID{SpellID: infusedMana})
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		cost := spell.CurCast.Cost
		c.amplifiedUsed(sim)
		mult := 1.0
		if c.vengeance != nil && up(c.vengeance.Get(target)) {
			mult += c.value(vengeanceDebuff, 0) / 100
		}
		var landed, crit bool
		var dealt float64
		with(spell, mult, func() { landed, crit, dealt = hit(sim, spell, a, target, c.amount(sim, spell, a, 0), 1) })
		if !landed {
			return
		}
		debuffs.Get(target).Activate(sim)
		if crit && c.maiev != nil {
			c.copyStrike(sim, c.maiev, target, dealt*0.4)
			c.copyStrike(sim, c.maiev, target, dealt*0.2)
		}
		if c.has(infusedBlades) && sim.Proc(c.chance(infusedBlades), "Infused Blades") {
			resetCooldown(sim, spell)
			c.g.AddMana(sim, cost, refund)
		}
	}
	return c.costsShare(config, a, 25, func() float64 {
		if up(c.amplified) {
			return 0
		}
		return 1
	})
}

// Astral Blade has its target take this much more from the character, and Vengeance has Astral Blade
// deal this much more, in percent: the server's table of effects the data lacks (the conformance runs'
// debuff_amount and vengeance_damage).
const (
	astralBladeTaken = 15.0
)

// amplifiedUsed ends Stellar Amplification, which made the Astral Blade being cast free.
func (c *Starcaller) amplifiedUsed(sim *core.Simulation) {
	if up(c.amplified) {
		c.amplified.Deactivate(sim)
	}
}

// registerUmbralBlade is Umbral Blade, which strikes the target and the enemies near it, each a fifth
// less than the one before, and consumes the stars on all of them. The server passes the cast's value
// to the hit as its base, which the hit's own level and die then raise.
func (c *Starcaller) registerUmbralBlade(a *coac.Ability) *core.Spell {
	blow := c.ability(c.spells.Spell(umbralHit))
	e := blow.Effect(0)
	lo, hi := e.Range()
	// The hit's own value without its first point, and the one the hand-off takes off.
	own := blow.ValueAt(e, blow.Level) - float64(lo) - 1
	config := c.hitSpell(a, blow)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		struck := c.enemies(target, max(1, blow.Targets(0)))
		mult := 1.0
		for _, t := range struck {
			base := blow.ModValue(0, c.amount(sim, spell, a, 0)+own+sim.Roll(1, float64(hi-lo)+1))
			landed := false
			with(spell, mult, func() { landed, _, _ = hit(sim, spell, blow, t, base, 1) })
			if landed && c.combatant != nil {
				c.combatant.Get(t).Activate(sim)
			}
			mult *= blow.EffectDamageMultiplier[0]
		}
		for _, t := range c.enemies(target, 0) {
			c.consume(sim, t)
		}
	}
	return c.g.RegisterSpell(config)
}

// registerSentinelGlaive is Sentinel Glaive, which Rally The Sentinels has give mana and put up a star.
func (c *Starcaller) registerSentinelGlaive(a *coac.Ability) *core.Spell {
	rally := c.g.NewManaMetrics(core.ActionID{SpellID: rallyMana})
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		landed, _, _ := hit(sim, spell, a, target, c.blade(sim, spell)+a.Value(0)+c.amount(sim, spell, a, 1), 1)
		if landed && c.has(rallyTheSentinels) {
			c.addStars(sim, target, 1)
			c.energize(sim, 20, 0, rally)
		}
	}
	return c.g.RegisterSpell(config)
}

// registerBondsOfJustice is Bonds of Justice: a tether that deals its damage as it runs out. A raid
// boss isn't pulled, but still takes it.
func (c *Starcaller) registerBondsOfJustice(a *coac.Ability) *core.Spell {
	pull := c.ability(c.spells.Spell(bondsOfJusticeHit))
	strike := triggered(c.hitSpell(pull, pull))
	strike.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		hit(sim, spell, pull, target, c.amount(sim, spell, pull, 0), 1)
	}
	snap := c.g.RegisterSpell(strike)
	long := length(a)
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		landed := result.Landed()
		spell.DealOutcome(sim, result)
		if landed {
			scheduled(sim, long, func(sim *core.Simulation) { snap.Cast(sim, target) })
		}
	}
	return c.g.RegisterSpell(config)
}

// registerShadowsongs is Shadowsong's Mandate: crit chance, and crits that can bring Warden's Blade
// for free.
func (c *Starcaller) registerShadowsongs(a *coac.Ability) *core.Spell {
	crit := stats.Stats{
		stats.MeleeCrit: a.Value(0) * core.CritRatingPerCritChance,
		stats.SpellCrit: a.Value(0) * core.CritRatingPerCritChance,
	}
	c.mandate = c.buff("Shadowsong's Mandate", a.ID)
	c.mandate.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, crit) })
	c.mandate.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, crit.Multiply(-1)) })
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.mandate.Activate(sim) }
	return c.g.RegisterSpell(config)
}

// registerAvatar is Avatar of Vengeance: Intellect for a while, and a strike that keeps dealing damage
// to the target.
func (c *Starcaller) registerAvatar(a *coac.Ability) *core.Spell {
	dep := c.g.NewDynamicMultiplyStat(stats.Intellect, 1+a.Value(1)/100)
	aura := c.buff("Avatar of Vengeance", a.ID)
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { c.g.EnableDynamicStatDep(sim, dep) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.g.DisableDynamicStatDep(sim, dep) })
	strike := c.damageOverTime(avatarStrike, avatarStrikeEffect)
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		aura.Activate(sim)
		strike.spell.Cast(sim, target)
	}
	return c.g.RegisterSpell(config)
}

// avatarStrikeEffect is the periodic effect of Avatar of Vengeance's strike.
const avatarStrikeEffect = 1

// registerShootingStar is Shooting Star, which Lunar Charge has charge the next auto attack, Celestial
// Strike or Starsunder. What the distance run adds isn't counted.
func (c *Starcaller) registerShootingStar(a *coac.Ability) *core.Spell {
	if c.charged == nil {
		return nil
	}
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.charged.Activate(sim) }
	return c.g.RegisterSpell(config)
}
