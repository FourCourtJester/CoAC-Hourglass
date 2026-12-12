package primalist

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The talent entries of the Spirit Charge build.
const (
	spiritChargeEntry     = "29363"
	spiritualWarriorEntry = "6236"
	verdantChaseEntry     = "29664"
	eternallyChosenEntry  = "30020"
	ancientOfWarEntry     = "29383"
	primordialEarthEntry  = "6235"
)

// withTalents is Ekawa's in-game addon link with the talent entries in drop left out and those in
// add learned at rank 1.
func withTalents(t *testing.T, add []string, drop ...string) *proto.Player {
	t.Helper()
	b, err := os.ReadFile("../coac/testdata/ekawa_addon.link")
	if err != nil {
		t.Fatal(err)
	}
	link := strings.TrimSpace(string(b))
	m := regexp.MustCompile(`([?&]t=)([^&]*)`).FindStringSubmatchIndex(link)
	if m == nil {
		t.Fatal("the link has no talents")
	}
	var parts []string
	for _, part := range strings.Split(link[m[4]:m[5]], "_") {
		keep := true
		for _, d := range drop {
			if strings.HasPrefix(part, d+"-") {
				keep = false
			}
		}
		if keep {
			parts = append(parts, part)
		}
	}
	for _, a := range add {
		parts = append(parts, a+"-1")
	}
	link = link[:m[4]] + strings.Join(parts, "_") + link[m[5]:]
	player := ekawa(t, nil)
	webdata.Load()
	player.Coac = &proto.CoacPlayer{Link: link}
	return player
}

// built is the Grovekeeper the player makes, unsimmed.
func built(t *testing.T, player *proto.Player) *Primalist {
	t.Helper()
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	return env.Raid.Parties[0].Players[0].(*Primalist)
}

// spellID is the id a built spell's metrics carry: its rank at her level.
func spellID(s *core.Spell) int32 { return s.ActionID.SpellID }

func simPlayer(t *testing.T, player *proto.Player, iterations int32, duration float64) *proto.UnitMetrics {
	t.Helper()
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = duration
	encounter.Targets = []*proto.Target{dynamicDummy()}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	return result.RaidMetrics.Parties[0].Players[0]
}

// critRate is a spell's crits over its landed hits on the dummy.
func critRate(metrics *proto.UnitMetrics, id int32) float64 {
	var crits, landed float64
	for _, a := range metrics.Actions {
		if a.Id.GetSpellId() != id || len(a.Targets) == 0 {
			continue
		}
		tm := a.Targets[0]
		crits += float64(tm.Crits)
		landed += float64(tm.Hits + tm.Crits)
	}
	if landed == 0 {
		return 0
	}
	return crits / landed
}

// spiritChargeFirst is the default rotation with Spirit Charge on top. The server's rules have it
// below the fillers, which are always ready, so the default rotation never reaches it.
func spiritChargeFirst(g *Primalist) *proto.APLRotation {
	r := g.DefaultRotation()
	r.PriorityList = append([]*proto.APLListItem{castSpell(spellID(g.SpiritCharge))}, r.PriorityList...)
	return r
}

