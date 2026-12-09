package grovekeeper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/primalist"
)

// The first ranks of Grovekeeper's spells. The sim's spells are the ranks at the character's level.
const (
	GeodeBarrageID       = 500402
	GeodeStoneID         = 803138 // Each stone of a Geode Barrage.
	SeismicCrashID       = 803981
	SeismicSpikeID       = 804433
	StoneshardID         = 680448
	WildclawID           = 800140
	WildclawOffhandID    = 504240
	EarthquakeID         = 520412
	TherazanesRageID     = 503736
	TherazanesRageAuraID = 503735
	SeismicWaveID        = 805462
	PrimalRushID         = 500696
	GroveTrainingID      = 92150
	AftershockID         = 301086

	// The Rage spells the server's scripts cast. AscensionPrimalistSeismicResources gives Crash's
	// when it's cast and Spike's for each enemy it hits; AscensionPrimalistTalents gives the
	// Barrage's for each stone that hits.
	CrashRageID        = 681355 // 20 Rage.
	SpikeRageID        = 681356 // 4 Rage.
	GeodeBarrageRageID = 802885 // 3 to 8 Rage.
)

// rageValue is the Rage an Energize spell gives: its effect's value is in tenths of Rage.
func rageValue(a *primalist.Ability) float64 {
	return a.Value(a.EffectIndex(coac.EffectEnergize, 0)) / 10
}

// The spells, nil for one the character doesn't have.
type spells struct {
	GeodeBarrage    *core.Spell
	GeodeStone      *core.Spell
	SeismicCrash    *core.Spell
	SeismicSpike    *core.Spell
	Stoneshard      *core.Spell
	Wildclaw        *core.Spell
	WildclawOffhand *core.Spell
	Earthquake      *core.Spell
	TherazanesRage  *core.Spell
	SeismicWave     *core.Spell
	PrimalRush      *core.Spell

	TherazanesRageAura *core.Aura
	Aftershock         *core.Aura

	talents
	cooldowns
	utility
}

func (g *Grovekeeper) registerSpells() {
	g.registerGeodeBarrage()
	g.registerSeismicCrash()
	g.registerSeismicSpike()
	g.registerStoneshard()
	g.registerWildclaw()
	g.registerEarthquake()
	g.registerTherazanesRage()
	g.registerSeismicWave()
	g.registerPrimalRush()
	g.registerGroveTraining()
	g.registerTalents()
	g.registerCooldowns()
	g.registerUtility()
	g.registerHealing()
}

// enemies are the spell's targets: target, then the encounter's other enemies, up to max (0 for
// no limit).
func enemies(sim *core.Simulation, target *core.Unit, max int) []*core.Unit {
	out := []*core.Unit{target}
	for _, u := range sim.Encounter.TargetUnits {
		if max > 0 && len(out) >= max {
			break
		}
		if u != target {
			out = append(out, u)
		}
	}
	return out
}

// Geode Barrage: a 2.5 sec cast that, if it lands, hurls three stones at the target, at once and
// every half second, each rolling its own hit and crit. A stone's damage is the Barrage's value
// with the stone's coefficients. Each stone that hits gives 3 to 8 Rage (802885).
func (g *Grovekeeper) registerGeodeBarrage() {
	a, stone := g.Ability(GeodeBarrageID), g.Ability(GeodeStoneID)
	i := a.EffectIndex(coac.EffectApplyAura, coac.AuraPeriodicTriggerSpellWithValue)
	n, period, atApply := a.Ticks(i)
	rageSpell := g.Ability(GeodeBarrageRageID)
	ri := rageSpell.EffectIndex(coac.EffectEnergize, 0)
	rage := g.NewRageMetrics(rageSpell.ActionID())

	stoneConfig := g.SpellConfig(stone)
	stoneConfig.Flags = core.SpellFlagNoOnCastComplete
	stoneConfig.Cast = core.CastConfig{}
	sp, ap := stone.Coefficients(0, false)
	stoneConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := stone.ModValue(0, a.Roll(sim, i)) + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
		if spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit).Landed() {
			g.AddRage(sim, rageSpell.Roll(sim, ri)/10, rage)
		}
	}
	g.GeodeStone = g.RegisterSpell(stoneConfig)

	config := g.SpellConfig(a)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Geode Barrage"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			g.GeodeStone.SkipCastAndApplyEffects(sim, target)
		},
	}
	used := g.aftershockUse(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		used(sim)
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			dot := spell.Dot(target)
			dot.Apply(sim)
			if atApply {
				dot.TickOnce(sim)
			}
		}
		spell.DealOutcome(sim, result)
	}
	g.GeodeBarrage = g.RegisterSpell(config)
}

