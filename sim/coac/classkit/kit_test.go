package classkit

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The tests play a Templar's spells with nothing but the Kit, on a character with no gear or talents.
const (
	classTemplar, specCrusader, familyTemplar = 19, 24, 25
	righteousLunge, holyCleave, condemn       = 570233, 573049, 567539
	divineForce                               = 807805
	// headlopped is a debuff that deals a share of a hit over its time.
	headlopped = 783054
)

// toy is the spec of a test: build registers what it needs, and start runs as the fight does.
type toy struct {
	*Kit
	build func(*Kit)
	start func(*core.Simulation)
}

func (s *toy) Initialize(*generic.Generic) { s.build(s.Kit) }

func (s *toy) Reset(sim *core.Simulation) {
	s.Kit.Reset()
	s.start(sim)
}

func (s *toy) TalentStatus(*coac.TalentInfo, int) (proto.CoacTalentStatus, string) {
	return proto.CoacTalentStatus_CoacTalentModeled, ""
}

// register has the sim know the generic player, once.
var register sync.Once

// play has the toy fight one target for five minutes, and returns how often each spell hit it and for how
// much in all.
func play(t *testing.T, build func(*Kit), start func(*core.Simulation)) (hits, damage map[int32]float64) {
	t.Helper()
	webdata.Load()
	register.Do(generic.RegisterGeneric)
	generic.RegisterSpec(specCrusader, func(g *generic.Generic) generic.Spec {
		return &toy{Kit: New(g, specCrusader, familyTemplar), build: build, start: start}
	})
	data, _ := coac.SimData()
	player := &proto.Player{
		Class: proto.Class_ClassCoac,
		Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
		Coac:  &proto.CoacPlayer{ClassId: classTemplar, SpecId: specCrusader, RaceId: int32(data.Characters.Races[0].ID)},
		// With no rotation it would have the server's. This one names a spell the character doesn't have.
		Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{
			CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: 1}}},
		}}}}},
	}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(player, nil, nil, nil), Encounter: core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	hits, damage = map[int32]float64{}, map[int32]float64{}
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		for _, target := range a.Targets {
			hits[a.Id.GetSpellId()] += float64(target.Hits + target.Crits)
			damage[a.Id.GetSpellId()] += target.Damage
		}
	}
	return hits, damage
}

// A debuff cast again keeps the pace of its ticks: one of 21 sec that ticks every 3 and is cast again after 4
// ticks 8 times in its 25, not 7.
func TestARefreshKeepsThePace(t *testing.T) {
	var k *Kit
	var p *Periodic
	hits, _ := play(t, func(kit *Kit) {
		k = kit
		p = k.NewPeriodic(k.Ability(condemn)).Triggered()
	}, func(sim *core.Simulation) {
		for _, at := range []time.Duration{time.Second, 5 * time.Second} {
			After(sim, at, func(sim *core.Simulation) { p.Apply(sim, k.G.CurrentTarget) })
		}
		After(sim, 6*time.Second, func(sim *core.Simulation) {
			if left, ticks := p.Left(sim, k.G.CurrentTarget); left != 20*time.Second || ticks != 7 || p.Stacks(k.G.CurrentTarget) != 2 {
				t.Errorf("%v and %d ticks are left of %d stacks, want 20s, 7 and 2", left, ticks, p.Stacks(k.G.CurrentTarget))
			}
		})
	})
	if hits[condemn] != 8 {
		t.Errorf("%.0f ticks, want 8", hits[condemn])
	}
}

// Restarting a periodic aura resets its cadence, also when the old aura has just
// expired but its scheduler has not yet discarded the pending action.
func TestRestartResetsPeriodicTimer(t *testing.T) {
	var k *Kit
	var p *Periodic
	var times []time.Duration
	play(t, func(kit *Kit) {
		k = kit
		p = k.NewPeriodic(k.Ability(condemn)).Triggered()
		p.OnTick = func(sim *core.Simulation, _ *core.Unit) { times = append(times, sim.CurrentTime) }
	}, func(sim *core.Simulation) {
		for _, at := range []time.Duration{1, 5, 27} {
			After(sim, at*time.Second, func(sim *core.Simulation) { p.Restart(sim, k.G.CurrentTarget) })
		}
	})
	want := []time.Duration{4, 8, 11, 14, 17, 20, 23, 26, 30, 33, 36, 39, 42, 45, 48}
	if len(times) != len(want) {
		t.Fatalf("tick times %v, want %v seconds", times, want)
	}
	for i, at := range want {
		if times[i] != at*time.Second {
			t.Errorf("tick %d at %v, want %vs", i, times[i], at)
		}
	}
}

