package primalist

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// ekawa is Primal Ekawa as a sim player, with the rotation given.
func ekawa(t *testing.T, rotation *proto.APLRotation) *proto.Player {
	t.Helper()
	imported, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	return &proto.Player{
		Name:     "Primal Ekawa",
		Race:     proto.Race_RaceDraenei,
		Class:    proto.Class_ClassPrimalist,
		Spec:     &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{}}},
		Coac:     imported.Player,
		Rotation: rotation,
	}
}

// Ekawa's spells have the level 60 ranks' costs, cast times, cooldowns and ticks, with her talents'
// modifiers.
func TestEkawaAbilities(t *testing.T) {
	player := ekawa(t, nil)
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	g := env.Raid.Parties[0].Players[0].(*Primalist)

	all := map[string]*core.Spell{
		"Geode Barrage": g.GeodeBarrage, "Seismic Crash": g.SeismicCrash, "Seismic Spike": g.SeismicSpike,
		"Stoneshard": g.Stoneshard, "Wildclaw": g.Wildclaw, "Earthquake": g.Earthquake,
		"Therazane's Rage": g.TherazanesRage, "Seismic Wave": g.SeismicWave, "Primal Rush": g.PrimalRush,
	}
	for name, s := range all {
		if s == nil {
			t.Fatalf("%s isn't registered", name)
		}
	}
	if g.WildclawOffhand == nil || g.Aftershock == nil {
		t.Fatal("Ekawa dual wields and has Grove Training")
	}

	// The class's GCDs are 1.25 sec, which haste leaves alone; Therazane's Rage is off the GCD.
	for name, s := range all {
		want := 1250 * time.Millisecond
		if s == g.TherazanesRage {
			want = 0
		}
		if s.DefaultCast.GCD != want {
			t.Errorf("%s: GCD %v, want %v", name, s.DefaultCast.GCD, want)
		}
	}

	// 30, 40, 25 and 40, less Environmentalist's 5% in tenths of Rage. Hand of a God cuts Seismic Wave's
	// too since live-2026-12-15, as it did before live-2026-12-08 (33 in game with the talent).
	rage := map[*core.Spell]float64{g.Wildclaw: 28.5, g.Stoneshard: 38, g.Earthquake: 23.7, g.SeismicWave: 33.2}
	for s, want := range rage {
		if s.DefaultCast.Cost != want {
			t.Errorf("%v: %v Rage, want %v", s.ActionID, s.DefaultCast.Cost, want)
		}
	}
	casts := map[*core.Spell]time.Duration{
		g.Stoneshard: 2 * time.Second, g.Earthquake: 2 * time.Second, g.GeodeBarrage: 2500 * time.Millisecond,
		g.Wildclaw: 0, g.SeismicCrash: 0,
	}
	for s, want := range casts {
		if s.DefaultCast.CastTime != want {
			t.Errorf("%v: cast %v, want %v", s.ActionID, s.DefaultCast.CastTime, want)
		}
	}

	// Seismic Crash, Spike and Wave share a 6 sec category cooldown. Earth's Guidance shortens
	// Crash's and Spike's but not Wave's, so Wave has a timer of its own that each cast keeps in step.
	shared := g.SeismicCrash.SharedCD
	if shared.Timer == nil || shared.Duration != 6*time.Second {
		t.Errorf("Seismic Crash's category cooldown: %+v", shared)
	}
	if g.SeismicSpike.SharedCD.Timer != shared.Timer || g.SeismicSpike.SharedCD.Duration != shared.Duration {
		t.Errorf("Seismic Spike doesn't share Seismic Crash's cooldown")
	}
	if wave := g.SeismicWave.SharedCD; wave.Duration != shared.Duration || wave.Timer == nil ||
		(wave.Timer == shared.Timer) == g.Coac.Learned(EarthsGuidanceID) {
		t.Errorf("Seismic Wave's cooldown %+v", wave)
	}
	// Primal Rush's 20 sec is its category's (613), which it has alone.
	if g.PrimalRush.SharedCD.Duration != 20*time.Second || g.PrimalRush.SharedCD.Timer == shared.Timer {
		t.Errorf("Primal Rush's cooldown %+v", g.PrimalRush.SharedCD)
	}

	// Ticks: one at once, the rest on the period.
	for _, c := range []struct {
		name   string
		dot    *core.Dot
		ticks  int32
		period time.Duration
	}{
		{"Geode Barrage", g.GeodeBarrage.Dot(g.CurrentTarget), 2, 500 * time.Millisecond},
		{"Seismic Crash", g.SeismicCrash.Dot(g.CurrentTarget), 4, 250 * time.Millisecond},
		{"Earthquake", g.Earthquake.AOEDot(), 3, 3 * time.Second},
	} {
		if c.dot.NumberOfTicks != c.ticks || c.dot.TickLength != c.period {
			t.Errorf("%s: %d ticks of %v, want %d of %v", c.name, c.dot.NumberOfTicks, c.dot.TickLength, c.ticks, c.period)
		}
	}
	if d := g.TherazanesRageAura.Duration; d != 10*time.Second {
		t.Errorf("Therazane's Rage lasts %v", d)
	}
}

