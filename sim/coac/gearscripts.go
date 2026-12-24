package coac

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// Gear whose effect is in the server's scripts, not its spell's data (live-2026-12-22).

// beforeFight runs do as each fight starts, ahead of what's cast before the pull. Auras can't go up in
// a reset effect when they change spells, which are reset after it.
func beforeFight(character *core.Character, do func(*core.Simulation)) {
	character.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: -time.Hour, OnAction: do})
	})
}

// Charblaze Rifle's Charred Barrel: for 6 sec the gun's auto shots deal a share of their damage again as
// Fire, and it fires slower.
const charredBarrel = 201121

func (b *procBuilder) charredBarrel(sp *Spell, label string, actionID core.ActionID) func(*core.Simulation, *core.Unit) {
	character := b.character
	effects := sp.Effects()
	if len(effects) != 2 || effects[0].Aura != AuraAscensionProcPercentEvent || effects[1].Aura != AuraModRangedHaste {
		return nil
	}
	burn := b.spells.Spell(effects[0].Trigger)
	if burn == nil {
		return nil
	}
	level := int(character.Level)
	share := sp.ValueAt(effects[0], level) / 100
	// A slow lengthens the swing by its percent (Unit::ApplyAttackTimePercentMod).
	slow := 1 - sp.ValueAt(effects[1], level)/100

	// The Fire damage is a copy of the shot's as dealt: nothing raises it again and it can't crit
	// (AscensionInheritsResolvedAmount, AscensionInheritsPowerScaling).
	strike := character.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: int32(burn.ID), Tag: actionID.Tag},
		SpellSchool: SimSchool(burn.SchoolMask),
		ProcMask:    core.ProcMaskSpellDamage | core.ProcMaskSuppressedProc,
		Flags: core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists |
			core.SpellFlagNoOnDamageDealt,
		DamageMultiplier: 1,
		CritMultiplier:   1,
		ThreatMultiplier: 1,
	})
	aura := character.RegisterAura(core.Aura{
		Label:    label + " Shots",
		ActionID: actionID,
		Duration: time.Duration(sp.DurationMs()) * time.Millisecond,
		OnGain:   func(_ *core.Aura, sim *core.Simulation) { character.MultiplyRangedSpeed(sim, 1/slow) },
		OnExpire: func(_ *core.Aura, sim *core.Simulation) { character.MultiplyRangedSpeed(sim, slow) },
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskRangedAuto) {
				return
			}
			target := result.Target
			strike.SpellMetrics[target.UnitIndex].Casts++
			strike.CalcAndDealDamage(sim, target,
				result.Damage*share/core.PvePowerDamageMultiplier(&character.Unit, target), strike.OutcomeMagicHit)
		},
	})
	return func(sim *core.Simulation, _ *core.Unit) { aura.Activate(sim) }
}

// Ish'thel Falesh's equip spell casts the next of its schools' powers each period, round and round
// (aura_worldforged_ishthel_falesh_rotation).
const ishthelFalesh = 201091

var ishthelFaleshPowers = [...]int{201092, 201093, 201094, 201095, 201096, 201097}

// schoolRotation plays it. It has turned since the staff was put on, so a fight starts anywhere in it.
func (b *procBuilder) schoolRotation(gs GearSpell) bool {
	sp := b.spells.Spell(gs.Spell)
	if gs.Trigger != ItemSpellOnEquip || sp == nil || sp.ID != ishthelFalesh || sp.EffectAmplitude[0] <= 0 {
		return false
	}
	character := b.character
	var powers []*Spell
	for _, id := range ishthelFaleshPowers {
		power := b.spells.Spell(id)
		if power == nil {
			return false
		}
		// Its second effect would cast the next power too: the script stops it.
		plain := *power
		plain.Effect[1] = 0
		if _, _, ok := SchoolPower(&plain, int(character.Level)); !ok {
			return false
		}
		powers = append(powers, &plain)
	}
	var auras []*core.Aura
	for _, power := range powers {
		auras = append(auras, SchoolPowerAura(character, power, b.unique(fmt.Sprintf("%s (%s)", power.SpellName, gs.Source)),
			core.ActionID{SpellID: int32(power.ID)}, time.Duration(power.DurationMs())*time.Millisecond))
	}
	period := time.Duration(sp.EffectAmplitude[0]) * time.Millisecond
	label := fmt.Sprintf("%s (%s)", sp.SpellName, gs.Source)
	beforeFight(character, func(sim *core.Simulation) {
		at := time.Duration(sim.RandomFloat(label) * float64(period) * float64(len(auras)))
		next, into := int(at/period)%len(auras), at%period
		turn := func(sim *core.Simulation) {
			auras[next].Activate(sim)
			auras[next].SetStacks(sim, 1)
			next = (next + 1) % len(auras)
		}
		up := auras[next]
		turn(sim)
		if left := up.Duration - into; left > 0 {
			up.UpdateExpires(sim.CurrentTime + left)
		} else {
			up.Deactivate(sim)
		}
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt: sim.CurrentTime + period - into,
			OnAction: func(sim *core.Simulation) {
				turn(sim)
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: period, OnAction: turn})
			},
		})
	})
	return true
}

