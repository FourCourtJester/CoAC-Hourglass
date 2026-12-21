package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Geomancy's abilities (spec 95), each a talent of its tree, and what they cast (AscensionPrimalist*.cpp; see
// docs/geomancy-notes.md).
const (
	SeismicTremorID      = 680442
	TremorRageID         = 681280 // Rage from each of Seismic Tremor's hits and ticks.
	TerrasurgeID         = 681119
	TerrasurgeDebuffID   = 573070
	LithicLanceID        = 681251
	MagmaFissureID       = 802793
	MagmaFissureBuffID   = 803299 // The next spell is instant.
	EruptionID           = 802335
	MagmaGeodeID         = 803140
	GolemFormID          = 805335
	GolemFormHasteID     = 801615
	TherazanesMightID    = 805336
	TherazanesBlessingID = 560156
	MagmatismID          = 706174

	// Seismic Tremor's first two ticks deal this share of what the spell's aura holds, and each two after them a step more,
	// up to so many steps (TremorTickMultiplier, live-2026-12-20).
	tremorFirst, tremorStep, tremorSteps = 0.55, 0.30, 3
	// terrasurgeLasts is how long Terrasurge's armor cut does: the spell gives its debuff twice the data's time.
	terrasurgeLasts = 10 * time.Second
	// lanceRage is what a Lithic Lance that deals damage gives.
	lanceRage = 20
	// magmatismAbove is the share of its health a target has more than for Magmatism.
	magmatismAbove = 0.75
)

// geomancy are the spec's spells and auras, nil for one the character doesn't have.
type geomancy struct {
	SeismicTremor    *core.Spell
	Terrasurge       *core.Spell
	TerrasurgeDebuff core.AuraArray
	LithicLance      *core.Spell
	MagmaFissure     *core.Spell
	MagmaFissureBuff *core.Aura
	Eruption         *core.Spell
	MagmaGeode       *core.Spell
	GolemForm        *core.Spell
	GolemFormAura    *core.Aura

	// hurried are how many buffs make each spell instant.
	hurried map[*core.Spell]int
	// lancing is whether the Geode Barrage being cast is a Lithic Lance.
	lancing bool
	// periodicCrits is whether Therazane's Blessing lets Seismic Tremor, Seismic Crash and Earthquake crit over time.
	periodicCrits bool
}

func (p *Primalist) registerGeomancy() {
	if p.Coac.SpecID == GeomancySpecID && p.Wildclaw != nil {
		// She fights at range.
		p.Wildclaw.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return false }
	}
	p.RegisterResetEffect(func(*core.Simulation) { p.lancing = false })
	p.registerSeismicTremor()
	p.registerTerrasurge()
	p.registerLithicLance()
	p.registerEruption()
	p.registerMagmaFissure()
	p.registerGolemForm()
}

// Seismic Tremor: a hit, and a tick every 3 sec for 24 of the effect's value and 55% of Nature spell power, which deal 55%
// of it, then 85%, 115% and 145%, two ticks at a time; the eight average out to all of it (live-2026-12-20). Each hit and
// tick that deals damage gives Rage.
func (p *Primalist) registerSeismicTremor() {
	if !p.Coac.Learned(SeismicTremorID) {
		return
	}
	a := p.Ability(SeismicTremorID)
	di, ti := a.EffectIndex(coac.EffectSchoolDamage, 0), a.EffectIndex(coac.EffectApplyAura, coac.AuraPeriodicDamage)
	period := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(ti).Amplitude))) * time.Millisecond
	lasts := time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
	ticks := int32(lasts / period)
	rageSpell := p.Ability(TremorRageID)
	metrics, gain := p.NewRageMetrics(rageSpell.ActionID()), rageValue(rageSpell)
	rage := func(sim *core.Simulation, result *core.SpellResult) {
		if result.Damage > 0 {
			p.AddRage(sim, gain, metrics)
		}
	}
	// The ticks take the periodic modifiers, and the spell's own multiplier has the direct ones.
	dots := a.DamageMultiplier(true) / a.DamageMultiplier(false)
	sp, ap := a.Coefficients(ti, true)

	config := p.SpellConfig(a)
	config.Flags |= core.SpellFlagApplyArmorReduction
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Seismic Tremor"},
		NumberOfTicks: ticks,
		TickLength:    period,
		OnSnapshot: func(_ *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			dot.SnapshotBaseDamage = (a.Value(ti) + sp*dot.Spell.SpellPower() + ap*dot.Spell.MeleeAttackPower()) * dots
			dot.SnapshotCritChance = dot.Spell.SpellCritChance(target)
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(dot.Spell.Unit.AttackTables[target.UnitIndex])
		},
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			whole := dot.SnapshotBaseDamage
			dot.SnapshotBaseDamage *= tremorTick(dot.TickCount)
			outcome := dot.OutcomeTick
			if p.periodicCrits {
				outcome = dot.OutcomeSnapshotCrit
			}
			rage(sim, dot.CalcAndDealPeriodicSnapshotDamage(sim, target, outcome))
			dot.SnapshotBaseDamage = whole
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealDamage(sim, target, a.Damage(sim, spell, di, false), spell.OutcomeMagicHitAndCrit)
		rage(sim, result)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
		p.earthshape(sim, tremorShapes)
	}
	p.SeismicTremor = p.RegisterSpell(config)
}

