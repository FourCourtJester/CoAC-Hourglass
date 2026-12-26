package primalist

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// A spell that a hit could interrupt starts both hands' swings over once it's cast, instant or not, and
// no weapon swings during a cast (Spell::_cast, Player::Update). The off hand starts half a main hand
// swing behind.
func TestSpellsRestartSwings(t *testing.T) {
	// Her hands swing every 1.33 and 1.17 sec with nothing but her own haste, sooner with a proc.
	const shortest = 0.8
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 180
	encounter.Targets = []*proto.Target{dynamicDummy()}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(ekawaAddon(t), nil, nil, nil), Encounter: encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 3, Debug: true},
	})
	cast := regexp.MustCompile(`\[([\d.]+)\] \[Primal Ekawa \(#1\)\] Casting \{(\w+): (\d+)(?:, Tag: (\d))?\}.*Cast Time = ([\d.]+)(m?s)`)
	var restarted, busyUntil, firstOff float64
	waves, casts := 0, 0
	for _, line := range strings.Split(result.Logs, "\n") {
		m := cast.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		at, _ := strconv.ParseFloat(m[1], 64)
		length, _ := strconv.ParseFloat(m[5], 64)
		if m[6] == "ms" {
			length /= 1000
		}
		id, _ := strconv.Atoi(m[3])
		switch {
		case m[2] == "OtherID" && id == int(proto.OtherAction_OtherActionAttack):
			if at < busyUntil {
				t.Errorf("a swing at %.2f, in a cast to %.2f", at, busyUntil)
			}
			if restarted > 0 && at < restarted+shortest {
				t.Errorf("a swing at %.2f, after a spell started them over at %.2f", at, restarted)
			}
			if m[4] == "2" && firstOff == 0 {
				firstOff = at
			}
		case id == 572878: // Seismic Wave, an instant
			waves++
			restarted = at
		case length > 0:
			casts++
			busyUntil = at + length - 0.01
			restarted = at + length
		}
	}
	if waves < 10 || casts < 3 {
		t.Errorf("%d Seismic Waves and %d casts, too few to tell", waves, casts)
	}
	if firstOff < 0.4 {
		t.Errorf("the off hand's first swing is at %.2f, want it well behind the main hand's", firstOff)
	}
}

// What the server's data has each kind of spell do to the swings.
func TestSwingEffects(t *testing.T) {
	webdata.Load()
	_, data := coac.SimData()
	for _, c := range []struct {
		name  string
		id    int
		want  core.SwingEffect
		lasts bool
	}{
		{name: "Seismic Wave", id: 572878, want: core.SwingEffect{Reset: true}},
		{name: "Geode Barrage, which a proc can make instant", id: 502776, want: core.SwingEffect{Reset: true, CastTime: true}},
		{name: "Brutal Swing, which takes a swing's place", id: 501001, want: core.SwingEffect{CastTime: true}},
		{name: "Carve, a channel", id: 800206, want: core.SwingEffect{Reset: true}, lasts: true},
		{name: "Sunslam, a channel", id: 807973, lasts: true},
		{name: "Sixfold Shot, a channel that shots go on through", id: 807364, want: core.SwingEffect{Pause: true}, lasts: true},
		{name: "Steady Shot, a cast that shots go on through", id: 56641, want: core.SwingEffect{CastTime: true, Pause: true}},
	} {
		got := data.Spell(c.id).Swings()
		if (got.Channel > 0) != c.lasts {
			t.Errorf("%s holds the swings for %v", c.name, got.Channel)
		}
		got.Channel = 0
		c.want.StopsWand = true // as every spell cast by hand does
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
