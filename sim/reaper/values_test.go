package reaper

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Reaper with no gear, and only these talents.
func bare(spec int, talents ...int) *Reaper {
	p := &Reaper{Kit: classkit.Bare(ClassReaper, spec, familyReaper, talents...)}
	p.Coefficients, p.OwnChances = coefficients, true
	return p
}

// The shares of attack power and spell power are the server's own rows for the same spells, where it has some
// (spell_bonus_data).
func TestSharesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecHarvest)
	for _, want := range []struct {
		id, i  int
		ap, sp float64
	}{
		{504622, 0, 0.18, 0}, {806823, 1, 0.18, 0.625}, {572342, 0, 0.36, 0.297}, {567532, 0, 0.35, 0}, {806844, 0, 0.40, 0},
		{soulBolt, 0, 0.40, 0}, {frenzyTick, 0, 0.36, 0}, {frenzyEnd, 0, 0.45, 0}, {505326, 0, 0.20, 0}, {jailersHit, 0, 0.18, 0},
		{graveHit, 0, 0.36, 0}, {harvestHit, 0, 0.05, 0.10}, {screechHit, 0, 0.25, 0},
	} {
		a := p.Ability(want.id)
		got := coefficients[classkit.Effect{Spell: p.First(a), Index: want.i}]
		if math.Abs(got.AP-want.ap) > 1e-9 || math.Abs(got.SP-want.sp) > 1e-9 {
			t.Errorf("%s has %.3f of the attack power and %.3f of the spell power, want %.3f and %.3f", a.SpellName, got.AP, got.SP, want.ap, want.sp)
		}
		row := a.Bonus
		if row == nil {
			t.Errorf("%s has no row of the server's", a.SpellName)
			continue
		}
		if sp := math.Max(0, row.DirectBonus); math.Abs(row.APBonus-want.ap) > 1e-6 || math.Abs(sp-want.sp) > 1e-6 {
			t.Errorf("%s: the server has %.3f of the attack power and %.3f of the spell power", a.SpellName, row.APBonus, sp)
		}
	}
}

// The spells cost and give the Runic Power that the server's runs measured.
func TestRunicPower(t *testing.T) {
	webdata.Load()
	p := bare(SpecHarvest)
	for id, want := range map[int]float64{504622: 30, 500646: 40, 806823: 40, 500434: 20, 504537: 30, 503531: 30, 572382: 40, 567532: 0} {
		if got := p.Ability(id).RunicPower(); got != want {
			t.Errorf("%s costs %.0f Runic Power, want %.0f", p.Spells.Spell(id).SpellName, got, want)
		}
	}
	if low, high := p.Ability(power7).Effect(0).Range(); low != 70 || high != 130 {
		t.Errorf("Reap gives %d to %d tenths of Runic Power, want 70 to 130", low, high)
	}
}

// The procs' chances are those of their tooltips, which the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecHarvest)
	for id, want := range map[int]float64{
		crimsonDeath: 0.20, soulforged2: 0.15, soulforged1: 0.08, soulsight: 0.15, painbringer: 0.10, culling: 0.10, beyondDeath: 0.08,
		soulstorm: 0.40, extinctTalent: 0.05,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// Soul Splinter's share of the attack power is the server's row (live-2026-12-31).
func TestSoulSplinterIsTheServers(t *testing.T) {
	webdata.Load()
	row := bare(SpecHarvest).Ability(splinter).Bonus
	if got := coefficients[classkit.Effect{Spell: splinter}].AP; row == nil || math.Abs(got-row.APDotBonus) > 1e-9 {
		t.Errorf("Soul Splinter has %.3f of the attack power, and the server %+v", got, row)
	}
}

// Soul Render is the server's spell_dbc row, on the talent that the data still has as Spirit Render: its penetration is
// every Reaper's now. Once the data has the new spells, reaper.go has to stop giving the penetration itself.
func TestRendersAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecSoul)
	found := false
	for _, row := range p.Spells.Server.Overrides {
		if row["ID"] != float64(soulRender) {
			continue
		}
		found = true
		if points, _ := row["EffectBasePoints_1"].(float64); points+1 != soulRenderCrits || row["EffectAura_1"] != float64(coac.AuraModCritDamageBonus) {
			t.Errorf("Soul Render is %v", row)
		}
	}
	if !found {
		t.Error("the server has no row for Soul Render")
	}
	if got := -p.Value(soulRender, 0); got != spiritRenderPenetration {
		t.Errorf("Spirit Render gives %.0f penetration", got)
	}
	if p.Spells.Spell(570340) != nil || p.Spells.Spell(soulRender).SpellName != "Spirit Render" {
		t.Error("the data has the new spells: read them from it")
	}
}
