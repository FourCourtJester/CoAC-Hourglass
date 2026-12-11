// Package necromancer is the Necromancer's spec code on the generic player (coac/generic). The
// data plays the spells it can alone; this plays the rest, as the server's scripts do (see
// docs/rime-notes.md).
package necromancer

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// SpecRime is Rime's spec ID.
const SpecRime = 36

func RegisterAll() {
	generic.RegisterSpec(SpecRime, func(g *generic.Generic) generic.Spec { return &Rime{g: g} })
}

// Necromancer spells and talents, by spell ID.
const (
	familyNecromancer = 29

	frozen             = 804328 // Ice Barrage's freeze, at the end of its volley.
	iceBarrageTick     = 803779
	glacialImpactHit   = 707592
	lichfrostEnergize  = 804112
	glacialTap         = 805369
	deathsDue          = 807796
	deathsDueHit       = 808016
	lichForm           = 500981
	permafrostTalent   = 704681 // Spells may grant Permafrost.
	permafrost         = 801747 // The next 2 spells treat the target as Frozen.
	soulfreezeTalent   = 572023 // Frost damage to a Frozen target may unleash Soulfreeze.
	soulfreeze         = 801724
	soulfreezeTick     = 801728
	soulfreezeEnergize = 800344
	masterLich         = 560848 // Soulfreeze's ticks raise the target's Frost damage taken.
	frozenBodiesTalent = 707562 // Frost crits grant Frozen Bodies.
	frozenBodies       = 712434
	archLichTalent     = 707588 // Frost crits refund mana.
	archLich           = 707886
	icecrownTalent     = 531135 // Frost damage raises the target's crit chance taken.
	icecrown           = 706732
	freezeDryTalent    = 704680 // Glacial Impact generates Runic Power.
	freezeDry          = 804111
	runicReservoir     = 803850 // More maximum Runic Power, by rank.
	runicReservoirLow  = 704670
	frozenPower        = 301303 // More crit damage with Frost spells.
	curseOfTheLich     = 300240 // Frost crit chance.
	chillingPresence   = 300958 // Crit chance for the raid.

	// AURA_OVERRIDE_CLASS_SCRIPTS' Necromancer scripts: crit chance, and crit damage, against a
	// Frozen target, for the spells of its mask.
	scriptCritVsFrozen       = 20000
	scriptCritDamageVsFrozen = 20001
)

// The Necromancer spells the spec plays, by their family flags (the server's scripts read them so).
func isIceBarrage(s *coac.Spell) bool    { return s.SpellFamilyFlags[1]&0x40 != 0 }
func isGlacialImpact(s *coac.Spell) bool { return s.SpellFamilyFlags[0]&0x20000000 != 0 }
func isLichfrost(s *coac.Spell) bool     { return s.SpellFamilyFlags[2]&0x8000000 != 0 }

// frozenScript is one of the talents' crit chance or crit damage against a Frozen target, for the
// spells of its mask.
type frozenScript struct {
	misc  int
	mask  [3]uint32
	value float64
}

// Rime is the Rime Necromancer's spells and talents.
type Rime struct {
	g *generic.Generic

	iceBarrage, iceBarrageHit, glacialImpact, lichfrost *core.Spell
	soulfreezeSpell, soulfreezeHit                      *core.Spell

	// Frozen on each enemy (Ice Barrage's freeze), and Permafrost's charges on the caster.
	frozen     core.AuraArray
	permafrost *core.Aura
	// Soulfreeze's frost damage taken (Master Lich), Icecrown's crit taken, on each enemy.
	soulfreezeTaken core.AuraArray
	icecrown        core.AuraArray
	frozenBodies    *core.Aura
	// Whether Ice Barrage's volley counts as on a Frozen target: Permafrost was up at its cast.
	iceBarrageFrozen bool

	scripts []frozenScript
	// Frost spells' extra crit damage (Frozen Power), a percent of the bonus.
	frostCritDamage float64
	// Frost crit chance (Curse of the Lich), as rating.
	frostCrit float64

	permafrostChance, soulfreezeChance, icecrownChance float64
	frozenBodiesPerStack                               float64

	rpMetrics map[int32]*core.ResourceMetrics
	// Arch Lich's mana on a Frost crit, a fraction of maximum mana.
	archLichPct     float64
	archLichMetrics *core.ResourceMetrics
}

