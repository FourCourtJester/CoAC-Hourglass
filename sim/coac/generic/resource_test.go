package generic_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
)

// A cast asks for what its cost rule does, or for the threshold it can only be cast with where its rank has no rule.
func TestResourceNeeds(t *testing.T) {
	const classStormbringer, specMaelstrom = 16, 14
	raid := core.SinglePlayerRaidProto(bare(classStormbringer, specMaelstrom, nil, 0), nil, nil, nil)
	env, _, _ := core.NewEnvironment(raid, core.MakeSingleTargetEncounter(0), false)
	resource := env.Raid.Parties[0].Players[0].(*generic.Generic).Resource
	for name, want := range map[string]struct{ spell, needs int32 }{
		"Call Lightning":            {501395, 50},
		"Discharge at level 60":     {807259, 20},
		"Discharge's first rank":    {805288, 20},
		"Shock, which asks nothing": {504634, 0},
	} {
		if got := resource.Needs(want.spell); got != want.needs {
			t.Errorf("%s asks for %d Static, want %d", name, got, want.needs)
		}
	}
}
