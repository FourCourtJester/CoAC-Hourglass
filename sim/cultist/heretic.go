package cultist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Heretic's spells and procs: what the healer deals. Most of its healing is a share of its damage,
// and the sim measures the damage, as it does for Grovekeeper.

type heretic struct {
	// Eldritch Eye's instant, critical casts.
	eye *core.Aura
	// Herald of the Depths.
	herald *core.Aura
	// Saronite Blessing's haste, and the auto attacks it has left.
	blessing *core.Aura
	prophecy func(*core.Simulation)
}

// hereticPassives are the stats the spec's talents give that the character data doesn't count.
func (c *Cultist) hereticPassives() {
	if c.has(powerOfYoggSaron) {
		// The server's script: attack power of 2.5 times the spell crit rating.
		rating := c.gearRating("critRating") + c.gearRating("critSpellRating")
		c.g.AddStat(stats.AttackPower, 2.5*rating)
	}
}

func (c *Cultist) registerHeretic() {
	c.buildEach(map[int]func(*coac.Ability){
		malevolence:     c.registerMalevolence,
		eldritchEye:     c.registerEldritchEye,
		heraldOfDepths:  c.registerHerald,
		handOfYoggSaron: c.registerHandOfYoggSaron,
	})
	if c.has(saroniteBlessing) {
		haste := 1 + c.value(saroniteBuff, 1)/100
		c.blessing = c.g.RegisterAura(core.Aura{
			Label:     "Saronite Blessing",
			ActionID:  core.ActionID{SpellID: saroniteBuff},
			Duration:  c.duration(saroniteBuff),
			MaxStacks: int32(c.spells.Spell(saroniteBuff).ProcCharges),
			OnGain:    func(_ *core.Aura, sim *core.Simulation) { c.g.MultiplyMeleeSpeed(sim, haste) },
			OnExpire:  func(_ *core.Aura, sim *core.Simulation) { c.g.MultiplyMeleeSpeed(sim, 1/haste) },
		})
	}
	if c.has(prophecyForetold) {
		metrics := c.g.NewManaMetrics(core.ActionID{SpellID: prophecyMana})
		mana := c.g.Coac.Class.Base.Mana * c.value(prophecyMana, 1) / 100
		c.prophecy = func(sim *core.Simulation) {
			c.restoreBlade(sim)
			c.g.AddMana(sim, mana, metrics)
		}
	}
}

// registerMalevolence is Malevolence, a melee strike with a cast time. Its Black Blood only heals.
func (c *Cultist) registerMalevolence(a *coac.Ability) {
	config := c.hitSpell(a, a)
	config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) {
		if c.eye != nil && c.eye.IsActive() {
			cast.CastTime = 0
		}
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		outcome := core.OutcomeApplier(spell.OutcomeMeleeSpecialHitAndCrit)
		if c.eye != nil && c.eye.IsActive() {
			outcome = c.guaranteedCrit(spell, outcome)
			c.eye.RemoveStack(sim)
		}
		spell.CalcAndDealDamage(sim, target, damage(sim, spell, a, 0), outcome)
	}
	c.g.RegisterSpell(config)
}

