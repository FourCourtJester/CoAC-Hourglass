package coac

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The gear's procs in the sim that buff stats for a while: a weapon's chance on hit, from the
// weapon or its enchant (Crusader's Holy Strength), and an equip spell's proc aura (Witching
// Hourglass). Procs that do more (damage, a slow) are left for later; uses are in simuses.go.

// The server's normalized weapon chance (ProcRate.Weapon) as procs per minute: main hand speed ×
// 1.8%, off hand × 1.6%.
const (
	weaponProcPPMMainHand = 1.8 * 60 / 100
	weaponProcPPMOffHand  = 1.6 * 60 / 100
)

// ApplyGearProcs registers the gear's procs the sim can play, read from spells at the character's
// level. It returns the gear spells it leaves out. Call it once auto attacks are enabled: a proc
// per minute needs the weapons' speeds.
func ApplyGearProcs(character *core.Character, gear *SimGear, spells *SpellData) (left []GearSpell) {
	for _, gs := range gear.Spells {
		if !applyWeaponProc(character, gs, spells) && !applyEquipProc(character, gs, spells) {
			left = append(left, gs)
		}
	}
	return left
}

// EquipProcBuff is the stat buff an equip spell's proc aura casts on the character, at level: the
// trigger spell of its PROC_TRIGGER_SPELL or PROC_TRIGGER_SPELL_WITH_VALUE aura, when that's the
// aura's only effect. A WITH_VALUE aura casts the buff with the aura's value as its first effect's
// (AuraEffect::HandleProcTriggerSpellWithValueAuraProc).
func EquipProcBuff(sp *Spell, spells *SpellData, level int) (*Spell, stats.Stats, bool) {
	effects := sp.Effects()
	if len(effects) != 1 || effects[0].Type != EffectApplyAura ||
		(effects[0].Aura != AuraProcTriggerSpell && effects[0].Aura != AuraProcTriggerSpellWithValue) {
		return nil, stats.Stats{}, false
	}
	trigger := spells.Spell(effects[0].Trigger)
	if trigger == nil || trigger.DurationMs() <= 0 || !onCaster(trigger, 0) {
		return nil, stats.Stats{}, false
	}
	buffSpell := trigger
	if effects[0].Aura == AuraProcTriggerSpellWithValue {
		valued := *trigger
		valued.EffectBasePoints[0] = int(sp.ValueAt(effects[0], level)) - 1
		valued.EffectDieSides[0] = 1
		valued.EffectRealPointsPerLevel[0] = 0
		buffSpell = &valued
	}
	buff, ok := BuffStats(buffSpell, level)
	if !ok {
		return nil, stats.Stats{}, false
	}
	buffStats, err := ItemStats(buff.Stats, buff.Armor, buff.Resistances)
	if err != nil || buffStats.Equals(stats.Stats{}) {
		return nil, stats.Stats{}, false
	}
	return trigger, buffStats, true
}

// applyEquipProc plays an equip spell whose proc aura buffs the character's stats for a while
// (Witching Hourglass: haste rating for 10 sec on a spell's hit, 45 sec cooldown). It procs on the
// damage events its spell_proc row takes, as ProcRule reads them; heals aren't played.
func applyEquipProc(character *core.Character, gs GearSpell, spells *SpellData) bool {
	if gs.Trigger != ItemSpellOnEquip || spells == nil {
		return false
	}
	sp := spells.Spell(gs.Spell)
	if sp == nil {
		return false
	}
	trigger, buffStats, ok := EquipProcBuff(sp, spells, int(character.Level))
	if !ok {
		return false
	}
	rule := NewProcRule(sp, spells)
	if rule.Flags == 0 {
		return false
	}
	var icd core.Cooldown
	if rule.Cooldown > 0 {
		icd = core.Cooldown{Timer: character.NewTimer(), Duration: rule.Cooldown}
	}

	// Each item's buff is its own aura: two trinkets are two.
	actionID := core.ActionID{SpellID: int32(trigger.ID), Tag: int32(gearSlotToSim[gs.Slot])}
	buff := character.NewTemporaryStatsAura(fmt.Sprintf("%s %s", trigger.SpellName, gs.Source), actionID, buffStats,
		time.Duration(trigger.DurationMs())*time.Millisecond)
	label := fmt.Sprintf("%s (%s)", sp.SpellName, gs.Source)
	fire := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool) {
		if !rule.Takes(spell, result, periodic) || (icd.Timer != nil && !icd.IsReady(sim)) || !rule.Roll(sim, spell, label) {
			return
		}
		if icd.Timer != nil {
			icd.Use(sim)
		}
		buff.Activate(sim)
	}
	core.MakePermanent(character.RegisterAura(core.Aura{
		Label: label,
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			fire(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			fire(sim, spell, result, true)
		},
	}))
	return true
}

func applyWeaponProc(character *core.Character, gs GearSpell, spells *SpellData) bool {
	if gs.Proc == nil || (gs.Trigger != EnchantSpell && gs.Trigger != ItemSpellChanceOnHit) || spells == nil {
		return false
	}
	var mask core.ProcMask
	switch gs.Slot {
	case "mainHand":
		mask = core.ProcMaskMeleeMH
	case "offHand":
		mask = core.ProcMaskMeleeOH
	default:
		return false
	}
	sp := spells.Spell(gs.Spell)
	if sp == nil || sp.DurationMs() <= 0 {
		return false
	}
	buff, ok := BuffStats(sp, int(character.Level))
	if !ok {
		return false
	}
	buffStats, err := ItemStats(buff.Stats, buff.Armor, buff.Resistances)
	if err != nil {
		return false
	}

	trigger := core.ProcTrigger{
		Name:     fmt.Sprintf("%s (%s)", sp.SpellName, gs.Source),
		Callback: core.CallbackOnSpellHitDealt,
		ProcMask: mask,
		Outcome:  core.OutcomeLanded,
		ICD:      time.Duration(gs.Proc.Cooldown) * time.Millisecond,
	}
	switch {
	case gs.Proc.PPM > 0:
		trigger.PPM = gs.Proc.PPM
	case gs.Proc.Weapon && gs.Slot == "offHand":
		trigger.PPM = weaponProcPPMOffHand
	case gs.Proc.Weapon:
		trigger.PPM = weaponProcPPMMainHand
	case gs.Proc.Chance > 0:
		trigger.ProcChance = gs.Proc.Chance / 100
	default:
		return false
	}

	// Each weapon's buff is its own aura.
	actionID := core.ActionID{SpellID: int32(sp.ID), Tag: int32(gearSlotToSim[gs.Slot])}
	aura := character.NewTemporaryStatsAura(fmt.Sprintf("%s %s", sp.SpellName, gs.Slot), actionID, buffStats,
		time.Duration(sp.DurationMs())*time.Millisecond)
	trigger.Handler = func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		aura.Activate(sim)
	}
	core.MakeProcTriggerAura(&character.Unit, trigger)
	return true
}