func castSpell(id int32) *proto.APLListItem {
	return &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{
		CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}},
	}}}
}

// runRotation sims Ekawa on a training dummy, casting the spells (by the ids the APL names them)
// in priority order.
func runRotation(t *testing.T, iterations int32, duration float64, ids ...int32) *proto.UnitMetrics {
	t.Helper()
	rotation := &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	for _, id := range ids {
		rotation.PriorityList = append(rotation.PriorityList, castSpell(id))
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = duration
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(ekawa(t, rotation), nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	return result.RaidMetrics.Parties[0].Players[0]
}

type tally struct{ casts, landed, damage float64 }

// tallies are each spell's casts, hits and damage a fight, on the dummy. Damage to anything else
// (Ekawa herself, say) is an error.
func tallies(t *testing.T, metrics *proto.UnitMetrics, iterations int32) map[int32]*tally {
	t.Helper()
	out := map[int32]*tally{}
	for _, a := range metrics.Actions {
		id := a.Id.GetSpellId()
		if out[id] == nil {
			out[id] = &tally{}
		}
		for i, tm := range a.Targets {
			if i > 0 {
				if tm.Damage != 0 {
					t.Errorf("%v dealt %.0f damage to unit %d", a.Id, tm.Damage, tm.UnitIndex)
				}
				continue
			}
			out[id].casts += float64(tm.Casts) / float64(iterations)
			out[id].landed += float64(tm.Hits+tm.Crits) / float64(iterations)
			out[id].damage += tm.Damage / float64(iterations)
		}
	}
	return out
}

// Each damaging ability, cast alone, deals damage to the dummy and nothing else: the off hand
// Wildclaw and Geode Barrage's stones included.
func TestEkawaAbilitiesDealDamage(t *testing.T) {
	for _, c := range []struct {
		cast    int32
		damages []int32
	}{
		{503264, []int32{503264}}, {582532, []int32{582532}}, {572878, []int32{572878}},
		{502724, []int32{502724}}, {520566, []int32{520566, 504240}}, {681536, []int32{681536}},
		{502776, []int32{803138}}, {520745, []int32{520745}},
	} {
		actions := tallies(t, runRotation(t, 5, 60, c.cast), 5)
		for _, id := range c.damages {
			a := actions[id]
			if a == nil || a.damage <= 0 {
				t.Errorf("spell %d dealt no damage", id)
				continue
			}
			t.Logf("%7d  %5.1f casts  %8.0f damage", id, actions[c.cast].casts, a.damage)
		}
	}
}

// Ekawa casts every ability on a priority list against a training dummy: the cooldowns hold, the
// Rage the scripts give comes in, and Grove Training procs Aftershock.
func TestEkawaRotation(t *testing.T) {
	const (
		iterations = 20
		duration   = 180.0
	)
	// The level 60 ranks, as the APL names spells. Stoneshard and Seismic Spike rarely get a turn.
	ranks := []int32{503736, 503264, 582532, 572878, 502724, 520566, 681536, 502776, 520745}
	metrics := runRotation(t, iterations, duration, ranks...)
	t.Logf("%.1f DPS", metrics.Dps.Avg)
	actions := tallies(t, metrics, iterations)
	for id, a := range actions {
		t.Logf("%7d  %5.1f casts  %8.0f damage", id, a.casts, a.damage)
	}

	// Each spell of the shared 6 sec cooldown, and Primal Rush's 20 sec one, at most once a period.
	// Earth's Guidance takes a second off Crash's and Spike's cooldown on a fifth of the Seismic
	// spells' hits and ticks, but not off Wave's.
	seismic := actions[503264].casts + actions[582532].casts + actions[572878].casts
	if wave := actions[572878].casts; wave > duration/6+1 {
		t.Errorf("%.1f Seismic Wave casts in %v sec", wave, duration)
	}
	if seismic > duration/6*1.5+1 {
		t.Errorf("%.1f Seismic casts in %v sec", seismic, duration)
	}
	if rush := actions[502724].casts; rush > duration/20+1 || rush < 1 {
		t.Errorf("%.1f Primal Rush casts in %v sec", rush, duration)
	}

	rage := map[int32]float64{}
	for _, r := range metrics.Resources {
		if r.Type == proto.ResourceType_ResourceTypeRage {
			rage[r.Id.GetSpellId()] += r.Gain / iterations
		}
	}
	// The script spells' Rage: 20 for each Seismic Crash cast, 4 for each enemy Seismic Spike hits,
	// and 3 to 8 for each Geode Barrage stone that hits.
	if got, want := rage[CrashRageID], 20*actions[503264].casts; abs(got-want) > 1e-6 {
		t.Errorf("Seismic Crash gave %.1f Rage, want %.1f", got, want)
	}
	if got, want := rage[SpikeRageID], 4*actions[582532].landed; abs(got-want) > 1e-6 {
		t.Errorf("Seismic Spike gave %.1f Rage, want %.1f", got, want)
	}
	if stones := actions[GeodeStoneID].landed; stones <= 0 {
		t.Error("no Geode Barrage stone landed")
	} else if per := rage[GeodeBarrageRageID] / stones; per < 5.3 || per > 5.7 {
		t.Errorf("%.2f Rage for each Geode Barrage stone, want 5.5 on average", per)
	}
	if rage[502724] <= 0 || rage[503736] <= 0 {
		t.Errorf("Primal Rush gave %.1f Rage, Therazane's Rage %.1f", rage[502724], rage[503736])
	}

	for _, a := range metrics.Auras {
		if a.Id.GetSpellId() == AftershockID {
			t.Logf("Aftershock: %.1f procs a fight", a.ProcsAvg)
			if a.ProcsAvg <= 0 {
				t.Error("Grove Training never gave Aftershock")
			}
			return
		}
	}
	t.Error("no Aftershock metrics")
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Primal Rush gives its Rage for each enemy its damage lands on, none for one it misses, as the
// server's spell_ascension_primal_rush_pet does.
func TestPrimalRushRagePerEnemy(t *testing.T) {
	for _, n := range []int{1, 3, 6} {
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Targets = nil
		for i := 0; i < n; i++ {
			encounter.Targets = append(encounter.Targets, dynamicDummy())
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(ekawa(t, nil), nil, nil, nil),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
		})
		sim.Reset()
		g := sim.Raid.Parties[0].Players[0].(*Primalist)
		g.PrimalRush.Cast(sim, sim.GetTargetUnit(0))
		landed := 0
		for _, enemy := range sim.Encounter.TargetUnits {
			if m := g.PrimalRush.SpellMetrics[enemy.UnitIndex]; m.Hits+m.Crits > 0 {
				landed++
			}
		}
		per := rageValue(g.Ability(PrimalRushID))
		got := 0.0
		for _, r := range g.Metrics.ToProto().Resources {
			if r.Id.GetSpellId() == g.PrimalRush.ActionID.SpellID && r.Type == proto.ResourceType_ResourceTypeRage {
				got += r.Gain
			}
		}
		if want := per * float64(landed); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d enemies: %v Rage from %d landed, want %v", n, got, landed, want)
		}
		if most := min(n, 5); landed > most || landed < most-1 {
			t.Errorf("%d enemies: Primal Rush landed on %d, want about %d", n, landed, most)
		}
		t.Logf("%d enemies: %d landed, %v Rage each", n, landed, per)
	}
}
