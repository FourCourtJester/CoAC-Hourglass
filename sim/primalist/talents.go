package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Grovekeeper's proc talents, and the spells they cast.
const (
	StonefacedID          = 706201
	EarthsRageID          = 806068 // Stonefaced's buff: 2 stacks for each Seismic cast.
	ShamanTrainingID      = 805445
	BioerosionID          = 575848 // Shaman Training's armor debuff.
	NaturesFuryID         = 300742
	NaturesFuryStrikeID   = 300743
	PrimalStrikesID       = 706171
	PrimalStrikeRageID    = 560970
	EarthsGuidanceID      = 706138
	EarthsGuidanceCDRID   = 681357
	EarthmothersPrecID    = 555723
	EarthmothersPrecAura  = 555724
	HammerOfLifeID        = 803973
	HammerOfLifeDamageID  = 807651
	PowerHammerID         = 303014
	PowerHammerTwoHandID  = 303030 // Power Hammer's extra Rage with a two-handed weapon.
	PrimordialEarthID     = 806536
	PrimordialSpiritID    = 572853 // Primordial Earth's summon: a Spirit of Life.
	LesserSpiritChargeID  = 572830 // Primordial Earth's spirit's spell.
	DouseID               = 807558
	DouseDamageID         = 807559
	DousedID              = 803514 // Douse's debuff.
	NeptulonsWrathID      = 807467
	NeptulonsWrathBuffID  = 537250
	NeptulonsWrathHitID   = 537252 // The buff's Froststorm damage.
	ExhaustionID          = 573255
	stonefacedStacksGiven = 2 // 573215's MODIFY_AURA_STACKS (175) misc value.
)

// The talents' auras and spells, nil for one the character doesn't have.
type talents struct {
	EarthsRage            *core.Aura
	Bioerosion            core.AuraArray
	NaturesFuryStrike     *core.Spell
	EarthmothersPrecision core.AuraArray
	HammerOfLife          *core.Spell
	SpiritCharge          *core.Spell
	LesserSpiritCharge    *core.Spell
	lifeSpiritStrike      *core.Spell
	DouseDamage           *core.Spell
	Doused                core.AuraArray
	NeptulonsWrath        *core.Spell
	NeptulonsWrathAura    *core.Aura
	NeptulonsWrathHit     *core.Spell

	// healed plays a heal for the talents that proc from effective healing; nil when none can.
	healed func(sim *core.Simulation, e healEvent)
}

// The server's rules for which spells a talent's spell_proc row takes (SpellMgr::CanSpellTriggerProcOnEvent,
// Aura::GetProcEffectMask):
//
//   - A row with a family mask takes only the spells of the family its mask matches, ticks included.
//   - A triggered spell procs nothing unless the row has PROC_ATTR_TRIGGERED_CAN_PROC, or the spell
//     has SPELL_ATTR3_NOT_A_PROC (the Geode stones, and the off hand Wildclaw by its script). The
//     sim marks the triggered spells without it with ProcMaskSuppressedProc: Nature's Fury's strike
//     and Hammer of Life's damage.
const procAttrTriggeredCanProc = 0x2

// talentProc is a talent's spell_proc row and the chance the server rolls for it.
type talentProc struct {
	row      *coac.ProcRow
	chance   float64
	affected *procSpells // The spells its family mask takes; nil for any.
}

// procSpells are the spells a row's family mask takes, found on the first event, once every
// spell is built.
type procSpells struct {
	spells func() []*core.Spell
	family int
	mask   [3]uint32
	takes  map[*core.Spell]bool
}

func (a *procSpells) has(spell *core.Spell) bool {
	if a.takes == nil {
		_, data := coac.SimData()
		a.takes = map[*core.Spell]bool{}
		for _, s := range a.spells() {
			if s != nil && data.Spell(int(s.ActionID.SpellID)).Affects(a.family, a.mask) {
				a.takes[s] = true
			}
		}
	}
	return a.takes[spell]
}

