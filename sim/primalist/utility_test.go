package primalist

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Every ability talent Ekawa has is a spell a rotation can cast: those that do little damage of
// their own included.
func TestUtilityTalentsBuilt(t *testing.T) {
	for _, c := range []struct {
		name    string
		player  *proto.Player
		bearkin bool
	}{
		{"saved", ekawa(t, nil), true},
		{"addon", ekawaAddon(t), false},
	} {
		env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(c.player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
		g := env.Raid.Parties[0].Players[0].(*Primalist)
		for name, spell := range map[string]*core.Spell{
			"Stone Grip":            g.StoneGrip,
			"Boulder Dash":          g.BoulderDash,
			"Sacred Grove":          g.SacredGrove,
			"Earthmother's Binding": g.EarthmothersBinding,
			"Primal Convergence":    g.PrimalConvergence,
		} {
			if spell == nil {
				t.Errorf("%s: no %s", c.name, name)
			}
		}
		if (g.Bearskin != nil) != c.bearkin {
			t.Errorf("%s: Bearskin %v, want built %v", c.name, g.Bearskin, c.bearkin)
		}
	}
}

// Boulder Dash pulses 19 times in its first 9 sec (one at apply, then every 0.5 sec), and she
// neither swings nor casts while she rolls.
func TestBoulderDash(t *testing.T) {
	const iterations = 3
	metrics := runRotation(t, iterations, 9, BoulderDashID, 503264)
	got := tallies(t, metrics, iterations)
	if casts := got[BoulderDashID].casts; casts != 1 {
		t.Errorf("Boulder Dash cast %.1f times, want 1", casts)
	}
	pulse := got[BoulderDashPulseID]
	if pulse == nil || pulse.casts != 19 || pulse.damage <= 0 {
		t.Fatalf("the pulse %+v, want 19 casts that deal damage", pulse)
	}
	// The swing at the pull, before her first cast, is the only one.
	if autos := got[0]; autos != nil && autos.casts > 1 {
		t.Errorf("%.1f auto attacks while she rolled", autos.casts)
	}
	if seismic := got[503264]; seismic != nil && seismic.casts != 0 {
		t.Errorf("Seismic Slam cast %.1f times while she rolled", seismic.casts)
	}

	// After it she swings and casts again.
	got = tallies(t, runRotation(t, iterations, 20, BoulderDashID, 503264), iterations)
	if got[0] == nil || got[0].casts == 0 || got[503264] == nil || got[503264].casts == 0 {
		t.Errorf("no swings or casts after Boulder Dash: %+v %+v", got[0], got[503264])
	}
	t.Logf("pulse %.0f avg", pulse.damage/pulse.casts)
}

// Sacred Grove gives her a share of her missing mana and Rage every 2 sec, 8 times. Nothing here
// spends Rage, so a tick that finds it all but full gives none: the share is rounded down.
func TestSacredGrove(t *testing.T) {
	metrics := runRotation(t, 1, 20, SacredGroveID)
	events := map[proto.ResourceType]int32{}
	for _, r := range metrics.Resources {
		if r.Id.GetSpellId() == SacredGroveRecoveryID {
			events[r.Type] += r.Events
			if r.Gain <= 0 {
				t.Errorf("Sacred Grove gave %v %v", r.Gain, r.Type)
			}
		}
	}
	if n := events[proto.ResourceType_ResourceTypeRage]; n < 6 || n > 8 {
		t.Errorf("Sacred Grove gave Rage %d times, want 8, or a little fewer at the cap", n)
	}
	t.Logf("events %v", events)
}

// boonSim is Ekawa with the class buffs given, reset and ready to play.
func boonSim(t *testing.T, buffs ...int32) (*core.Simulation, *Primalist) {
	t.Helper()
	imported, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	imported.Player.ClassBuffs = buffs
	player := ekawa(t, nil)
	player.Coac = imported.Player
	encounter := core.MakeSingleTargetEncounter(0)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*Primalist)
}