func (r *Rime) has(id int) bool {
	for _, s := range r.g.Coac.TalentSpells() {
		if s == id {
			return true
		}
	}
	return r.g.Coac.Learned(id)
}

// chance is a talent's proc chance as the server's Chance(id) rolls it: its proc chance, 100% for
// none.
func chance(s *coac.Spell) float64 {
	if s == nil || s.ProcChance <= 0 || s.ProcChance >= 101 {
		return 1
	}
	return float64(s.ProcChance) / 100
}

func (r *Rime) Initialize(g *generic.Generic) {
	_, spells := coac.SimData()
	r.rpMetrics = map[int32]*core.ResourceMetrics{}
	r.registerRunicPower()
	r.readTalents(spells)
	r.registerFrozen(spells)

	for _, id := range g.Coac.LearnedSpells(spells) {
		s := spells.Spell(id)
		if s == nil || s.SpellFamilyName != familyNecromancer || s.IsPassive() {
			continue
		}
		switch {
		case isIceBarrage(s) && r.iceBarrage == nil:
			r.registerIceBarrage(s)
		case isGlacialImpact(s) && r.glacialImpact == nil:
			r.registerGlacialImpact(s)
		case isLichfrost(s) && r.lichfrost == nil:
			r.registerLichfrost(s)
		case s.ID == glacialTap:
			r.registerGlacialTap(s)
		case s.ID == deathsDue:
			r.registerDeathsDue(s)
		case s.ID == lichForm:
			r.registerLichForm(s)
		case s.SpellName == "Harvest Plague":
			// The server makes its leech periodic damage, which the data's dummy beside it keeps
			// the generic player from playing.
			g.DamageSpell(withCoefficients(g.AbilityOf(s)))
		}
	}
	if r.has(soulfreezeTalent) {
		r.registerSoulfreeze(spells)
	}
	if r.has(icecrownTalent) {
		r.registerIcecrown(spells)
	}
	if r.has(archLichTalent) && g.HasManaBar() {
		r.archLichPct = g.AbilityOf(spells.Spell(archLich)).Value(0) / 100
		r.archLichMetrics = g.NewManaMetrics(core.ActionID{SpellID: archLich})
	}
	if r.has(frozenBodiesTalent) {
		fb := spells.Spell(frozenBodies)
		r.frozenBodiesPerStack = g.AbilityOf(fb).Value(0)
		r.frozenBodies = g.RegisterAura(core.Aura{
			Label:     "Frozen Bodies",
			ActionID:  core.ActionID{SpellID: frozenBodies},
			Duration:  time.Duration(fb.DurationMs()) * time.Millisecond,
			MaxStacks: int32(max(fb.StackAmount, 1)),
		})
	}
	// The spells the data plays: Frost crit chance and crit damage, and the talents' crit against
	// a Frozen target.
	g.OnSpellRegistered(func(spell *core.Spell) {
		if r.ownSpell(spell) || !spell.ProcMask.Matches(core.ProcMaskSpellDamage) || spell.ApplyEffects == nil {
			return
		}
		s := spells.Spell(int(spell.ActionID.SpellID))
		if s == nil || s.SpellFamilyName != familyNecromancer {
			return
		}
		apply := spell.ApplyEffects
		spell.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			r.withCrit(spell, s, r.isFrozen(target), func() { apply(sim, target, spell) })
		}
	})
	core.MakePermanent(g.RegisterAura(core.Aura{
		Label:           "Rime",
		OnSpellHitDealt: r.onSpellHitDealt,
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			r.onSpellHitDealt(aura, sim, spell, result)
		},
		OnCastComplete: r.onCastComplete,
	}))
}

func (r *Rime) Reset(_ *core.Simulation) {
	r.iceBarrageFrozen = false
}

// ownSpell says whether the spell is one this file plays its crits for.
func (r *Rime) ownSpell(spell *core.Spell) bool {
	switch spell {
	case nil:
		return false
	case r.iceBarrage, r.iceBarrageHit, r.glacialImpact, r.lichfrost, r.soulfreezeHit:
		return true
	}
	return false
}