func (p *Primalist) talentProc(id int) talentProc {
	_, data := coac.SimData()
	row := data.Proc(id)
	if row == nil {
		panic("grovekeeper: no spell_proc row for talent")
	}
	tp := talentProc{row: row, chance: row.Chance / 100}
	if row.Chance == 0 {
		tp.chance = float64(data.Spell(id).ProcChance) / 100
	}
	if mask := row.FamilyMask(); mask != [3]uint32{} {
		tp.affected = &procSpells{spells: p.procCandidates, family: row.SpellFamilyName, mask: mask}
	}
	return tp
}

// procCandidates are the spells a talent's family mask can take.
func (p *Primalist) procCandidates() []*core.Spell {
	return []*core.Spell{
		p.GeodeBarrage, p.GeodeStone, p.SeismicCrash, p.SeismicSpike, p.Stoneshard, p.Wildclaw,
		p.WildclawOffhand, p.Earthquake, p.TherazanesRage, p.SeismicWave, p.PrimalRush,
		p.SpiritCharge, p.LesserSpiritCharge, p.BoulderDash, p.RockBarrierGeode,
		p.RylaksBite, p.TotemicSmash, p.PulverizeArea, p.TotemicEcho,
		p.SeismicTremor, p.Terrasurge, p.LithicLance, p.MagmaFissure, p.Eruption, p.MagmaGeode, p.Rockslide, p.Crag,
		p.SeismicSmash, p.Quake, p.MountainHammer, p.RagingEarth, p.HammerHit, p.MountainFuryHit, p.Bash,
	}
}

// takes says whether the row takes spell's events, before outcome and chance.
func (p talentProc) takes(spell *core.Spell) bool {
	if p.affected != nil && !p.affected.has(spell) {
		return false
	}
	if spell.ProcMask.Matches(core.ProcMaskSuppressedProc) && p.row.AttributesMask&procAttrTriggeredCanProc == 0 {
		return false
	}
	return true
}

func (p talentProc) roll(sim *core.Simulation, label string) bool {
	return p.chance >= 1 || sim.RandomFloat(label) < p.chance
}

// auraValue is the value of the spell's first effect applying aura, with no modifiers. Any effect that
// applies an aura counts, the party and raid area auras included.
func auraValue(s *coac.Spell, aura int) float64 {
	for _, e := range s.Effects() {
		if e.Aura == aura {
			return float64(e.Value())
		}
	}
	panic("grovekeeper: spell has no such aura")
}

func (p *Primalist) registerTalents() {
	// The spells the proc talents' rows can take come first.
	p.registerSpiritCharge()
	p.registerLesserSpiritCharge()
	p.registerStonefaced()
	p.registerShamanTraining()
	p.registerNaturesFury()
	p.registerPrimalStrikes()
	p.registerEarthsGuidance()
	p.registerEarthmothersPrecision()
	p.registerHammerOfLife()
	p.registerPrimordialEarth()
	p.registerEternallyChosen()
	p.registerVerdantChase()
	p.registerDouse()
	p.registerNeptulonsWrath()
}

// passive registers a talent's aura, up for the whole fight.
func (p *Primalist) passive(aura core.Aura) {
	core.MakePermanent(p.RegisterAura(aura))
}

// Stonefaced: a Seismic spell that lands gives 2 stacks of Earth's Rage (806068): 3% melee haste
// a stack, up to 5, for 8 sec. The proc is at the cast's finish, once a cast, and wants a target
// it landed on.
//
// Earth's Rage itself is in mountaintalents.go, with what Mountain King's talents do to it.
func (p *Primalist) registerStonefaced() {
	if !p.Coac.Learned(StonefacedID) {
		return
	}
	proc := p.talentProc(StonefacedID)
	rage := p.earthsRage()

	var lastSpell *core.Spell
	lastAt := time.Duration(-1)
	p.passive(core.Aura{
		Label: "Stonefaced",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !proc.takes(spell) || (spell == lastSpell && sim.CurrentTime == lastAt) {
				return
			}
			lastSpell, lastAt = spell, sim.CurrentTime
			if !proc.roll(sim, "Stonefaced") {
				return
			}
			rage.Activate(sim)
			rage.SetStacks(sim, min(rage.MaxStacks, rage.GetStacks()+stonefacedStacksGiven))
		},
	})
}

