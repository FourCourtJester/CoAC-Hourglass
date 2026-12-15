package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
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
func rageValue(a *Ability) float64 {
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

	// shard is Stoneshard, and threwShard what each one thrown brings, whether it lands or not; nil for nothing.
	shard      *Ability
	threwShard func(sim *core.Simulation, target *core.Unit)

	specAbilities
	specProcs
	earthshaping
	geomancy
	geotalents
	mountain
	mountainTalents
	talents
	cooldowns
	utility
	untaken
}

func (p *Primalist) registerSpells() {
	p.hurried = map[*core.Spell]int{}
	p.registerGeodeBarrage()
	p.registerSeismicCrash()
	p.registerSeismicSpike()
	p.registerStoneshard()
	p.registerWildclaw()
	p.registerEarthquake()
	p.registerTherazanesRage()
	p.registerSeismicWave()
	p.registerPrimalRush()
	p.registerGroveTraining()
	p.registerSpecAbilities()
	p.registerEarthshaping()
	p.registerGeomancy()
	p.registerTalents()
	p.registerSpecTalents()
	p.registerCooldowns()
	p.registerUtility()
	p.registerUntaken()
	p.registerGeotalents()
	p.registerMountain()
	p.registerMountainTalents()
	p.registerHealing()
	p.registerBeastTalents()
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
func (p *Primalist) registerGeodeBarrage() {
	a, stone := p.Ability(GeodeBarrageID), p.Ability(GeodeStoneID)
	i := a.EffectIndex(coac.EffectApplyAura, coac.AuraPeriodicTriggerSpellWithValue)
	n, period, atApply := a.Ticks(i)
	rageSpell := p.Ability(GeodeBarrageRageID)
	ri := rageSpell.EffectIndex(coac.EffectEnergize, 0)
	rage := p.NewRageMetrics(rageSpell.ActionID())

	stoneConfig := p.SpellConfig(stone)
	stoneConfig.Flags = core.SpellFlagNoOnCastComplete
	stoneConfig.Cast = core.CastConfig{}
	sp, ap := stone.Coefficients(0, false)
	stoneConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := stone.ModValue(0, a.Roll(sim, i)) + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
		if spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit).Landed() {
			p.AddRage(sim, rageSpell.Roll(sim, ri)/10, rage)
			p.earthshape(sim, 1)
		}
	}
	p.GeodeStone = p.RegisterSpell(stoneConfig)

	config := p.SpellConfig(a)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Geode Barrage"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			p.GeodeStone.SkipCastAndApplyEffects(sim, target)
		},
	}
	used := p.aftershockUse(&config)
	p.lanceUse(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		used(sim)
		if p.lancing {
			// The button's cast is the lance's.
			p.lancing = false
			spell.SpellMetrics[target.UnitIndex].Casts--
			p.LithicReady.Deactivate(sim)
			p.LithicLance.Cast(sim, target)
			return
		}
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
	p.GeodeBarrage = p.RegisterSpell(config)
}

// Seismic Crash: 20 Rage when cast; if it lands, Physical damage at once and every quarter
// second for a second, armor counting and no crits.
func (p *Primalist) registerSeismicCrash() {
	a := p.Ability(SeismicCrashID)
	i := a.EffectIndex(coac.EffectApplyAura, coac.AuraPeriodicDamage)
	n, period, atApply := a.Ticks(i)
	crashRage := p.Ability(CrashRageID)
	rage, rageGain := p.NewRageMetrics(crashRage.ActionID()), rageValue(crashRage)

	config := p.SpellConfig(a)
	config.Flags |= core.SpellFlagApplyArmorReduction
	config.DamageMultiplier = a.DamageMultiplier(true)
	// Earthshaker and Therazane's Blessing let the ticks crit, at spell crit (the spell is magic).
	crits := p.Coac.Learned(EarthshakerID) || p.Coac.Learned(TherazanesBlessingID)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Seismic Crash"},
		NumberOfTicks: n,
		TickLength:    period,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			dot.SnapshotBaseDamage = a.Damage(sim, dot.Spell, i, true)
			if crits {
				dot.SnapshotCritChance = dot.Spell.SpellCritChance(target)
			}
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(dot.Spell.Unit.AttackTables[target.UnitIndex])
		},
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			outcome := dot.OutcomeTick
			if crits {
				outcome = dot.OutcomeSnapshotCrit
			}
			dot.CalcAndDealPeriodicSnapshotDamage(sim, target, outcome)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.AddRage(sim, rageGain, rage)
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			dot := spell.Dot(target)
			dot.Apply(sim)
			if atApply {
				dot.TickOnce(sim)
			}
		}
		spell.DealOutcome(sim, result)
		p.earthshape(sim, crashShapes)
	}
	p.SeismicCrash = p.RegisterSpell(config)
}