// registerRunicPower is the Necromancer's Runic Power: 100, more with Runic Reservoir. Mana stays
// the bar the sim shows.
func (r *Rime) registerRunicPower() {
	g := r.g
	maxRP := 100.0
	_, spells := coac.SimData()
	for _, id := range []int{runicReservoir, runicReservoirLow} {
		if r.has(id) {
			maxRP += spells.Spell(id).ValueAt(spells.Spell(id).Effects()[0], g.Coac.Level) / 10
			break
		}
	}
	g.EnableRunicPowerBar(0, maxRP, 10*time.Second, nil, nil)
	if g.HasManaBar() {
		g.SetCurrentPowerBar(core.ManaBar)
	}
}

// gainRP gives the caster Runic Power, from the spell of the ID.
func (r *Rime) gainRP(sim *core.Simulation, id int32, amount float64) {
	if amount <= 0 {
		return
	}
	m := r.rpMetrics[id]
	if m == nil {
		m = r.g.NewRunicPowerMetrics(core.ActionID{SpellID: id})
		r.rpMetrics[id] = m
	}
	r.g.AddRunicPower(sim, amount, m)
}

// rpMetricsFor registers the Runic Power metrics of a spell before the sim starts.
func (r *Rime) rpMetricsFor(id int32) {
	if r.rpMetrics[id] == nil {
		r.rpMetrics[id] = r.g.NewRunicPowerMetrics(core.ActionID{SpellID: id})
	}
}

// readTalents reads the talents' crit chance and crit damage, and their proc chances.
func (r *Rime) readTalents(spells *coac.SpellData) {
	g := r.g
	seen := map[int]bool{}
	ids := append(append([]int{}, g.Coac.TalentSpells()...), g.Coac.LearnedSpells(spells)...)
	for _, id := range ids {
		s := spells.Spell(id)
		if s == nil || seen[id] || !s.IsPassive() {
			continue
		}
		seen[id] = true
		for _, e := range s.Effects() {
			if e.Type != coac.EffectApplyAura {
				continue
			}
			switch {
			case e.Aura == coac.AuraOverrideClassScripts && (e.Misc == scriptCritVsFrozen || e.Misc == scriptCritDamageVsFrozen):
				r.scripts = append(r.scripts, frozenScript{e.Misc, e.ClassMask, s.ValueAt(e, g.Coac.Level)})
			case id == frozenPower && e.Aura == coac.AuraModCritDamageBonus:
				r.frostCritDamage += s.ValueAt(e, g.Coac.Level)
			case id == curseOfTheLich && e.Aura == coac.AuraModSpellCritChanceSchool:
				r.frostCrit += s.ValueAt(e, g.Coac.Level) * core.CritRatingPerCritChance
			}
		}
	}
	// Chilling Presence: crit chance for the raid, the caster's own included.
	if r.has(chillingPresence) {
		v := float64(spells.Spell(chillingPresence).Effects()[0].Value()) * core.CritRatingPerCritChance
		g.AddStats(stats.Stats{stats.SpellCrit: v, stats.MeleeCrit: v})
	}
	r.permafrostChance = chance(spells.Spell(permafrostTalent))
	r.soulfreezeChance = chance(spells.Spell(soulfreezeTalent))
	r.icecrownChance = chance(spells.Spell(icecrownTalent))
}

// critVsFrozen is the talents' crit chance (in percent) or crit damage (a percent of the bonus)
// against a Frozen target, for the spell.
func (r *Rime) critVsFrozen(s *coac.Spell, misc int) float64 {
	sum := 0.0
	for _, sc := range r.scripts {
		if sc.misc == misc && s.Affects(familyNecromancer, sc.mask) {
			sum += sc.value
		}
	}
	return sum
}

