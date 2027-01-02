// Package stormbringer is the Stormbringer's spec code on the generic player (coac/generic). The
// data plays the spells it can alone; this plays the rest, as the server's scripts do (see
// docs/maelstrom-notes.md).
package stormbringer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// SpecMaelstrom is Maelstrom's spec ID.
const SpecMaelstrom = 14

func RegisterAll() {
	generic.RegisterSpec(SpecMaelstrom, func(g *generic.Generic) generic.Spec { return &Maelstrom{g: g} })
	for _, spec := range []int{SpecWind, SpecLightning} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newStormbringer(g, spec) })
	}
}

// Stormbringer spells and talents, by spell ID.
const (
	familyStormbringer = 22

	conductiveTalent     = 92098  // Brine or Shock grants Conductive; Torrential Wrath triggers Conduction.
	conductive           = 567559 // On the caster: Torrential Wrath and Deluge trigger Conduction while it's up.
	conductiveStacks     = 567573 // On the caster: each stack adds to Conduction, Deluge and Electrocute.
	conduction           = 567560
	conductiveWipe       = 100 * time.Millisecond // From a Deluge or Torrential Wrath hit to its stacks coming off.
	geyser               = 800374
	stormcloud           = 801859
	charge               = 804826
	stormfury            = 532751
	drowning             = 806406
	drownBlast           = 806408
	unbridledFlow        = 578299 // Brine or Shock deals 15% more while channeling Stormflow.
	stormSynergy         = 578300 // Electrocute while channeling Stormflow grants Conductive.
	shockinglyPowerful   = 572310 // Torrential Wrath crits trigger Conduction.
	bursting             = 806397 // Drowning's stacks are worth 20% more.
	prodigy              = 560023 // Stormflow can crit.
	kineticEnergyTalent  = 806409 // Torrential Wrath or Deluge grants a stack of Kinetic Energy.
	kineticEnergy        = 806410
	lethalCurrent1       = 705663 // Electrocute's crit chance below 20% health, by rank.
	lethalCurrent2       = 707797
	flowOfWrath          = 801855 // Crit chance against a target with Drown on it.
	hydroPowered         = 300616 // More damage from crits.
	stormflowCooldownTag = 1
)

// The Stormbringer spells the spec plays, by their family flags (the server's scripts read them so).
func isTorrentialWrath(s *coac.Spell) bool {
	return s.SpellFamilyFlags[1]&1 != 0 && s.SpellFamilyFlags[2]&0x20 != 0
}
func isBrine(s *coac.Spell) bool         { return s.SpellFamilyFlags[1]&0x80 != 0 }
func isShock(s *coac.Spell) bool         { return s.SpellFamilyFlags[0]&0x800 != 0 }
func isDeluge(s *coac.Spell) bool        { return s.SpellFamilyFlags[1]&0x8000 != 0 }
func isStormflow(s *coac.Spell) bool     { return s.SpellFamilyFlags[1]&0x10000 != 0 }
func isDrown(s *coac.Spell) bool         { return s.SpellFamilyFlags[1]&0x8000000 != 0 }
func isEyeOfTheStorm(s *coac.Spell) bool { return s.SpellFamilyFlags[2]&0x400 != 0 }
func isElectrocute(s *coac.Spell) bool {
	return s.SpellFamilyFlags[0]&0x2000000 != 0 && s.SpellFamilyFlags[2]&0x20 != 0
}