// A Spirit Charge build: Spirit Charge in place of Ancient of War, with Spiritual Warrior, Verdant
// Chase and Eternally Chosen, casting Spirit Charge first. Each cast of it or
// Primal Rush, past the 1.5 sec cooldown, sends 2 Lesser Spirit Charges.
func TestSpiritChargeBuild(t *testing.T) {
	const iterations = 20
	player := withTalents(t, []string{spiritChargeEntry, spiritualWarriorEntry, verdantChaseEntry, eternallyChosenEntry},
		ancientOfWarEntry, primordialEarthEntry)

	g := built(t, player)
	if g.SpiritCharge == nil || g.LesserSpiritCharge == nil {
		t.Fatal("Spirit Charge or Lesser Spirit Charge wasn't built")
	}
	if g.AncientOfWar != nil {
		t.Error("Ancient of War was built without its talent")
	}

	sims := withTalents(t, []string{spiritChargeEntry, spiritualWarriorEntry, verdantChaseEntry, eternallyChosenEntry},
		ancientOfWarEntry, primordialEarthEntry)
	sims.Rotation = spiritChargeFirst(g)
	actions := tallies(t, simPlayer(t, sims, iterations, 180), iterations)
	charge, lesser, rush := actions[spellID(g.SpiritCharge)], actions[spellID(g.LesserSpiritCharge)], actions[spellID(g.PrimalRush)]
	if charge == nil || charge.casts <= 0 || charge.damage <= 0 {
		t.Fatalf("Spirit Charge: %+v", charge)
	}
	if lesser == nil || lesser.damage <= 0 {
		t.Fatalf("Lesser Spirit Charge: %+v", lesser)
	}
	var rushes float64
	if rush != nil {
		rushes = rush.casts
	}
	// Each proc sends 2; casts within 1.5 sec of a proc send none.
	if lesser.casts > 2*(charge.casts+rushes)+0.01 || lesser.casts < charge.casts {
		t.Errorf("%.1f Lesser Spirit Charges from %.1f Spirit Charges and %.1f Primal Rushes", lesser.casts, charge.casts, rushes)
	}
	t.Logf("Spirit Charge %.1f casts %.0f damage; Primal Rush %.1f casts; Lesser %.1f casts %.0f damage",
		charge.casts, charge.damage, rushes, lesser.casts, lesser.damage)
}

// Spiritual Warrior's 25% crit chance on Spirit Charge reaches the Lesser Spirit Charges too.
func TestSpiritualWarriorCrit(t *testing.T) {
	const iterations = 40
	base := []string{spiritChargeEntry, verdantChaseEntry, eternallyChosenEntry}
	g := built(t, withTalents(t, base, ancientOfWarEntry, primordialEarthEntry))
	run := func(add ...string) *proto.UnitMetrics {
		player := withTalents(t, append(base, add...), ancientOfWarEntry, primordialEarthEntry)
		player.Rotation = spiritChargeFirst(g)
		return simPlayer(t, player, iterations, 180)
	}
	without, with := run(), run(spiritualWarriorEntry)
	for _, id := range []int32{spellID(g.SpiritCharge), spellID(g.LesserSpiritCharge)} {
		lo, hi := critRate(without, id), critRate(with, id)
		t.Logf("%d: crit %.1f%% without, %.1f%% with", id, 100*lo, 100*hi)
		if gain := hi - lo; gain < 0.15 || gain > 0.35 {
			t.Errorf("%d: Spiritual Warrior added %.1f%% crit, want about 25%%", id, 100*gain)
		}
	}
}

// Verdant Chase takes 5% of what's left of Spirit Charge's cooldown every 2.5 sec, so a rotation of
// Spirit Charge alone casts it more often.
func TestVerdantChase(t *testing.T) {
	const iterations = 5
	casts := func(add ...string) float64 {
		player := withTalents(t, append([]string{spiritChargeEntry}, add...), ancientOfWarEntry, primordialEarthEntry)
		id := spellID(built(t, player).SpiritCharge)
		player.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL,
			PriorityList: []*proto.APLListItem{castSpell(id)}}
		a := tallies(t, simPlayer(t, player, iterations, 300), iterations)[id]
		if a == nil {
			t.Fatal("Spirit Charge wasn't cast")
		}
		return a.casts
	}
	without, with := casts(), casts(verdantChaseEntry)
	t.Logf("Spirit Charge: %.1f casts without Verdant Chase, %.1f with", without, with)
	if with <= without {
		t.Errorf("Verdant Chase didn't speed up Spirit Charge: %.1f casts, %.1f without", with, without)
	}
}

// dynamicDummy is the Dynamic Training Dummy (967254) a level 60 character fights. The server's
// npc_advanced_training_dummy sets it to the player's level and gives it that level's base armor
// (creature_classlevelstats): 3750 for a warrior class creature at 60, with no armor modifier.
// The 12/5 log fits that: 10% of her swings glanced, as at an equal level. The dummy's class and
// armor modifier aren't in the server code we have, so the armor is the likely value, not a
// known one.
func dynamicDummy() *proto.Target {
	target := core.NewDefaultTarget()
	target = &proto.Target{Level: 60, Stats: append([]float64(nil), target.Stats...), MobType: target.MobType}
	target.Stats[stats.Armor] = 3750
	return target
}