// withCrit runs f with the spell's crit chance and crit damage for a Frost spell against a target
// Frozen or not: Curse of the Lich's crit chance, Frozen Power's crit damage, and the talents'
// against a Frozen target (Unit::SpellCriticalDamageBonus, Unit::GetUnitCriticalChance).
func (r *Rime) withCrit(spell *core.Spell, s *coac.Spell, frozen bool, f func()) {
	critDamage, crit := 0.0, 0.0
	if spell.SpellSchool.Matches(core.SpellSchoolFrost) {
		critDamage += r.frostCritDamage
		crit += r.frostCrit
	}
	if frozen {
		critDamage += r.critVsFrozen(s, scriptCritDamageVsFrozen)
		crit += r.critVsFrozen(s, scriptCritVsFrozen) * core.CritRatingPerCritChance
	}
	oldMult := spell.CritMultiplier
	spell.CritMultiplier = r.g.SpellCritMultiplier(1, critDamage/100)
	spell.BonusCritRating += crit
	f()
	spell.BonusCritRating -= crit
	spell.CritMultiplier = oldMult
}

// registerFrozen is Frozen on the enemies, and Permafrost's charges on the caster.
func (r *Rime) registerFrozen(spells *coac.SpellData) {
	g := r.g
	fz := spells.Spell(frozen)
	r.frozen = g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		return t.RegisterAura(core.Aura{
			Label:    "Frozen",
			ActionID: core.ActionID{SpellID: frozen},
			Duration: time.Duration(fz.DurationMs()) * time.Millisecond,
		})
	})
	pf := spells.Spell(permafrost)
	r.permafrost = g.RegisterAura(core.Aura{
		Label:     "Permafrost",
		ActionID:  core.ActionID{SpellID: permafrost},
		Duration:  time.Duration(pf.DurationMs()) * time.Millisecond,
		MaxStacks: 2,
	})
}

// isFrozen says whether the caster's spells treat the target as Frozen: it's frozen, or the caster
// has Permafrost.
func (r *Rime) isFrozen(target *core.Unit) bool {
	return r.frozen.Get(target).IsActive() || r.permafrost.IsActive()
}

// spendPermafrost takes one of Permafrost's charges, as Ice Barrage, Glacial Impact and Lichfrost
// do when they're cast.
func (r *Rime) spendPermafrost(sim *core.Simulation) {
	if !r.permafrost.IsActive() {
		return
	}
	if r.permafrost.GetStacks() <= 1 {
		r.permafrost.Deactivate(sim)
		return
	}
	r.permafrost.RemoveStack(sim)
}

// hitSpell is a spell that only deals damage another spell's code computes: no cast, no cost, and
// not cast by the rotation. It procs as the spell it is.
func (r *Rime) hitSpell(a *coac.Ability) core.SpellConfig {
	config := r.g.SpellConfig(a)
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.RuneCost = core.RuneCostOptions{}
	config.Flags = core.SpellFlagNoOnCastComplete
	config.ProcMask = core.ProcMaskSpellDamage
	config.BonusCritRating = 0
	return config
}

// registerIceBarrage is Ice Barrage: for 30 Runic Power, after its cast, a volley of frost every
// quarter second (faster with Deathly Chill), then Frozen on its target. A volley cast with
// Permafrost up counts as on a Frozen target.
func (r *Rime) registerIceBarrage(s *coac.Spell) {
	g := r.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	tickA := withCoefficients(g.AbilityOf(spells.Spell(iceBarrageTick)))
	value := a.Value(0)
	spCoef, _ := tickA.Coefficients(0, false)

	hc := r.hitSpell(tickA)
	hc.DamageMultiplier = tickA.DamageMultiplier(false)
	hc.BonusCritRating = a.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	hc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		frozen := r.iceBarrageFrozen || r.isFrozen(target)
		r.withCrit(spell, s, frozen, func() {
			spell.CalcAndDealDamage(sim, target, value+spCoef*spell.SpellPower(), spell.OutcomeMagicHitAndCrit)
		})
	}
	r.iceBarrageHit = g.RegisterSpell(hc)

	e := a.Effect(0)
	duration := a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))
	period := a.Mods.Apply(coac.SpellModActivationTime, float64(e.Amplitude))
	n := int32(math.Round(duration / period))

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskSpellDamage
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Ice Barrage"},
		NumberOfTicks: n,
		TickLength:    time.Duration(period * float64(time.Millisecond)),
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			r.iceBarrageHit.Cast(sim, target)
			if dot.TickCount >= dot.NumberOfTicks {
				r.frozen.Get(target).Activate(sim)
				r.iceBarrageFrozen = false
			}
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		r.iceBarrageFrozen = r.permafrost.IsActive()
		r.spendPermafrost(sim)
		spell.Dot(target).Apply(sim)
	}
	r.iceBarrage = g.RegisterSpell(config)
}