// Maelstrom is the Maelstrom Stormbringer's spells and talents.
type Maelstrom struct {
	g *generic.Generic

	torrentialWrath, brine, shock, deluge, electrocute, stormflow, drown *core.Spell
	conduction, geyser, drownBlast, chargeSpell                          *core.Spell

	// Stormflow's channel on the caster: Brine, Shock and (with Storm Synergy) Electrocute cast
	// instantly during it, and any other cast ends it.
	channel     *core.Aura
	conductive  *core.Aura
	stacks      *core.Aura
	charge      *core.Aura
	kinetic     *core.Aura
	drowning    core.AuraArray
	stormclouds core.AuraArray
	// The target of the caster's last Drown, which Conductive's stacks add Drowning to.
	drownTarget *core.Unit

	// The Conductive stacks' percents per stack on Conduction and Deluge, Deluge alone (Voltaic
	// Mastery) and Electrocute (Hydromatic).
	perStack, delugePerStack, electrocutePerStack float64
	drowningPerStack                              float64
	// Whether Conductive's damage stacks are to come off (consumeStacks).
	consuming bool

	maelstromProcs
	maelstromTree
}

func (m *Maelstrom) has(id int) bool {
	for _, s := range m.g.Coac.TalentSpells() {
		if s == id {
			return true
		}
	}
	return m.g.Coac.Learned(id)
}

func (m *Maelstrom) Initialize(g *generic.Generic) {
	_, spells := coac.SimData()
	for _, id := range g.Coac.LearnedSpells(spells) {
		s := spells.Spell(id)
		if s == nil || s.SpellFamilyName != familyStormbringer || s.IsPassive() {
			continue
		}
		switch {
		case isTorrentialWrath(s) && m.torrentialWrath == nil:
			m.torrentialWrath = m.castSpell(s)
		case isStormflow(s) && m.stormflow == nil:
			m.registerStormflow(s)
		case isBrine(s) && m.brine == nil:
			m.brine = m.castSpell(s)
		case isShock(s) && m.shock == nil:
			m.shock = m.castSpell(s)
		case isDeluge(s) && m.deluge == nil:
			m.deluge = m.castSpell(s)
		case isElectrocute(s) && m.electrocute == nil:
			m.electrocute = m.castSpell(s)
		case isDrown(s) && m.drown == nil:
			m.registerDrown(s)
		case isEyeOfTheStorm(s):
			m.registerEyeOfTheStorm(s)
		case s.ID == stormcloud:
			m.registerStormcloud(s)
		case s.ID == charge:
			m.registerCharge(s)
		case s.ID == stormfury:
			m.registerStormfury(s)
		}
	}
	m.registerConductive(spells)
	if m.has(kineticEnergyTalent) {
		m.registerKineticEnergy(spells.Spell(kineticEnergy))
	}
	if m.channel != nil {
		// The spells the sim casts for their cost and GCD alone (utility, movement, buffs it
		// doesn't play) wait for Stormflow's channel to end: they'd only end it for nothing.
		g.OnSpellRegistered(func(spell *core.Spell) {
			if !spell.Flags.Matches(core.SpellFlagAPL) || !spell.Flags.Matches(core.SpellFlagNoMetrics) {
				return
			}
			extra := spell.ExtraCastCondition
			spell.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
				return !m.channel.IsActive() && (extra == nil || extra(sim, target))
			}
		})
	}
	m.registerProcs()
	m.registerTree()
	m.hardenCrits(spells)
	core.MakePermanent(g.RegisterAura(core.Aura{
		Label:           "Maelstrom",
		OnSpellHitDealt: m.onSpellHitDealt,
		OnCastComplete:  m.onCastComplete,
	}))
}

// hardenCrits is Hydro Powered: more damage from the crits of every school but Physical (MOD_CRIT_DAMAGE_BONUS), which the
// character sheet has no stat for.
func (m *Maelstrom) hardenCrits(spells *coac.SpellData) {
	if !m.has(hydroPowered) {
		return
	}
	more := 1 + float64(spells.Spell(hydroPowered).Effects()[0].Value())/100
	m.g.OnSpellRegistered(func(spell *core.Spell) {
		if !spell.SpellSchool.Matches(core.SpellSchoolPhysical) && spell.CritMultiplier > 1 {
			spell.CritMultiplier = 1 + (spell.CritMultiplier-1)*more
		}
	})
}

func (m *Maelstrom) Reset(sim *core.Simulation) {
	m.drownTarget = nil
	m.consuming = false
	m.resetTree(sim)
}

