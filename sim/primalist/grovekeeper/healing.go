package grovekeeper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The talents that proc from her heals. The sim plays no health, so the Effective healing setting
// says what share of her heals land on someone missing health; at 0 (the default, a dummy) none
// do, and these talents do nothing.
const (
	BattleweaverID           = 300733
	BattleweaverBuffID       = 300737 // 2% melee haste and damage a stack, up to 3, for 5 sec.
	InfusionOfNeptulonID     = 300731
	InfusionOfNeptulonBuffID = 300735 // 15% attack power a stack, up to 3, for 12 sec or 3 melee hits.
	VitalitySurgeID          = 504214
	VitalitySurgeBuffID      = 504215 // 5% melee and cast haste for 20 sec.
	InfusedWithPowerID       = 503718
	InfusedWithPowerBuffID   = 503719 // 5% crit for 10 sec.
	HammerOfLifeHealID       = 806073 // Hammer of Life's heal, 20% of the hit, on her and her allies.
)

// The spell_proc row's hit mask bits (PROC_HIT_NORMAL, PROC_HIT_CRITICAL).
const (
	procHitNormal   = 0x1
	procHitCritical = 0x2
)

// effectiveHealing is the Effective healing setting, a share from 0 to 1.
func (g *Grovekeeper) effectiveHealing() float64 {
	return max(0, min(g.Options.GetEffectiveHealing()/100, 1))
}

// A heal of hers the sim plays. The server's heals the sim plays:
//   - Hammer of Life's heal (806073), each time its damage is dealt. Cast triggered, with its
//     proc events allowed (AscensionPrimalistSecondary.cpp), so only the talents whose row has
//     PROC_ATTR_TRIGGERED_CAN_PROC take it: not Infusion of Neptulon.
//   - Seismic Wave's heal, each cast.
//   - Spirit Charge's heal, each cast.
//
// Not played: Hand of the Earthmother (the sim doesn't cast it), Grove Guardian's heal over time
// (its ticks wait on the in-game check), and Running on Instinct's heal. Lesser Spirit Charge's and
// Sacred Grove's heals are cast fully triggered, so they proc nothing.
//
// Each heal is one event, however many allies it heals, and it's effective at the setting's chance.
type healEvent struct {
	spellID    int
	triggered  bool
	critChance float64 // 0 for a heal that can't crit
}

// healTalent is a talent that procs from effective healing: its spell_proc row decides which heals.
type healTalent struct {
	proc  talentProc
	heals map[int]bool // The heals its family mask takes; nil for any.
	apply func(sim *core.Simulation)
}

func (h healTalent) takes(e healEvent, crit bool) bool {
	if h.heals != nil && !h.heals[e.spellID] {
		return false
	}
	if e.triggered && h.proc.row.AttributesMask&procAttrTriggeredCanProc == 0 {
		return false
	}
	hit := uint32(procHitNormal)
	if crit {
		hit = procHitCritical
	}
	if mask := h.proc.row.HitMask; mask != 0 && mask&hit == 0 {
		return false
	}
	return true
}

// registerHealing builds the healing talents she has, when the setting is above 0.
func (g *Grovekeeper) registerHealing() {
	share := g.effectiveHealing()
	if share <= 0 {
		return
	}
	var talents []healTalent
	add := func(id int, apply func(*core.Simulation)) {
		if !g.Coac.Learned(id) {
			return
		}
		_, data := coac.SimData()
		t := healTalent{proc: g.talentProc(id), apply: apply}
		if mask := t.proc.row.FamilyMask(); mask != [3]uint32{} {
			t.heals = map[int]bool{}
			for _, heal := range []int{HammerOfLifeHealID, SeismicWaveID, SpiritChargeID} {
				if data.Spell(heal).Affects(t.proc.row.SpellFamilyName, mask) {
					t.heals[heal] = true
				}
			}
		}
		talents = append(talents, t)
	}
	add(BattleweaverID, g.registerBattleweaver())
	add(InfusionOfNeptulonID, g.registerInfusionOfNeptulon())
	add(VitalitySurgeID, g.registerVitalitySurge())
	add(InfusedWithPowerID, g.registerInfusedWithPower())
	if len(talents) == 0 {
		return
	}

	g.healed = func(sim *core.Simulation, e healEvent) {
		if sim.RandomFloat("Effective Healing") >= share {
			return
		}
		crit := e.critChance > 0 && sim.RandomFloat("Heal Crit") < e.critChance
		for _, t := range talents {
			if t.takes(e, crit) && t.proc.roll(sim, "Healing Talent") {
				t.apply(sim)
			}
		}
	}
}

// heal plays one of her heals, for the talents that proc from them.
func (g *Grovekeeper) heal(sim *core.Simulation, e healEvent) {
	if g.healed != nil {
		g.healed(sim, e)
	}
}

func buffDuration(s *coac.Spell) time.Duration {
	return time.Duration(s.DurationMs()) * time.Millisecond
}

// addStack gives aura one more stack, up to its most, and starts it over.
func addStack(sim *core.Simulation, aura *core.Aura) {
	aura.Activate(sim)
	aura.SetStacks(sim, min(aura.MaxStacks, aura.GetStacks()+1))
}