// Primal Convergence doubles her Boons for 30 sec: Boon of the Bear's attack power and Rage from
// damage, Boon of the Hawk's spell haste and cost cut. They go back as it ends.
func TestPrimalConvergence(t *testing.T) {
	t.Run("bear", func(t *testing.T) {
		sim, g := boonSim(t, 500939)
		if len(g.PrimalConvergenceUnmodeled) != 0 {
			t.Errorf("unmodeled: %v", g.PrimalConvergenceUnmodeled)
		}
		ap, rage := g.GetStat(stats.AttackPower), g.RageFromDamageDealt()
		g.PrimalConvergenceAura.Activate(sim)
		if got := g.GetStat(stats.AttackPower); got <= ap {
			t.Errorf("attack power %v under Primal Convergence, %v without", got, ap)
		}
		if got := g.RageFromDamageDealt(); got <= rage {
			t.Errorf("Rage from damage %v under Primal Convergence, %v without", got, rage)
		}
		t.Logf("attack power %.0f -> %.0f, Rage from damage %.2f -> %.2f", ap, g.GetStat(stats.AttackPower), rage, g.RageFromDamageDealt())
		if d := g.PrimalConvergenceAura.Duration.Seconds(); d != 30 {
			t.Errorf("Primal Convergence lasts %v sec", d)
		}
		g.PrimalConvergenceAura.Deactivate(sim)
		if got := g.GetStat(stats.AttackPower); math.Abs(got-ap) > 1e-6 {
			t.Errorf("attack power %v after Primal Convergence, %v before", got, ap)
		}
		if got := g.RageFromDamageDealt(); math.Abs(got-rage) > 1e-9 {
			t.Errorf("Rage from damage %v after, %v before", got, rage)
		}
	})
	t.Run("hawk", func(t *testing.T) {
		sim, g := boonSim(t, 500943)
		if len(g.PrimalConvergenceUnmodeled) != 0 {
			t.Errorf("unmodeled: %v", g.PrimalConvergenceUnmodeled)
		}
		haste := g.PseudoStats.CastSpeedMultiplier
		g.PrimalConvergenceAura.Activate(sim)
		if got := g.PseudoStats.CastSpeedMultiplier; got <= haste {
			t.Errorf("cast speed %v under Primal Convergence, %v without", got, haste)
		}
		cut := 0
		for _, spell := range g.Spellbook {
			if spell.Cost != nil && spell.CostMultiplier < 1 {
				cut++
			}
		}
		if cut == 0 {
			t.Error("no spell costs less under Primal Convergence")
		}
		t.Logf("cast speed %.4f -> %.4f; %d spells cost less", haste, g.PseudoStats.CastSpeedMultiplier, cut)
		g.PrimalConvergenceAura.Deactivate(sim)
		if got := g.PseudoStats.CastSpeedMultiplier; math.Abs(got-haste) > 1e-9 {
			t.Errorf("cast speed %v after Primal Convergence, %v before", got, haste)
		}
		for _, spell := range g.Spellbook {
			if math.Abs(spell.CostMultiplier-1) > 1e-9 {
				t.Errorf("%v costs x%v after Primal Convergence", spell.ActionID, spell.CostMultiplier)
			}
		}
	})
}

// Protector of the Grove: each of her direct hits takes 1 sec off Boulder Dash's and Primal
// Convergence's cooldowns (effect 0's value, for all three, as the server reads it).
func TestProtectorOfTheGrove(t *testing.T) {
	sim, g := boonSim(t)
	if !g.Coac.Learned(ProtectorOfTheGroveID) {
		t.Skip("Ekawa doesn't have Protector of the Grove")
	}
	g.PrimalConvergence.CD.Use(sim)
	g.BoulderDash.CD.Use(sim)
	before := g.PrimalConvergence.CD.ReadyAt()
	dash := g.BoulderDash.CD.ReadyAt()
	slam := g.GetSpell(core.ActionID{SpellID: 520566})
	for i := 0; i < 10; i++ {
		slam.SkipCastAndApplyEffects(sim, g.CurrentTarget)
	}
	cut := before - g.PrimalConvergence.CD.ReadyAt()
	if cut <= 0 || cut%time.Second != 0 {
		t.Errorf("10 hits cut Primal Convergence's cooldown by %v, want whole seconds", cut)
	}
	if d := dash - g.BoulderDash.CD.ReadyAt(); d != cut {
		t.Errorf("they cut Boulder Dash's by %v and Primal Convergence's by %v", d, cut)
	}
	t.Logf("10 hits cut %v", cut)
}