// registerGlacialImpact is Glacial Impact, cast on a Frozen target only: its value and spell
// power, more for each stack of Frozen Bodies and for the caster's Frost crit chance; it always
// crits at full Frozen Bodies, and with Glacier Lord on a Frozen target. Freeze Dry: Runic Power.
func (r *Rime) registerGlacialImpact(s *coac.Spell) {
	g := r.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	hit := spells.Spell(glacialImpactHit)
	hitA := withCoefficients(g.AbilityOf(hit))
	value := a.Value(0)
	spCoef, _ := hitA.Coefficients(0, false)
	rp := 0.0
	if r.has(freezeDryTalent) {
		rp = g.AbilityOf(spells.Spell(freezeDry)).Value(0) / 10
		r.rpMetricsFor(int32(s.ID))
	}

	config := g.SpellConfig(a)
	config.DamageMultiplier = hitA.DamageMultiplier(false)
	config.BonusCritRating = hitA.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), func(_ *core.Simulation, target *core.Unit) bool {
		return r.isFrozen(target)
	})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		frozen := r.isFrozen(target)
		r.spendPermafrost(sim)
		// The caster's Frost crit chance, before the guaranteed crits, adds to the damage.
		critChance := 0.0
		mult := 1.0
		r.withCrit(spell, hit, false, func() { critChance = min(1, spell.SpellCritChance(target)) })
		mult *= 1 + critChance
		forced := 0.0
		if r.frozenBodies != nil {
			stacks := r.frozenBodies.GetStacks()
			mult *= 1 + r.frozenBodiesPerStack/100*float64(stacks)
			if stacks >= r.frozenBodies.MaxStacks {
				forced = 100 * core.CritRatingPerCritChance
			}
		}
		spell.DamageMultiplier *= mult
		spell.BonusCritRating += forced
		r.withCrit(spell, hit, frozen, func() {
			spell.CalcAndDealDamage(sim, target, value+spCoef*spell.SpellPower(), spell.OutcomeMagicHitAndCrit)
		})
		spell.BonusCritRating -= forced
		spell.DamageMultiplier /= mult
		r.gainRP(sim, int32(s.ID), rp)
	}
	r.glacialImpact = g.RegisterSpell(config)
}

// registerLichfrost is Lichfrost: its frost damage, and Runic Power on a hit (its trigger's).
func (r *Rime) registerLichfrost(s *coac.Spell) {
	g := r.g
	_, spells := coac.SimData()
	a := withCoefficients(g.AbilityOf(s))
	energize := g.AbilityOf(spells.Spell(lichfrostEnergize))
	r.rpMetricsFor(int32(s.ID))
	config := g.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		frozen := r.isFrozen(target)
		r.spendPermafrost(sim)
		var result *core.SpellResult
		r.withCrit(spell, s, frozen, func() {
			result = spell.CalcAndDealDamage(sim, target, a.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit)
		})
		if result.Landed() {
			r.gainRP(sim, int32(s.ID), energize.Roll(sim, 1)/10)
		}
	}
	r.lichfrost = g.RegisterSpell(config)
}

// registerGlacialTap is Glacial Tap: Runic Power, for mana.
func (r *Rime) registerGlacialTap(s *coac.Spell) {
	g := r.g
	a := g.AbilityOf(s)
	rp := a.Value(0) / 10
	r.rpMetricsFor(int32(s.ID))
	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.Flags |= core.SpellFlagNoMetrics
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		r.gainRP(sim, int32(s.ID), rp)
	}
	g.RegisterSpell(config)
}