// castSpell registers one of the spec's damage spells, cast instantly while channeling Stormflow
// when the server lets it be, and ending the channel at its start when not.
func (m *Maelstrom) castSpell(s *coac.Spell) *core.Spell {
	a := m.g.AbilityOf(s)
	config := m.g.DamageSpellConfig(a)
	config.Cast.ModifyCast = func(sim *core.Simulation, spell *core.Spell, cast *core.Cast) {
		if spell == m.torrentialWrath {
			m.hurries(cast)
		}
		if m.channel == nil || !m.channel.IsActive() {
			return
		}
		if m.castsDuringChannel(spell) {
			cast.CastTime = 0
		} else {
			m.endChannel(sim)
		}
	}
	if isBrine(s) || isShock(s) {
		// Unbridled Flow: more damage while channeling Stormflow (the server's script, from its
		// first effect, which it dummies).
		if m.has(unbridledFlow) {
			_, spells := coac.SimData()
			mult := 1 + float64(spells.Spell(unbridledFlow).Effects()[0].Value())/100
			apply := config.ApplyEffects
			config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				if m.channel != nil && m.channel.IsActive() {
					spell.DamageMultiplier *= mult
					apply(sim, target, spell)
					spell.DamageMultiplier /= mult
					return
				}
				apply(sim, target, spell)
			}
		}
	}
	if isDeluge(s) || isElectrocute(s) {
		// Conductive's stacks add to Deluge and Electrocute.
		apply := config.ApplyEffects
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			per := m.electrocutePerStack
			if spell == m.deluge {
				per = m.perStack + m.delugePerStack
			}
			mult := 1 + per/100*float64(m.stacks.GetStacks())
			spell.DamageMultiplier *= mult
			apply(sim, target, spell)
			spell.DamageMultiplier /= mult
		}
	}
	if isElectrocute(s) {
		m.lethalCurrent(&config)
	}
	if isTorrentialWrath(s) {
		m.spreads(a, &config)
	}
	return m.g.RegisterSpell(config)
}

// lethalCurrent is Lethal Current's crit chance for Electrocute on a target below 20% health
// (its ADD_PCT_MODIFIER of crit chance, with the server's health condition), at the rank taken.
func (m *Maelstrom) lethalCurrent(config *core.SpellConfig) {
	_, spells := coac.SimData()
	var crit float64
	for _, id := range []int{lethalCurrent1, lethalCurrent2} {
		if m.has(id) {
			crit = float64(spells.Spell(id).Effects()[0].Value()) * core.CritRatingPerCritChance
		}
	}
	if crit == 0 {
		return
	}
	apply := config.ApplyEffects
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if !sim.IsExecutePhase20() {
			apply(sim, target, spell)
			return
		}
		spell.BonusCritRating += crit
		apply(sim, target, spell)
		spell.BonusCritRating -= crit
	}
}

// castsDuringChannel says whether the spell casts during Stormflow's channel without ending it
// (Unit::CanCastDuringChannel): Brine, Shock, and Electrocute with Storm Synergy.
func (m *Maelstrom) castsDuringChannel(spell *core.Spell) bool {
	switch {
	case spell == m.brine || spell == m.shock:
		return true
	case spell == m.electrocute:
		return m.has(stormSynergy)
	}
	return false
}

func (m *Maelstrom) endChannel(sim *core.Simulation) {
	if m.channel.IsActive() {
		m.stormflow.Dot(m.channelTarget()).Deactivate(sim)
		m.channel.Deactivate(sim)
	}
}

func (m *Maelstrom) channelTarget() *core.Unit {
	for _, t := range m.g.Env.Encounter.TargetUnits {
		if m.stormflow.Dot(t).IsActive() {
			return t
		}
	}
	return m.g.CurrentTarget
}

