package coac

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
)

// Ported from Masterwork's src/planner/talentTree.test.ts and talents.test.ts. Masterwork asks
// whether a talent can take another rank (addBlock); Hourglass only imports builds, so the same
// rules are checked through what a build breaks.

func ip(n int) *int { return &n }

func ranks(n int) []TalentRank {
	out := make([]TalentRank, n)
	for i := range out {
		out[i] = TalentRank{Spell: i + 1}
	}
	return out
}

func talent(t TalentInfo) *TalentInfo {
	if t.Name == "" {
		t.Name = fmt.Sprintf("T%d", t.ID)
	}
	if t.Ranks == nil {
		t.Ranks = ranks(1)
	}
	return &t
}

func byID(cls *ClassInfo, id int) *TalentInfo {
	for _, t := range cls.Talents {
		if t.ID == id {
			return t
		}
	}
	panic(fmt.Sprintf("no talent %d", id))
}

func problemKinds(problems []TalentProblem) []string {
	var out []string
	for _, p := range problems {
		out = append(out, p.Kind)
	}
	return out
}

func activeIDs(active []LearnedTalent) []string {
	var out []string
	for _, a := range active {
		out = append(out, fmt.Sprintf("%d@%d", a.Talent.ID, a.Rank))
	}
	return out
}

var barbarian = &ClassInfo{
	ID:           12,
	Name:         "Barbarian",
	TalentPoints: &TalentPoints{Class: 6, Spec: 5},
	Talents: []*TalentInfo{
		// Class tree: top row, then a row unlocking after 3 points.
		talent(TalentInfo{ID: 1, Cost: 1, Ranks: ranks(3)}),
		talent(TalentInfo{ID: 2, Cost: 2}),
		talent(TalentInfo{ID: 3, Cost: 1, Unlock: 3, Requires: []int{1}}),
		// The spec's signature, in the class tree.
		talent(TalentInfo{ID: 4, Cost: 1, Signature: []int{7}}),
		// Spec tree: its identity passive, a bought talent, and one granted once that is learned.
		talent(TalentInfo{ID: 10, Spec: 7, Automatic: true}),
		talent(TalentInfo{ID: 11, Spec: 7, Cost: 2, Ranks: ranks(2)}),
		talent(TalentInfo{ID: 12, Spec: 7, Automatic: true, Requires: []int{11}}),
		talent(TalentInfo{ID: 13, Spec: 7, Cost: 1, Unlock: 4}),
		// Another spec's.
		talent(TalentInfo{ID: 20, Spec: 8, Cost: 1}),
	},
}

func TestSignatureAndGranted(t *testing.T) {
	tree := NewTalentTree(barbarian, 7, nil)
	if tree.Rank(byID(barbarian, 4)) != 1 || tree.Spent("class") != 1 {
		t.Errorf("the signature should come with the spec, out of the class points")
	}
	if tree.Rank(byID(barbarian, 10)) != 1 || tree.Rank(byID(barbarian, 12)) != 0 {
		t.Errorf("the spec passive is granted; Talent 12 waits for Talent 11")
	}
	// Another spec's signature is bought like any talent.
	if NewTalentTree(barbarian, 8, nil).Rank(byID(barbarian, 4)) != 0 {
		t.Errorf("another spec's signature isn't learned")
	}
	if NewTalentTree(barbarian, 7, map[int]int{11: 1}).Rank(byID(barbarian, 12)) != 1 {
		t.Errorf("a talent is granted once what it needs is learned")
	}
}

