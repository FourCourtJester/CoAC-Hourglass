package primalist

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The talent tree entries of the talents Ekawa doesn't take, and the ones in the same slot she
// takes instead.
const (
	rageRollingEntry         = "6665"
	rollingMomentumEntry     = "6289"
	bramblepatchEntry        = "29299"
	rockBarrierEntry         = "7321"
	primalFuryEntry          = "30689"
	primalStrikesEntry       = "12567"
	dreamslipEntry           = "7798"
	primalTotemEntry         = "6269"
	wildheartEntry           = "30105"
	protectorOfTheGroveEntry = "7322"
	thornsEntry              = "30968"
	keeperOfTheGroveEntry    = "6230"
	groveTenderEntry         = "30784"
	earthmothersWarden       = "11184"
	flourishingGrowthEntry   = "11163"
	douseEntry               = "9733"
	primalAwakeningEntry     = "11153"
	neptulonsWrathEntry      = "11134"
	ancientOfLoreEntry       = "7333"
)

// untakenPlayer is Ekawa with every talent she doesn't take, in place of the ones that share
// their slot.
func untakenPlayer(t *testing.T) *proto.Player {
	return withTalents(t, []string{rageRollingEntry, bramblepatchEntry, rockBarrierEntry, primalFuryEntry,
		dreamslipEntry, primalTotemEntry, wildheartEntry, thornsEntry, keeperOfTheGroveEntry, groveTenderEntry,
		flourishingGrowthEntry, primalAwakeningEntry, ancientOfLoreEntry},
		rollingMomentumEntry, primalStrikesEntry, earthmothersWarden, douseEntry, neptulonsWrathEntry, ancientOfWarEntry)
}

// first is the default rotation with spells on top, in order.
func first(g *Primalist, spells ...*core.Spell) *proto.APLRotation {
	r := g.DefaultRotation()
	var top []*proto.APLListItem
	for _, s := range spells {
		top = append(top, castSpell(spellID(s)))
	}
	r.PriorityList = append(top, r.PriorityList...)
	return r
}

// simAttacked sims the player on the training dummy, the dummy swinging at her if attacks is set.
func simAttacked(t *testing.T, player *proto.Player, iterations int32, duration float64, attacks bool) *proto.UnitMetrics {
	t.Helper()
	target := dynamicDummy()
	raid := core.SinglePlayerRaidProto(player, nil, nil, nil)
	if attacks {
		target.SwingSpeed, target.MinBaseDamage, target.TankIndex = 2, 1500, 0
		raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = duration
	encounter.Targets = []*proto.Target{target}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	return result.RaidMetrics.Parties[0].Players[0]
}

// resource is a spell's gains of one resource a fight: events and amount, averaged.
func resource(metrics *proto.UnitMetrics, id int32, typ proto.ResourceType, iterations int32) (events, gain float64) {
	for _, r := range metrics.Resources {
		if r.Id.GetSpellId() == id && r.Type == typ {
			events += float64(r.Events) / float64(iterations)
			gain += r.Gain / float64(iterations)
		}
	}
	return
}

// talentSim is the player's sim, reset and ready to play.
func talentSim(t *testing.T, player *proto.Player) (*core.Simulation, *Primalist) {
	t.Helper()
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*Primalist)
}

// Each talent builds its spells with the talent, and not without.
func TestUntakenTalentsBuild(t *testing.T) {
	g := built(t, untakenPlayer(t))
	ekawa := built(t, withTalents(t, nil))
	for name, pair := range map[string][2]any{
		"Rock Barrier":       {g.RockBarrier, ekawa.RockBarrier},
		"Rock Barrier Geode": {g.RockBarrierGeode, ekawa.RockBarrierGeode},
		"Bramblepatch":       {g.Bramblepatch, ekawa.Bramblepatch},
		"Bramblepatch aura":  {g.BramblepatchAura, ekawa.BramblepatchAura},
		"Primal Totem":       {g.PrimalTotem, ekawa.PrimalTotem},
		"Ancient of Lore":    {g.AncientOfLore, ekawa.AncientOfLore},
		"Wildheart":          {g.Wildheart, ekawa.Wildheart},
		"Thorns":             {g.ThornsDot, ekawa.ThornsDot},
		"Flourishing Growth": {g.FlourishingGrowth, ekawa.FlourishingGrowth},
		"Primal Awakening":   {g.PrimalAwakening, ekawa.PrimalAwakening},
		"Dreamslip":          {g.Dreamslip, ekawa.Dreamslip},
	} {
		if isNil(pair[0]) {
			t.Errorf("%s wasn't built with its talent", name)
		}
		if !isNil(pair[1]) {
			t.Errorf("%s was built without its talent", name)
		}
	}
	// Keeper of the Grove: 30 sec off Bramblepatch's 120. Grove Tender: twice its 12 sec.
	if d := g.Bramblepatch.CD.Duration; d != 90*time.Second {
		t.Errorf("Bramblepatch's cooldown is %v, want 90s", d)
	}
	if d := g.BramblepatchAura.Duration; d != 24*time.Second {
		t.Errorf("Bramblepatch lasts %v, want 24s", d)
	}
	if hits := g.RockBarrierAura.MaxStacks; hits != 10 {
		t.Errorf("Rock Barrier takes %d hits, want 10", hits)
	}
}