// Seismic Spike: Physical damage to up to 5 enemies, and 4 Rage for each it hits.
func (p *Primalist) registerSeismicSpike() {
	a := p.Ability(SeismicSpikeID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	spikeRage := p.Ability(SpikeRageID)
	rage, rageGain := p.NewRageMetrics(spikeRage.ActionID()), rageValue(spikeRage)

	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, a.Targets(i)+p.cracks()) {
			result := spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
			if result.Landed() {
				p.AddRage(sim, rageGain, rage)
			}
		}
		p.earthshape(sim, spikeShapes)
	}
	p.SeismicSpike = p.RegisterSpell(config)
}

// Stoneshard: a 2 sec cast of Physical damage, 5% stronger for each Earthshaping.
func (p *Primalist) registerStoneshard() {
	p.shard = p.Ability(StoneshardID)
	config := p.SpellConfig(p.shard)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.throwShard(sim, target, spell)
	}
	p.Stoneshard = p.RegisterSpell(config)
}

// throwShard plays a Stoneshard at the target with the spell: the cast one, or Rockslide's.
func (p *Primalist) throwShard(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
	damage := p.shard.Damage(sim, spell, p.shard.EffectIndex(coac.EffectSchoolDamage, 0), false) * p.shaped(p.shapedShard)
	spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
	if p.threwShard != nil {
		p.threwShard(sim, target)
	}
}

// Wildclaw: a main hand strike of normalized weapon damage and a bonus and, if it lands, an off
// hand strike of its own (504240) with a bonus the main hand's spell gives it. The game halves the
// off hand's bonus with its damage.
func (p *Primalist) registerWildclaw() {
	a, oh := p.Ability(WildclawID), p.Ability(WildclawOffhandID)
	mhBonus := a.Value(a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0))
	ohBonus := a.Value(a.EffectIndex(coac.EffectTriggerSpellWithValue, 0))

	if p.AutoAttacks.IsDualWielding {
		ohConfig := p.SpellConfig(oh)
		ohConfig.ProcMask = core.ProcMaskMeleeOHSpecial
		ohConfig.Flags = core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete
		ohConfig.Cast = core.CastConfig{}
		ohConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := spell.Unit.OHNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + ohBonus*0.5
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		}
		p.WildclawOffhand = p.RegisterSpell(ohConfig)
	}

	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		// Wild Carnage jumps the strike to more enemies, each jump doing less.
		jumps, mult := 0, p.primalMightClaw
		if p.WildCarnage != nil && p.WildCarnage.IsActive() {
			jumps = p.wildCarnageJumps
		}
		var primary *core.SpellResult
		for _, enemy := range enemies(sim, target, 1+jumps) {
			damage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + mhBonus
			damage *= mult * p.bleedBonus(enemy)
			result := spell.CalcAndDealDamage(sim, enemy, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
			if primary == nil {
				primary = result
			}
			mult *= p.wildCarnageJump
		}
		if primary.Landed() && p.WildclawOffhand != nil {
			p.WildclawOffhand.SkipCastAndApplyEffects(sim, target)
		}
	}
	p.Wildclaw = p.RegisterSpell(config)
}

// Earthquake: a 2 sec cast that shakes the ground under the target, Nature damage to up to 12
// enemies there at once and every 3 sec for 9 sec. Nothing misses it (it's a persistent area
// aura) and its ticks don't crit.
func (p *Primalist) registerEarthquake() {
	a := p.Ability(EarthquakeID)
	i := a.EffectIndex(coac.EffectPersistentAreaAura, 0)
	n, period, atApply := a.Ticks(i)
	// The damage of a tick, and the enemy the ground shakes under: an AOE dot ticks on its caster.
	var tick float64
	var center *core.Unit

	config := p.SpellConfig(a)
	config.DamageMultiplier = a.DamageMultiplier(true)
	config.Dot = core.DotConfig{
		IsAOE:         true,
		Aura:          core.Aura{Label: "Earthquake"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
			outcome := dot.OutcomeTick
			if p.periodicCrits {
				outcome = dot.OutcomeSnapshotCrit
			}
			for _, enemy := range enemies(sim, center, a.Targets(i)) {
				dot.Spell.CalcAndDealPeriodicDamage(sim, enemy, tick*p.cragged(enemy), outcome)
			}
		},
	}
	used := p.aftershockUse(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		used(sim)
		tick, center = a.Damage(sim, spell, i, true)*p.shaped(p.shapedQuake), target
		dot := spell.AOEDot()
		dot.Apply(sim)
		dot.SnapshotCritChance = spell.SpellCritChance(target)
		if atApply {
			dot.TickOnce(sim)
		}
	}
	p.Earthquake = p.RegisterSpell(config)
}