// registerStormflow is Stormflow's channel: its ticks, hasted, on the target, while the caster
// channels. It isn't cast again while it's channeled.
func (m *Maelstrom) registerStormflow(s *coac.Spell) {
	g := m.g
	m.channel = g.RegisterAura(core.Aura{
		Label:    "Stormflow (channel)",
		ActionID: core.ActionID{SpellID: int32(s.ID), Tag: stormflowCooldownTag},
		Duration: core.NeverExpires,
	})
	config := g.DamageSpellConfig(g.AbilityOf(s))
	config.Dot.AffectedByCastSpeed = true
	config.Dot.Aura.OnGain = func(_ *core.Aura, sim *core.Simulation) { m.channel.Activate(sim) }
	config.Dot.Aura.OnExpire = func(_ *core.Aura, sim *core.Simulation) { m.channel.Deactivate(sim) }
	if m.has(prodigy) {
		snapshot := config.Dot.OnSnapshot
		config.Dot.OnSnapshot = func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
			snapshot(sim, target, dot, isRollover)
			dot.SnapshotCritChance = dot.Spell.SpellCritChance(target)
		}
		config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeSnapshotCrit)
		}
	}
	tick := config.Dot.OnTick
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		tick(sim, target, dot)
		m.paceFlow(sim, dot)
	}
	apply := config.ApplyEffects
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		dot := spell.Dot(target)
		if m.unstable != nil {
			dot.TickLength = m.flowLength
		}
		apply(sim, target, spell)
		if dot.IsActive() {
			m.startFlow(sim, dot)
		}
	}
	extra := config.ExtraCastCondition
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return !m.channel.IsActive() && (extra == nil || extra(sim, target))
	}
	m.stormflow = g.RegisterSpell(config)
}

// registerConductive is Conductive on the caster, its stacks, and Conduction, which they add to.
func (m *Maelstrom) registerConductive(spells *coac.SpellData) {
	g := m.g
	m.conductive = g.RegisterAura(core.Aura{
		Label:    "Conductive",
		ActionID: core.ActionID{SpellID: conductive},
		Duration: time.Duration(spells.Spell(conductive).DurationMs()) * time.Millisecond,
	})
	st := spells.Spell(conductiveStacks)
	m.stacks = g.RegisterAura(core.Aura{
		Label:     "Conductive (stacks)",
		ActionID:  core.ActionID{SpellID: conductiveStacks},
		Duration:  time.Duration(st.DurationMs()) * time.Millisecond,
		MaxStacks: int32(max(st.StackAmount, 1)),
	})
	sa := g.AbilityOf(st)
	m.perStack = sa.Value(0)
	m.electrocutePerStack = sa.Value(1)
	m.delugePerStack = sa.Value(2)
	m.conduction = g.TriggeredDamageSpell(g.AbilityOf(spells.Spell(conduction)))
	apply := m.conduction.ApplyEffects
	m.conduction.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		mult := 1 + m.perStack/100*float64(m.stacks.GetStacks())
		spell.DamageMultiplier *= mult
		apply(sim, target, spell)
		spell.DamageMultiplier /= mult
	}
	if m.has(stormcloud) {
		m.geyser = g.TriggeredDamageSpell(g.AbilityOf(spells.Spell(geyser)))
	}
}

// consumeStacks is Conductive's proc on a Deluge or Torrential Wrath hit (spell_proc 567559, from
// live-2026-12-17): 567577 then 570039 take the damage stacks off 100 ms later, after the Conduction it
// triggered. Conductive itself stays.
func (m *Maelstrom) consumeStacks(sim *core.Simulation) {
	if m.consuming {
		return
	}
	m.consuming = true
	classkit.After(sim, conductiveWipe, func(sim *core.Simulation) {
		m.consuming = false
		m.stacks.Deactivate(sim)
	})
}

// gainConductive is a stack of Conductive, and of Drowning on the caster's Drown target.
func (m *Maelstrom) gainConductive(sim *core.Simulation) {
	m.conductive.Activate(sim)
	m.stacks.Activate(sim)
	m.stacks.AddStack(sim)
	if t := m.drownTarget; t != nil && m.drown != nil && m.drown.Dot(t).IsActive() {
		d := m.drowning.Get(t)
		d.Activate(sim)
		d.AddStack(sim)
	}
}

