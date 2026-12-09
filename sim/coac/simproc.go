package coac

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// What a proc aura takes, from the server's rules (SpellMgr::CanSpellTriggerProcOnEvent): its
// spell_proc row, else the proc flags and chance on the spell itself.

// The spell_proc row's masks (SpellMgr.h).
const (
	ProcSpellTypeDamage uint32 = 1
	ProcSpellTypeHeal          = 2
	ProcSpellTypeNoDmg         = 4

	ProcHitNormal   uint32 = 1
	ProcHitCritical        = 2
	ProcHitMiss            = 4
	ProcHitDodge           = 16
	ProcHitParry           = 32
	ProcHitBlock           = 64
	ProcHitAbsorb          = 1024

	// PROC_ATTR_TRIGGERED_CAN_PROC: triggered spells proc it too.
	ProcAttrTriggeredCanProc uint32 = 0x2
)

// ProcRule is what a proc aura takes, and how often it procs.
type ProcRule struct {
	Flags         uint32
	SchoolMask    int
	Family        int
	FamilyMask    [3]uint32
	SpellTypeMask uint32
	HitMask       uint32
	Attributes    uint32
	Chance        float64 // 0 to 1
	PPM           float64
	Cooldown      time.Duration

	spells *SpellData
	// The data spells of the sim's spells, by action, nil for a spell with none (auto attacks).
	data map[*core.Spell]*Spell
}

// NewProcRule is the proc aura's rule: its spell_proc row, else the spell's own proc flags and
// chance, as the server builds one for a spell with no row (proc on a hit of any kind).
func NewProcRule(sp *Spell, spells *SpellData) *ProcRule {
	r := &ProcRule{spells: spells, data: map[*core.Spell]*Spell{}}
	row := spells.Proc(sp.ID)
	if row == nil {
		r.Flags = sp.ProcFlags
		r.Chance = float64(sp.ProcChance) / 100
		return r
	}
	r.Flags = row.ProcFlags
	r.SchoolMask = row.SchoolMask
	r.Family = row.SpellFamilyName
	r.FamilyMask = row.FamilyMask()
	r.SpellTypeMask = row.SpellTypeMask
	r.HitMask = row.HitMask
	r.Attributes = row.AttributesMask
	r.Chance = row.Chance / 100
	r.PPM = row.ProcsPerMinute
	// The row's blanks take the spell's values (SpellMgr::LoadSpellProcs).
	if r.Flags == 0 {
		r.Flags = sp.ProcFlags
	}
	if row.Chance == 0 && row.ProcsPerMinute == 0 {
		r.Chance = float64(sp.ProcChance) / 100
	}
	r.Cooldown = time.Duration(row.Cooldown) * time.Millisecond
	return r
}

// dataSpell is the data's spell behind the sim's spell, nil for none.
func (r *ProcRule) dataSpell(spell *core.Spell) *Spell {
	sp, ok := r.data[spell]
	if !ok {
		if id := spell.ActionID.SpellID; id != 0 {
			sp = r.spells.Spell(int(id))
		}
		r.data[spell] = sp
	}
	return sp
}

// eventFlags are the proc flags of a damage event the character deals: an auto attack, a periodic
// tick, or a spell's hit by its damage class.
func (r *ProcRule) eventFlags(spell *core.Spell, periodic bool) uint32 {
	switch {
	case periodic:
		return ProcFlagDonePeriodic
	case spell.ProcMask.Matches(core.ProcMaskMeleeMHAuto):
		return ProcFlagDoneMeleeAutoAttack | ProcFlagDoneMainhandAttack
	case spell.ProcMask.Matches(core.ProcMaskMeleeOHAuto):
		return ProcFlagDoneMeleeAutoAttack | ProcFlagDoneOffhandAttack
	case spell.ProcMask.Matches(core.ProcMaskRangedAuto):
		return ProcFlagDoneRangedAutoAttack
	}
	class := -1
	if sp := r.dataSpell(spell); sp != nil {
		class = sp.DmgClass
	}
	switch {
	case class == DmgClassMelee || (class < 0 && spell.ProcMask.Matches(core.ProcMaskMeleeSpecial)):
		if spell.ProcMask.Matches(core.ProcMaskMeleeOHSpecial) {
			return ProcFlagDoneSpellMeleeDmgClass | ProcFlagDoneOffhandAttack
		}
		return ProcFlagDoneSpellMeleeDmgClass | ProcFlagDoneMainhandAttack
	case class == DmgClassRanged || (class < 0 && spell.ProcMask.Matches(core.ProcMaskRangedSpecial)):
		return ProcFlagDoneSpellRangedDmgClass
	case class == DmgClassNone:
		return ProcFlagDoneSpellNoneDmgClassNeg
	default:
		return ProcFlagDoneSpellMagicDmgClassNeg
	}
}

// Takes says whether the rule takes the damage event, before its chance.
func (r *ProcRule) Takes(spell *core.Spell, result *core.SpellResult, periodic bool) bool {
	if r.Flags&r.eventFlags(spell, periodic) == 0 {
		return false
	}
	// A hit that deals damage is a damage event; one that deals none (a debuff) is of neither damage
	// nor heal. A row of no type takes every type.
	kind := uint32(ProcSpellTypeNoDmg)
	if result.Damage > 0 {
		kind = ProcSpellTypeDamage
	}
	if r.SpellTypeMask != 0 && r.SpellTypeMask&kind == 0 {
		return false
	}
	if !r.hit(result) {
		return false
	}
	if r.SchoolMask != 0 && SimSchool(r.SchoolMask)&spell.SpellSchool == 0 {
		return false
	}
	if r.FamilyMask != [3]uint32{} {
		sp := r.dataSpell(spell)
		if sp == nil || !sp.Affects(r.Family, r.FamilyMask) {
			return false
		}
	}
	if spell.ProcMask.Matches(core.ProcMaskSuppressedProc) && r.Attributes&ProcAttrTriggeredCanProc == 0 {
		return false
	}
	return true
}

// hit says whether the event's outcome is one the row takes. A HitMask of 0 takes hits that land:
// normal hits, crits and absorbs.
func (r *ProcRule) hit(result *core.SpellResult) bool {
	mask := r.HitMask
	if mask == 0 {
		mask = ProcHitNormal | ProcHitCritical | ProcHitAbsorb
	}
	switch {
	case result.Outcome.Matches(core.OutcomeCrit):
		return mask&ProcHitCritical != 0
	case result.Landed():
		return mask&(ProcHitNormal|ProcHitAbsorb) != 0
	case result.Outcome.Matches(core.OutcomeDodge):
		return mask&ProcHitDodge != 0
	case result.Outcome.Matches(core.OutcomeParry):
		return mask&ProcHitParry != 0
	default:
		return mask&ProcHitMiss != 0
	}
}

// Roll rolls the rule's chance: its procs per minute, from the swing speed of the event's weapon
// (the main hand's for a spell), else its chance.
func (r *ProcRule) Roll(sim *core.Simulation, spell *core.Spell, label string) bool {
	chance := r.Chance
	if r.PPM > 0 {
		aa := &spell.Unit.AutoAttacks
		weapon := aa.MH()
		if spell.ProcMask.Matches(core.ProcMaskMeleeOH) {
			weapon = aa.OH()
		}
		speed := 0.0
		if weapon != nil {
			speed = weapon.SwingSpeed
		}
		chance = r.PPM * speed / 60
	}
	return chance >= 1 || sim.RandomFloat(label) < chance
}