// Six pieces of Warlord's or Field Marshal's Regalia check each second that Magical Surge is up or cooling down, and
// put it up when neither. It shortens the next direct damage spell with a cast time, of any class.
const magicalSurgeSet = 954160

func (b *procBuilder) magicalSurge(gs GearSpell) bool {
	set := b.spells.Spell(gs.Spell)
	if gs.Trigger != ItemSpellOnEquip || set == nil || set.ID != magicalSurgeSet {
		return false
	}
	surge := b.spells.Spell(set.EffectTriggerSpell[0])
	if surge == nil || surge.EffectApplyAuraName[0] != AuraAddPctModifier || surge.EffectMiscValue[0] != SpellModCastingTime {
		return false
	}
	character := b.character
	// Percent modifiers of a cast time add up on the server.
	faster := surge.ValueAt(surge.Effects()[0], int(character.Level)) / 100
	cooldown := time.Duration(surge.RecoveryTime) * time.Millisecond
	affected := map[*core.Spell]bool{}
	character.OnSpellRegistered(func(spell *core.Spell) {
		if data := b.spells.Spell(int(spell.ActionID.SpellID)); directDamage(data, b.spells) && !spell.ProcMask.Matches(core.ProcMaskRangedAuto) {
			affected[spell] = true
		}
	})
	var ready time.Duration
	change := func(by float64) {
		for spell := range affected {
			spell.CastTimeBonus += by
		}
	}
	aura := character.RegisterAura(core.Aura{
		Label:    surge.SpellName,
		ActionID: core.ActionID{SpellID: int32(surge.ID)},
		Duration: core.NeverExpires,
		OnGain:   func(*core.Aura, *core.Simulation) { change(faster) },
		OnExpire: func(*core.Aura, *core.Simulation) { change(-faster) },
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			// A cast that began before it came up isn't shortened and leaves it up.
			if cast := spell.CurCast.CastTime; affected[spell] && cast > 0 && aura.StartedAt() <= sim.CurrentTime-cast {
				aura.Deactivate(sim)
				ready = sim.CurrentTime + cooldown
			}
		},
	})
	beforeFight(character, func(sim *core.Simulation) {
		ready = sim.CurrentTime
		aura.Activate(sim)
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: time.Duration(set.EffectAmplitude[0]) * time.Millisecond,
			OnAction: func(sim *core.Simulation) {
				if !aura.IsActive() && sim.CurrentTime >= ready {
					aura.Activate(sim)
				}
			},
		})
	})
	return true
}

// directDamage is true for a spell that deals damage at once, or whose missile or trigger does.
func directDamage(sp *Spell, spells *SpellData) bool {
	if sp == nil {
		return false
	}
	for _, e := range sp.Effects() {
		switch e.Type {
		case EffectSchoolDamage, EffectHealthLeech:
			return true
		case EffectTriggerMissile, EffectTriggerMissileSpellWithValue, EffectTriggerSpell, EffectTriggerSpell2,
			EffectTriggerSpellWithValue:
			if triggered := spells.Spell(e.Trigger); triggered != nil {
				for _, t := range triggered.Effects() {
					if t.Type == EffectSchoolDamage || t.Type == EffectHealthLeech {
						return true
					}
				}
			}
		}
	}
	return false
}