// registerKineticEnergy is Kinetic Energy's stacks of crit chance, for 12 sec from the first:
// another stack doesn't refresh them (its tooltip).
func (m *Maelstrom) registerKineticEnergy(s *coac.Spell) {
	g := m.g
	// MOD_CRIT_PCT: crit chance, melee and spell, per stack.
	crit := g.AbilityOf(s).Value(0) * core.CritRatingPerCritChance
	add := stats.Stats{stats.MeleeCrit: crit, stats.SpellCrit: crit}
	m.kinetic = g.RegisterAura(core.Aura{
		Label:     "Kinetic Energy",
		ActionID:  core.ActionID{SpellID: int32(s.ID)},
		Duration:  time.Duration(s.DurationMs()) * time.Millisecond,
		MaxStacks: int32(max(s.StackAmount, 1)),
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			aura.Unit.AddStatsDynamic(sim, add.Multiply(float64(newStacks-oldStacks)))
		},
	})
}

// gainKineticEnergy is a stack of Kinetic Energy, which keeps the duration it has.
func (m *Maelstrom) gainKineticEnergy(sim *core.Simulation) {
	if m.kinetic == nil {
		return
	}
	if !m.kinetic.IsActive() {
		m.kinetic.Activate(sim)
	}
	m.kinetic.AddStack(sim)
}

// registerDrown is Drown: at the end of its 7.9 sec, a blast of its third effect's value and
// spell power, more for each stack of Drowning on its target, which it spends.
func (m *Maelstrom) registerDrown(s *coac.Spell) {
	g := m.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	e := a.Effect(2)
	config := g.SpellConfig(a)
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.Flags |= core.SpellFlagAPL
	config.ProcMask = core.ProcMaskSpellDamage
	// Flow of Wrath: the crit is against Drown's target, the only target in a single-target fight.
	var crit stats.Stats
	if m.has(flowOfWrath) {
		v := float64(spells.Spell(flowOfWrath).Effects()[0].Value()) * core.CritRatingPerCritChance
		crit = stats.Stats{stats.MeleeCrit: v, stats.SpellCrit: v}
	}
	config.Dot = core.DotConfig{
		Aura: core.Aura{
			Label: "Drown",
			OnGain: func(_ *core.Aura, sim *core.Simulation) {
				g.AddStatsDynamic(sim, crit)
			},
			OnExpire: func(_ *core.Aura, sim *core.Simulation) {
				g.AddStatsDynamic(sim, crit.Multiply(-1))
			},
		},
		NumberOfTicks: 1,
		TickLength:    time.Duration(e.Amplitude) * time.Millisecond,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			m.drownBlast.Cast(sim, target)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		spell.DealOutcome(sim, result)
		if result.Landed() {
			m.drownTarget = target
			spell.Dot(target).Apply(sim)
		}
	}
	m.drown = g.RegisterSpell(config)

	ds := spells.Spell(drowning)
	m.drowningPerStack = float64(ds.Effects()[0].Value())
	if m.has(bursting) {
		m.drowningPerStack *= 1.2
	}
	m.drowning = g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		return t.RegisterAura(core.Aura{
			Label:     "Drowning",
			ActionID:  core.ActionID{SpellID: drowning},
			Duration:  time.Duration(ds.DurationMs()) * time.Millisecond,
			MaxStacks: int32(max(ds.StackAmount, 1)),
		})
	})
	blast := g.AbilityOf(spells.Spell(drownBlast))
	bc := g.SpellConfig(blast)
	bc.Cast = core.CastConfig{}
	bc.ManaCost = core.ManaCostOptions{}
	bc.Flags = bc.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	bc.ProcMask |= core.ProcMaskSuppressedProc
	// PERIODIC_TRIGGER_SPELL_WITH_VALUE: the blast is Drown's third effect's value, with its
	// spell power (Drown's tooltip).
	value := a.Value(2)
	spCoef, _ := a.Coefficients(2, false)
	bc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		d := m.drowning.Get(target)
		mult := 1 + m.drowningPerStack/100*float64(d.GetStacks())
		damage := (value + spCoef*spell.SpellPower()) * mult
		spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
		d.Deactivate(sim)
	}
	m.drownBlast = g.RegisterSpell(bc)
}