// Seismic Crash: 20 Rage when cast; if it lands, Physical damage at once and every quarter
// second for a second, armor counting and no crits.
func (g *Grovekeeper) registerSeismicCrash() {
	a := g.Ability(SeismicCrashID)
	i := a.EffectIndex(coac.EffectApplyAura, coac.AuraPeriodicDamage)
	n, period, atApply := a.Ticks(i)
	crashRage := g.Ability(CrashRageID)
	rage, rageGain := g.NewRageMetrics(crashRage.ActionID()), rageValue(crashRage)

	config := g.SpellConfig(a)
	config.Flags |= core.SpellFlagApplyArmorReduction
	config.DamageMultiplier = a.DamageMultiplier(true)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Seismic Crash"},
		NumberOfTicks: n,
		TickLength:    period,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			dot.SnapshotBaseDamage = a.Damage(sim, dot.Spell, i, true)
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(dot.Spell.Unit.AttackTables[target.UnitIndex])
		},
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		g.AddRage(sim, rageGain, rage)
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			dot := spell.Dot(target)
			dot.Apply(sim)
			if atApply {
				dot.TickOnce(sim)
			}
		}
		spell.DealOutcome(sim, result)
	}
	g.SeismicCrash = g.RegisterSpell(config)
}

// Seismic Spike: Physical damage to up to 5 enemies, and 4 Rage for each it hits.
func (g *Grovekeeper) registerSeismicSpike() {
	a := g.Ability(SeismicSpikeID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	spikeRage := g.Ability(SpikeRageID)
	rage, rageGain := g.NewRageMetrics(spikeRage.ActionID()), rageValue(spikeRage)

	config := g.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, a.MaxAffectedTargets) {
			result := spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
			if result.Landed() {
				g.AddRage(sim, rageGain, rage)
			}
		}
	}
	g.SeismicSpike = g.RegisterSpell(config)
}

// Stoneshard: a 2 sec cast of Physical damage.
func (g *Grovekeeper) registerStoneshard() {
	a := g.Ability(StoneshardID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)

	config := g.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
	}
	g.Stoneshard = g.RegisterSpell(config)
}

// Wildclaw: a main hand strike of normalized weapon damage and a bonus and, if it lands, an off
// hand strike of its own (504240) with a bonus the main hand's spell gives it. The game halves the
// off hand's bonus with its damage.
func (g *Grovekeeper) registerWildclaw() {
	a, oh := g.Ability(WildclawID), g.Ability(WildclawOffhandID)
	mhBonus := a.Value(a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0))
	ohBonus := a.Value(a.EffectIndex(coac.EffectTriggerSpellWithValue, 0))

	if g.AutoAttacks.IsDualWielding {
		ohConfig := g.SpellConfig(oh)
		ohConfig.ProcMask = core.ProcMaskMeleeOHSpecial
		ohConfig.Flags = core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete
		ohConfig.Cast = core.CastConfig{}
		ohConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := spell.Unit.OHNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + ohBonus*0.5
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		}
		g.WildclawOffhand = g.RegisterSpell(ohConfig)
	}

	config := g.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + mhBonus
		result := spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		if result.Landed() && g.WildclawOffhand != nil {
			g.WildclawOffhand.SkipCastAndApplyEffects(sim, target)
		}
	}
	g.Wildclaw = g.RegisterSpell(config)
}

// Earthquake: a 2 sec cast that shakes the ground under the target, Nature damage to up to 12
// enemies there at once and every 3 sec for 9 sec. Nothing misses it (it's a persistent area
// aura) and its ticks don't crit.
func (g *Grovekeeper) registerEarthquake() {
	a := g.Ability(EarthquakeID)
	i := a.EffectIndex(coac.EffectPersistentAreaAura, 0)
	n, period, atApply := a.Ticks(i)
	// The damage of a tick, and the enemy the ground shakes under: an AOE dot ticks on its caster.
	var tick float64
	var center *core.Unit

	config := g.SpellConfig(a)
	config.DamageMultiplier = a.DamageMultiplier(true)
	config.Dot = core.DotConfig{
		IsAOE:         true,
		Aura:          core.Aura{Label: "Earthquake"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
			for _, enemy := range enemies(sim, center, a.MaxAffectedTargets) {
				dot.Spell.CalcAndDealPeriodicDamage(sim, enemy, tick, dot.OutcomeTick)
			}
		},
	}
	used := g.aftershockUse(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		used(sim)
		tick, center = a.Damage(sim, spell, i, true), target
		dot := spell.AOEDot()
		dot.Apply(sim)
		if atApply {
			dot.TickOnce(sim)
		}
	}
	g.Earthquake = g.RegisterSpell(config)
}