// tremorTick is the share of what its aura holds that a tick of Seismic Tremor deals, the first being 1.
func tremorTick(tick int32) float64 {
	return tremorFirst + tremorStep*float64(min((max(tick, 1)-1)/2, tremorSteps))
}

// Terrasurge: a 2.5 sec cast for 45 Rage, 10% stronger for each Earthshaping, that halves its target's armor. With
// Therazane's Might it always crits a target with Seismic Tremor.
func (p *Primalist) registerTerrasurge() {
	if !p.Coac.Learned(TerrasurgeID) {
		return
	}
	a := p.Ability(TerrasurgeID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	left := 1 + p.Ability(TerrasurgeDebuffID).Value(0)/100
	p.TerrasurgeDebuff = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Terrasurge",
			ActionID: core.ActionID{SpellID: TerrasurgeDebuffID},
			Duration: terrasurgeLasts,
			OnGain:   func(aura *core.Aura, _ *core.Simulation) { aura.Unit.PseudoStats.ArmorMultiplier *= left },
			OnExpire: func(aura *core.Aura, _ *core.Simulation) { aura.Unit.PseudoStats.ArmorMultiplier /= left },
		})
	})
	sure := p.Coac.Learned(TherazanesMightID)

	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := a.Damage(sim, spell, i, false) * p.shaped(p.shapedSurge) * p.geomolded()
		outcome := spell.OutcomeMagicHitAndCrit
		if sure && p.SeismicTremor != nil && p.SeismicTremor.Dot(target).IsActive() {
			spell.BonusCritRating += 100 * core.CritRatingPerCritChance
			defer func() { spell.BonusCritRating -= 100 * core.CritRatingPerCritChance }()
		}
		if spell.CalcAndDealDamage(sim, target, damage, outcome).Landed() {
			p.TerrasurgeDebuff.Get(target).Activate(sim)
		}
		p.surged(sim)
	}
	p.Terrasurge = p.RegisterSpell(config)
}

// Lithic Lance: what Geode Barrage casts while it's ready, an instant hit for 20 Rage and 2 Earthshaping.
func (p *Primalist) registerLithicLance() {
	if p.LithicReady == nil {
		return
	}
	a := p.Ability(LithicLanceID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	rage := p.NewRageMetrics(a.ActionID())
	config := p.SpellConfig(a)
	// Geode Barrage's button has its cost and global cooldown.
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if spell.CalcAndDealDamage(sim, target, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit).Damage > 0 {
			p.AddRage(sim, lanceRage, rage)
		}
		p.earthshape(sim, lanceShapes)
		p.ruptured(sim)
	}
	p.LithicLance = p.RegisterSpell(config)
	// The lance costs 2% of base mana, and the barrage 12%.
	p.lanceCost = float64(a.ManaCostPercentage) / float64(p.Ability(GeodeBarrageID).ManaCostPercentage)
}

// lanceUse notes, as a Geode Barrage starts, whether it's a Lithic Lance.
func (p *Primalist) lanceUse(config *core.SpellConfig) {
	noted := config.Cast.ModifyCast
	config.Cast.ModifyCast = func(sim *core.Simulation, spell *core.Spell, cast *core.Cast) {
		if noted != nil {
			noted(sim, spell, cast)
		}
		p.lancing = p.LithicReady != nil && p.LithicReady.IsActive()
	}
}