// Shaman Training: a main hand Wildclaw that lands puts a stack of Bioerosion (575848) on the
// target: 4% less armor a stack, up to 5, for 20 sec.
func (p *Primalist) registerShamanTraining() {
	if !p.Coac.Learned(ShamanTrainingID) {
		return
	}
	proc := p.talentProc(ShamanTrainingID)
	_, data := coac.SimData()
	debuff := data.Spell(BioerosionID)
	armor := -auraValue(debuff, coac.AuraModResistancePct) / 100

	p.Bioerosion = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:     "Bioerosion",
			ActionID:  core.ActionID{SpellID: BioerosionID},
			Duration:  time.Duration(debuff.DurationMs()) * time.Millisecond,
			MaxStacks: int32(debuff.StackAmount),
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				aura.Unit.PseudoStats.ArmorMultiplier *= (1 - armor*float64(newStacks)) / (1 - armor*float64(oldStacks))
			},
		})
	})
	p.passive(core.Aura{
		Label: "Shaman Training",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !proc.takes(spell) || !proc.roll(sim, "Shaman Training") {
				return
			}
			aura := p.Bioerosion.Get(result.Target)
			aura.Activate(sim)
			aura.AddStack(sim)
		},
	})
}

// Nature's Fury: an auto attack that lands, from either hand, has a 20% chance of a strike (300743)
// of normalized main hand weapon damage + 1 that gives 5% of maximum mana. The strike is a
// triggered spell the server lets proc only Grove Training.
func (p *Primalist) registerNaturesFury() {
	if !p.Coac.Learned(NaturesFuryID) {
		return
	}
	proc := p.talentProc(NaturesFuryID)
	a := p.Ability(NaturesFuryStrikeID)
	bonus := a.Value(a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0))
	manaPct := a.Value(a.EffectIndex(coac.EffectEnergizePct, 0)) / 100
	mana := p.NewManaMetrics(a.ActionID())

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskMeleeMHSpecial | core.ProcMaskSuppressedProc
	config.Flags = core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.AddMana(sim, p.MaxMana()*manaPct, mana)
		damage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + bonus
		spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
	}
	p.NaturesFuryStrike = p.RegisterSpell(config)

	core.MakeProcTriggerAura(&p.Unit, core.ProcTrigger{
		Name:       "Nature's Fury",
		ActionID:   core.ActionID{SpellID: NaturesFuryID},
		Callback:   core.CallbackOnSpellHitDealt,
		ProcMask:   core.ProcMaskMeleeWhiteHit,
		Outcome:    core.OutcomeLanded,
		ProcChance: proc.chance,
		Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			p.NaturesFuryStrike.Cast(sim, result.Target)
		},
	})
}

// Primal Strikes: a Physical spell's crit, not an auto attack's, gives 3 Rage (560970).
func (p *Primalist) registerPrimalStrikes() {
	if !p.Coac.Learned(PrimalStrikesID) {
		return
	}
	proc := p.talentProc(PrimalStrikesID)
	a := p.Ability(PrimalStrikeRageID)
	rage := rageValue(a)
	metrics := p.NewRageMetrics(a.ActionID())

	p.passive(core.Aura{
		Label: "Primal Strikes",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Outcome.Matches(core.OutcomeCrit) || spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) ||
				spell.SpellSchool != core.SpellSchoolPhysical || !proc.takes(spell) || !proc.roll(sim, "Primal Strikes") {
				return
			}
			p.AddRage(sim, rage, metrics)
		},
	})
}

