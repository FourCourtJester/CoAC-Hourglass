package runemaster

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Runemaster with no gear, and only these talents.
func bare(spec int, talents ...int) *Runemaster {
	p := &Runemaster{Kit: classkit.Bare(ClassRunemaster, spec, familyRunemaster, talents...)}
	p.Coefficients = p.coefficients()
	p.OwnChances = true
	return p
}

func near(got, want float64) bool { return math.Abs(got-want) < 1e-6 }

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecGlyphic)
	for id, want := range map[int]float64{
		fireRune: 0.30, iceRune: 0.40, arcaneRune: 0.40, earthRune: 0.15, airRune: 0.15,
		decoder: 0.20, powerGlyphs: 0.10, runeslinger: 0.05, coldElements: 0.20, oblivionTalent: 0.20,
		overwhelming: 0.35, mastery: 0.33, leystone: 0.15, skyAndStone: 0.10, steamConjurer: 0.05,
		primordialEchoes: 0.40, spellfireChance: 0.20,
	} {
		if got := p.Chance(id); !near(got, want) {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// Talents change the shares of the character's powers: in points for the flat ones, as a percent for the others.
func TestTalentsShares(t *testing.T) {
	webdata.Load()
	for _, want := range []struct {
		name           string
		spec, spell, i int
		periodic       bool
		talents        []int
		sp, ap         float64
	}{
		{"Runeblade", SpecRiftblade, runeblade, 0, false, nil, 0.30, 0.30},
		{"Runeblade with Elemental Acuity", SpecRiftblade, runeblade, 0, false, []int{706671}, 0.30, 0.55},
		{"Elemental Burst with Advanced Magi", SpecGlyphic, elemental, 0, false, []int{804557}, 0.6875, 0.05},
		{"Primordial Blast with Mark of Strength", SpecEngravement, primordial, 0, false, []int{560050}, 0.858, 0.22},
		{"Frigid Blast with Frigid Elements", SpecGlyphic, frigidBlast, 0, false, []int{frigidElements}, 0.975, 0},
		{"Arcane Glyph with Unleashed Power", SpecGlyphic, arcaneUnleash, 0, false, []int{unleashedPower}, 0.28, 0},
		{"Flame Glyph's ticks with Unleashed Power", SpecGlyphic, flameUnleash, 1, true, []int{unleashedPower}, 0.20, 0},
	} {
		sp, ap := bare(want.spec, want.talents...).Ability(want.spell).Coefficients(want.i, want.periodic)
		if !near(sp, want.sp) || !near(ap, want.ap) {
			t.Errorf("%s: %.4f of spell power and %.4f of attack power, want %.4f and %.4f", want.name, sp, ap, want.sp, want.ap)
		}
	}

	plain, forbid := bare(SpecEngravement).coefficients(), bare(SpecEngravement, forbidden).coefficients()
	for _, id := range []int{firebrand, iceHit, earthHit, arcaneHit} {
		e := classkit.Effect{Spell: id}
		if more := forbid[e].SP / plain[e].SP; !near(more, 1.2) {
			t.Errorf("Forbidden Engraving raises the spell power of %d by %.3f, want 1.2", id, more)
		}
		if more := forbid[e].AP / plain[e].AP; !near(more, 1.2) {
			t.Errorf("Forbidden Engraving raises the attack power of %d by %.3f, want 1.2", id, more)
		}
	}
	if got := bare(SpecGlyphic, unleashedPower).coefficients()[classkit.Effect{Spell: frostUnleash}].SP; !near(got, 0.10) {
		t.Errorf("Frost Glyph has %.2f of spell power with Unleashed Power, want 0.10", got)
	}
}

// The server's runs measured these hits on its test character, whose damage talents and target raise by 10.85%: the
// Glyphs with no spell power, and Weapon Engraving: Ice with 20,000 and some attack power.
func TestMeasuredHits(t *testing.T) {
	webdata.Load()
	const raised = 1.1087
	p := bare(SpecGlyphic)
	for _, want := range []struct {
		name string
		got  float64
		want float64
	}{
		{"Frost Glyph", p.Value(frostUnleash, 0) * levelShare, 478.5},
		{"Flame Glyph", p.Value(flameUnleash, 0) * levelShare, 273},
		{"Arcane Glyph", p.Value(arcaneUnleash, 0) * levelShare, 301.5},
		{"a Chapter", p.Value(flameScript, 0), 359.25},
		{"a tick of Manuscription", p.Value(manuscribed, 0) + 0.38*20000, 8795.75},
	} {
		if got := want.got * raised; math.Abs(got-want.want) > want.want*0.005 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, got, want.want)
		}
	}
}
