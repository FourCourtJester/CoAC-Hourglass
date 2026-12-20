package templar

import (
	"math"
	"slices"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a level 60 Templar of the spec with no gear or sim, and only the talents that give one of the
// spells: enough to read its spells.
func bare(spec int, talents ...int) *Templar {
	webdata.Load()
	data, spells := coac.SimData()
	c := &coac.Character{Class: data.Class(ClassTemplar), SpecID: spec, Level: 60}
	classTree, specTree := coac.Trees(c.Class, spec)
	for _, ti := range append(slices.Clone(classTree), specTree...) {
		for i, rank := range ti.Ranks {
			if slices.Contains(talents, rank.Spell) {
				c.Talents = append(c.Talents, coac.LearnedTalent{Talent: ti, Rank: i + 1})
			}
		}
	}
	g := &generic.Generic{}
	g.Caster = coac.NewCaster(nil, c)
	return &Templar{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{},
	}
}

// The spells' rolls at level 60 are those the server's conformance runs measured
// (apps/coa-gameplay-test/conformance/classes/templar.json in the server's source).
func TestBaseDamageIsTheServers(t *testing.T) {
	b := bare(SpecCrusader)
	for _, want := range []struct {
		name      string
		id, i     int
		low, high float64
	}{
		{"Righteous Lunge", 570233, 0, 249, 249},
		{"Righteous Lunge's weapon", 570233, 1, 155, 155},
		{"Holy Cleave", 573049, 0, 186, 186},
		{"Holy Cleave's weapon", 573049, 1, 85, 85},
		{"Chastise", 503141, 0, 338, 371},
		{"Condemn", 567539, 0, 97, 97},
		{"Vindication", 573324, 0, 519, 577},
		{"Righteous Upheaval", 572027, 0, 659, 882},
		{"Argent Blade", 807268, 0, 421, 421},
		{"Argent Blade's weapon", 807268, 1, 215, 215},
		{"Zealotry's weapon", zealotry, 1, 80, 80},
		{"Righteous Tempest", 570205, 0, 154, 154},
		{"Force of Golganneth", golgannethHit, 0, 310, 312},
		{"Reckoning", 572741, 0, 166, 214},
		{"Divine Fury", divineFury, 0, 504, 511},
	} {
		a := b.ability(want.id)
		e := a.Effect(want.i)
		lo, hi := e.Range()
		off := levelPoints(a, want.i)
		low, high := a.RollAt(e, a.Level, float64(lo))-off, a.RollAt(e, a.Level, float64(hi))-off
		if math.Abs(low-want.low) > 1 || math.Abs(high-want.high) > 1 {
			t.Errorf("%s: %.2f to %.2f, want %.2f to %.2f", want.name, low, high, want.low, want.high)
		}
	}
	hammer := b.ability(scarletHammer)
	if got := flatDamage(hammer, hammer.Effect(1)); got != 42 {
		t.Errorf("Scarlet Hammer's flat damage is %.0f, want 42 at any level", got)
	}
}

// A strike's damage is what the server's runs read for its formula, with a 2.5 sec staff of 6.56 to 10.94
// and 313 attack power, on their target. The target's armor is what Righteous Tempest's 172.4 says it is. The
// Templar's damage is cut by a fifth there, as it is in the sim.
func TestStrikesAreTheServers(t *testing.T) {
	const ap = 313.0
	b := bare(SpecCrusader)
	staff := (6.5625+10.9375)/2 + ap/14*3.3
	tempest := weaponHit(b.ability(570205), staff, 0)
	if math.Abs(tempest-236.53) > 0.1 {
		t.Errorf("Righteous Tempest is %.2f before armor, want 236.53", tempest)
	}
	kept := 172.4 / 236.53
	for _, want := range []struct {
		name string
		got  float64
		is   float64
	}{
		{"Righteous Lunge", weaponHit(b.ability(570233), staff, 0) * kept, 373},
		{"Sacred Swing", weaponHit(b.ability(572769), staff, 0) * kept, 472.6},
		{"Force of Golganneth", b.ability(golgannethHit).Value(0) + 1 + coefficients[golgannethHit].ap*ap, 389.25},
		{"a tick of Blade of Faith", 0.8 * (b.ability(803880).Value(0) + coefficients[bladeOfFaith].ap*ap), 191},
	} {
		if math.Abs(want.got-want.is) > 2 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, want.got, want.is)
		}
	}
}

// holding has the Templar hold so many of each Oath.
func (t *Templar) holding(oaths map[int]int) *Templar {
	t.oaths.stacks = func(oath int) float64 { return float64(oaths[oath]) }
	return t
}