func isNil(v any) bool {
	switch x := v.(type) {
	case *core.Spell:
		return x == nil
	case *core.Aura:
		return x == nil
	}
	return v == nil
}

// The whole set plays: a fight with every one of them on top of the default rotation.
func TestUntakenTalentsPlay(t *testing.T) {
	const iterations = 5
	player := untakenPlayer(t)
	g := built(t, player)
	player.Rotation = first(g, g.RockBarrier, g.Bramblepatch, g.PrimalTotem, g.AncientOfLore, g.Wildheart,
		g.PrimalAwakening, g.FlourishingGrowth)
	metrics := simAttacked(t, player, iterations, 180, true)
	got := tallies(t, metrics, iterations)
	for _, s := range []*core.Spell{g.RockBarrier, g.Bramblepatch, g.PrimalTotem, g.AncientOfLore, g.Wildheart,
		g.PrimalAwakening, g.FlourishingGrowth} {
		if a := got[spellID(s)]; a == nil || a.casts <= 0 {
			t.Errorf("%v wasn't cast", s.ActionID)
		}
	}
	for _, s := range []*core.Spell{g.RockBarrierGeode, g.ThornsDot} {
		if a := got[spellID(s)]; a == nil || a.damage <= 0 {
			t.Errorf("%v dealt no damage", s.ActionID)
		}
	}
	t.Logf("%.0f DPS", metrics.Dps.Avg)
}

// Primal Fury: 4 Rage every 5 sec from the start.
func TestPrimalFury(t *testing.T) {
	const iterations = 2
	player := withTalents(t, []string{primalFuryEntry}, primalStrikesEntry)
	events, gain := resource(simPlayer(t, player, iterations, 60), PrimalFuryID, proto.ResourceType_ResourceTypeRage, iterations)
	if events < 11 || events > 12 {
		t.Errorf("Primal Fury gave Rage %.1f times in 60 sec, want 12", events)
	}
	if gain <= 0 || gain > 4*events+1e-9 {
		t.Errorf("Primal Fury gave %.1f Rage in %.1f events", gain, events)
	}
}

// Rage Rolling: 50 Rage from each Boulder Dash.
func TestRageRolling(t *testing.T) {
	const iterations = 2
	player := withTalents(t, []string{rageRollingEntry}, rollingMomentumEntry)
	g := built(t, player)
	player.Rotation = first(g, g.BoulderDash)
	metrics := simPlayer(t, player, iterations, 60)
	dashes := tallies(t, metrics, iterations)[spellID(g.BoulderDash)]
	events, gain := resource(metrics, RageRollingRageID, proto.ResourceType_ResourceTypeRage, iterations)
	if dashes == nil || dashes.casts == 0 || events != dashes.casts {
		t.Fatalf("Rage Rolling gave Rage %.1f times for %+v Boulder Dashes", events, dashes)
	}
	t.Logf("%.1f Boulder Dashes, %.1f Rage", dashes.casts, gain)
}

