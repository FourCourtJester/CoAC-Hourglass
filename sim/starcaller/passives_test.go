package starcaller_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/starcaller"
)

// The passives the character sheet doesn't read, or reads otherwise than the server plays them, reach
// the character's stats.
func TestPassivesReachTheStats(t *testing.T) {
	stat := func(spec int, take func(*coac.TalentInfo) bool, s proto.Stat) float64 {
		r := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(build(t, spec, take), nil, nil, nil)})
		return r.RaidStats.Parties[0].Players[0].FinalStats.Stats[s]
	}
	const flowOfMana = 704604
	for _, p := range []struct {
		name  string
		spec  int
		from  proto.Stat
		to    proto.Stat
		share float64
	}{
		{"Huntress Training", starcaller.SpecSentinel, proto.Stat_StatIntellect, proto.Stat_StatSpellHaste, 0.08},
		{"Huntress Training's shots", starcaller.SpecSentinel, proto.Stat_StatIntellect, proto.Stat_StatMeleeHaste, 0.08},
		{"Explosive Moonlight", starcaller.SpecSentinel, proto.Stat_StatIntellect, proto.Stat_StatMeleeHit, 0.03},
		{"Astral Archer", starcaller.SpecSentinel, proto.Stat_StatIntellect, proto.Stat_StatMeleeCrit, 0.10},
		{"Crystal Shield", starcaller.SpecMoonGuard, proto.Stat_StatAttackPower, proto.Stat_StatSpellPower, 0.25},
	} {
		// Flow of Mana raises Intellect and Strength, and the passive's share of what came with them.
		from := stat(p.spec, only(flowOfMana), p.from) - stat(p.spec, none, p.from)
		to := stat(p.spec, only(flowOfMana), p.to) - stat(p.spec, none, p.to)
		if from <= 0 || !near(to/from, p.share, 0.02) {
			t.Errorf("%s gives %.2f for %.2f, want %.0f%%", p.name, to, from, 100*p.share)
		}
	}
	plain := stat(starcaller.SpecMoonGuard, none, proto.Stat_StatBlockValue)
	if got := stat(starcaller.SpecMoonGuard, only(300250), proto.Stat_StatBlockValue); !near(got, 1.5*plain, 0.01) {
		t.Errorf("block value %.0f with Moonstone Hilt, %.0f without", got, plain)
	}
}

// Starburst Invigoration brings energy for more Celestial Strikes.
func TestStarburstInvigoration(t *testing.T) {
	plain := run(t, priority(build(t, starcaller.SpecMoonGuard, none), nil, line{id: celestial}), 10)
	with := run(t, priority(build(t, starcaller.SpecMoonGuard, only(704792)), nil, line{id: celestial}), 10)
	if !near(with.casts[celestial]/plain.casts[celestial], 1.15, 0.03) {
		t.Errorf("%.0f strikes with it, %.0f without", with.casts[celestial], plain.casts[celestial])
	}
}

// Moonwell costs its mana and, for 15 sec every two minutes, doubles what Spirit brings back, of which there's none during
// the five seconds after a cast without a talent for it.
func TestMoonwell(t *testing.T) {
	const moonwell = 804739
	f := run(t, priority(build(t, starcaller.SpecMoonPriest, only(moonwell)), nil, line{id: moonwell}), 10)
	if f.casts[moonwell] != 3 || !near(f.uptime[moonwell], 45, 0.05) {
		t.Errorf("%.1f Moonwells for %.0f sec, want three of 15", f.casts[moonwell], f.uptime[moonwell])
	}
}