// registerEyeOfTheStorm is Eye of the Storm: a mark that zaps its target every second (its second
// effect's value, with spell power) and blasts it at the end (its first effect's).
func (m *Maelstrom) registerEyeOfTheStorm(s *coac.Spell) {
	g := m.g
	a := g.AbilityOf(s)
	zap := m.valueSpell(a, 1, core.ActionID{SpellID: int32(s.ID), Tag: 1})
	blast := m.valueSpell(a, 0, core.ActionID{SpellID: int32(s.ID), Tag: 2})
	n, period, _ := a.Ticks(1)
	config := g.SpellConfig(a)
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.ProcMask = core.ProcMaskSpellDamage
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Eye of the Storm"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			zap.Cast(sim, target)
			if dot.TickCount >= dot.NumberOfTicks {
				blast.Cast(sim, target)
			}
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		spell.DealOutcome(sim, result)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
	}
	g.RegisterSpell(config)
}

// valueSpell is a hit of one of a's periodic trigger effects (PERIODIC_TRIGGER_SPELL_WITH_VALUE):
// the effect's value and spell power from a's tooltip, which can crit and doesn't proc.
func (m *Maelstrom) valueSpell(a *coac.Ability, i int, id core.ActionID) *core.Spell {
	config := m.g.SpellConfig(a)
	config.ActionID = id
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.ProcMask = core.ProcMaskSpellDamage | core.ProcMaskSuppressedProc
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
	}
	return m.g.RegisterSpell(config)
}

// registerStormcloud is Stormcloud: its target takes more damage from the caster's spells, and
// Torrential Wrath on it erupts a Geyser.
func (m *Maelstrom) registerStormcloud(s *coac.Spell) {
	g := m.g
	mult := 1 + float64(s.Effects()[0].Value())/100
	m.stormclouds = g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		return t.RegisterAura(core.Aura{
			Label:    "Stormcloud",
			ActionID: core.ActionID{SpellID: int32(s.ID)},
			Duration: time.Duration(s.DurationMs()) * time.Millisecond,
			OnGain: func(_ *core.Aura, _ *core.Simulation) {
				g.TakenFromCaster(t, mult)
			},
			OnExpire: func(_ *core.Aura, _ *core.Simulation) {
				g.TakenFromCaster(t, 1/mult)
			},
		})
	})
	config := g.SpellConfig(g.AbilityOf(s))
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		m.stormclouds.Get(target).Activate(sim)
	}
	g.RegisterSpell(config)
}

// registerCharge is Charge: its Static (the Resource), and 30% spell haste for the next spell
// with a cast time.
func (m *Maelstrom) registerCharge(s *coac.Spell) {
	g := m.g
	haste := 1 + float64(s.Effects()[2].Value())/100
	m.charge = g.RegisterAura(core.Aura{
		Label:    "Charge",
		ActionID: core.ActionID{SpellID: int32(s.ID)},
		Duration: time.Duration(s.DurationMs()) * time.Millisecond,
		OnGain:   func(_ *core.Aura, _ *core.Simulation) { g.MultiplyCastSpeed(haste) },
		OnExpire: func(_ *core.Aura, _ *core.Simulation) { g.MultiplyCastSpeed(1 / haste) },
	})
	config := g.SpellConfig(g.AbilityOf(s))
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		m.charge.Activate(sim)
	}
	m.chargeSpell = g.RegisterSpell(config)
}