// Battleweaver: effective healing gives a stack of 300737, 2% melee haste and 2% damage done a
// stack, up to 3, for 5 sec.
func (g *Grovekeeper) registerBattleweaver() func(*core.Simulation) {
	if !g.Coac.Learned(BattleweaverID) {
		return nil
	}
	_, data := coac.SimData()
	buff := data.Spell(BattleweaverBuffID)
	haste := auraValue(buff, coac.AuraModMeleeHaste) / 100
	damage := auraValue(buff, coac.AuraModDamagePercentDone) / 100
	aura := g.RegisterAura(core.Aura{
		Label:     "Battleweaver",
		ActionID:  core.ActionID{SpellID: BattleweaverBuffID},
		Duration:  buffDuration(buff),
		MaxStacks: int32(buff.StackAmount),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			g.MultiplyMeleeSpeed(sim, (1+haste*float64(newStacks))/(1+haste*float64(oldStacks)))
			g.PseudoStats.DamageDealtMultiplier *= (1 + damage*float64(newStacks)) / (1 + damage*float64(oldStacks))
		},
	})
	return func(sim *core.Simulation) { addStack(sim, aura) }
}

// Infusion of Neptulon: a heal that crits gives a stack of 300735, 15% attack power a stack, up
// to 3, for 12 sec. Its spell_proc row gives it 3 charges, which melee hits and melee spells that
// land use up; a new stack sets them back to 3. Its tooltip, about Geode Barrage's cast time, is
// another spell's: the aura is attack power percent.
func (g *Grovekeeper) registerInfusionOfNeptulon() func(*core.Simulation) {
	if !g.Coac.Learned(InfusionOfNeptulonID) {
		return nil
	}
	_, data := coac.SimData()
	buff := data.Spell(InfusionOfNeptulonBuffID)
	pct := auraValue(buff, coac.AuraModAttackPowerPct) / 100
	row := data.Proc(InfusionOfNeptulonBuffID)
	maxCharges := row.Charges

	deps := make([]*stats.StatDependency, buff.StackAmount+1)
	for n := 1; n <= buff.StackAmount; n++ {
		deps[n] = g.NewDynamicMultiplyStat(stats.AttackPower, 1+pct*float64(n))
	}
	charges := 0
	var aura *core.Aura
	aura = g.RegisterAura(core.Aura{
		Label:     "Infusion of Neptulon",
		ActionID:  core.ActionID{SpellID: InfusionOfNeptulonBuffID},
		Duration:  buffDuration(buff),
		MaxStacks: int32(buff.StackAmount),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			if oldStacks > 0 {
				g.DisableDynamicStatDep(sim, deps[oldStacks])
			}
			if newStacks > 0 {
				g.EnableDynamicStatDep(sim, deps[newStacks])
			}
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskMelee) ||
				spell.ProcMask.Matches(core.ProcMaskSuppressedProc) {
				return
			}
			if charges--; charges <= 0 {
				aura.Deactivate(sim)
			}
		},
	})
	return func(sim *core.Simulation) {
		addStack(sim, aura)
		charges = maxCharges
	}
}

// Vitality Surge: effective healing has a 25% chance to give 504215, 5% melee and cast haste for
// 20 sec. It gives the party the same; the sim plays her alone.
func (g *Grovekeeper) registerVitalitySurge() func(*core.Simulation) {
	if !g.Coac.Learned(VitalitySurgeID) {
		return nil
	}
	_, data := coac.SimData()
	buff := data.Spell(VitalitySurgeBuffID)
	melee := coac.HasteFactor(auraValue(buff, coac.AuraModMeleeRangedHaste))
	cast := coac.HasteFactor(auraValue(buff, coac.AuraHasteSpells))
	aura := g.RegisterAura(core.Aura{
		Label:    "Vitality Surge",
		ActionID: core.ActionID{SpellID: VitalitySurgeBuffID},
		Duration: buffDuration(buff),
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			g.MultiplyMeleeSpeed(sim, melee)
			g.MultiplyCastSpeed(cast)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			g.MultiplyMeleeSpeed(sim, 1/melee)
			g.MultiplyCastSpeed(1 / cast)
		},
	})
	return func(sim *core.Simulation) { aura.Activate(sim) }
}

// Infused With Power: effective healing from Hammer of Life or Hand of the Earthmother has a 20%
// chance to give 503719, 5% crit for 10 sec. It gives the party the same; the sim plays her alone.
func (g *Grovekeeper) registerInfusedWithPower() func(*core.Simulation) {
	if !g.Coac.Learned(InfusedWithPowerID) {
		return nil
	}
	_, data := coac.SimData()
	buff := data.Spell(InfusedWithPowerBuffID)
	crit := auraValue(buff, coac.AuraModCritPct) * core.CritRatingPerCritChance
	aura := g.RegisterAura(core.Aura{
		Label:    "Infused With Power",
		ActionID: core.ActionID{SpellID: InfusedWithPowerBuffID},
		Duration: buffDuration(buff),
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			g.AddStatsDynamic(sim, stats.Stats{stats.MeleeCrit: crit, stats.SpellCrit: crit})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			g.AddStatsDynamic(sim, stats.Stats{stats.MeleeCrit: -crit, stats.SpellCrit: -crit})
		},
	})
	return func(sim *core.Simulation) { aura.Activate(sim) }
}
