package generic_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// A Reaper's spells cost Runic Power, of which it has none as a fight starts and nothing but its own spells gives any.
func TestRunicPowerLimitsAReaper(t *testing.T) {
	const (
		classReaper, specHarvest = 30, 56
		murder                   = 504622 // 30 Runic Power, with no cooldown.
	)
	webdata.Load()
	_, spells := coac.SimData()
	if cost := (&coac.Ability{Spell: spells.Spell(murder), Level: 60}).RunicPower(); cost != 30 {
		t.Errorf("Murder costs %.0f Runic Power, want 30", cost)
	}
	reaper := bare(classReaper, specHarvest, nil, 0)
	unit := inSim(reaper)
	if !unit.HasRunicPowerBar() || unit.MaxRunicPower() != 100 || unit.CurrentRunicPower() != 0 {
		t.Fatalf("the Reaper has %.0f Runic Power of %.0f", unit.CurrentRunicPower(), unit.MaxRunicPower())
	}
	reaper.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
		Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: murder}}}},
	}}}}
	result := runSim(reaper)
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		if a.Id.GetSpellId() == murder {
			for _, target := range a.Targets {
				if target.Casts > 0 {
					t.Errorf("%d Murders with no Runic Power", target.Casts)
				}
			}
		}
	}
}