// Earth's Guidance: a Seismic spell's damage, a tick included, has a 20% chance to take 1 sec off
// the cooldowns of Seismic Crash and Seismic Spike (681357).
//
// The server keeps a cooldown for each spell of a category: casting one puts its category cooldown
// on each. The sim's Seismic spells share one timer, which is the same while nothing shortens one
// but not the others. With Earth's Guidance, Seismic Wave gets its own, and a cast of any of them
// sets the other's too.
func (p *Primalist) registerEarthsGuidance() {
	if !p.Coac.Learned(EarthsGuidanceID) {
		return
	}
	proc := p.talentProc(EarthsGuidanceID)
	_, data := coac.SimData()
	var reduced *core.Timer
	var reduction time.Duration
	for _, e := range data.Spell(EarthsGuidanceCDRID).Effects() {
		for _, s := range []*core.Spell{p.SeismicCrash, p.SeismicSpike} {
			if s != nil && firstRankOf(s) == e.Misc && s.SharedCD.Timer != nil {
				reduced = s.SharedCD.Timer
				reduction = -time.Duration(e.Value()) * time.Millisecond
			}
		}
	}
	if reduced == nil {
		return
	}
	p.splitSharedCooldown(p.SeismicWave, reduced, p.SeismicCrash, p.SeismicSpike)

	hit := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if !result.Landed() || result.Damage <= 0 || !proc.takes(spell) || !proc.roll(sim, "Earth's Guidance") {
			return
		}
		reduced.Set(max(sim.CurrentTime, reduced.ReadyAt()-reduction))
	}
	p.passive(core.Aura{
		Label: "Earth's Guidance",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			hit(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			hit(sim, spell, result)
		},
	})
}

// firstRankOf is the first rank of a Primalist spell in the sim.
func firstRankOf(s *core.Spell) int {
	_, data := coac.SimData()
	return data.FirstRank(int(s.ActionID.SpellID))
}

// splitSharedCooldown gives spell a timer of its own, off the shared one the others use, and has a
// cast of any of them put the cast's cooldown on the other timer too.
func (p *Primalist) splitSharedCooldown(spell *core.Spell, shared *core.Timer, others ...*core.Spell) {
	if spell == nil || spell.SharedCD.Timer != shared {
		return
	}
	own := p.NewTimer()
	spell.SharedCD.Timer = own
	p.passive(core.Aura{
		Label: "Seismic Cooldowns",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, cast *core.Spell) {
			var other *core.Timer
			switch {
			case cast == spell:
				other = shared
			case cast.SharedCD.Timer == shared:
				other = own
			default:
				return
			}
			other.Set(max(other.ReadyAt(), sim.CurrentTime+cast.SharedCD.Duration))
		},
	})
}

// Earthmother's Precision: Seismic Crash's damage, a tick included, puts Earthmother's Precision
// (555724) on the target for 15 sec: spells of every school, Physical included (the server widens
// the client's mask), have 3% more chance to hit it.
func (p *Primalist) registerEarthmothersPrecision() {
	if !p.Coac.Learned(EarthmothersPrecID) {
		return
	}
	proc := p.talentProc(EarthmothersPrecID)
	_, data := coac.SimData()
	debuff := data.Spell(EarthmothersPrecAura)
	var schoolMask int
	var hit float64
	for _, e := range debuff.Effects() {
		if e.Aura == coac.AuraModAttackerSpellHitChance {
			schoolMask, hit = e.Misc, float64(e.Value())*core.SpellHitRatingPerHitChance
		}
	}
	var schools []stats.SchoolIndex
	for i := stats.SchoolIndexPhysical; i < stats.SchoolLen; i++ {
		if schoolMask&(1<<(i-stats.SchoolIndexPhysical)) != 0 {
			schools = append(schools, i)
		}
	}

	p.EarthmothersPrecision = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Earthmother's Precision",
			ActionID: core.ActionID{SpellID: EarthmothersPrecAura},
			Duration: time.Duration(debuff.DurationMs()) * time.Millisecond,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, i := range schools {
					aura.Unit.PseudoStats.SchoolBonusSpellHitRatingTaken[i] += hit
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, i := range schools {
					aura.Unit.PseudoStats.SchoolBonusSpellHitRatingTaken[i] -= hit
				}
			},
		})
	})
	hitDealt := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if !result.Landed() || result.Damage <= 0 || !proc.takes(spell) || !proc.roll(sim, "Earthmother's Precision") {
			return
		}
		p.EarthmothersPrecision.Get(result.Target).Activate(sim)
	}
	p.passive(core.Aura{
		Label: "Earthmother's Precision Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			hitDealt(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			hitDealt(sim, spell, result)
		},
	})
}

