package chronomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Time, the healer: the damage it deals (AscensionChronomancerTime.cpp, AscensionChronomancerRipple.cpp).
// Besides the class's spells that's its heals turned to damage, while Aeon of Oblivion is up: Epoch,
// whose heal strikes an enemy too, and Ripple, which pulses.
type timeSpec struct {
	epoch, strike *core.Spell
	ripple, pulse *core.Spell
	oblivion      *core.Aura
	aeons         []*core.Aura
	// The Aeon switched on in the planner, which the fight starts in; nil for none.
	startAeon    *core.Aura
	sands        *core.Aura
	endless      *core.Aura
	shimmer      *core.Aura
	regeneration *core.Aura
	ideal        *core.Aura
}

func (c *Chronomancer) registerTime() {
	g := c.g
	if c.has(shimmeringShard) {
		per := c.value(shimmer, 0) / 100
		c.shimmer = c.buff("Shimmer", shimmer)
		c.shimmer.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, before, now int32) {
			g.PseudoStats.DamageDealtMultiplier *= (1 + per*float64(now)) / (1 + per*float64(before))
		}
	}
	if c.has(throughTheAeons) {
		more := 1 + c.value(throughTheAeonsUp, 0)/100
		c.regeneration = c.buff("Through The Aeons", throughTheAeonsUp)
		c.regeneration.ApplyOnGain(func(*core.Aura, *core.Simulation) { c.regenerate(more) })
		c.regeneration.ApplyOnExpire(func(*core.Aura, *core.Simulation) { c.regenerate(1 / more) })
	}
	if c.has(endlessSands) || c.has(wondersOfTime) {
		c.endless = c.buff("Endless Sands", endlessSandsBuff)
		if c.has(timeless) {
			// The modifier is on the buff's second effect, the cost of every spell.
			cheaper := -c.value(endlessSandsBuff, 1) / 100
			c.endless.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, before, now int32) {
				g.PseudoStats.CostMultiplier -= cheaper * float64(now-before)
			}
		}
	}
	if c.has(idealTime) {
		c.registerIdealTime()
	}
}

// regenerate multiplies the mana that Spirit regenerates.
func (c *Chronomancer) regenerate(by float64) {
	c.g.PseudoStats.SpiritRegenMultiplier *= by
	c.g.UpdateManaRegenRates()
}

// registerIdealTime is Ideal Time: every 30 sec, everything crits until something the character casts
// has. Damage over time that's applied meanwhile always crits, and doesn't use it up.
func (c *Chronomancer) registerIdealTime() {
	crit := c.value(idealTimeBuff, 0) * core.CritRatingPerCritChance
	give := stats.Stats{stats.SpellCrit: crit, stats.MeleeCrit: crit}
	c.ideal = c.buff("Ideal Time", idealTimeBuff)
	c.ideal.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, give) })
	c.ideal.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, give.Multiply(-1)) })
	every := time.Duration(c.spells.Spell(idealTime).Effects()[0].Amplitude) * time.Millisecond
	core.MakePermanent(c.g.RegisterAura(core.Aura{
		Label: "Ideal Time (talent)",
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   every,
				OnAction: func(sim *core.Simulation) { c.ideal.Activate(sim) },
			})
		},
	}))
}

// registerAeon is one of the Aeons, which end each other. Only Oblivion changes the damage.
func (c *Chronomancer) registerAeon(a *coac.Ability) {
	aura := c.buff(a.SpellName, a.ID)
	aura.Duration = core.NeverExpires
	c.aeons = append(c.aeons, aura)
	for _, b := range c.g.Coac.ClassBuffs {
		if b.ID == c.spells.FirstRank(a.ID) {
			c.startAeon = aura
		}
	}
	if a.ID == aeonOfOblivion {
		c.oblivion = aura
		cheaper, crit := -c.value(a.ID, 0)/100, c.value(a.ID, 1)*core.CritRatingPerCritChance
		aura.ApplyOnGain(func(*core.Aura, *core.Simulation) {
			c.epoch.CostMultiplier -= cheaper
			c.epoch.BonusCritRating += crit
		})
		aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) {
			c.epoch.CostMultiplier += cheaper
			c.epoch.BonusCritRating -= crit
		})
	}
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		for _, other := range c.aeons {
			if other != aura {
				other.Deactivate(sim)
			}
		}
		aura.Activate(sim)
		if c.shimmer != nil {
			stack(sim, c.shimmer)
		}
		if c.regeneration != nil {
			c.regeneration.Activate(sim)
		}
	}
	c.g.RegisterSpell(config)
}

// The most stacks of Sands of Time Epoch gives: the cast after them takes them all.
const sandsMost = 5

