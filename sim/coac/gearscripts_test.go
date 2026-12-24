package coac_test

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

func auraUptime(id int32) float64 {
	for _, aura := range lastProcAuras {
		if core.ProtoToActionID(aura.Id).SpellID == id {
			return aura.UptimeSecondsAvg
		}
	}
	return 0
}

// Charblaze Rifle's Charred Barrel (live-2026-12-22): 8% of its auto shots' damage again as Fire, and
// shots 15% further apart, while it's up.
func TestCharredBarrel(t *testing.T) {
	webdata.Load()
	nextProcShoots = true
	defer func() { nextProcShoots = false }()
	shots := func(gear []coac.GearSpell) (map[core.ActionID]*proto.ActionMetrics, float64, int32) {
		left, metrics := playProcs(t, gear, 200)
		if len(left) != 0 {
			t.Fatalf("left out: %v", left)
		}
		for id, m := range metrics {
			if id.OtherID == proto.OtherAction_OtherActionShoot {
				damage, landed := 0.0, int32(0)
				for _, target := range m.Targets {
					damage += target.Damage
					landed += target.Hits + target.Crits
				}
				return metrics, damage, landed
			}
		}
		t.Fatal("no auto shots")
		return nil, 0, 0
	}
	_, _, plain := shots(nil)
	metrics, damage, landed := shots([]coac.GearSpell{{Source: "Charblaze Rifle", Slot: "ranged", Spell: 201121,
		Trigger: coac.ItemSpellChanceOnHit, Proc: &coac.ProcRate{Weapon: true}}})
	burnt, burns := damageBySpell(metrics)
	if burns[201122] == 0 {
		t.Fatal("no Fire damage")
	}
	share := (burnt[201122] / float64(burns[201122])) / (damage / float64(landed))
	if math.Abs(share-0.08) > 0.004 {
		t.Errorf("a burn is %.4f of a shot, want 0.08", share)
	}
	up := auraUptime(201121) / 360
	want := 1 - up + up/1.15
	if got := float64(landed) / float64(plain); up <= 0 || math.Abs(got-want) > 0.02 {
		t.Errorf("%.3f of the shots at %.3f uptime, want %.3f", got, up, want)
	}
	t.Logf("%.1f%% uptime, %d of %d shots burn", 100*up, burns[201122], landed)
}

// Ish'thel Falesh's six schools take turns, 10 of every 10.05 sec each.
func TestIshthelFalesh(t *testing.T) {
	webdata.Load()
	left, _ := playProcs(t, []coac.GearSpell{{Source: "Ish'thel Falesh", Slot: "mainHand", Spell: 201091,
		Trigger: coac.ItemSpellOnEquip}}, 200)
	if len(left) != 0 {
		t.Fatalf("left out: %v", left)
	}
	total := 0.0
	for id := int32(201092); id <= 201097; id++ {
		up := auraUptime(id)
		if math.Abs(up-60) > 2 {
			t.Errorf("%d is up %.1f sec, want about 60", id, up)
		}
		total += up
	}
	if want := 360 * 10 / 10.05; math.Abs(total-want) > 0.5 {
		t.Errorf("up %.2f sec in all, want %.2f", total, want)
	}
}

// Magical Surge takes a fifth off one direct damage cast, and comes back 15 sec after it.
func TestMagicalSurge(t *testing.T) {
	webdata.Load()
	defer func() { nextProcCast = 0 }()
	gear := []coac.GearSpell{{Source: "set 387 (6)", Spell: 954160, Trigger: coac.ItemSpellOnEquip}}
	const slow, fast = 2 * time.Second, 1600 * time.Millisecond

	nextProcCast = 10391 // Lightning Bolt
	left, _ := playProcs(t, gear, 1)
	if len(left) != 0 {
		t.Fatalf("left out: %v", left)
	}
	casts := lastProcAgent.castTimes
	// One shortened cast and the 8 or 9 it takes for the next: 17.6 to 19.6 sec.
	if len(casts) != 2 || casts[fast] < 18 || casts[fast] > 21 || casts[slow] < 150 {
		t.Errorf("casts by time: %v", casts)
	}
	t.Log(casts)

	nextProcCast = 14053 // Heal deals no damage
	playProcs(t, gear, 1)
	if casts := lastProcAgent.castTimes; casts[fast] != 0 || casts[slow] == 0 {
		t.Errorf("Heal's casts by time: %v", casts)
	}
}
