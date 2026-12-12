package ranger

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a level 60 Ranger of the spec with no talents, gear or sim: enough to read its spells.
func bare(spec int) *Ranger {
	webdata.Load()
	data, spells := coac.SimData()
	g := &generic.Generic{}
	g.Caster = coac.NewCaster(nil, &coac.Character{Class: data.Class(ClassRanger), SpecID: spec, Level: 60})
	return &Ranger{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{},
	}
}

// The spells' rolls and shares of attack power at level 60 are those the server's conformance runs
// measured (apps/coa-gameplay-test/conformance/classes/ranger.json in the server's source).
func TestBaseDamageIsTheServers(t *testing.T) {
	r := bare(SpecArchery)
	for _, want := range []struct {
		name      string
		id, i     int
		low, high float64
		share     float64
		dot       bool
	}{
		{"Quick Shot", 572732, 0, 123, 123, 0, false},
		{"Skullpiercer", 501721, 0, 314, 326, 0, false}, // Its script adds the attack power.
		{"Precision Shot", 572113, 0, 1004, 1057, 0.485, false},
		{"Hunting Shot", 547205, 0, 31, 33, 0, false},
		{"Incendiary Shot", 524870, 0, 799, 871, 0.27, false},
		{"Neurotoxin Arrow", 500071, 0, 58, 58, 0.360687, false},
		{"Snapseed", 503453, 0, 263, 305, 0.3, false},
		{"Serrated Shot", 575836, 0, 139, 139, 0.25, true},
		{"Toxic Dart", 807330, 0, 92, 92, 0.1, true},
		{"Poison Quiver", poisonArrow, 0, 35, 35, 0.03, true},
		{"Flank", 582530, 0, 139, 192, 0, false},
		{"Quills", 561186, 0, 66, 95, 0.3, false},
		{"Hookshot", 802397, 0, 450, 450, 0.4785, false},
		{"Decoy Strike", decoyStrike, 0, 852, 931, 0.55, false},
		{"Viper's Bite on a bleeding target", vipersVenom, 0, 600, 600, 0.25, false},
		{"Barbed Quills", barbedBleed, 0, 41, 43, 0.045, true},
		{"Woodland Arrow", 806448, 0, 286, 340, 0.35, false},
		{"Emerald Arrow", 806924, 0, 51, 60, 0.2, false},
		{"Enchanted Flare", enchantedFlare, 0, 221.2, 223.2, 0.2, true},
		{"Quel'dorei Poison", queldoreiPoison, 0, 148.1, 148.1, 0.15, true},
		{"Whipvine Arrow", 806342, 1, 78, 96, 0.33, false},
	} {
		a := r.ability(want.id)
		e := a.Effect(want.i)
		lo, hi := e.Range()
		low, high := a.RollAt(e, a.Level, float64(lo)), a.RollAt(e, a.Level, float64(hi))
		if math.Abs(low-want.low) > 0.5 || math.Abs(high-want.high) > 0.5 {
			t.Errorf("%s: %.2f to %.2f, want %.2f to %.2f", want.name, low, high, want.low, want.high)
		}
		if _, share := a.Coefficients(want.i, want.dot); math.Abs(share-want.share) > 1e-6 {
			t.Errorf("%s: %.4f of attack power, want %.4f", want.name, share, want.share)
		}
	}
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	r := bare(SpecArchery)
	for id, want := range map[int]float64{
		rapidStrikes: 0.25, aQuickDemise: 0.20, corrosiveTalent: 0.05, silentButDeadly: 0.08,
		beatdownTalent: 0.05, tipOfTheSpear: 0.15, markedForDeath: 1,
		falconsAid: 0.10, peckingTalent: 0.25, forestHerald: 0.20,
	} {
		if got := r.chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// Falconstrike's rank follows the character's level.
func TestFalconstrikeRank(t *testing.T) {
	r := bare(SpecFarstrider)
	if got := r.falconstrikeRank(); got != 806443 {
		t.Errorf("at level 60 it's %d, want 806443", got)
	}
	r.g.Coac.Level = 12
	if got := r.falconstrikeRank(); got != 806345 {
		t.Errorf("at level 12 it's %d, want 806345", got)
	}
}

// Hawkeye's data has its percent of the weapon before its flat damage, so the server takes it off the
// weapon alone (Spell::EffectWeaponDmg goes through the effects in order). The other shots have it after.
func TestHawkeyesPercentComesFirst(t *testing.T) {
	a := bare(SpecArchery).ability(hawkeyeArrow)
	if a.Effect(0).Type != coac.EffectWeaponPercentDamage || a.Effect(1).Type != coac.EffectNormalizedWeaponDmg {
		t.Error("Hawkeye's effects are in another order, so registerHawkeye's formula is wrong")
	}
	for _, id := range []int{572732, 570014, 573246, 582530} {
		if a := bare(SpecArchery).ability(id); a.Effect(0).Type != coac.EffectNormalizedWeaponDmg {
			t.Errorf("%s has its percent first, so its formula is wrong", a.SpellName)
		}
	}
}