// Eruption: a Magma Geode at once and every 0.2 sec for 0.2 sec, and 0.2 more for each Earthshaping, which it needs. It
// isn't a channel: the character casts on.
func (p *Primalist) registerEruption() {
	if !p.Coac.Learned(EruptionID) {
		return
	}
	a, geode := p.Ability(EruptionID), p.Ability(MagmaGeodeID)
	high := 1.0
	if p.Coac.Learned(MagmatismID) {
		high += p.Ability(MagmatismID).Value(1) / 100
	}
	geodeConfig := p.SpellConfig(geode)
	geodeConfig.Flags = core.SpellFlagNoOnCastComplete
	geodeConfig.Cast = core.CastConfig{}
	// The server has it deal Fire and Nature damage at once.
	geodeConfig.SpellSchool = core.SpellSchoolFire | core.SpellSchoolNature
	geodeConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := geode.Damage(sim, spell, 0, false)
		if sim.GetRemainingDurationPercent() > magmatismAbove {
			damage *= high
		}
		spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
	}
	p.MagmaGeode = p.RegisterSpell(geodeConfig)

	_, period, _ := a.Ticks(0)
	config := p.SpellConfig(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool {
		return p.Earthshaping != nil && p.Earthshaping.IsActive()
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			lasts := time.Duration(a.DurationMs()) * time.Millisecond
			if p.Earthshaping.IsActive() {
				lasts += p.shapedEruption * time.Duration(p.Earthshaping.GetStacks())
			}
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period: period, NumTicks: 1 + int(lasts/period), TickImmediately: true,
				OnAction: func(sim *core.Simulation) { p.MagmaGeode.Cast(sim, target) },
			})
		}
		spell.DealOutcome(sim, result)
	}
	p.Eruption = p.RegisterSpell(config)
}

// Magma Fissure: Fire damage in a line, and the next Geode Barrage, Terrasurge, Stoneshard or Earthquake within 6 sec is
// instant.
func (p *Primalist) registerMagmaFissure() {
	if !p.Coac.Learned(MagmaFissureID) {
		return
	}
	a, buff := p.Ability(MagmaFissureID), p.Ability(MagmaFissureBuffID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	affected := &procSpells{spells: p.procCandidates, family: a.SpellFamilyName, mask: buff.Effects()[0].ClassMask}
	hurry := func(by int) {
		for _, s := range p.procCandidates() {
			// Only what the character casts itself has a cast to hurry.
			if s != nil && s.Flags.Matches(core.SpellFlagAPL) && affected.has(s) {
				p.hurry(s, by)
			}
		}
	}
	p.MagmaFissureBuff = p.RegisterAura(core.Aura{
		Label:    "Magma Fissure",
		ActionID: buff.ActionID(),
		Duration: time.Duration(buff.DurationMs()) * time.Millisecond,
		OnGain:   func(*core.Aura, *core.Simulation) { hurry(1) },
		OnExpire: func(*core.Aura, *core.Simulation) { hurry(-1) },
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// A Lithic Lance is no Geode Barrage, and leaves it be.
			if affected.has(spell) && !(spell == p.GeodeBarrage && p.lancing) {
				aura.Deactivate(sim)
			}
		},
	})
	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, 0) {
			spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
		}
		p.MagmaFissureBuff.Activate(sim)
	}
	p.MagmaFissure = p.RegisterSpell(config)
}

// Golem Form: 20 sec of 20% haste, for spells and attacks. Its armor isn't played.
func (p *Primalist) registerGolemForm() {
	if !p.Coac.Learned(GolemFormID) {
		return
	}
	a, haste := p.Ability(GolemFormID), p.Ability(GolemFormHasteID)
	melee := 1 + haste.Value(haste.EffectIndex(coac.EffectApplyAura, coac.AuraModMeleeHaste))/100
	casts := 1 + haste.Value(haste.EffectIndex(coac.EffectApplyAura, coac.AuraHasteSpells))/100
	p.GolemFormAura = p.RegisterAura(core.Aura{
		Label:    "Golem Form",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, melee)
			p.MultiplyCastSpeed(casts)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, 1/melee)
			p.MultiplyCastSpeed(1 / casts)
		},
	})
	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.GolemFormAura.Activate(sim)
	}
	p.GolemForm = p.RegisterSpell(config)
}