// Therazane's Rage: off the GCD, Rage and a share of maximum mana at once, then Rage every second
// and mana every 2 sec for 10 sec (503735).
//
// With Therazane's Gift it's 25 Rage and 15% of maximum mana, then 7 Rage a second and 97 mana
// every 2 sec: 3 mana and 1.55 a level past 2, cut to 89, and the Gift's 5. The 12/5 dummy log
// has these to the point. The tooltip's "2 Rage every 2 sec" is wrong; it ticks every second.
// 503735's INTERRUPT_REGEN aura isn't played.
func (p *Primalist) registerTherazanesRage() {
	a, buff := p.Ability(TherazanesRageID), p.Ability(TherazanesRageAuraID)
	actionID := a.ActionID()
	rage, mana := p.NewRageMetrics(actionID), p.NewManaMetrics(actionID)
	tickRage, tickMana := p.NewRageMetrics(buff.ActionID()), p.NewManaMetrics(buff.ActionID())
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
	p.TherazanesRageAura = p.RegisterAura(core.Aura{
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
							p.AddMana(sim, r.amount, tickMana)
						} else {
							p.AddRage(sim, r.amount, tickRage)
						}
					},
				}))
			}
		},
	})

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		p.AddRage(sim, rageNow, rage)
		p.AddMana(sim, p.MaxMana()*manaPct, mana)
		p.TherazanesRageAura.Activate(sim)
	}
	p.TherazanesRage = p.RegisterSpell(config)
}

// Seismic Wave: Nature damage to up to 8 enemies, and a heal, played only for the talents that
// proc from healing (healing.go).
func (p *Primalist) registerSeismicWave() {
	if !p.Coac.Learned(SeismicWaveID) {
		return
	}
	a := p.Ability(SeismicWaveID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)

	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.heal(sim, healEvent{spellID: SeismicWaveID, critChance: spell.SpellCritChance(&p.Unit)})
		for _, enemy := range enemies(sim, target, a.Targets(i)) {
			spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
		}
	}
	p.SeismicWave = p.RegisterSpell(config)
}

// Primal Rush: a rush to the target for 20 Rage and Nature damage to up to 5 enemies, no
// coefficient. The sim doesn't move.
func (p *Primalist) registerPrimalRush() {
	a := p.Ability(PrimalRushID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	rage := p.NewRageMetrics(a.ActionID())
	rageGain := rageValue(a)

	config := p.SpellConfig(a)
	// The Rage comes per enemy the damage lands on, none on a miss: the server skips the flat
	// energize and grants it from the damage effect's hits (spell_ascension_primal_rush_pet).
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, a.Targets(i)) {
			result := spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
			if result.Landed() {
				p.AddRage(sim, rageGain, rage)
			}
		}
	}
	p.PrimalRush = p.RegisterSpell(config)
}

// Grove Training: melee hits have a 10% chance to give Aftershock, which makes the next Geode
// Barrage or Earthquake instant and 75% cheaper.
func (p *Primalist) registerGroveTraining() {
	if !p.Coac.Learned(GroveTrainingID) {
		return
	}
	p.registerAftershock(GroveTrainingID, "Grove Training", core.ProcMaskMelee)
}

// registerAftershock has the hits of the mask give Aftershock, at the talent's chance.
func (p *Primalist) registerAftershock(talent int, name string, mask core.ProcMask) {
	_, data := coac.SimData()
	aftershock := p.aftershock()
	core.MakeProcTriggerAura(&p.Unit, core.ProcTrigger{
		Name:       name,
		ActionID:   core.ActionID{SpellID: int32(talent)},
		Callback:   core.CallbackOnSpellHitDealt,
		ProcMask:   mask,
		Outcome:    core.OutcomeLanded,
		ProcChance: float64(data.Spell(talent).ProcChance) / 100,
		Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			aftershock.Activate(sim)
		},
	})
}

// aftershock is Aftershock (301086), which Grove Training, Mountain Giant and Seismic Smash give, built once.
func (p *Primalist) aftershock() *core.Aura {
	if p.Aftershock != nil {
		return p.Aftershock
	}
	a := p.Ability(AftershockID)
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
	affected := []*core.Spell{p.GeodeBarrage, p.Earthquake}

	p.Aftershock = p.RegisterAura(core.Aura{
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
	return p.Aftershock
}

// aftershockUse makes a spell Aftershock speeds note, when its cast starts, whether Aftershock is
// up; the func it returns, called as the spell lands, spends Aftershock's charge if it was.
func (p *Primalist) aftershockUse(config *core.SpellConfig) func(*core.Simulation) {
	var used bool
	config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, _ *core.Cast) {
		used = p.Aftershock != nil && p.Aftershock.IsActive()
	}
	return func(sim *core.Simulation) {
		if used {
			p.Aftershock.Deactivate(sim)
			used = false
		}
	}
}