// Rock Barrier: armor while it's up, and a Geode at the attacker from each hit she takes, up to 10.
// Two charges, 20 sec apiece.
func TestRockBarrier(t *testing.T) {
	sim, g := talentSim(t, withTalents(t, []string{rockBarrierEntry}))
	armor := g.GetStat(stats.Armor)
	g.RockBarrierAura.Activate(sim)
	want := armor + g.Ability(RockBarrierID).Value(0) + 3*g.GetStat(stats.Stamina) // level-scaled base, plus the server script's Stamina×3
	if got := g.GetStat(stats.Armor); math.Abs(got-want) > 1 {
		t.Errorf("armor %.0f under Rock Barrier, want %.0f", got, want)
	}
	g.RockBarrierAura.Deactivate(sim)
	if got := g.GetStat(stats.Armor); math.Abs(got-armor) > 1e-6 {
		t.Errorf("armor %.0f after Rock Barrier, %.0f before", got, armor)
	}

	const iterations, duration = 5, 120
	player := withTalents(t, []string{rockBarrierEntry})
	g = built(t, player)
	player.Rotation = first(g, g.RockBarrier)
	got := tallies(t, simAttacked(t, player, iterations, duration, true), iterations)
	barrier, geode := got[spellID(g.RockBarrier)], got[spellID(g.RockBarrierGeode)]
	if barrier == nil || geode == nil || geode.damage <= 0 {
		t.Fatalf("Rock Barrier %+v, Geodes %+v", barrier, geode)
	}
	if most := 2 + duration/20.0; barrier.casts > most {
		t.Errorf("Rock Barrier cast %.1f times in %d sec, want at most %.0f", barrier.casts, duration, most)
	}
	if geode.casts > 10*barrier.casts {
		t.Errorf("%.1f Geodes from %.1f Rock Barriers", geode.casts, barrier.casts)
	}
	t.Logf("%.1f Rock Barriers, %.1f Geodes, %.0f damage", barrier.casts, geode.casts, geode.damage)

	// Nothing hits her on the training dummy.
	got = tallies(t, simAttacked(t, player, iterations, duration, false), iterations)
	if geode := got[spellID(g.RockBarrierGeode)]; geode != nil && geode.casts > 0 {
		t.Errorf("%.1f Geodes with nothing hitting her", geode.casts)
	}
}

// Bramblepatch with Grove Tender: the Seismic cooldowns started inside it are 80% shorter, and they
// go back as it ends.
func TestGroveTender(t *testing.T) {
	sim, g := talentSim(t, withTalents(t, []string{bramblepatchEntry, groveTenderEntry}, earthmothersWarden))
	seismic := map[*core.Spell]time.Duration{}
	for _, s := range []*core.Spell{g.SeismicCrash, g.SeismicSpike, g.SeismicWave} {
		if s != nil && s.CD.Duration > 0 {
			seismic[s] = s.CD.Duration
		}
	}
	if g.SeismicCrash == nil || seismic[g.SeismicCrash] == 0 {
		t.Fatal("Seismic Crash has no cooldown")
	}
	other := g.PrimalRush.CD.Duration
	g.BramblepatchAura.Activate(sim)
	for s, d := range seismic {
		if got := s.CD.Duration; math.Abs(float64(got)-0.2*float64(d)) > float64(time.Millisecond) {
			t.Errorf("%v's cooldown %v in Bramblepatch, %v out of it", s.ActionID, got, d)
		}
	}
	if got := g.PrimalRush.CD.Duration; got != other {
		t.Errorf("Primal Rush's cooldown %v in Bramblepatch, %v out of it", got, other)
	}
	g.BramblepatchAura.Deactivate(sim)
	for s, d := range seismic {
		if got := s.CD.Duration; got != d {
			t.Errorf("%v's cooldown %v after Bramblepatch, %v before", s.ActionID, got, d)
		}
	}

	// It casts more Seismic Crashes.
	const iterations = 5
	crashes := func(withPatch bool) float64 {
		player := withTalents(t, []string{bramblepatchEntry, groveTenderEntry, keeperOfTheGroveEntry}, earthmothersWarden)
		g := built(t, player)
		if withPatch {
			player.Rotation = first(g, g.Bramblepatch)
		} else {
			player.Rotation = g.DefaultRotation()
		}
		return tallies(t, simPlayer(t, player, iterations, 120), iterations)[spellID(g.SeismicCrash)].casts
	}
	without, with := crashes(false), crashes(true)
	t.Logf("Seismic Crash: %.1f casts without Bramblepatch, %.1f with", without, with)
	if with <= without {
		t.Errorf("Bramblepatch didn't add Seismic Crashes: %.1f, %.1f without", with, without)
	}
}

// Primal Totem and Ancient of Lore: 20% more primary stats, and Ancient of Lore's 30% lower costs.
func TestStatTransforms(t *testing.T) {
	sim, g := talentSim(t, withTalents(t, []string{primalTotemEntry, ancientOfLoreEntry}, ancientOfWarEntry))
	for _, aura := range []*core.Aura{g.PrimalTotemAura, g.AncientOfLoreAura} {
		str := g.GetStat(stats.Strength)
		aura.Activate(sim)
		if got := g.GetStat(stats.Strength); math.Abs(got-1.2*str) > 1 {
			t.Errorf("%s: Strength %.0f, %.0f without", aura.Label, got, str)
		}
		aura.Deactivate(sim)
		if got := g.GetStat(stats.Strength); math.Abs(got-str) > 1e-6 {
			t.Errorf("%s: Strength %.0f after, %.0f before", aura.Label, got, str)
		}
	}
	before := map[*core.Spell]float64{}
	for _, s := range g.Spellbook {
		before[s] = s.CostMultiplier
	}
	g.AncientOfLoreAura.Activate(sim)
	cut := 0
	for _, s := range g.Spellbook {
		if s.Cost != nil && s.CostMultiplier < before[s] {
			cut++
		}
	}
	if cut == 0 {
		t.Error("nothing costs less as an Ancient of Lore")
	}
	g.AncientOfLoreAura.Deactivate(sim)
	for s, m := range before {
		if math.Abs(s.CostMultiplier-m) > 1e-9 {
			t.Errorf("%v costs x%v after Ancient of Lore, x%v before", s.ActionID, s.CostMultiplier, m)
		}
	}
}