// A debuff that's renewed or ended by another spell lasts, and stops, when it should.
func TestADebuffCanBeRenewedAndEnded(t *testing.T) {
	var p *Periodic
	var k *Kit
	ended := 0
	hits, _ := play(t, func(kit *Kit) {
		k = kit
		p = k.NewPeriodic(k.Ability(condemn))
		p.OnEnd = func(*core.Simulation, *core.Unit) { ended++ }
		p.Triggered()
	}, func(sim *core.Simulation) {
		ended = 0
		on := k.G.CurrentTarget
		After(sim, time.Second, func(sim *core.Simulation) { p.Apply(sim, on) })
		After(sim, 20*time.Second, func(sim *core.Simulation) { p.Last(sim, on) })
		After(sim, 30*time.Second, func(sim *core.Simulation) { p.End(sim, on) })
		After(sim, 31*time.Second, func(*core.Simulation) {
			if p.Up(on) || ended != 1 {
				t.Errorf("up %v after it was ended, %d times", p.Up(on), ended)
			}
		})
	})
	if hits[condemn] != 9 {
		t.Errorf("%.0f ticks in 29 sec, want 9", hits[condemn])
	}
}

// A debuff that deals a share of a hit takes in what's left of the last one, so two of them deal the share of
// both hits.
func TestRollingDebuffsLoseNothing(t *testing.T) {
	var r *Rolling
	var k *Kit
	_, damage := play(t, func(kit *Kit) {
		k = kit
		r = k.NewRolling(headlopped, 0.30)
	}, func(sim *core.Simulation) {
		After(sim, time.Second, func(sim *core.Simulation) { r.Add(sim, k.G.CurrentTarget, 1000) })
		After(sim, 4*time.Second, func(sim *core.Simulation) { r.Add(sim, k.G.CurrentTarget, 500) })
	})
	if got := damage[headlopped]; math.Abs(got-450) > 1 {
		t.Errorf("30%% of 1000 and of 500 deals %.0f, want 450", got)
	}
}

// A debuff whose share is each tick's starts again from a new hit, with nothing kept of the last one, and says
// what each tick dealt.
func TestRollingPerTickReplaces(t *testing.T) {
	var r *Rolling
	var k *Kit
	told := 0.0
	_, damage := play(t, func(kit *Kit) {
		k = kit
		r = k.NewRolling(headlopped, 0.10)
		r.PerTick = true
		r.OnDealt = func(_ *core.Simulation, _ *core.Unit, dealt float64) { told += dealt }
	}, func(sim *core.Simulation) {
		told = 0
		After(sim, time.Second, func(sim *core.Simulation) {
			r.Add(sim, k.G.CurrentTarget, 1000)
			After(sim, r.every+time.Millisecond, func(sim *core.Simulation) { r.Add(sim, k.G.CurrentTarget, 500) })
		})
	})
	want := 100 + 50*float64(r.count)
	if got := damage[headlopped]; math.Abs(got-want) > 1 || math.Abs(told-got) > 1 {
		t.Errorf("10%% a tick of 1000, then of 500, deals %.0f and says %.0f, want %.0f", got, told, want)
	}
}

