package guardian_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/guardian"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	pulverize  = 573292
	ram        = 573211
	sweep      = 504182
	reprisal   = 802744
	arena      = 300983
	perilHit   = 524608
	centurion  = 802738
	heavyBlow  = 503125
	hammer     = 707713
	conqueror  = 574340
	sound      = 572612
	melody     = 572821
	assault    = 803417
	line       = 803130
	valiance   = 803936
	standard   = 800335
	supremacy  = 800346
	rallied    = 500299
	calculated = 705342
	bleed      = 706808
	favor      = 712476
	ringing    = 520651
	echoes     = 575831
)

// centurionTalent is the talent that teaches Centurion Strike.
const centurionTalent = 802286

// The third Ram's Glory has the next deal two and a half times as much.
func TestGlory(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecGladiator, None), Cast(ram)), 100)
	plain := Run(t, Priority(class.Build(t, guardian.SpecVanguard, None), Cast(ram)), 100)
	// Of every four Rams, one is worth two and a half.
	tuned := f.Damage[ram] / f.Damage[0] / (plain.Damage[ram] / plain.Damage[0])
	if tuned < 1.1 || f.Casts[ram] < 25 {
		t.Errorf("%.1f Rams are worth %.2f of a Vanguard's, want more", f.Casts[ram], tuned)
	}
}

// Reprisal asks for an opening, which Centurion Strike gives with Supremacy, and gives Energy.
func TestReprisalNeedsAnOpening(t *testing.T) {
	if f := Run(t, Priority(class.Build(t, guardian.SpecGladiator, None), Cast(reprisal)), 5); f.Casts[reprisal] != 0 {
		t.Errorf("%.1f Reprisals with nothing to allow them", f.Casts[reprisal])
	}
	f := Run(t, Priority(class.Build(t, guardian.SpecGladiator, Only(centurionTalent, 504140)), Cast(centurion), Cast(reprisal)), 20)
	if f.Casts[centurion] < 10 || !Near(f.Casts[reprisal], f.Casts[centurion], 0.03) {
		t.Errorf("%.1f Reprisals for %.1f Centurion Strikes, want one each", f.Casts[reprisal], f.Casts[centurion])
	}
}

// Reprisal is cast while the GCD runs, the moment Centurion Strike opens the target, and its GCD of a second
// doesn't stretch Centurion Strike's.
func TestReprisalIgnoresTheGCD(t *testing.T) {
	player := Priority(class.Build(t, guardian.SpecGladiator, Only(centurionTalent, 504140)), Cast(centurion), Cast(reprisal), Cast(sweep))
	casts := regexp.MustCompile(`^\[(-?[\d.]+)\] \[[^]]*\] Casting \{SpellID: (\d+)\}`)
	var at []string
	for _, line := range strings.Split(firstLog(t, player), "\n") {
		if m := casts.FindStringSubmatch(line); m != nil {
			at = append(at, m[2]+"@"+m[1])
		}
	}
	want := []string{fmt.Sprint(centurion, "@0.00"), fmt.Sprint(reprisal, "@0.00"), fmt.Sprint(sweep, "@1.50")}
	if len(at) < 3 || !slices.Equal(at[:3], want) {
		t.Errorf("first casts %v, want %v", at[:min(3, len(at))], want)
	}
}

// firstLog is the log of the player's first fight with the default raid boss.
func firstLog(t *testing.T, player *proto.Player) string {
	t.Helper()
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(player, nil, nil, nil), Encounter: core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, Debug: true},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	return result.Logs
}

// Centurion Strike brings three swings with a sword, and strikes again with a polearm.
func TestCenturionStrikeKnowsItsWeapon(t *testing.T) {
	with := Run(t, Priority(class.Build(t, guardian.SpecGladiator, Only(centurionTalent)), Cast(centurion)), 50)
	without := Run(t, Priority(class.Build(t, guardian.SpecGladiator, Only(centurionTalent)), Cast(hammer)), 50)
	landed := with.Landed(centurion)
	if got := (with.Casts[0] - without.Casts[0]) / landed; landed < 10 || !(got >= 2.6 && got <= 3.2) {
		t.Errorf("%.2f swings for each Centurion Strike, want 3", got)
	}
	axe := Run(t, Priority(class.Wearing(t, guardian.SpecGladiator, Only(centurionTalent), Leather+"214143.1389227.0"), Cast(centurion)), 20)
	if axe.Casts[centurion] < 10 || axe.Hits[centurion] != 0 {
		t.Errorf("%.2f Centurion Strikes with an axe don't crit", axe.Hits[centurion])
	}
}

// Deadly Blow bleeds for 40% of the blow, and PvE Power's share of that.
func TestDeadlyBlow(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecGladiator, Only(706807)), Cast(centurion)), 50)
	if got := f.Damage[bleed] / f.Damage[centurion]; got < 0.38 || got > 0.48 {
		t.Errorf("it bleeds for %.0f%%, want 40%% and PvE Power's", 100*got)
	}
}