// Wildheart cuts the cooldowns of her spells that deal no damage, and gives her Rage. Without
// Protector of the Grove's cuts, Primal Convergence's 3 min cooldown fits one cast in the fight,
// two with Wildheart.
func TestWildheart(t *testing.T) {
	const iterations, duration = 3, 170
	convergences := func(withWildheart bool) (float64, *proto.UnitMetrics) {
		player := withTalents(t, []string{wildheartEntry}, protectorOfTheGroveEntry)
		g := built(t, player)
		ids := []int32{spellID(g.PrimalConvergence)}
		if withWildheart {
			ids = append([]int32{spellID(g.Wildheart)}, ids...)
		}
		player.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
		for _, id := range ids {
			player.Rotation.PriorityList = append(player.Rotation.PriorityList, castSpell(id))
		}
		metrics := simPlayer(t, player, iterations, duration)
		return tallies(t, metrics, iterations)[spellID(g.PrimalConvergence)].casts, metrics
	}
	without, _ := convergences(false)
	with, metrics := convergences(true)
	t.Logf("Primal Convergence: %.1f casts without Wildheart, %.1f with", without, with)
	if with <= without {
		t.Errorf("Wildheart didn't speed up Primal Convergence: %.1f casts, %.1f without", with, without)
	}
	// 6 restores a cast, at once and every 3 sec for 15 sec.
	if events, _ := resource(metrics, WildheartRecoveryID, proto.ResourceType_ResourceTypeRage, iterations); events == 0 {
		t.Error("Wildheart gave no Rage")
	}
}

// Flourishing Growth and Primal Awakening give her their power and haste for 20 sec.
func TestRaidBuffTalents(t *testing.T) {
	sim, g := talentSim(t, withTalents(t, []string{flourishingGrowthEntry, primalAwakeningEntry}, douseEntry, neptulonsWrathEntry))
	growth := g.GetAura("Flourishing Growth")
	if growth == nil || growth.Duration != 20*time.Second {
		t.Fatalf("Flourishing Growth's aura: %v", growth)
	}
	ap := g.GetStat(stats.AttackPower)
	growth.Activate(sim)
	if got := g.GetStat(stats.AttackPower); got <= ap {
		t.Errorf("attack power %.0f under Flourishing Growth, %.0f without", got, ap)
	}
	t.Logf("attack power %.0f -> %.0f", ap, g.GetStat(stats.AttackPower))

	awakening := g.GetAura("Primal Awakening")
	if awakening == nil {
		t.Fatal("no Primal Awakening aura")
	}
	melee, cast := g.PseudoStats.MeleeSpeedMultiplier, g.PseudoStats.CastSpeedMultiplier
	awakening.Activate(sim)
	if got := g.PseudoStats.MeleeSpeedMultiplier / melee; math.Abs(got-1.3) > 1e-9 {
		t.Errorf("Primal Awakening's melee speed x%v, want x1.3", got)
	}
	if got := g.PseudoStats.CastSpeedMultiplier / cast; math.Abs(got-1.3) > 1e-9 {
		t.Errorf("Primal Awakening's cast speed x%v, want x1.3", got)
	}
	awakening.Deactivate(sim)
	if math.Abs(g.PseudoStats.MeleeSpeedMultiplier-melee) > 1e-9 || math.Abs(g.PseudoStats.CastSpeedMultiplier-cast) > 1e-9 {
		t.Error("Primal Awakening's haste stayed after it ended")
	}
}

// Thorns: a Nature bleed on the dummy from her Physical hits, and from the hits she takes.
func TestThorns(t *testing.T) {
	const iterations = 10
	player := withTalents(t, []string{thornsEntry})
	g := built(t, player)
	for _, attacks := range []bool{false, true} {
		got := tallies(t, simAttacked(t, player, iterations, 120, attacks), iterations)
		thorns := got[spellID(g.ThornsDot)]
		if thorns == nil || thorns.damage <= 0 {
			t.Fatalf("attacked %v: Thorns %+v", attacks, thorns)
		}
		t.Logf("attacked %v: Thorns %.1f casts, %.0f damage", attacks, thorns.casts, thorns.damage)
	}
}