// Hammer of Life: an auto attack or melee spell that lands deals 30% of its damage again as Nature
// damage (807651) to up to 3 enemies around the character (AscensionPrimalistSecondary.cpp). Since
// live-2026-12-19.2 the damage is the value of the effect that triggers 807651 (EFFECT_2, 30%), and
// the heal (806073) the first effect's (20%; Ancient of War adds 30 to it alone). The talent's row
// has a 100 ms cooldown, so both hands' hits at the same moment make one. The damage rolls spell
// hit, can't crit and ignores the character's and the target's modifiers. It's a triggered spell,
// so nothing procs from it, and Nature's Fury's strike doesn't proc it. Its heal is played only
// for the talents that proc from healing (healing.go).
func (p *Primalist) registerHammerOfLife() {
	if !p.Coac.Learned(HammerOfLifeID) {
		return
	}
	proc := p.talentProc(HammerOfLifeID)
	_, data := coac.SimData()
	var share float64
	for _, e := range data.Spell(HammerOfLifeID).Effects() {
		if e.Trigger == HammerOfLifeDamageID {
			share = float64(e.Value()) / 100
		}
	}
	icd := core.Cooldown{Timer: p.NewTimer(), Duration: time.Duration(proc.row.Cooldown) * time.Millisecond}
	a := p.Ability(HammerOfLifeDamageID)

	var amount float64
	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskSuppressedProc
	config.Flags = core.SpellFlagIgnoreModifiers | core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.DamageMultiplier = 1
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, a.Targets(a.EffectIndex(coac.EffectSchoolDamage, 0))) {
			spell.CalcAndDealDamage(sim, enemy, amount, spell.OutcomeMagicHit)
		}
	}
	p.HammerOfLife = p.RegisterSpell(config)

	p.passive(core.Aura{
		Label: "Hammer of Life Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || result.Damage <= 0 || !spell.ProcMask.Matches(core.ProcMaskMelee) ||
				!proc.takes(spell) || !icd.IsReady(sim) || !proc.roll(sim, "Hammer of Life") {
				return
			}
			icd.Use(sim)
			amount = result.Damage * share
			p.heal(sim, healEvent{spellID: HammerOfLifeHealID, triggered: true})
			p.HammerOfLife.Cast(sim, result.Target)
		},
	})
}

// Primordial Earth: a melee crit, from an auto attack or a melee spell, summons a Spirit of Life
// (572853) that casts Lesser Spirit Charge (572830, spiritcharge.go) at once and swings once
// (AscensionPrimalistPrimordialEarth.cpp). The talent's row has a 250 ms cooldown (since
// live-2026-12-19.2), so crits at the same moment, such as both hands' Wildclaws, summon one
// spirit. The row has no PROC_ATTR_TRIGGERED_CAN_PROC, so Nature's Fury's strike and Hammer of
// Life don't proc it.
func (p *Primalist) registerPrimordialEarth() {
	if !p.Coac.Learned(PrimordialEarthID) {
		return
	}
	proc := p.talentProc(PrimordialEarthID)
	icd := core.Cooldown{Timer: p.NewTimer(), Duration: time.Duration(proc.row.Cooldown) * time.Millisecond}

	p.passive(core.Aura{
		Label: "Primordial Earth",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Outcome.Matches(core.OutcomeCrit) || !spell.ProcMask.Matches(core.ProcMaskMelee) ||
				!proc.takes(spell) || !icd.IsReady(sim) || !proc.roll(sim, "Primordial Earth") {
				return
			}
			icd.Use(sim)
			p.spiritOfLife(sim, result.Target)
		},
	})
}

