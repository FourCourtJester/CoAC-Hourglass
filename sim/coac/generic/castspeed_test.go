package generic_test

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
)

// A shot's cast is as much faster as the bow is (Unit::ModSpellCastTime), Auto Shot's third included, and
// spell haste does nothing for it: Precision Shot's 3.5 sec are 2.5 for an archer with Deft Hands. A melee
// spell's cast, which Crush has, isn't hasted at all.
func TestCastsAreHastedByTheirClass(t *testing.T) {
	const (
		precisionShot, crush            = 500075, 500915
		classBarbarian, specBrutality   = 12, 2
		precisionShotCast, crushCasting = 3500 * time.Millisecond, 2 * time.Second
	)
	webdata.Load()
	data, spells := coac.SimData()
	// with is the character with that spell's talent, and those besides, and the spell as the sim has it.
	with := func(class, spec, spell int, talents map[int32]int32) (*core.Character, *core.Spell) {
		for _, tl := range data.Class(class).Talents {
			if tl.Ranks[0].Spell == spell {
				talents[int32(tl.ID)] = 1
			}
		}
		char := inSim(bare(class, spec, talents, bow))
		for _, s := range char.Spellbook {
			if spells.FirstRank(int(s.ActionID.SpellID)) == spell && s.ActionID.SpellID != 0 {
				return char, s
			}
		}
		t.Fatalf("no spell %d for class %d", spell, class)
		return nil, nil
	}

	archer, shot := with(classRanger, specArchery, precisionShot, map[int32]int32{deftHands: 1})
	want := time.Duration(float64(precisionShotCast) / archer.RangedSwingSpeed())
	archer.MultiplyCastSpeed(1.5)
	if got := shot.CastTime(); got != want || got > 2600*time.Millisecond {
		t.Errorf("Precision Shot takes %v, want %v", got, want)
	}

	brute, strike := with(classBarbarian, specBrutality, crush, map[int32]int32{})
	brute.MultiplyCastSpeed(1.5)
	if got := strike.CastTime(); got != crushCasting {
		t.Errorf("Crush takes %v, want %v", got, crushCasting)
	}
}