func TestUnlockAndRequires(t *testing.T) {
	t3 := byID(barbarian, 3)
	// 1 point in Talent 1 and 1 in the signature: one more to go.
	tree := NewTalentTree(barbarian, 7, map[int]int{1: 1})
	if got := tree.MissingToUnlock(t3, tree.Ranks); got != 1 {
		t.Errorf("missing to unlock: got %d, want 1", got)
	}
	tree = NewTalentTree(barbarian, 7, map[int]int{1: 2})
	if got := tree.MissingToUnlock(t3, tree.Ranks); got != 0 {
		t.Errorf("missing to unlock: got %d, want 0", got)
	}
	// Points in the spec tree don't unlock the class tree's rows.
	tree = NewTalentTree(barbarian, 7, map[int]int{11: 2})
	if got := tree.MissingToUnlock(t3, tree.Ranks); got != 2 {
		t.Errorf("missing to unlock: got %d, want 2", got)
	}
	tree = NewTalentTree(barbarian, 7, map[int]int{2: 1})
	if got := tree.MissingRequired(t3, tree.Ranks); !slices.Equal(got, []string{"T1"}) {
		t.Errorf("missing required: got %v", got)
	}
	tree = NewTalentTree(barbarian, 7, map[int]int{1: 3, 2: 1})
	if tree.Spent("class") != 6 || len(tree.Problems()) != 0 {
		t.Errorf("6 of 6 points: spent %d, problems %v", tree.Spent("class"), tree.Problems())
	}
	// A rank past the top counts as the top rank.
	if NewTalentTree(barbarian, 7, map[int]int{1: 5}).Rank(byID(barbarian, 1)) != 3 {
		t.Errorf("rank past the top")
	}
}