// What the Oaths make of an Oath Breaker is what the server's runs measured, with the talents that make them
// stronger.
func TestOathsRaiseWhatTheServerHasThemRaise(t *testing.T) {
	lunge, condemned := map[int]int{oathLunge: 1}, map[int]int{oathCondemn: 1}
	both := map[int]int{oathLunge: 1, oathCondemn: 1}
	cleave, cleaves := map[int]int{oathCleave: 1}, map[int]int{oathCleave: 5}
	cleavesAndLunge := map[int]int{oathCleave: 5, oathLunge: 1}
	for _, want := range []struct {
		name    string
		spec    int
		talents []int
		spell   int
		oaths   map[int]int
		is      float64
	}{
		{"Vindication with Righteous Lunge's", SpecZealot, nil, 573324, lunge, 1.05},
		{"Vindication with Condemn's", SpecZealot, nil, 573324, condemned, 1},
		{"Chastise with Righteous Lunge's", SpecZealot, nil, 503141, lunge, 1.35},
		{"Chastise with both", SpecZealot, nil, 503141, both, 1.65},
		{"Righteous Upheaval with Righteous Lunge's", SpecZealot, nil, 572027, lunge, 1.35},
		{"Reckoning with both", SpecOathkeeper, nil, 572741, both, 1.65},
		{"Chastise with Radiant Blade 1", SpecCrusader, []int{524822}, 503141, lunge, 1.35 * 1.0593},
		{"Chastise with Radiant Blade 2", SpecCrusader, []int{525080}, 503141, lunge, 1.35 * 1.1259},
		{"Chastise with Combat Training", SpecZealot, []int{706320}, 503141, lunge, 1.35 * 1.0519},
		{"Chastise with Combat Training and Condemn's", SpecZealot, []int{706320}, 503141, condemned, 1.30 * 1.0462},
		{"Reckoning with Holy Cleave's", SpecOathkeeper, nil, 572741, cleave, 1.30},
		{"Righteous Upheaval with five of Holy Cleave's", SpecZealot, nil, 572027, cleaves, 2.50},
		{"Chastise with five of Holy Cleave's and Righteous Lunge's", SpecZealot, nil, 503141, cleavesAndLunge, 2.85},
		{"Chastise with five of Holy Cleave's and Combat Training", SpecZealot, []int{706320}, 503141, cleaves, 2.80},
		{"Holy Cleave with five of Holy Cleave's", SpecOathkeeper, nil, 573049, cleaves, 1},
	} {
		b := bare(want.spec, want.talents...).holding(want.oaths)
		if got := b.sworn(b.ability(want.spell)); math.Abs(got-want.is) > 0.002 {
			t.Errorf("%s: %.4f times the damage, want %.4f", want.name, got, want.is)
		}
	}
	tempest := bare(SpecCrusader).holding(both)
	if got := 1 + tempest.breakers(); math.Abs(got-1.6) > 1e-9 {
		t.Errorf("Righteous Tempest with both: %.2f times the damage, want 1.60", got)
	}
	tempest = bare(SpecCrusader).holding(cleaves)
	if got := 1 + tempest.breakers(); math.Abs(got-2.5) > 1e-9 {
		t.Errorf("Righteous Tempest with five of Holy Cleave's: %.2f times the damage, want 2.50", got)
	}
}

// Each kind of Oath raises Blade of Faith's ticks in its own way, and all five together by 2.71.
func TestOathsRaiseBladeOfFaith(t *testing.T) {
	const tick = 191.0
	for name, want := range map[string]struct {
		oaths map[int]int
		is    float64
	}{
		"Righteous Lunge": {map[int]int{oathLunge: 1}, 1.3}, "Condemn": {map[int]int{oathCondemn: 1}, 1.25},
		"Holy Cleave": {map[int]int{oathCleave: 1}, 1.1309}, "Retribution": {map[int]int{oathRetribution: 1}, 1.3},
		"Vindication": {map[int]int{oathVindication: 1}, 1.25}, "Righteous Lunge and Condemn": {map[int]int{oathLunge: 1, oathCondemn: 1}, 1.625},
		"all": {map[int]int{oathLunge: 1, oathCondemn: 1, oathCleave: 1, oathRetribution: 1, oathVindication: 1}, 2.7141},
	} {
		b := bare(SpecCrusader).holding(want.oaths)
		if got := (tick + b.bladePoints()) * b.bladeOaths() / tick; math.Abs(got-want.is) > 0.001 {
			t.Errorf("Oath: %s makes it %.4f, want %.4f", name, got, want.is)
		}
	}
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	for id, want := range map[int]float64{
		scourgebaneChance: 0.20, warriorOfDawn: 0.10, retribution: 0.20, lightsEcho1: 0.10, lightsEcho2: 0.20,
		condemnZealotry: 0.15, mightOfAggramar: 0.25, bladeSermon1: 0.05, bladeSermon2: 0.10, paladinTraining: 0.08,
		pulverizing: 0.15, lightkeeper: 0.15,
	} {
		if got := bare(SpecCrusader).chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
	if got := bare(SpecCrusader, 707852).chance(scourgebaneChance); math.Abs(got-0.30) > 1e-9 {
		t.Errorf("Scourgebane with Pure Focus: %g, want 0.3", got)
	}
}
