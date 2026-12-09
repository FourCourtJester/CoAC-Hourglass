package coac

import (
	"slices"
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Masterwork's item stats: the keys of STAT_LABELS in src/data/schema.ts (Masterwork 32717a6).
var masterworkItemStats = []string{
	"mana", "health", "agility", "strength", "intellect", "spirit", "stamina", "defenseRating",
	"dodgeRating", "parryRating", "blockRating", "hitMeleeRating", "hitRangedRating", "hitSpellRating",
	"critMeleeRating", "critRangedRating", "critSpellRating", "hitTakenMeleeRating", "hitTakenRangedRating",
	"hitTakenSpellRating", "critTakenMeleeRating", "critTakenRangedRating", "critTakenSpellRating",
	"hasteMeleeRating", "hasteRangedRating", "hasteSpellRating", "hitRating", "critRating", "hitTakenRating",
	"critTakenRating", "resilienceRating", "hasteRating", "expertiseRating", "attackPower",
	"rangedAttackPower", "feralAttackPower", "spellHealing", "spellDamage", "manaRegen",
	"armorPenetrationRating", "spellPower", "healthRegen", "spellPenetration", "blockValue", "pvePower",
	"pvpPower",
}

func TestEveryItemStatIsKnown(t *testing.T) {
	want := slices.Clone(masterworkItemStats)
	slices.Sort(want)
	if got := KnownItemStats(); !slices.Equal(got, want) {
		t.Errorf("known item stats:\n got %v\nwant %v", got, want)
	}
}

func TestItemStats(t *testing.T) {
	// Cenarion Infantry Helmet, Primal Ekawa's head.
	got, err := ItemStats(map[string]float64{"strength": 17, "stamina": 17, "critRating": 19, "expertiseRating": 10, "pvePower": 38}, 557, nil)
	if err != nil {
		t.Fatal(err)
	}
	var want stats.Stats
	want[stats.Strength], want[stats.Stamina], want[stats.Expertise], want[stats.PvePower], want[stats.Armor] = 17, 17, 10, 38, 557
	// Crit rating counts for melee and spells both.
	want[stats.MeleeCrit], want[stats.SpellCrit] = 19, 19
	if got != want {
		t.Errorf("got %v\nwant %v", got, want)
	}

	got, err = ItemStats(map[string]float64{"attackPower": 44, "hitMeleeRating": 3, "pvpPower": 9, "spellHealing": 20}, 0,
		map[string]float64{"fire": 10, "holy": 5})
	if err != nil {
		t.Fatal(err)
	}
	want = stats.Stats{}
	want[stats.AttackPower], want[stats.RangedAttackPower], want[stats.MeleeHit], want[stats.FireResistance] = 44, 44, 3, 10
	if got != want {
		t.Errorf("got %v\nwant %v", got, want)
	}

	if _, err := ItemStats(map[string]float64{"weaponSkill": 5}, 0, nil); err == nil {
		t.Errorf("an unknown item stat should be an error")
	}
}

func TestWeightLines(t *testing.T) {
	var codes []string
	for _, w := range WeightLines {
		codes = append(codes, w.Code)
		for _, k := range w.ItemStats {
			if !slices.Contains(masterworkItemStats, k) {
				t.Errorf("%s scores %s, which isn't an item stat", w.Stat, k)
			}
		}
		if w.Measure != "" && !slices.Contains(w.ItemStats, w.Measure) {
			t.Errorf("%s is measured by %s, which it doesn't score", w.Stat, w.Measure)
		}
	}
	// Masterwork's WEIGHT_CODES, in order (docs/masterwork-import.md).
	want := []string{"str", "agi", "sta", "int", "spi", "dps", "mhd", "ohd", "rgd", "ap", "rap", "exp", "arp", "sp", "spp", "hit", "crit", "has",
		"pve", "pvp", "res", "hp", "mp", "arm", "hpr", "mpr", "def", "dod", "par", "blk", "bv", "rho", "rfi", "rna", "rfr",
		"rsh", "rar"}
	if !slices.Equal(codes, want) {
		t.Errorf("codes:\n got %v\nwant %v", codes, want)
	}

	line := func(stat string) WeightLine {
		for _, w := range WeightLines {
			if w.Stat == stat {
				return w
			}
		}
		t.Fatalf("no line %s", stat)
		return WeightLine{}
	}
	// A point of hit rating: melee and spell hit.
	delta, measured := line("hit").Delta()
	if !measured || delta[stats.MeleeHit] != 1 || delta[stats.SpellHit] != 1 {
		t.Errorf("hit: %v", delta)
	}
	if delta, measured := line("pvePower").Delta(); !measured || delta[stats.PvePower] != 1 {
		t.Errorf("pve: %v", delta)
	}
	if delta, measured := line("natureResistance").Delta(); !measured || delta[stats.NatureResistance] != 1 {
		t.Errorf("nature resistance: %v", delta)
	}
	// What the sim can't measure: PvP Power, healing per 5, holy resistance, and weaponDps, one weight
	// for any weapon, which the sim measures per slot.
	for _, stat := range []string{"pvpPower", "healthRegen", "holyResistance", "weaponDps"} {
		if _, measured := line(stat).Delta(); measured {
			t.Errorf("%s shouldn't be measured by a stat", stat)
		}
		if _, ok := line(stat).WeaponSlot(); ok {
			t.Errorf("%s shouldn't be measured by a weapon slot", stat)
		}
	}
	// Each weapon slot's weight is measured by that slot's bonus DPS, and by no stat.
	for stat, want := range map[string]proto.PseudoStat{
		"mainHandDps": proto.PseudoStat_PseudoStatMainHandDps,
		"offHandDps":  proto.PseudoStat_PseudoStatOffHandDps,
		"rangedDps":   proto.PseudoStat_PseudoStatRangedDps,
	} {
		if slot, ok := line(stat).WeaponSlot(); !ok || slot != want {
			t.Errorf("%s: slot %v, %v", stat, slot, ok)
		}
		if _, measured := line(stat).Delta(); measured {
			t.Errorf("%s shouldn't be measured by a stat", stat)
		}
		if !slices.Contains(DamageWeights(), stat) {
			t.Errorf("%s isn't among the damage weights", stat)
		}
	}
}