// Douse: each hit of a Seismic spell, ticks included, deals Frost damage (807559) and puts Doused
// (803514) on the target for 10 sec. Its row has PROC_ATTR_TRIGGERED_CAN_PROC, so the hits of
// Seismic spells triggered by other spells count too.
//
// AscensionPrimalistDouse.cpp changes both spells' data:
//   - The damage's base is 0 (BasePoints -1, DieSides 1), not the data's 87: it's 8% of attack
//     power alone. It rolls spell hit and crit, takes the character's modifiers, and procs nothing.
//   - Doused's damage taken is +2% (BasePoints 1), not the data's -2%, for every school but
//     Physical. Its other effect lowers every magic resistance, by 76 at level 60.
//
// In the 12/5 log, the 205 Douse hits were the 160 hits of Seismic Crash and the 45 of Seismic
// Wave, and each non-crit was 8% of her attack power times her modifiers.
const dousedDamageTakenPct = 2

func (p *Primalist) registerDouse() {
	if !p.Coac.Learned(DouseID) {
		return
	}
	proc := p.talentProc(DouseID)
	a := p.Ability(DouseDamageID)
	_, apCoef := a.Coefficients(a.EffectIndex(coac.EffectSchoolDamage, 0), false)

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskSuppressedProc
	config.Flags = core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, apCoef*spell.MeleeAttackPower(), spell.OutcomeMagicHitAndCrit)
	}
	p.DouseDamage = p.RegisterSpell(config)

	debuff := p.Ability(DousedID)
	resist := debuff.Value(debuff.EffectIndex(coac.EffectApplyAura, coac.AuraModResistance))
	resistances := stats.Stats{}
	for _, stat := range []stats.Stat{stats.ArcaneResistance, stats.FireResistance, stats.FrostResistance,
		stats.NatureResistance, stats.ShadowResistance} {
		resistances[stat] = resist
	}
	taken := 1 + dousedDamageTakenPct/100.0
	p.Doused = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Doused",
			ActionID: core.ActionID{SpellID: DousedID},
			Duration: time.Duration(debuff.DurationMs()) * time.Millisecond,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.AddStatsDynamic(sim, resistances)
				for school := stats.SchoolIndexArcane; school < stats.SchoolLen; school++ {
					aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] *= taken
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.AddStatsDynamic(sim, resistances.Multiply(-1))
				for school := stats.SchoolIndexArcane; school < stats.SchoolLen; school++ {
					aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] /= taken
				}
			},
		})
	})

	onHit := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if !result.Landed() || result.Damage <= 0 || !proc.takes(spell) || !proc.roll(sim, "Douse") {
			return
		}
		p.Doused.Get(result.Target).Activate(sim)
		p.DouseDamage.Cast(sim, result.Target)
	}
	p.passive(core.Aura{
		Label: "Douse",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			onHit(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			onHit(sim, spell, result)
		},
	})
}

