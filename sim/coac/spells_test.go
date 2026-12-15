package coac

import (
	"os"
	"slices"
	"testing"
)

func loadGrovekeeperSpells(t *testing.T) *SpellData {
	t.Helper()
	// The Primalist's class spells and ranks, the class and Grovekeeper talent spells, what they
	// trigger and the server's rows for them, from Masterwork's public/data/spells.json
	// (dataVersion 536e394838315141, Masterwork 844d468), cut by tools/coac_fixtures.py.
	f, err := os.Open("testdata/grovekeeper_spells.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	spells, err := LoadSpells(f)
	if err != nil {
		t.Fatal(err)
	}
	return spells
}

func TestSpellsGoWithTheData(t *testing.T) {
	if spells, data := loadGrovekeeperSpells(t), loadPrimalist(t); spells.DataVersion != data.DataVersion {
		t.Errorf("spells %s, data %s", spells.DataVersion, data.DataVersion)
	}
}

func TestEveryGrovekeeperTalentHasItsSpell(t *testing.T) {
	spells, data := loadGrovekeeperSpells(t), loadPrimalist(t)
	for _, talent := range data.Class(31).Talents {
		if talent.Spec != 0 && talent.Spec != 58 {
			continue
		}
		for _, rank := range talent.Ranks {
			if spells.Spell(rank.Spell) == nil {
				t.Errorf("%s: no spell %d", talent.Name, rank.Spell)
			}
		}
	}
}

func TestHammerOfLife(t *testing.T) {
	spells := loadGrovekeeperSpells(t)
	hammer := spells.Spell(803973)
	if hammer == nil || hammer.SpellName != "Hammer of Life" {
		t.Fatalf("got %v", hammer)
	}
	effects := hammer.Effects()
	// 20% of melee damage done heals allies (806073), 30% damages enemies (807651).
	heal, damage := effects[0], effects[2]
	if heal.Aura != AuraAscensionProcPercentEvent || heal.Value() != 20 || heal.Trigger != 806073 {
		t.Errorf("heal: %+v", heal)
	}
	if damage.Aura != AuraAscensionProcPercentEvent || damage.Value() != 30 || damage.Trigger != 807651 {
		t.Errorf("damage: %+v", damage)
	}
	if proc := spells.Proc(803973); proc == nil || proc.ProcFlags != ProcFlagDoneMeleeAutoAttack|ProcFlagDoneSpellMeleeDmgClass {
		t.Errorf("proc: %+v", proc)
	}
	if got := spells.Scripts(803973); !slices.Equal(got, []string{"aura_ascension_hammer_of_life"}) {
		t.Errorf("scripts: %v", got)
	}
	if EffectNames[heal.Type] != "APPLY_AURA" || AuraNames[heal.Aura] != "ASCENSION_PROC_PERCENT_EVENT" {
		t.Errorf("names: %s %s", EffectNames[heal.Type], AuraNames[heal.Aura])
	}
}

func TestSeismicWave(t *testing.T) {
	spells := loadGrovekeeperSpells(t)
	wave := spells.Spell(805462)
	effects := wave.Effects()
	if lo, hi := effects[0].Range(); effects[0].Type != EffectHeal || lo != 67 || hi != 72 {
		t.Errorf("heal: %+v", effects[0])
	}
	if lo, hi := effects[1].Range(); effects[1].Type != EffectSchoolDamage || lo != 47 || hi != 50 {
		t.Errorf("damage: %+v", effects[1])
	}
	if b := spells.Bonus(805462); b == nil || b.DirectBonus != 0.3 || b.APBonus != 0.28 {
		t.Errorf("bonus: %+v", b)
	}
	// Its rank chain, from spell_ranks: rank 7 at level 58. The higher ranks themselves aren't in
	// the export yet (docs/spell-export.md).
	chain := spells.Chain(805462)
	if len(chain) != 7 || chain[0] != 805462 || chain[6] != 572878 || spells.FirstRank(572878) != 805462 {
		t.Errorf("chain: %v", chain)
	}
	// The script is on every rank: a negative ID in spell_script_names.
	if got := spells.Scripts(572878); !slices.Equal(got, []string{"spell_ascension_seismic_wave"}) {
		t.Errorf("scripts of rank 7: %v", got)
	}
	// Earthmother's Warden takes 2 sec off Seismic abilities' cooldowns.
	warden := spells.Spell(707514).Effects()[0]
	if warden.Misc != SpellModCooldown || warden.Value() != -2000 || !wave.Affects(37, warden.ClassMask) {
		t.Errorf("warden: %+v", warden)
	}
	if spells.Spell(500696).Affects(37, warden.ClassMask) {
		t.Errorf("Primal Rush isn't a Seismic ability")
	}
}

func TestProcsAndAuras(t *testing.T) {
	spells := loadGrovekeeperSpells(t)
	// Nature's Fury: 20% of auto attacks.
	if p := spells.Proc(300742); p == nil || p.Chance != 20 || p.ProcFlags != ProcFlagDoneMeleeAutoAttack {
		t.Errorf("Nature's Fury: %+v", p)
	}
	// Earth's Rage: 3% melee haste for 8 sec.
	rage := spells.Spell(806068)
	if rage.DurationMs() != 8000 || rage.Effects()[1].Aura != AuraModMeleeHaste || rage.Effects()[1].Value() != 3 {
		t.Errorf("Earth's Rage: %+v", rage.Effects())
	}
	// Keen Senses: 3% crit, spell haste and melee haste.
	var auras []int
	for _, e := range spells.Spell(806533).Effects() {
		if e.Value() != 3 {
			t.Errorf("Keen Senses: %+v", e)
		}
		auras = append(auras, e.Aura)
	}
	if !slices.Equal(auras, []int{AuraModCritPct, AuraHasteSpells, AuraModMeleeRangedHaste}) {
		t.Errorf("Keen Senses auras: %v", auras)
	}
	// Grove Guardian's damage: every 5 sec, 45% of attack power over the ticks.
	grove := spells.Spell(504824).Effects()[0]
	if grove.Aura != AuraPeriodicDamage || grove.Amplitude != 5000 || spells.Bonus(504824).APDotBonus != 0.45 {
		t.Errorf("Grove Guardian: %+v", grove)
	}
	if spells.Proc(999999999) != nil || spells.Bonus(999999999) != nil || len(spells.Scripts(999999999)) != 0 {
		t.Errorf("an unknown spell has no rows")
	}
}

// Hand of a God cuts Seismic Wave's cost as well as Hand of the Earthmother's: the server follows its
// DBC mask since live-2026-12-15 (Primalist ADR 0024).
func TestHandOfAGodCutsSeismicWave(t *testing.T) {
	spells := loadGrovekeeperSpells(t)
	god := spells.Spell(561208)
	if god == nil {
		t.Fatal("no Hand of a God")
	}
	mask := god.Effects()[0].ClassMask
	if hand := spells.Named("Hand of the Earthmother"); len(hand) == 0 || !spells.Spell(hand[0]).Affects(god.SpellFamilyName, mask) {
		t.Errorf("Hand of a God misses Hand of the Earthmother: %v %v", hand, mask)
	}
	if !spells.Spell(805462).Affects(god.SpellFamilyName, mask) {
		t.Errorf("Hand of a God misses Seismic Wave: %v", mask)
	}
}

func TestEarthmothersPrecisionCoversPhysical(t *testing.T) {
	spells := loadGrovekeeperSpells(t)
	debuff := spells.Spell(555724)
	if debuff == nil {
		t.Skip("no Earthmother's Precision in the fixture")
	}
	if m := debuff.Effects()[0].Misc; m&1 == 0 {
		t.Errorf("Earthmother's Precision misses Physical: school mask %d", m)
	}
}
