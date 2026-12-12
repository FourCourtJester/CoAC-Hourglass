package primalist

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The cast talents in a 180 sec fight: each is cast as its cooldown allows, Grove Guardian's grove
// ticks once as it ends, and Primal Rush keeps Running on Instinct up for 20 sec a cast.
func TestCooldowns(t *testing.T) {
	metrics, get := simAddon(t)

	// Cooldowns: Grove Guardian 60 sec (0, 60, 120), Ancient of War 150 sec (0, 150).
	if casts := get(GroveGuardianID).casts; casts != 3 {
		t.Errorf("Grove Guardian cast %.1f times, want 3", casts)
	}
	// Each grove ends 20 sec after its cast: at 20, 80 and 140 sec.
	grove := get(GroveGuardianGroveID)
	if grove.landed != 3 {
		t.Errorf("the grove ticked %.1f times, want 3", grove.landed)
	}
	// The 12/5 log's ticks were 1,224 to 1,459. The sim is short of them, by more since the tuning auras
	// take 9% off (Tuning in docs/primalist-spells.md).
	if avg := grove.damage / grove.landed; avg < 1000 || avg > 1300 {
		t.Errorf("the grove's tick averaged %.0f, want about 1,100", avg)
	}
	if casts := get(AncientOfWarID).casts; casts != 2 {
		t.Errorf("Ancient of War cast %.1f times, want 2", casts)
	}
	if casts := get(ProtectiveRoarID).casts; casts < 1 {
		t.Errorf("Protective Roar cast %.1f times, want at least 1", casts)
	}

	auras := map[int32]*proto.AuraMetrics{}
	for _, a := range metrics.Auras {
		auras[a.Id.GetSpellId()] = a
	}
	if a := auras[AncientOfWarID]; a == nil || math.Abs(a.UptimeSecondsAvg-40) > 0.5 {
		t.Errorf("Ancient of War up %v, want 40 sec", a)
	}
	rush := get(502724).casts // Primal Rush at her level.
	if rush > 0 {
		a := auras[RunningOnInstinctBuffID]
		if a == nil || a.UptimeSecondsAvg <= 0 || a.UptimeSecondsAvg > rush*20+0.5 {
			t.Errorf("Running on Instinct up %v for %.1f Primal Rushes", a, rush)
		}
	}
	t.Logf("grove %.0f avg; Ancient of War %.1f casts; Roar %.1f; Rush %.1f", grove.damage/grove.landed,
		get(AncientOfWarID).casts, get(ProtectiveRoarID).casts, rush)
}

// Ancient of War gives 20% crit and makes Hammer of Life's share 30% larger: 20% to 26%.
func TestAncientOfWar(t *testing.T) {
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(ekawaAddon(t), nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	g := env.Raid.Parties[0].Players[0].(*Primalist)
	if g.AncientOfWar == nil {
		t.Fatal("no Ancient of War")
	}
	if math.Abs(0.2*g.ancientOfWarHammer-0.26) > 1e-9 {
		t.Errorf("Hammer of Life's share in Ancient of War is %.3f, want 0.26", 0.2*g.ancientOfWarHammer)
	}
}
