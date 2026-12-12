package generic_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Ranger's Focus is on the energy bar: 100 at most, 12 a second, and its spells cost it.
func TestFocusPacesARanger(t *testing.T) {
	const quickShot = 572732 // 40 Focus, with no cooldown and a 1 sec global cooldown.
	webdata.Load()
	_, spells := coac.SimData()
	if cost := (&coac.Ability{Spell: spells.Spell(quickShot), Level: 60}).Energy(); cost != 40 {
		t.Errorf("Quick Shot costs %.0f, want 40", cost)
	}
	archer := bare(classRanger, specArchery, nil, bow)
	if got := inSim(archer).MaxEnergy(); got != 100 {
		t.Errorf("%.0f Focus at most, want 100", got)
	}
	archer.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
		Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: quickShot}}}},
	}}}}
	result := runSim(archer)
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	shots := 0.0
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		if a.Id.GetSpellId() == quickShot {
			for _, tg := range a.Targets {
				shots += float64(tg.Casts) / 3
			}
		}
	}
	if want := (100 + 12*300.0) / 40; math.Abs(shots-want) > 2 {
		t.Errorf("%.1f Quick Shots in five minutes, want about %.0f", shots, want)
	}
}
