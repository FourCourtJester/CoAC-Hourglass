package coac

import (
	"slices"
	"testing"
)

func TestApplySpellMod(t *testing.T) {
	ms := SpellMods{
		{Op: SpellModDamage, Pct: true, Value: 30},
		{Op: SpellModDamage, Pct: true, Value: 10},
		{Op: SpellModDamage, Value: 5},
		{Op: SpellModCooldown, Pct: true, Value: -20},
		{Op: SpellModCooldown, Pct: true, Value: -10},
		{Op: SpellModCooldown, Value: -2000},
		{Op: SpellModCastingTime, Pct: true, Value: -50},
		{Op: SpellModCastingTime, Value: -500},
		{Op: SpellModCriticalChance, Pct: true, Value: 5},
		{Op: SpellModCriticalChance, Value: 2},
	}
	for _, c := range []struct {
		op         int
		base, want float64
	}{
		{SpellModDamage, 100, 100*1.3*1.1 + 5},      // damage percents multiply
		{SpellModCooldown, 10000, 10000*0.7 - 2000}, // the rest add
		{SpellModCooldown, 0, -2000},                // percents leave a base of 0 alone
		{SpellModCastingTime, 2000, 750},            // cast time: flat first
		{SpellModCastingTime, 400, 0},
		{SpellModCriticalChance, 0, 7}, // a percent crit modifier adds points
		{SpellModRange, 30, 30},
	} {
		if got := ms.Apply(c.op, c.base); !near(got, c.want) {
			t.Errorf("op %d on %v: %v, want %v", c.op, c.base, got, c.want)
		}
	}
}

// Ekawa's talents change her abilities by their modifier auras.
func TestEkawaSpellMods(t *testing.T) {
	data, spells := ekawaData(t)
	spells.Merge(loadGrovekeeperSpells(t))
	c, err := data.Character(ParseLink(ekawa), spells)
	if err != nil {
		t.Fatal(err)
	}
	if c.Level != 60 || len(c.Talents) == 0 {
		t.Fatalf("level %d, %d talents", c.Level, len(c.Talents))
	}
	mods, unknown := spells.SpellMods(c.TalentSpells(), c.Level)
	for _, m := range mods {
		t.Logf("%d %s op %d pct %v %v mask %x", m.Spell, spells.Spell(m.Spell).SpellName, m.Op, m.Pct, m.Value, m.Mask)
	}
	for _, m := range unknown {
		t.Logf("no class mask: %d %s op %d pct %v %v", m.Spell, spells.Spell(m.Spell).SpellName, m.Op, m.Pct, m.Value)
	}
	ms := SpellMods(mods)

	for _, x := range []struct {
		name  string
		spell int
		op    int
		base  float64
		want  float64
	}{
		{"Wildclaw: Verdant Warrior", 520566, SpellModDamage, 100, 130},
		{"Wildclaw's off hand: Verdant Warrior", 504240, SpellModDamage, 100, 130},
		{"Seismic Crash: Crashing Out", 503264, SpellModDot, 100, 130},
		{"Seismic Crash: Earthmother's Warden", 503264, SpellModCooldown, 8000, 6000},
		{"Seismic Spike: Earthmother's Warden", 582532, SpellModCooldown, 8000, 6000},
		{"Seismic Wave: Earthmother's Warden", 572878, SpellModCooldown, 8000, 6000},
		{"Primal Rush: Tectonic Flow", 502724, SpellModCooldown, 25000, 20000},
		{"Therazane's Rage: Therazane's Gift, Rage", 503736, SpellModEffect1, 200, 250},
		{"Therazane's Rage: Therazane's Gift, mana", 503736, SpellModEffect3, 10, 15},
		{"Geode Barrage: nothing", 502776, SpellModDamage, 100, 100},
		{"Stoneshard: nothing", 681536, SpellModDamage, 100, 100},
	} {
		s := spells.Spell(x.spell)
		if s == nil {
			t.Errorf("%s: no spell %d", x.name, x.spell)
			continue
		}
		if got := ms.For(s).Apply(x.op, x.base); !near(got, x.want) {
			t.Errorf("%s: %v, want %v", x.name, got, x.want)
		}
	}
}

