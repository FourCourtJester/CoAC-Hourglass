package webdata_test

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// TestSpecDump prints a spec's talent tree with what the sim needs to build it: each talent's rank
// spells and tooltip, and for each rank spell, and the spells its effects trigger, the effects,
// cooldown, duration, proc row, coefficients and server scripts, from the site's data (every class's
// spells, not the test fixtures'). It's the first step of a new spec (docs/adding-a-spec.md); it
// only runs when asked:
//
//	SPEC=60 CLASS=31 go test ./coac/webdata -run TestSpecDump -v > /tmp/mk.txt
//
// CLASS defaults to the Primalist, 31. TREE=class prints the class tree, which the class's specs share.
func TestSpecDump(t *testing.T) {
	specID, err := strconv.Atoi(os.Getenv("SPEC"))
	if err != nil {
		t.Skip("set SPEC to a spec ID to dump its tree")
	}
	classID := 31
	if c, err := strconv.Atoi(os.Getenv("CLASS")); err == nil {
		classID = c
	}
	webdata.Load()
	data, spells := coac.SimData()
	classTree, tree := coac.Trees(data.Class(classID), specID)
	if os.Getenv("TREE") == "class" {
		tree = classTree
	}
	if len(tree) == 0 {
		t.Fatalf("class %d has no tree for spec %d", classID, specID)
	}
	var b strings.Builder
	var all []string
	for _, ti := range tree {
		var ids []string
		for _, r := range ti.Ranks {
			ids = append(ids, strconv.Itoa(r.Spell))
			all = append(all, strconv.Itoa(r.Spell))
		}
		fmt.Fprintf(&b, "\n## %s [%s]\n%s\n", ti.Name, strings.Join(ids, " "), strings.TrimSpace(ti.Ranks[len(ti.Ranks)-1].Text))
		seen := map[int]bool{}
		for _, r := range ti.Ranks {
			dumpSpell(&b, spells, r.Spell, 0, seen)
		}
	}
	fmt.Printf("# Spec %d: %d talents\n\nRank spells, for the coverage test:\n%s\n%s", specID, len(tree), strings.Join(all, " "), b.String())
}

func dumpSpell(b *strings.Builder, d *coac.SpellData, id, depth int, seen map[int]bool) {
	if seen[id] || depth > 2 {
		return
	}
	seen[id] = true
	pad := strings.Repeat("  ", depth)
	s := d.Spells[id]
	if s == nil {
		fmt.Fprintf(b, "%s- %d: not in the data\n", pad, id)
		return
	}
	fmt.Fprintf(b, "%s- %d %s: cd %d ms, category %d (%d ms), cast %d ms, duration %d ms, family %d %x\n",
		pad, id, s.SpellName, s.RecoveryTime, s.Category, s.CategoryRecoveryTime, s.CastTimeMs(), s.DurationMs(), s.SpellFamilyName, s.SpellFamilyFlags)
	for _, e := range s.Effects() {
		fmt.Fprintf(b, "%s  e%d type %d aura %d value %d (+%d) misc %d/%d trigger %d period %d mask %x\n",
			pad, e.Index, e.Type, e.Aura, e.Value(), e.DieSides, e.Misc, e.MiscB, e.Trigger, e.Amplitude, e.ClassMask)
	}
	if p := d.Proc(id); p != nil {
		fmt.Fprintf(b, "%s  proc: flags %#x phase %d hit %#x chance %v charges %d family %d mask %x\n",
			pad, p.ProcFlags, p.SpellPhaseMask, p.HitMask, p.Chance, p.Charges, p.SpellFamilyName, p.FamilyMask())
	}
	if bonus := d.Bonus(id); bonus != nil {
		fmt.Fprintf(b, "%s  bonus: %+v\n", pad, *bonus)
	}
	if sc := d.Scripts(id); len(sc) > 0 {
		fmt.Fprintf(b, "%s  scripts: %s\n", pad, strings.Join(sc, ", "))
	}
	for _, e := range s.Effects() {
		if e.Trigger != 0 {
			dumpSpell(b, d, e.Trigger, depth+1, seen)
		}
	}
}