// registerStormfury is Stormfury: for its duration, a strike of lightning on its target every
// 2 sec.
func (m *Maelstrom) registerStormfury(s *coac.Spell) {
	g := m.g
	_, spells := coac.SimData()
	e := s.Effects()[0]
	strike := g.TriggeredDamageSpell(g.AbilityOf(spells.Spell(e.Trigger)))
	period := time.Duration(e.Amplitude) * time.Millisecond
	var pa *core.PendingAction
	aura := g.RegisterAura(core.Aura{
		Label:    "Stormfury",
		ActionID: core.ActionID{SpellID: int32(s.ID)},
		Duration: time.Duration(s.DurationMs()) * time.Millisecond,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			pa = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				NumTicks: int(aura.Duration / period),
				OnAction: func(sim *core.Simulation) { strike.Cast(sim, g.CurrentTarget) },
			})
		},
		OnExpire: func(_ *core.Aura, _ *core.Simulation) {
			if pa != nil {
				pa.Cancel(nil)
			}
		},
	})
	config := g.SpellConfig(g.AbilityOf(s))
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), func(_ *core.Simulation, _ *core.Unit) bool {
		return !aura.IsActive()
	})
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		aura.Activate(sim)
	}
	g.RegisterSpell(config)
}

// onSpellHitDealt is the server's OnSpellHitResult for the spec (AscensionStormbringerTalents.cpp,
// AscensionClassMechanics12To17.cpp): on a landed hit that dealt damage, from a cast spell,
//   - Brine or Shock grants Conductive (with the Conductive passive);
//   - Torrential Wrath triggers Conduction while Conductive is up, erupts a Geyser on a target
//     under the caster's Stormcloud, and on a crit triggers Conduction (Shockingly Powerful);
//   - Deluge triggers Conduction while Conductive is up;
//   - either, with Conductive up, takes Conductive's damage stacks off 100 ms later;
//   - Electrocute while channeling Stormflow grants Conductive (Storm Synergy).
func (m *Maelstrom) onSpellHitDealt(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	if !result.Landed() || result.Damage <= 0 || spell.ProcMask.Matches(core.ProcMaskSuppressedProc) {
		return
	}
	switch {
	case spell == m.brine || spell == m.shock:
		if m.has(conductiveTalent) {
			m.gainConductive(sim)
		}
	case spell == m.torrentialWrath:
		if m.conductive.IsActive() {
			m.conduction.Cast(sim, result.Target)
			m.consumeStacks(sim)
		}
		if m.geyser != nil && m.stormclouds.Get(result.Target).IsActive() {
			m.geyser.Cast(sim, result.Target)
		}
		if result.DidCrit() && m.has(shockinglyPowerful) {
			m.conduction.Cast(sim, result.Target)
		}
	case spell == m.deluge && m.deluge != nil:
		if m.conductive.IsActive() {
			m.conduction.Cast(sim, result.Target)
			m.consumeStacks(sim)
		}
	case spell == m.electrocute && m.electrocute != nil:
		if m.has(stormSynergy) && m.channel != nil && m.channel.IsActive() {
			m.gainConductive(sim)
		}
	}
}

// onCastComplete ends Stormflow's channel on any other cast the rotation makes (the spec's own
// spells end it at their start), and spends Charge on the next spell with a cast time.
func (m *Maelstrom) onCastComplete(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
	if !spell.Flags.Matches(core.SpellFlagAPL) || spell.ProcMask.Matches(core.ProcMaskSuppressedProc) {
		return
	}
	if m.channel != nil && m.channel.IsActive() && spell != m.stormflow && !m.castsDuringChannel(spell) {
		m.endChannel(sim)
	}
	m.treeCast(sim, spell)
	if spell == m.torrentialWrath || (spell == m.deluge && m.deluge != nil) {
		m.gainKineticEnergy(sim)
	}
	if m.charge != nil && m.charge.IsActive() && spell != m.chargeSpell && spell.CurCast.CastTime > 0 {
		m.charge.Deactivate(sim)
	}
}

var talentStatus = generic.SpecStatus(SpecMaelstrom, maelstromStatuses())

func (m *Maelstrom) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatus(t, spell)
}
