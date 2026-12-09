package grovekeeper

import (
	"os"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Ekawa's 12/6 addon export, which has Douse and Neptulon's Wrath, read against the web sim's data:
// her saved sheet's fixtures don't have those talents' spells.
func ekawaAddon(t *testing.T) *proto.Player {
	t.Helper()
	b, err := os.ReadFile("../../coac/testdata/ekawa_addon.link")
	if err != nil {
		t.Fatal(err)
	}
	player := ekawa(t, nil)
	webdata.Load()
	player.Coac = &proto.CoacPlayer{Link: strings.TrimSpace(string(b))}
	return player
}

// The default rotation casts Neptulon's Wrath as its cooldown and Exhaustion allow: at 0, 60 and
// 120 sec of a 180 sec fight. Its hits come only while it's up, and Douse hits with the Seismic
// spells.
func TestNeptulonsWrathAndDouse(t *testing.T) {
	_, get := simAddon(t)

	if casts := get(NeptulonsWrathID).casts; casts != 3 {
		t.Errorf("Neptulon's Wrath cast %.1f times, want 3", casts)
	}
	wrath := get(NeptulonsWrathHitID)
	if wrath.landed <= 0 {
		t.Fatal("Neptulon's Wrath never hit")
	}
	// The buff is up for 45 of the 180 sec, so it hits on about a quarter of the direct hits.
	var direct float64
	for _, id := range []int32{0, 520566, 504240, 503264, 572878, 803138, 582532, 502724, 681536} {
		direct += get(id).landed
	}
	if share := wrath.landed / direct; share < 0.15 || share > 0.35 {
		t.Errorf("Neptulon's Wrath hit %.0f times, %.0f%% of %.0f direct hits", wrath.landed, share*100, direct)
	}

	// Douse strikes on every Seismic hit, Seismic Crash's ticks included (which count as hits), and
	// rolls its own spell hit, so it lands a little less often than they do.
	douse := get(DouseDamageID)
	if seismic := get(503264).landed + get(572878).landed + get(582532).landed; douse.landed > seismic || douse.landed < 0.85*seismic {
		t.Errorf("Douse hit %.1f times for %.1f Seismic hits", douse.landed, seismic)
	}
	t.Logf("Wrath %.1f hits, %.0f avg; Douse %.1f hits, %.0f avg", wrath.landed, wrath.damage/wrath.landed,
		douse.landed, douse.damage/douse.landed)
}

// simAddon runs ekawaAddon's default rotation for 20 fights of 180 sec against the Dynamic Training
// Dummy, and gives her metrics and each spell's tally a fight.
func simAddon(t *testing.T) (*proto.UnitMetrics, func(id int32) tally) {
	t.Helper()
	const iterations = 20
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 180
	encounter.Targets = []*proto.Target{dynamicDummy()}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(ekawaAddon(t), nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	metrics := result.RaidMetrics.Parties[0].Players[0]
	actions := tallies(t, metrics, iterations)
	return metrics, func(id int32) tally {
		if a := actions[id]; a != nil {
			return *a
		}
		return tally{}
	}
}
