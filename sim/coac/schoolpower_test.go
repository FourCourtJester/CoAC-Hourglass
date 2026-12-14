package coac_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
)

// Spell power for one school is played on that school's spells, not counted as spell power: Necromancer's
// Touch (Staff of the Twisted Spirit's proc) and the Call of the Matriarch use are buffs of it, and
// Kazkaz's Ceremonial Mask always has it.
func TestSchoolPower(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	for _, c := range []struct {
		id     int
		school core.SpellSchool
		power  float64
		kind   string
	}{
		{202083, core.SpellSchoolShadow, 2, coac.ProcSchoolPower},
		{303087, core.SpellSchoolFire, 0, coac.ProcSchoolPower},
		{202019, core.SpellSchoolShadow, 0, ""},
		{202106, core.SpellSchoolHoly, 0, ""},
	} {
		sp := spells.Spell(c.id)
		school, power, ok := coac.SchoolPower(sp, 60)
		if !ok || school != c.school || power <= 0 || c.power > 0 && power != c.power {
			t.Errorf("%s (%d): %v %v %v, want %v %v", sp.SpellName, c.id, school, power, ok, c.school, c.power)
		}
		if _, ok := coac.EquipSpellStats(sp); ok {
			t.Errorf("%s (%d) counted as stats", sp.SpellName, c.id)
		}
		if kind := coac.ProcKind(sp, spells, 60); kind != c.kind {
			t.Errorf("%s (%d): kind %q, want %q", sp.SpellName, c.id, kind, c.kind)
		}
	}
	// Every school of magic is spell power.
	for _, sp := range []*coac.Spell{spells.Spell(806285)} {
		if _, _, ok := coac.SchoolPower(sp, 60); ok {
			t.Errorf("%s (%d) played as one school's", sp.SpellName, sp.ID)
		}
	}
	if rule := coac.NewProcRule(spells.Spell(202082), spells); rule.Flags != coac.ProcFlagDonePeriodic || rule.Chance != 0.15 {
		t.Errorf("Staff of the Twisted Spirit procs on %x at %v, want periodic damage at 0.15", rule.Flags, rule.Chance)
	}
}