// registerDeathsDue is Death's Due: a curse that, at its end, deals its second effect's value and
// twice spell power in Shadowfrost to a target below 20% health.
func (r *Rime) registerDeathsDue(s *coac.Spell) {
	g := r.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	hitA := withCoefficients(g.AbilityOf(spells.Spell(deathsDueHit)))
	value := a.Value(1)
	spCoef, _ := hitA.Coefficients(0, false)
	hc := r.hitSpell(hitA)
	hc.ActionID = core.ActionID{SpellID: int32(s.ID), Tag: 1}
	hc.SpellSchool = core.SpellSchoolShadow | core.SpellSchoolFrost
	hc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, value+spCoef*spell.SpellPower(), spell.OutcomeMagicHitAndCrit)
	}
	hit := g.RegisterSpell(hc)

	e := a.Effect(1)
	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Death's Due"},
		NumberOfTicks: 1,
		TickLength:    time.Duration(e.Amplitude) * time.Millisecond,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			if sim.IsExecutePhase20() {
				hit.Cast(sim, target)
			}
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.Dot(target).Apply(sim)
	}
	g.RegisterSpell(config)
}

// registerLichForm is Lich Form, up all fight (it lasts until cancelled): more Frost damage, and
// Runic Power every 5 sec.
func (r *Rime) registerLichForm(s *coac.Spell) {
	g := r.g
	a := g.AbilityOf(s)
	e := a.Effect(0)
	rp := a.Value(0) / 10
	period := time.Duration(e.Amplitude) * time.Millisecond
	mult := 1 + a.Value(1)/100
	r.rpMetricsFor(int32(s.ID))
	var pa *core.PendingAction
	aura := g.RegisterAura(core.Aura{
		Label:    "Lich Form",
		ActionID: core.ActionID{SpellID: int32(s.ID)},
		Duration: core.NeverExpires,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFrost] *= mult
			pa = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				OnAction: func(sim *core.Simulation) { r.gainRP(sim, int32(s.ID), rp) },
			})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFrost] /= mult
			if pa != nil {
				pa.Cancel(sim)
			}
		},
	})
	core.MakePermanent(aura)
	// The form is up from the start: the rotation doesn't cast it.
	g.RegisterSpell(core.SpellConfig{
		ActionID:           core.ActionID{SpellID: int32(s.ID)},
		Flags:              core.SpellFlagNoMetrics,
		ProcMask:           core.ProcMaskEmpty,
		ExtraCastCondition: func(*core.Simulation, *core.Unit) bool { return false },
		ApplyEffects:       func(*core.Simulation, *core.Unit, *core.Spell) {},
	})
}

// registerSoulfreeze is Soulfreeze: 3 ticks of frost on its target, each with Runic Power and,
// with Master Lich, a stack of Frost damage taken from the caster.
func (r *Rime) registerSoulfreeze(spells *coac.SpellData) {
	g := r.g
	sf := spells.Spell(soulfreeze)
	tick := spells.Spell(soulfreezeTick)
	tickA := withCoefficients(g.AbilityOf(tick))
	energize := g.AbilityOf(spells.Spell(soulfreezeEnergize))
	r.rpMetricsFor(soulfreeze)

	if r.has(masterLich) {
		per := tickA.Value(1) / 100
		duration := tickA.Mods.Apply(coac.SpellModDuration, float64(tick.DurationMs()))
		maxStacks := int32(max(tick.StackAmount, 3))
		r.soulfreezeTaken = g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
			return t.RegisterAura(core.Aura{
				Label:     "Soulfreeze (Master Lich)",
				ActionID:  core.ActionID{SpellID: soulfreezeTick},
				Duration:  time.Duration(duration) * time.Millisecond,
				MaxStacks: maxStacks,
				OnStacksChange: func(aura *core.Aura, _ *core.Simulation, oldStacks, newStacks int32) {
					t := aura.Unit
					t.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexFrost] *= (1 + per*float64(newStacks)) / (1 + per*float64(oldStacks))
				},
			})
		})
	}

	hc := r.hitSpell(tickA)
	hc.DamageMultiplier = tickA.DamageMultiplier(false)
	hc.BonusCritRating = tickA.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance
	hc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		r.withCrit(spell, tick, r.isFrozen(target), func() {
			spell.CalcAndDealDamage(sim, target, tickA.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit)
		})
		r.gainRP(sim, soulfreeze, energize.Roll(sim, 1)/10)
		if r.soulfreezeTaken != nil {
			st := r.soulfreezeTaken.Get(target)
			st.Activate(sim)
			st.AddStack(sim)
		}
	}
	r.soulfreezeHit = g.RegisterSpell(hc)

	e := sf.Effects()[0]
	config := core.SpellConfig{
		ActionID:    core.ActionID{SpellID: soulfreeze},
		SpellSchool: core.SpellSchoolFrost,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagNoMetrics,
		Cast: core.CastConfig{CD: core.Cooldown{
			Timer:    g.NewTimer(),
			Duration: time.Duration(max(sf.RecoveryTime, sf.CategoryRecoveryTime)) * time.Millisecond,
		}},
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		Dot: core.DotConfig{
			Aura:          core.Aura{Label: "Soulfreeze"},
			NumberOfTicks: int32(sf.DurationMs() / e.Amplitude),
			TickLength:    time.Duration(e.Amplitude) * time.Millisecond,
			OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
				r.soulfreezeHit.Cast(sim, target)
			},
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.Dot(target).Apply(sim)
		},
	}
	r.soulfreezeSpell = g.RegisterSpell(config)
}