// A modifier with no class mask changes the spells its SpellAffect.dbc rows name: a spell, or, for
// a negative row, every rank of the chain starting at that spell.
func TestSpellAffects(t *testing.T) {
	d := &SpellData{
		SpellAffects: []SpellAffect{{Modifier: 1, Affected: 10}, {Modifier: 1, Affected: -20}, {Modifier: 1, Affected: -40}},
		Server: SpellServerTables{Ranks: []RankRow{
			{FirstSpellID: 20, SpellID: 20, Rank: 1}, {FirstSpellID: 20, SpellID: 21, Rank: 2},
		}},
	}
	d.index()
	if got, want := d.affectedBy(1), []int{10, 20, 21, 40}; !slices.Equal(got, want) {
		t.Errorf("affected %v, want %v", got, want)
	}
	if d.affectedBy(2) != nil {
		t.Errorf("a modifier with no rows affects %v", d.affectedBy(2))
	}
	ms := SpellMods{{Spell: 1, Op: SpellModDamage, Pct: true, Value: 10, Affected: d.affectedBy(1)}}
	for id, want := range map[int]bool{10: true, 21: true, 40: true, 11: false} {
		if got := len(ms.For(&Spell{ID: id})) == 1; got != want {
			t.Errorf("spell %d affected: %v, want %v", id, got, want)
		}
	}
}

// Modifiers of a coefficient work in percent of the stat: a flat one adds points, a percent one scales it
// (Unit::ApplyAscensionCoefficientMods).
func TestCoefficientMods(t *testing.T) {
	ability := func(sp, ap float64, mods ...SpellMod) *Ability {
		return &Ability{
			Spell: &Spell{DmgClass: DmgClassMagic}, Bonus: &BonusRow{DirectBonus: sp, DotBonus: sp, APBonus: ap, APDotBonus: ap},
			Mods: mods,
		}
	}
	for _, c := range []struct {
		name           string
		a              *Ability
		periodic       bool
		wantSP, wantAP float64
	}{
		{"none", ability(0.5, 0.2), false, 0.5, 0.2},
		{"points of spell power", ability(0.5, 0.2, SpellMod{Op: SpellModBonusMultiplier, Value: 10}), false, 0.6, 0.2},
		{"no points for a spell without any", ability(0, 0.2, SpellMod{Op: SpellModBonusMultiplier, Value: 10}), false, 0, 0.2},
		{"a share of spell power", ability(0.5, 0.2, SpellMod{Op: SpellModSpCoefficient, Pct: true, Value: 20}), false, 0.6, 0.2},
		{"points of attack power", ability(0.5, 0.3, SpellMod{Op: SpellModApCoefficient, Value: 25}), false, 0.5, 0.55},
		{"a share of attack power", ability(0.5, 0.2, SpellMod{Op: SpellModApCoefficient2, Pct: true, Value: 50}), false, 0.5, 0.3},
		{"direct ones leave ticks alone", ability(0.5, 0.2, SpellMod{Op: SpellModApCoefficient, Value: 25}), true, 0.5, 0.2},
		{"ticks of attack power", ability(0.5, 0.2, SpellMod{Op: SpellModApDotCoefficient2, Pct: true, Value: 50}), true, 0.5, 0.3},
		{"ticks of spell power", ability(0.5, 0.2, SpellMod{Op: SpellModSpDotCoefficient, Pct: true, Value: 20}), true, 0.6, 0.2},
	} {
		if sp, ap := c.a.Coefficients(0, c.periodic); !near(sp, c.wantSP) || !near(ap, c.wantAP) {
			t.Errorf("%s: %.3f of spell power and %.3f of attack power, want %.3f and %.3f", c.name, sp, ap, c.wantSP, c.wantAP)
		}
	}
}