// registerEpoch is Epoch, a heal. With Aeon of Oblivion it deals what it heals for, overhealing too,
// to an enemy near the one it heals.
func (c *Chronomancer) registerEpoch(a *coac.Ability) {
	copied := c.ability(c.spells.Spell(oblivionCopy))
	strike := triggered(c.hitSpell(copied, copied))
	strike.DamageMultiplier = 1
	strike.Flags |= core.SpellFlagIgnoreModifiers
	strike.ApplyEffects = nil
	c.strike = c.g.RegisterSpell(strike)

	healing := c.healingMultiplier()
	power, _ := a.Coefficients(0, false)
	spirit := c.healingFromSpirit()
	crits := c.critMultiplier(a)
	faster := -c.value(sandsOfTime, 0) / 100

	config := c.utility(a)
	config.BonusCritRating = a.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) {
		if n := float64(c.sands.GetStacks()); n > 0 {
			cast.CastTime = time.Duration(float64(cast.CastTime) * max(0, 1-faster*n))
			// A global cooldown a modifier has shortened isn't hasted as well
			// (Spell::TriggerGlobalCooldown): take the haste back out.
			gcd := max(float64(time.Second), float64(cast.GCD)*max(0, 1-faster*n))
			cast.GCD = time.Duration(gcd / c.g.CastSpeed)
		}
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		mult := healing
		if c.has(carbonDating) {
			mult *= 1 + c.value(sandsOfTime, 2)/100*float64(c.sands.GetStacks())
		}
		if c.shimmer != nil {
			// The server gives its healing the share of its damage.
			mult *= 1 + c.value(shimmer, 0)/100*float64(c.shimmer.GetStacks())
		}
		heal := (a.Roll(sim, 0) + power*(spell.SpellPower()+spirit*c.g.GetStat(stats.Spirit))) * mult
		crit := spell.HealingCritCheck(sim)
		if crit {
			heal *= crits
		}
		if c.sands.GetStacks() >= sandsMost {
			c.sands.Deactivate(sim)
		} else {
			stack(sim, c.sands)
		}
		if c.endless != nil {
			if c.has(endlessSands) {
				stack(sim, c.endless)
			}
			if c.has(wondersOfTime) && sim.Proc(c.chance(wondersOfTime), "Wonders of Time") {
				stack(sim, c.endless)
			}
		}
		c.countInstance(sim)
		if crit {
			c.castCrit(sim)
		}
		if up(c.oblivion) {
			copyHit(sim, c.strike, heal, target)
		}
	}
	c.sands = c.buff("Sands of Time", sandsOfTime)
	c.epoch = c.g.RegisterSpell(config)
}

// healingMultiplier is what the tuning auras leave of its healing. The shared code only plays their damage.
func (c *Chronomancer) healingMultiplier() float64 {
	mult := 1.0
	for _, id := range c.g.Coac.TuningSpells() {
		s := c.spells.Spell(id)
		if s == nil {
			continue
		}
		for _, e := range s.Effects() {
			if e.Aura == coac.AuraModHealingDonePercent {
				mult *= 1 + s.ValueAt(e, c.g.Coac.Level)/100
			}
		}
	}
	return mult
}

// healingFromSpirit is the healing Sands of Life gives for each point of Spirit.
func (c *Chronomancer) healingFromSpirit() float64 {
	if id := c.rank(sandsOfLife2, sandsOfLife1); id != 0 {
		return c.value(id, 0) / 100
	}
	return 0
}

// registerRipple is Ripple: a 5 sec channel, which with Eternity Warper pulses on every enemy near the
// character while Aeon of Oblivion is up.
func (c *Chronomancer) registerRipple(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(ripplingPulse))
	pulse := triggered(c.hitSpell(hit, hit))
	pulse.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range c.enemies(target, hit.MaxAffectedTargets) {
			spell.CalcAndDealDamage(sim, t, hit.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit)
		}
	}
	c.pulse = c.g.RegisterSpell(pulse)

	every := time.Duration(c.spells.Spell(ripplingChannel).Effects()[0].Amplitude) * time.Millisecond
	pulses := c.has(eternityWarper)
	config := c.utility(a)
	config.Flags |= core.SpellFlagChanneled
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Ripple"},
		NumberOfTicks: int32(length(a) / every),
		TickLength:    every,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			if pulses && up(c.oblivion) {
				c.pulse.Cast(sim, target)
			}
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) { spell.Dot(target).Apply(sim) }
	c.ripple = c.g.RegisterSpell(config)
}

// timeProcs are what damage procs with Time's talents.
func (c *Chronomancer) timeProcs(sim *core.Simulation, spell *core.Spell, crit, isPeriodic bool) {
	if crit && !isPeriodic && !spell.ProcMask.Matches(core.ProcMaskSuppressedProc) {
		c.castCrit(sim)
	}
}

// castCrit is a crit of something the character cast: it uses up Ideal Time, and A Ripple In Time
// takes a second off Ripple.
func (c *Chronomancer) castCrit(sim *core.Simulation) {
	if c.ideal != nil {
		c.ideal.Deactivate(sim)
	}
	if c.ripple != nil && c.has(aRippleInTime) {
		cut := time.Duration(-c.value(aRippleInTimeCut, 0)) * time.Millisecond
		cooldowns(sim, c.ripple, func(left time.Duration) time.Duration { return left - cut })
	}
}