// Neptulon's Wrath: a 15 sec buff (537250) on the character and her raid, cast at a 60 sec
// cooldown for 19% of base mana. While it's up, each direct hit she lands deals 35% of her attack
// power more as Froststorm damage (537252) (AscensionPrimalistNeptulonWrath.cpp). The amount is
// her total melee attack power when she casts it. It also puts Exhaustion (573255) on her for
// 60 sec, which keeps her from casting it again: the same time as its cooldown. Only the
// character's own buff is played, not the raid's.
//
// The damage rolls spell hit and crit and takes her modifiers. It's triggered, so it procs
// nothing. The buff's row has no PROC_ATTR_TRIGGERED_CAN_PROC, so the triggered spells marked
// ProcMaskSuppressedProc don't proc it, Boulder Dash's pulse (500693) among them. Since
// live-2026-12-19.2 the script also skips that pulse and Wildclaw's off hand (504240). In the 12/5
// log, inside the 5 casts' 15 sec, auto attacks, Wildclaw, Seismic Wave, the Geode stones and
// Primal Rush procced it. Hammer of Life (0 of 123), Douse (0 of 45) and Lesser Spirit Charge (0 of
// 40) didn't, and a swing with a Nature's Fury strike made one Wrath hit, not two. Each non-crit was 35% of her attack power times her
// modifiers and Doused.
const neptulonsWrathScaling = 0.35

func (p *Primalist) registerNeptulonsWrath() {
	if !p.Coac.Learned(NeptulonsWrathID) {
		return
	}
	a, buff, exhaustion := p.Ability(NeptulonsWrathID), p.Ability(NeptulonsWrathBuffID), p.Ability(ExhaustionID)
	hit := p.Ability(NeptulonsWrathHitID)

	var amount float64
	config := p.SpellConfig(hit)
	config.ProcMask = core.ProcMaskSuppressedProc
	config.Flags = core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeMagicHitAndCrit)
	}
	p.NeptulonsWrathHit = p.RegisterSpell(config)

	exhausted := p.RegisterAura(core.Aura{
		Label:    "Exhaustion",
		ActionID: exhaustion.ActionID(),
		Duration: time.Duration(exhaustion.DurationMs()) * time.Millisecond,
	})
	p.NeptulonsWrathAura = p.RegisterAura(core.Aura{
		Label:    "Neptulon's Wrath",
		ActionID: buff.ActionID(),
		Duration: time.Duration(buff.DurationMs()) * time.Millisecond,
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || result.Damage <= 0 || spell.ProcMask.Matches(core.ProcMaskSuppressedProc) ||
				spell == p.WildclawOffhand {
				return
			}
			p.NeptulonsWrathHit.Cast(sim, result.Target)
		},
	})

	config = p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = func(_ *core.Simulation, _ *core.Unit) bool { return !exhausted.IsActive() }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		amount = neptulonsWrathScaling * spell.MeleeAttackPower()
		p.NeptulonsWrathAura.Activate(sim)
		exhausted.Activate(sim)
	}
	p.NeptulonsWrath = p.RegisterSpell(config)
}

// rageFromDamageDealt is MOD_RAGE_FROM_DAMAGE_DEALT (213) as a multiplier: a class buff's (Boon of
// the Bear's 10%), and Power Hammer's 10% more Rage from auto attacks, another 15% with a two-handed
// weapon (303030, AscensionPrimalistPowerHammer.cpp). It's called before the talents' spells are
// built, so it reads the data straight.
func (p *Primalist) rageFromDamageDealt() float64 {
	_, data := coac.SimData()
	// A class buff's, as Boon of the Bear's.
	pct := coac.PassiveAura(p.Coac.PassiveEffects(data), coac.AuraModRageFromDamageDealt,
		func(e coac.PassiveEffect) bool { return e.Buff != nil })
	if !p.Coac.Learned(PowerHammerID) {
		return 1 + pct/100
	}
	pct += auraValue(data.Spell(PowerHammerID), coac.AuraModRageFromDamageDealt)
	if mh := p.GetMHWeapon(); mh != nil && mh.HandType == proto.HandType_HandTypeTwoHand {
		pct += auraValue(data.Spell(PowerHammerTwoHandID), coac.AuraModRageFromDamageDealt)
	}
	return 1 + pct/100
}
