package primalist

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core/proto"
)

func init() {
	RegisterWildwalker()
	RegisterMountainKing()
	RegisterGeomancy()
}

// The other three specs, each with its Player message.
var otherSpecs = []struct {
	name string
	id   int
	spec func(*proto.Player)
}{
	{"Wildwalker", WildwalkerSpecID, func(p *proto.Player) {
		p.Spec = &proto.Player_Wildwalker{Wildwalker: &proto.Wildwalker{Options: &proto.Wildwalker_Options{}}}
	}},
	{"Mountain King", MountainKingSpecID, func(p *proto.Player) {
		p.Spec = &proto.Player_MountainKing{MountainKing: &proto.MountainKing{Options: &proto.MountainKing_Options{}}}
	}},
	{"Geomancy", GeomancySpecID, func(p *proto.Player) {
		p.Spec = &proto.Player_Geomancy{Geomancy: &proto.Geomancy{Options: &proto.Geomancy_Options{}}}
	}},
}

// specTalents are the talent tree entries of a spec's tree: with all, every talent at its top rank
// (both of each choice); without, the first of each choice, at top rank.
func specTalents(t *testing.T, specID int, all bool) []string {
	t.Helper()
	_, data, _ := coactest.Ekawa(t)
	cls := data.Class(ClassID)
	_, tree := coac.Trees(cls, specID)
	partners := coac.ChoicePairs(tree)
	taken := map[int]bool{}
	var out []string
	for _, ti := range tree {
		if !all {
			if p := partners[ti.ID]; p != nil && taken[p.ID] {
				continue
			}
		}
		taken[ti.ID] = true
		out = append(out, fmt.Sprintf("%d-%d", ti.ID, len(ti.Ranks)))
	}
	return out
}

// specPlayer is Ekawa as a player of another Primalist spec: her gear and class tree, the spec's
// tree in place of Grovekeeper's (specTalents), and no track.
func specPlayer(t *testing.T, specID int, spec func(*proto.Player), all bool) *proto.Player {
	t.Helper()
	_, data, _ := coactest.Ekawa(t)
	cls := data.Class(ClassID)
	grovekeeper := map[string]bool{}
	for _, ti := range cls.Talents {
		if ti.Spec == GrovekeeperSpecID {
			grovekeeper[fmt.Sprint(ti.ID)] = true
		}
	}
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
		if !grovekeeper[strings.SplitN(part, "-", 2)[0]] {
			parts = append(parts, part)
		}
	}
	parts = append(parts, specTalents(t, specID, all)...)
	link = link[:m[4]] + strings.Join(parts, "_") + link[m[5]:]
	link = regexp.MustCompile(`([?&]s=)\d+`).ReplaceAllString(link, fmt.Sprintf("${1}%d", specID))
	link = regexp.MustCompile(`([?&]c=)[^&]*`).ReplaceAllString(link, "${1}PRIMALIST")

	player := ekawa(t, nil)
	webdata.Load()
	player.Coac = &proto.CoacPlayer{Link: link}
	spec(player)
	return player
}

// Each spec builds, with every talent of its tree, and fights its default rotation.
func TestOtherSpecsBuild(t *testing.T) {
	for _, s := range otherSpecs {
		t.Run(s.name, func(t *testing.T) {
			for _, all := range []bool{false, true} {
				player := specPlayer(t, s.id, s.spec, all)
				g := built(t, player)
				if g.Coac.SpecID != s.id {
					t.Fatalf("spec %d, want %d", g.Coac.SpecID, s.id)
				}
				report := g.RotationUnit().Build(false)
				var skipped []string
				for _, sk := range report.Skipped {
					skipped = append(skipped, sk.Rule.Spell+": "+sk.Reason)
				}
				slices.Sort(skipped)
				t.Logf("all=%v rotation: %d actions; skipped %v", all, len(report.Rotation.PriorityList), skipped)
				metrics := simAttacked(t, player, 20, 180, false)
				t.Logf("all=%v DPS %.0f", all, metrics.Dps.Avg)
				for _, a := range metrics.Actions {
					var dmg float64
					for _, tg := range a.Targets {
						dmg += tg.Damage
					}
					t.Logf("  %v: %.0f", a.Id, dmg/20)
				}
				for _, u := range g.Unmodeled {
					t.Logf("  unmodeled: %+v", u)
				}
			}
		})
	}
}
