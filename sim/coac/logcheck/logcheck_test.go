package logcheck

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/coac/combatlog"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// A line of the sim's own log: when, whose, on whom, and what.
var simLine = regexp.MustCompile(`^\[(-?[\d.]+)\] \[([^\]]+)\] (.*)$`)

var (
	casting  = regexp.MustCompile(`^Casting \{SpellID: (\d+)[^}]*\} \(Cost = [\d.]+, Cast Time = ([^,]+),`)
	castDone = regexp.MustCompile(`^Completed cast \{SpellID: (\d+)`)
	struck   = regexp.MustCompile(`^\[Target 1\] \{(SpellID|OtherID): (\d+)[^}]*\} (tick )?(Hit|Crit|Glance|Miss|Dodge|Parry)(?: for ([\d.]+) damage)?`)
)

// gameLog is the sim's fight as the game's client would have logged it, with the minions summoned as they first act.
func gameLog(t *testing.T, simLog string) string {
	t.Helper()
	const me, dummy = `0x0700000000000001,"Tester",0x511`, `0xF130007E92000001,"Training Dummy",0xa48`
	began := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	var b strings.Builder
	minions := map[string]string{}
	for _, line := range strings.Split(simLog, "\n") {
		m := simLine.FindStringSubmatch(line)
		if m == nil || strings.HasPrefix(m[2], "Target") {
			continue
		}
		secs, _ := strconv.ParseFloat(m[1], 64)
		at := began.Add(time.Duration(secs * float64(time.Second))).Format("1/2 15:04:05.000")
		src := me
		if _, name, ok := strings.Cut(m[2], " - "); ok {
			if minions[name] == "" {
				minions[name] = fmt.Sprintf(`0xF1300000000%05d,"%s",0x2111`, len(minions)+1, name)
				fmt.Fprintf(&b, "%s  SPELL_SUMMON,%s,%s,1,\"Summon\",0x20\n", at, me, minions[name])
			}
			src = minions[name]
		}
		if c := casting.FindStringSubmatch(m[3]); c != nil && c[2] != "0s" {
			fmt.Fprintf(&b, "%s  SPELL_CAST_START,%s,0x0000000000000000,nil,0x80000000,%s,\"Spell\",0x1\n", at, src, c[1])
		}
		if c := castDone.FindStringSubmatch(m[3]); c != nil {
			fmt.Fprintf(&b, "%s  SPELL_CAST_SUCCESS,%s,%s,%s,\"Spell\",0x1\n", at, src, dummy, c[1])
		}
		h := struck.FindStringSubmatch(m[3])
		if h == nil {
			continue
		}
		prefix, spell := "SPELL", h[2]+`,"Spell",0x1,`
		switch {
		case h[1] == "OtherID":
			prefix, spell = "SWING", ""
		case h[3] != "":
			prefix = "SPELL_PERIODIC"
		}
		if h[5] == "" {
			fmt.Fprintf(&b, "%s  %s_MISSED,%s,%s,%s%s\n", at, prefix, src, dummy, spell, strings.ToUpper(h[4]))
			continue
		}
		amount, _ := strconv.ParseFloat(h[5], 64)
		flags := map[string]string{"Hit": "nil,nil,nil", "Crit": "1,nil,nil", "Glance": "nil,1,nil"}[h[4]]
		fmt.Fprintf(&b, "%s  %s_DAMAGE,%s,%s,%s%.0f,0,1,0,0,0,%s\n", at, prefix, src, dummy, spell, amount, flags)
	}
	return b.String()
}

// fights has a class's spec fight the dummy in the sim once, and its fight read back from the game's kind of log.
func fights(t *testing.T, class, spec int, gear string) (fight *combatlog.Fight, link string, dps float64) {
	t.Helper()
	player := classtest.Class{ID: class}.Wearing(t, spec, classtest.Every, gear)
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets[0].Level = DummyLevel
	encounter.Targets[0].Stats[proto.Stat_StatArmor] = DummyArmor
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 7, DebugFirstIteration: true},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	read, err := combatlog.Read(strings.NewReader(gameLog(t, result.Logs)), combatlog.Options{})
	if err != nil || len(read) != 1 {
		t.Fatalf("%d fights, %v", len(read), err)
	}
	return read[0], player.Coac.Link, result.RaidMetrics.Parties[0].Players[0].Dps.Avg
}

// A fight of the sim's own, through the game's kind of log and back, comes out as the same fight: its damage, its casts
// and what each spell deals. Riftblade swings two weapons, Death's damage is mostly its minions', and Infernal casts.
func TestRoundTrip(t *testing.T) {
	for _, c := range []struct {
		name        string
		class, spec int
		gear        string
		minions     bool
	}{
		{"Riftblade", 32, 63, classtest.Leather + classtest.Maces, false},
		{"Death", 23, 34, classtest.Cloth + classtest.Wand, true},
		{"Infernal", 14, 7, classtest.Cloth + classtest.Wand, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			fight, link, dps := fights(t, c.class, c.spec, c.gear)
			if off := fight.DPS()/dps - 1; math.Abs(off) > 0.02 {
				t.Errorf("the log has %.0f DPS of the sim's %.0f", fight.DPS(), dps)
			}
			if (len(fight.Minions) > 0) != c.minions || c.minions && fight.MinionDamage() < fight.Damage()*0.2 {
				t.Errorf("%d kinds of minions, with %.0f damage beside the character's %.0f", len(fight.Minions), fight.MinionDamage(), fight.Damage())
			}

			check, err := Run(fight, Options{Link: link, Iterations: 200})
			if err != nil {
				t.Fatal(err)
			}
			if at, of := check.atSimsDamage(); math.Abs(at/of-1) > 0.08 || of < 0.9*(fight.Damage()+fight.MinionDamage()) {
				t.Errorf("at the sim's averages the log has %.3f of its damage, over %.2f of it", at/of, of/(fight.Damage()+fight.MinionDamage()))
			}
			if off := check.player().Dps.Avg/fight.DPS() - 1; math.Abs(off) > 0.25 {
				t.Errorf("the replay has %.0f DPS of the log's %.0f", check.player().Dps.Avg, fight.DPS())
			}
			own, _ := check.simmed()
			for id, l := range fromLog(fight.Spells) {
				s := own[id]
				if id == combatlog.MeleeID || l.casts < 20 || s.casts == 0 {
					continue
				}
				if math.Abs(s.casts/l.casts-1) > 0.4 {
					t.Errorf("spell %d is cast %.1f times, and %.0f in the log", id, s.casts, l.casts)
				}
			}
			if report := check.Report(); !strings.Contains(report, "## Spells") || strings.Contains(report, "## Pets") != c.minions {
				t.Errorf("the report lacks a table:\n%s", report)
			}
		})
	}
}