func TestProblemsOfASavedBuild(t *testing.T) {
	// 3 + 2 + 1 + the signature: 7 of 6 points.
	got := NewTalentTree(barbarian, 7, map[int]int{3: 1, 1: 3, 2: 1}).Problems()
	want := []TalentProblem{{Kind: ProblemPoints, Tree: "class", Spent: 7, Points: 6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := problemKinds(NewTalentTree(barbarian, 7, map[int]int{3: 1}).Problems()); !slices.Equal(got, []string{ProblemRequires, ProblemUnlock}) {
		t.Errorf("got %v", got)
	}
	// The spec tree: Talent 13 unlocks after 4 points.
	if got := problemKinds(NewTalentTree(barbarian, 7, map[int]int{11: 1, 13: 1}).Problems()); !slices.Equal(got, []string{ProblemUnlock}) {
		t.Errorf("got %v", got)
	}
	if got := NewTalentTree(barbarian, 7, map[int]int{11: 2, 13: 1}).Problems(); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestRowAboveAGate(t *testing.T) {
	gated := &ClassInfo{ID: 12, Name: "Barbarian", TalentPoints: &TalentPoints{Class: 6}, Talents: []*TalentInfo{
		talent(TalentInfo{ID: 1, Cost: 1, Row: ip(0), Ranks: ranks(3)}),
		talent(TalentInfo{ID: 2, Cost: 1, Row: ip(1), Unlock: 2, Ranks: ranks(2)}),
		talent(TalentInfo{ID: 3, Cost: 1, Row: ip(2), Unlock: 2}),
	}}
	t3 := gated.Talents[2]
	tree := NewTalentTree(gated, 0, map[int]int{1: 2})
	if !tree.MissingRowAbove(t3, tree.Ranks) {
		t.Errorf("row 2 needs a point in row 1")
	}
	tree = NewTalentTree(gated, 0, map[int]int{1: 2, 2: 1})
	if tree.MissingRowAbove(t3, tree.Ranks) {
		t.Errorf("row 1 has its point")
	}
	got := NewTalentTree(gated, 0, map[int]int{1: 2, 3: 1}).Problems()
	if want := []TalentProblem{{Kind: ProblemRow, Talent: t3}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestLinesLeadingToATalent(t *testing.T) {
	lines := &ClassInfo{ID: 12, Name: "Barbarian", TalentPoints: &TalentPoints{Class: 6}, Talents: []*TalentInfo{
		talent(TalentInfo{ID: 1, Cost: 1, Row: ip(0), Column: ip(0)}),
		talent(TalentInfo{ID: 2, Cost: 1, Row: ip(0), Column: ip(2)}),
		// A choice below Talent 1, and one Talents 1 and 2 both lead to.
		talent(TalentInfo{ID: 3, Cost: 1, Row: ip(1), Column: ip(0), Connects: []int{1}}),
		talent(TalentInfo{ID: 4, Cost: 1, Row: ip(1), Column: ip(0), Connects: []int{1}}),
		talent(TalentInfo{ID: 5, Cost: 1, Row: ip(1), Column: ip(1), Connects: []int{1, 2}}),
		// Below the choice: either of it leads on.
		talent(TalentInfo{ID: 6, Cost: 1, Row: ip(2), Column: ip(0), Connects: []int{3}}),
	}}
	tl := func(id int) *TalentInfo { return byID(lines, id) }
	missing := func(chosen map[int]int, id int) []string {
		tree := NewTalentTree(lines, 0, chosen)
		return tree.MissingParent(tl(id), tree.Ranks)
	}
	cases := []struct {
		chosen map[int]int
		id     int
		want   []string
	}{
		{nil, 1, nil},
		{nil, 3, []string{"T1"}},
		{nil, 4, []string{"T1"}},
		{nil, 5, []string{"T1", "T2"}},
		{map[int]int{2: 1}, 5, nil},
		{map[int]int{2: 1}, 3, []string{"T1"}},
		// Either talent of a choice leads on from it.
		{map[int]int{1: 1, 4: 1}, 6, nil},
	}
	for _, c := range cases {
		if got := missing(c.chosen, c.id); !slices.Equal(got, c.want) {
			t.Errorf("%v, T%d: got %v, want %v", c.chosen, c.id, got, c.want)
		}
	}
	got := NewTalentTree(lines, 0, map[int]int{3: 1}).Problems()
	if want := []TalentProblem{{Kind: ProblemParent, Talent: tl(3), Names: []string{"T1"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestAChoiceOfTwo(t *testing.T) {
	pair := &ClassInfo{ID: 12, Name: "Barbarian", TalentPoints: &TalentPoints{Class: 4}, Talents: []*TalentInfo{
		talent(TalentInfo{ID: 1, Cost: 1, Row: ip(0), Column: ip(0)}),
		talent(TalentInfo{ID: 2, Cost: 1, Row: ip(0), Column: ip(0)}),
		talent(TalentInfo{ID: 3, Cost: 1, Row: ip(0), Column: ip(1), Ranks: ranks(2)}),
		// The next row, unlocking after 1 point spent on the top row.
		talent(TalentInfo{ID: 4, Cost: 1, Row: ip(1), Column: ip(0), Unlock: 1}),
	}}
	tree := NewTalentTree(pair, 0, map[int]int{1: 1})
	if tree.Partner(pair.Talents[0]) != pair.Talents[1] || tree.Partner(pair.Talents[2]) != nil {
		t.Errorf("Talents 1 and 2 are a pair, Talent 3 is alone")
	}
	got := NewTalentTree(pair, 0, map[int]int{1: 1, 2: 1}).Problems()
	if want := []TalentProblem{{Kind: ProblemChoice, Talent: pair.Talents[0], Other: pair.Talents[1]}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	// Swapped for the other, the row below keeps its point.
	if got := NewTalentTree(pair, 0, map[int]int{2: 1, 4: 1}).Problems(); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestASupportTrack(t *testing.T) {
	support := &ClassInfo{ID: 12, Name: "Barbarian", Talents: []*TalentInfo{
		talent(TalentInfo{ID: 10, Name: "Presence", Spec: 7, ChoiceGroup: 3, Level: 20}),
		talent(TalentInfo{ID: 11, Name: "Other aura", Spec: 7, ChoiceGroup: 3, Level: 20}),
		talent(TalentInfo{ID: 12, Name: "Growth", Spec: 7, ChoiceGroup: 2, Level: 10}),
		talent(TalentInfo{ID: 13, Name: "Other spec's", Spec: 8, ChoiceGroup: 4, Level: 10}),
	}}
	if _, specTree := Trees(support, 7); len(specTree) != 0 {
		t.Errorf("the track isn't in the spec tree")
	}
	var tiers []string
	for _, tier := range TrackTiers(support, 7) {
		var ids []int
		for _, o := range tier.Options {
			ids = append(ids, o.ID)
		}
		tiers = append(tiers, fmt.Sprint(tier.Level, ids))
	}
	if want := []string{"10 [12]", "20 [10 11]"}; !slices.Equal(tiers, want) {
		t.Errorf("tiers: got %v, want %v", tiers, want)
	}
	cases := []struct {
		chosen map[int]int
		want   []string
	}{
		{nil, nil},
		{map[int]int{10: 1}, []string{"10@1"}},
		// One option per tier: the first in the data counts.
		{map[int]int{10: 1, 11: 1}, []string{"10@1"}},
		{map[int]int{11: 1, 12: 1}, []string{"12@1", "11@1"}},
		{map[int]int{13: 1}, nil},
	}
	for _, c := range cases {
		if got := activeIDs(ActiveTalents(support, 7, c.chosen)); !slices.Equal(got, c.want) {
			t.Errorf("%v: got %v, want %v", c.chosen, got, c.want)
		}
	}
}

func TestActiveTalents(t *testing.T) {
	cls := &ClassInfo{ID: 12, Name: "Barbarian", Talents: []*TalentInfo{
		talent(TalentInfo{ID: 1, Name: "Savagery", Ranks: ranks(3)}),
		talent(TalentInfo{ID: 2, Name: "Bear Instinct"}),
		talent(TalentInfo{ID: 3, Name: "Thick Hide", Spec: 7, Automatic: true}),
		talent(TalentInfo{ID: 4, Name: "Other spec", Spec: 8, Automatic: true}),
	}}
	if got, want := activeIDs(ActiveTalents(cls, 7, map[int]int{1: 2, 2: 1})), []string{"1@2", "2@1", "3@1"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func loadPrimalist(t *testing.T) *Data {
	t.Helper()
	// The Primalist class from Masterwork's public/data/items.json (dataVersion ac842f3ea785ec6e,
	// Masterwork 11d210d), with every race's ID and name.
	f, err := os.Open("testdata/primalist.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	data, err := LoadData(f)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestGrovekeeperData(t *testing.T) {
	data := loadPrimalist(t)
	cls := data.Class(31)
	if cls == nil || cls.Name != "Primalist" || cls.Spec(58) == nil || cls.Spec(58).Name != "Grovekeeper" {
		t.Fatalf("no Primalist Grovekeeper in the data")
	}
	if cls.Points() != (TalentPoints{Class: 26, Spec: 25}) {
		t.Errorf("points: got %v", cls.Points())
	}
	// Grovekeeper's support track, as docs/masterwork-import.md lists it.
	var tiers []string
	for _, tier := range TrackTiers(cls, 58) {
		var names []string
		for _, o := range tier.Options {
			names = append(names, o.Name)
		}
		tiers = append(tiers, fmt.Sprint(tier.Level, " ", tier.Group, " ", names))
	}
	want := []string{
		"20 127887 [Grovekeeper's Presence Vitality Surge]",
		"30 735421 [Infused With Power Protector's Hand]",
		"40 856162 [Douse Flourishing Growth]",
		"50 856163 [Neptulon's Wrath Primal Awakening]",
	}
	if !slices.Equal(tiers, want) {
		t.Errorf("tiers:\n got %v\nwant %v", tiers, want)
	}
	// With nothing bought: the signature (Stone Grip) and the spec passive (Grove Training).
	if got := activeIDs(ActiveTalents(cls, 58, nil)); !slices.Equal(got, []string{"30633@1", "4060@1"}) {
		t.Errorf("got %v", got)
	}
}