// Therazane's Rage: off the GCD, Rage and a share of maximum mana at once, then Rage every second
// and mana every 2 sec for 10 sec (503735).
//
// With Therazane's Gift it's 25 Rage and 15% of maximum mana, then 7 Rage a second and 97 mana
// every 2 sec: 3 mana and 1.55 a level past 2, cut to 89, and the Gift's 5. The 12/5 dummy log
// has these to the point. The tooltip's "2 Rage every 2 sec" is wrong; it ticks every second.
// 503735's INTERRUPT_REGEN aura isn't played.
func (g *Grovekeeper) registerTherazanesRage() {
	a, buff := g.Ability(TherazanesRageID), g.Ability(TherazanesRageAuraID)
	actionID := a.ActionID()
	rage, mana := g.NewRageMetrics(actionID), g.NewManaMetrics(actionID)
	tickRage, tickMana := g.NewRageMetrics(buff.ActionID()), g.NewManaMetrics(buff.ActionID())
	rageNow := rageValue(a)
	manaPct := a.Value(a.EffectIndex(coac.EffectEnergizePct, 0)) / 100

	type regen struct {
		amount float64
		period time.Duration
		mana   bool
	}
	var regens []regen
	for _, e := range buff.Effects() {
		if e.Type != coac.EffectApplyAura || e.Aura != coac.AuraPeriodicEnergize {
			continue
		}
		r := regen{amount: buff.Value(e.Index), period: time.Duration(e.Amplitude) * time.Millisecond, mana: e.Misc == 0}
		if !r.mana {
			r.amount /= 10
		}
		regens = append(regens, r)
	}
	duration := time.Duration(buff.DurationMs()) * time.Millisecond
	var actions []*core.PendingAction
	g.TherazanesRageAura = g.RegisterAura(core.Aura{
		Label:    "Therazane's Rage",
		ActionID: buff.ActionID(),
		Duration: duration,
		// The last ticks land as the buff ends (the log has all 10 Rage and 5 mana ticks), so a
		// cast stops only the ticks of the one before it, not the buff's expiry.
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, pa := range actions {
				pa.Cancel(sim)
			}
			actions = actions[:0]
			for _, r := range regens {
				r := r
				actions = append(actions, core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:   r.period,
					NumTicks: int(duration / r.period),
					OnAction: func(sim *core.Simulation) {
						if r.mana {
							g.AddMana(sim, r.amount, tickMana)
						} else {
							g.AddRage(sim, r.amount, tickRage)
						}
					},
				}))
			}
		},
	})

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		g.AddRage(sim, rageNow, rage)
		g.AddMana(sim, g.MaxMana()*manaPct, mana)
		g.TherazanesRageAura.Activate(sim)
	}
	g.TherazanesRage = g.RegisterSpell(config)
}

// Seismic Wave: Nature damage to up to 8 enemies, and a heal, played only for the talents that
// proc from healing (healing.go).
func (g *Grovekeeper) registerSeismicWave() {
	a := g.Ability(SeismicWaveID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)

	config := g.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		g.heal(sim, healEvent{spellID: SeismicWaveID, critChance: spell.SpellCritChance(&g.Unit)})
		for _, enemy := range enemies(sim, target, a.MaxAffectedTargets) {
			spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
		}
	}
	g.SeismicWave = g.RegisterSpell(config)
}

// Primal Rush: a rush to the target for 20 Rage and Nature damage to up to 5 enemies, no
// coefficient. The sim doesn't move.
func (g *Grovekeeper) registerPrimalRush() {
	a := g.Ability(PrimalRushID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	rage := g.NewRageMetrics(a.ActionID())
	rageGain := rageValue(a)

	config := g.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		g.AddRage(sim, rageGain, rage)
		for _, enemy := range enemies(sim, target, a.MaxAffectedTargets) {
			spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
		}
	}
	g.PrimalRush = g.RegisterSpell(config)
}

// Grove Training: melee hits have a 10% chance to give Aftershock, which makes the next Geode
// Barrage or Earthquake instant and 75% cheaper.
func (g *Grovekeeper) registerGroveTraining() {
	if !g.Coac.Learned(GroveTrainingID) {
		return
	}
	_, data := coac.SimData()
	training := data.Spell(GroveTrainingID)
	a := g.Ability(AftershockID)
	var castTime, cost float64
	for _, e := range a.Effects() {
		if e.Aura != coac.AuraAddPctModifier {
			continue
		}
		switch e.Misc {
		case coac.SpellModCastingTime:
			castTime = a.Value(e.Index) / 100
		case coac.SpellModCost:
			cost = a.Value(e.Index) / 100
		}
	}
	affected := []*core.Spell{g.GeodeBarrage, g.Earthquake}

	g.Aftershock = g.RegisterAura(core.Aura{
		Label:    "Aftershock",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, s := range affected {
				s.CastTimeMultiplier += castTime
				s.CostMultiplier += cost
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, s := range affected {
				s.CastTimeMultiplier -= castTime
				s.CostMultiplier -= cost
			}
		},
	})
	core.MakeProcTriggerAura(&g.Unit, core.ProcTrigger{
		Name:       "Grove Training",
		ActionID:   core.ActionID{SpellID: GroveTrainingID},
		Callback:   core.CallbackOnSpellHitDealt,
		ProcMask:   core.ProcMaskMelee,
		Outcome:    core.OutcomeLanded,
		ProcChance: float64(training.ProcChance) / 100,
		Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			g.Aftershock.Activate(sim)
		},
	})
}

// aftershockUse makes a spell Aftershock speeds note, when its cast starts, whether Aftershock is
// up; the func it returns, called as the spell lands, spends Aftershock's charge if it was.
func (g *Grovekeeper) aftershockUse(config *core.SpellConfig) func(*core.Simulation) {
	var used bool
	config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, _ *core.Cast) {
		used = g.Aftershock != nil && g.Aftershock.IsActive()
	}
	return func(sim *core.Simulation) {
		if used {
			g.Aftershock.Deactivate(sim)
			used = false
		}
	}
}