// registerIcecrown is Icecrown's stacks of crit chance taken on the enemies.
func (r *Rime) registerIcecrown(spells *coac.SpellData) {
	g := r.g
	ic := spells.Spell(icecrown)
	per := g.AbilityOf(ic).Value(0) * core.CritRatingPerCritChance
	r.icecrown = g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		return t.RegisterAura(core.Aura{
			Label:     "Icecrown",
			ActionID:  core.ActionID{SpellID: icecrown},
			Duration:  time.Duration(ic.DurationMs()) * time.Millisecond,
			MaxStacks: int32(max(ic.StackAmount, 1)),
			OnStacksChange: func(aura *core.Aura, _ *core.Simulation, oldStacks, newStacks int32) {
				aura.Unit.PseudoStats.BonusSpellCritRatingTaken += per * float64(newStacks-oldStacks)
			},
		})
	})
}

// onSpellHitDealt is the server's frost damage scripts (AscensionNecromancerEvents.cpp): on the
// caster's Frost damage,
//   - Icecrown's chance of a stack on its target;
//   - on a Frozen target, Soulfreeze's chance to unleash it;
//   - on a crit, a stack of Frozen Bodies and Arch Lich's mana.
func (r *Rime) onSpellHitDealt(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	if !result.Landed() || result.Damage <= 0 || !spell.SpellSchool.Matches(core.SpellSchoolFrost) {
		return
	}
	target := result.Target
	if r.icecrown != nil && sim.Proc(r.icecrownChance, "Icecrown") {
		ic := r.icecrown.Get(target)
		ic.Activate(sim)
		ic.AddStack(sim)
	}
	if r.soulfreezeSpell != nil && r.soulfreezeSpell.IsReady(sim) &&
		(r.isFrozen(target) || (spell == r.iceBarrageHit && r.iceBarrageFrozen)) &&
		sim.Proc(r.soulfreezeChance, "Soulfreeze") {
		r.soulfreezeSpell.Cast(sim, target)
	}
	if result.DidCrit() {
		if r.frozenBodies != nil {
			r.frozenBodies.Activate(sim)
			r.frozenBodies.AddStack(sim)
		}
		if r.archLichMetrics != nil {
			r.g.AddMana(sim, r.archLichPct*r.g.MaxMana(), r.archLichMetrics)
		}
	}
}

// onCastComplete is Permafrost's chance on any Necromancer spell the caster casts (its 2 charges).
func (r *Rime) onCastComplete(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
	if !r.has(permafrostTalent) || !spell.Flags.Matches(core.SpellFlagAPL) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(int(spell.ActionID.SpellID))
	if s == nil || s.SpellFamilyName != familyNecromancer {
		return
	}
	if sim.Proc(r.permafrostChance, "Permafrost") {
		r.permafrost.Activate(sim)
		r.permafrost.SetStacks(sim, 2)
	}
}

var talentStatus = generic.SpecStatus(SpecRime, talentCoverages)

func (r *Rime) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatus(t, spell)
}