// Charges come back one at a time, sooner when a talent has them.
func TestCharges(t *testing.T) {
	var k *Kit
	var ch *Charges
	play(t, func(kit *Kit) {
		k = kit
		ch = k.NewCharges(3, 8*time.Second)
		a := k.Ability(righteousLunge)
		config := k.HitSpell(a)
		config.Cast.CD = ch.Cooldown(k)
		config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
		ch.Spell = k.G.RegisterSpell(config)
	}, func(sim *core.Simulation) {
		left := func(at time.Duration, want int) {
			After(sim, at, func(sim *core.Simulation) {
				if ch.Left() != want || (want > 0) != ch.Spell.CD.IsReady(sim) {
					t.Errorf("after %v there are %d charges, ready %v, want %d", at, ch.Left(), ch.Spell.CD.IsReady(sim), want)
				}
			})
		}
		After(sim, time.Second, func(sim *core.Simulation) {
			for i := 0; i < 3; i++ {
				ch.Use(sim)
			}
		})
		left(2*time.Second, 0)
		left(10*time.Second, 1)
		left(18*time.Second, 2)
		After(sim, 19*time.Second, func(sim *core.Simulation) { ch.Sooner(sim, 4*time.Second) })
		left(20*time.Second, 2)
		left(22*time.Second, 3)
		After(sim, 30*time.Second, func(sim *core.Simulation) {
			ch.Use(sim)
			ch.Use(sim)
			ch.Fill(sim)
		})
		left(31*time.Second, 3)
	})
}

// What a class's hooks say reaches the hits, the crits and the costs.
func TestHooks(t *testing.T) {
	var k *Kit
	var strike *core.Spell
	mult, share := 1.0, 1.0
	var dealt []float64
	play(t, func(kit *Kit) {
		k = kit
		k.MoreDamage = func(*core.Simulation, *coac.Ability, *core.Unit, bool) float64 { return mult }
		k.MoreCrit = func(*core.Simulation, *coac.Ability, *core.Unit) float64 { return 100 }
		k.CostShare = func(*coac.Ability) float64 { return share }
		a := k.Ability(divineForce)
		strike = k.Fire(Strike{
			A: a, Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 { return 1000 },
			Each: func(_ *core.Simulation, hit Blow) {
				if hit.Landed {
					dealt = append(dealt, hit.Dealt)
				}
				if hit.Landed && !hit.Crit || !hit.Cast {
					t.Errorf("%+v, want a crit of the character's", hit)
				}
			},
		})
	}, func(sim *core.Simulation) {
		dealt, mult, share = nil, 1, 1
		for i := 1; i <= 2; i++ {
			i := i
			After(sim, time.Duration(i)*130*time.Second, func(sim *core.Simulation) {
				if i > 1 {
					mult, share = 2, 0.5
				}
				if !strike.Cast(sim, k.G.CurrentTarget) {
					t.Errorf("cast %d fails", i)
				}
				if want := 15 * share; strike.CurCast.Cost != want {
					t.Errorf("it costs %.0f, want %.0f", strike.CurCast.Cost, want)
				}
			})
		}
	})
	if first, last := dealt[0], dealt[len(dealt)-1]; math.Abs(last/first-2) > 1e-6 {
		t.Errorf("it deals %.0f, then %.0f with twice the damage", first, last)
	}
}

// How many enemies a spell reaches is what its data says.
func TestReach(t *testing.T) {
	play(t, func(k *Kit) {
		for _, want := range []struct {
			name  string
			id, n int
		}{{"Righteous Lunge", righteousLunge, 1}, {"Holy Cleave", holyCleave, 2}, {"Righteous Tempest's hit", 570205, 20}} {
			if got := k.Reach(k.Ability(want.id)); got != want.n {
				t.Errorf("%s reaches %d, want %d", want.name, got, want.n)
			}
		}
	}, func(*core.Simulation) {})
}

// A strike can have a cooldown its data doesn't.
func TestOwnCooldown(t *testing.T) {
	play(t, func(k *Kit) {
		a := k.Ability(righteousLunge)
		spell := k.Fire(Strike{A: a, Base: k.Rolled(a, 0), CD: 9 * time.Second})
		if spell.CD.Timer == nil || spell.CD.Duration != 9*time.Second {
			t.Errorf("the strike has a cooldown of %v, want 9 sec", spell.CD.Duration)
		}
	}, func(*core.Simulation) {})
}

// Two spells that share a name have an aura each, and one spell's aura is there once.
func TestAurasOfOneNameAreApart(t *testing.T) {
	var first, again, other *core.Aura
	play(t, func(k *Kit) {
		first, again = k.BuffNamed("Reckoning", 802058), k.BuffNamed("Reckoning", 802058)
		other = k.BuffNamed("Reckoning", 524632)
	}, func(*core.Simulation) {})
	if first != again || first == other || other.Label != "Reckoning (524632)" {
		t.Errorf("auras %q, %q and %q, want the first two to be one", first.Label, again.Label, other.Label)
	}
}