// registerEldritchEye is Eldritch Eye: the next few Malevolences are instant and always crit.
func (c *Cultist) registerEldritchEye(a *coac.Ability) {
	charges := int32(a.Mods.Apply(coac.SpellModCharges, float64(a.ProcCharges)))
	c.eye = c.g.RegisterAura(core.Aura{
		Label:     "Eldritch Eye",
		ActionID:  a.ActionID(),
		Duration:  c.duration(a.ID),
		MaxStacks: charges,
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.eye.Activate(sim)
		c.eye.SetStacks(sim, charges)
	}
	c.g.RegisterSpell(config)
}

// registerHerald is Herald of the Depths, at 80 Insanity: 15% more damage from the Cultist's spells
// and melee, 20% more crit chance and 5 sec less of it with Blessing of Yogg-Saron. All the Insanity
// goes when it ends.
func (c *Cultist) registerHerald(a *coac.Ability) {
	mult := 1 + a.Value(2)/100
	length := c.duration(a.ID)
	var crit stats.Stats
	if c.has(blessingOfYogg) {
		points := c.value(yoggMonstrosity, 1) * core.CritRatingPerCritChance
		crit = stats.Stats{stats.MeleeCrit: points, stats.SpellCrit: points}
		length -= time.Duration(-c.spells.Spell(yoggMonstrosity).Effects()[0].Value()) * time.Millisecond
	}
	// It multiplies what the script calls the Cultist's own: not gear's procs, nor the copies of a hit.
	change := func(by float64) {
		for _, spell := range c.registered {
			s := c.spells.Spell(int(spell.ActionID.SpellID))
			own := s != nil && s.SpellFamilyName == familyCultist && !spell.Flags.Matches(core.SpellFlagIgnoreTargetModifiers)
			if own || spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
				spell.DamageMultiplier *= by
			}
		}
	}
	c.herald = c.g.RegisterAura(core.Aura{
		Label:    "Herald of the Depths",
		ActionID: a.ActionID(),
		Duration: length,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			change(mult)
			c.g.AddStatsDynamic(sim, crit)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			change(1 / mult)
			c.g.AddStatsDynamic(sim, crit.Multiply(-1))
			c.g.Resource.Add(sim, -c.stacks())
		},
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.herald.Activate(sim) }
	c.g.RegisterSpell(config)
}

// registerHandOfYoggSaron is Hand of Yogg-Saron on an ally, whose damage the sim doesn't have. With
// Horrific Revelations it gives the Cultist 5 Insanity a second.
func (c *Cultist) registerHandOfYoggSaron(a *coac.Ability) {
	length := c.duration(a.ID)
	var ticks *core.PendingAction
	aura := c.g.RegisterAura(core.Aura{
		Label:    "Hand of Yogg-Saron",
		ActionID: a.ActionID(),
		Duration: length,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			if !c.has(horrificRevelations) {
				return
			}
			ticks = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   time.Second,
				NumTicks: int(length / time.Second),
				OnAction: func(sim *core.Simulation) { c.g.Resource.Add(sim, 5) },
			})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			if ticks != nil {
				ticks.Cancel(sim)
				ticks = nil
			}
		},
	})
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
	c.g.RegisterSpell(config)
}

// bladeCrit is the crit chance Forbidden Strength gives Blade of the Empire during Herald.
func (c *Cultist) bladeCrit() float64 {
	if c.herald == nil || !c.herald.IsActive() || !c.has(forbiddenStrength) {
		return 0
	}
	return c.value(forbiddenStrength, 0) * core.CritRatingPerCritChance
}

// hereticMelee are what Heretic's melee hits proc.
func (c *Cultist) hereticMelee(sim *core.Simulation, white, crit bool) {
	// An auto attack uses one of the blessing's before its crit brings a new one.
	if white && c.blessing != nil && c.blessing.IsActive() {
		c.blessing.RemoveStack(sim)
	}
	if !crit {
		return
	}
	if c.blessing != nil {
		c.blessing.Activate(sim)
		c.blessing.SetStacks(sim, c.blessing.MaxStacks)
	}
	if c.prophecy != nil {
		c.prophecy(sim)
	}
}

// swingWeapons has Heretic fight with its weapons. Its main stat is Intellect, which the generic
// player reads as a spec that stands back, but its strikes, and the talents that heal from its
// swings and their crits, are a melee healer's.
func (c *Cultist) swingWeapons() {
	c.g.EnableAutoAttacks(c.g, core.AutoAttackOptions{
		MainHand:       c.g.WeaponFromMainHand(c.g.DefaultMeleeCritMultiplier()),
		OffHand:        c.g.WeaponFromOffHand(c.g.DefaultMeleeCritMultiplier()),
		AutoSwingMelee: true,
	})
}