// Calculated Strike deals 2% of the weapon's damage for each Energy there was.
func TestCalculatedStrike(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecGladiator, Only(705341)), Cast(sweep)), 50)
	if !Near(f.Casts[calculated], f.Landed(sweep), 0.01) {
		t.Errorf("%.1f strikes for %.1f hits of Broad Sweep", f.Casts[calculated], f.Landed(sweep))
	}
	// Broad Sweep costs 50, so there are 50 to 60 Energy: a bit more than a swing.
	per, swing := f.Damage[calculated]/f.Landed(calculated), f.Damage[0]/f.Landed(0)
	if per < 0.9*swing || per > 1.4*swing {
		t.Errorf("each deals %.0f, and a swing %.0f", per, swing)
	}
}

// Twenty crits are five times the weapon's damage with the next swing.
func TestFavor(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecGladiator, None), Cast(sweep)), 200)
	crits := f.Crits[0] + f.Crits[sweep]
	if got := crits / f.Casts[favor]; got < 18 || got > 30 {
		t.Errorf("a blow of Favor for every %.1f crits, want 20", got)
	}
	if per, swing := f.Damage[favor]/f.Landed(favor), f.Damage[0]/f.Landed(0); per < 4.2*swing || per > 6*swing {
		t.Errorf("each deals %.0f, want five times a swing's %.0f", per, swing)
	}
}

// Peril deals a tenth of attack power a stack when Pulverize takes it.
func TestPeril(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecVanguard, Only(arena)), Cast(arena), Cast(pulverize)), 50)
	if f.Casts[perilHit] < 10 || f.Casts[arena] < 5 {
		t.Errorf("%.1f gorings from %.1f Glorious Arenas", f.Casts[perilHit], f.Casts[arena])
	}
}

// Every third Ballad of the Conqueror is a Sound of War.
func TestTempo(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecInspiration, None), Cast(pulverize)), 20)
	if f.Casts[pulverize] != 0 || !Near(f.Casts[conqueror]/f.Casts[sound], 3, 0.05) {
		t.Errorf("%.1f Ballads, %.1f Pulverizes and %.1f Sounds of War", f.Casts[conqueror], f.Casts[pulverize], f.Casts[sound])
	}
}

// Harrowing Melody asks for Line Formation, which the character can change to.
func TestMelodyNeedsLineFormation(t *testing.T) {
	build := class.Build(t, guardian.SpecInspiration, Only(melody))
	if f := Run(t, Priority(build, Cast(melody)), 5); f.Casts[melody] != 0 {
		t.Errorf("%.1f Harrowing Melodies in Assault Formation", f.Casts[melody])
	}
	f := Run(t, Priority(build, Cast(line), Cast(melody), Cast(pulverize)), 5)
	if f.Casts[line] != 1 || f.Casts[melody] < 11 || f.Uptime[assault] > 5 {
		t.Errorf("%.1f Melodies after %.1f changes, with Assault Formation up for %.0f s", f.Casts[melody], f.Casts[line], f.Uptime[assault])
	}
}

// Reverberations strengthens three melee attacks after each Ram.
func TestReverberations(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecInspiration, Only(520650)), Cast(ram), Cast(pulverize)), 20)
	if !Near(f.Casts[ringing], 3*f.Casts[ram], 0.08) {
		t.Errorf("%.1f for %.1f Rams, want three each", f.Casts[ringing], f.Casts[ram])
	}
}

// One cast after a Sound of War echoes, for 15% of its damage and PvE Power's share.
func TestEchoesOfWar(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecInspiration, Only(704539)), Cast(pulverize)), 50)
	per := f.Damage[echoes] / f.Casts[echoes] / (f.Damage[conqueror] / f.Landed(conqueror))
	if !Near(f.Casts[echoes], f.Casts[sound], 0.12) || per < 0.15 || per > 0.20 {
		t.Errorf("%.1f echoes of %.0f%% for %.1f Sounds of War", f.Casts[echoes], 100*per, f.Casts[sound])
	}
}

// One Standard stands at a time. Valiance strikes every 2 sec for 20, and as it's planted.
func TestStandards(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecVanguard, None), Line{ID: supremacy, Without: rallied}), 5)
	if f.Casts[supremacy] > 2 || f.Uptime[rallied] < 295 {
		t.Errorf("Standard of Supremacy planted %.1f times, up for %.0f s", f.Casts[supremacy], f.Uptime[rallied])
	}
	one := RunOn(t, Priority(class.Build(t, guardian.SpecVanguard, None), Cast(valiance)), 5, Enemies(2, proto.MobType_MobTypeHumanoid))
	// It's planted again every 5 sec, which leaves it three blows on each enemy.
	if got := one.Casts[standard] / one.Casts[valiance]; got < 5.5 || got > 6.5 {
		t.Errorf("%.1f blows for each Standard of Valiance planted, want six", got)
	}
}

// Heavy Blow asks for nothing, and Hammer of the Law strikes in the same moment.
func TestVanguard(t *testing.T) {
	f := Run(t, Priority(class.Build(t, guardian.SpecVanguard, Only(803129, 704418)), Cast(hammer), Cast(heavyBlow)), 20)
	if f.Casts[hammer] != 8 || f.Casts[heavyBlow] < 28 {
		t.Errorf("%.1f Hammers and %.1f Heavy Blows, want 8 and 29", f.Casts[hammer], f.Casts[heavyBlow])
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }
