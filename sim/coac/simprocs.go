package coac

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// The gear's procs in the sim: a weapon's chance on hit, from the weapon or its enchant, that
// buffs stats for a while (Crusader's Holy Strength). Procs that do more (damage, a slow) and uses
// are left for later.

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
		if !applyWeaponProc(character, gs, spells) {
			left = append(left, gs)
		}
	}
	return left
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
