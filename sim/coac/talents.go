package coac

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// The talent rules, ported from Masterwork's src/planner/talentTree.ts and talents.ts, which follow
// the CoAC server (AscensionCoATalentState.cpp). Each tree has its points (the class tree's, and the
// active spec's). A talent unlocks once enough points are spent in its tree on talents that unlock
// sooner; past a gate's first row it also needs a point in the row above; it needs what it
// `requires` learned first, and one of the talents a line joins it to above. The spec's signature
// comes with the spec at rank 1, out of the class tree's points. Two talents drawn in one spot are a
// choice: a character learns one of them. Granted talents come free once what they need is learned.
// A support track is a list of free choices, one option per tier.

// DefaultTalentPoints are the points at CoAC's level cap (60), when the data doesn't say.
var DefaultTalentPoints = TalentPoints{Class: 26, Spec: 25}

// Points are the points to spend in the class tree and in the spec's.
func (c *ClassInfo) Points() TalentPoints {
	if c.TalentPoints != nil {
		return *c.TalentPoints
	}
	return DefaultTalentPoints
}

// IsBought says whether the player buys the talent's ranks with points (not granted, not a free
// choice).
func IsBought(t *TalentInfo) bool {
	return !t.Automatic && t.ChoiceGroup == 0
}

// IsSignature says whether the talent comes with the spec: at least rank 1, never unlearned.
func IsSignature(t *TalentInfo, specID int) bool {
	return specID != 0 && slices.Contains(t.Signature, specID)
}

// Trees are the two trees a character spends points in: the class tree and its spec's, free
// choices aside.
func Trees(cls *ClassInfo, specID int) (classTree []*TalentInfo, specTree []*TalentInfo) {
	if cls == nil {
		return nil, nil
	}
	for _, t := range cls.Talents {
		if t.ChoiceGroup != 0 {
			continue
		}
		if t.Spec == 0 {
			classTree = append(classTree, t)
		} else if specID != 0 && t.Spec == specID {
			specTree = append(specTree, t)
		}
	}
	return classTree, specTree
}

// ChoicePairs are the talents a tree draws two to a spot, each to the other of its pair.
func ChoicePairs(tree []*TalentInfo) map[int]*TalentInfo {
	type spot struct{ row, column int }
	spots := map[spot][]*TalentInfo{}
	var order []spot
	for _, t := range tree {
		if !IsBought(t) || t.Row == nil || t.Column == nil {
			continue
		}
		s := spot{*t.Row, *t.Column}
		if _, ok := spots[s]; !ok {
			order = append(order, s)
		}
		spots[s] = append(spots[s], t)
	}
	pairs := map[int]*TalentInfo{}
	for _, s := range order {
		if ts := spots[s]; len(ts) == 2 {
			pairs[ts[0].ID] = ts[1]
			pairs[ts[1].ID] = ts[0]
		}
	}
	return pairs
}

// LearnedRanks is the rank of each talent the character has in its two trees: the rank bought of
// each bought talent (its signature at least 1), and the top rank of each granted one whose
// requires are all learned. Free choices aren't in it.
func LearnedRanks(cls *ClassInfo, specID int, chosen map[int]int) map[int]int {
	classTree, specTree := Trees(cls, specID)
	all := append(slices.Clone(classTree), specTree...)
	ranks := map[int]int{}
	for _, t := range all {
		if !IsBought(t) {
			continue
		}
		rank := min(chosen[t.ID], len(t.Ranks))
		if IsSignature(t, specID) {
			rank = max(rank, 1)
		}
		if rank > 0 {
			ranks[t.ID] = rank
		}
	}
	// Granted talents, once what each needs is learned (one may need another granted one).
	for changed := true; changed; {
		changed = false
		for _, t := range all {
			if !t.Automatic {
				continue
			}
			if _, ok := ranks[t.ID]; ok {
				continue
			}
			learned := true
			for _, id := range t.Requires {
				if _, ok := ranks[id]; !ok {
					learned = false
					break
				}
			}
			if learned {
				ranks[t.ID] = len(t.Ranks)
				changed = true
			}
		}
	}
	return ranks
}

// SpentIn is the points spent in a tree.
func SpentIn(tree []*TalentInfo, ranks map[int]int) int {
	n := 0
	for _, t := range tree {
		n += t.Cost * ranks[t.ID]
	}
	return n
}

// InvestedBelow is the points spent in a tree on talents that unlock before threshold points:
// what unlocks a talent at that threshold.
func InvestedBelow(tree []*TalentInfo, ranks map[int]int, threshold int) int {
	n := 0
	for _, t := range tree {
		if t.Unlock < threshold {
			n += t.Cost * ranks[t.ID]
		}
	}
	return n
}

// Kinds of TalentProblem.
const (
	ProblemPoints   = "points"
	ProblemUnlock   = "unlock"
	ProblemRow      = "row"
	ProblemRequires = "requires"
	ProblemParent   = "parent"
	ProblemChoice   = "choice"
)

// TalentProblem is a rule a build breaks. Masterwork opens such a build all the same, and so does
// Hourglass; the problems are listed beside the results.
type TalentProblem struct {
	Kind   string
	Talent *TalentInfo // Every kind but points.
	// Points: the tree ("class" or "spec"), the points spent in it and the points it has.
	Tree   string
	Spent  int
	Points int
	// Unlock: the points still to spend in the tree.
	Missing int
	// Requires and parent: the names of what's missing.
	Names []string
	// Choice: the other talent of the pair, also learned.
	Other *TalentInfo
}

func (p TalentProblem) String() string {
	switch p.Kind {
	case ProblemPoints:
		return fmt.Sprintf("%d of %d %s tree points spent", p.Spent, p.Points, p.Tree)
	case ProblemUnlock:
		return fmt.Sprintf("%s needs %d more points spent in its tree", p.Talent.Name, p.Missing)
	case ProblemRow:
		return fmt.Sprintf("%s needs a point in the row above", p.Talent.Name)
	case ProblemRequires:
		return fmt.Sprintf("%s needs %s learned first", p.Talent.Name, strings.Join(p.Names, " and "))
	case ProblemParent:
		return fmt.Sprintf("%s needs %s learned first", p.Talent.Name, strings.Join(p.Names, " or "))
	case ProblemChoice:
		return fmt.Sprintf("%s and %s are a choice: only one can be learned", p.Talent.Name, p.Other.Name)
	}
	return p.Kind
}

// TalentTree is the talent trees of a class and spec, with the character's ranks.
type TalentTree struct {
	ClassTree []*TalentInfo
	SpecTree  []*TalentInfo
	Points    TalentPoints
	Ranks     map[int]int
	specID    int
	byID      map[int]*TalentInfo
	pairs     map[int]*TalentInfo
}

func NewTalentTree(cls *ClassInfo, specID int, chosen map[int]int) *TalentTree {
	tree := &TalentTree{specID: specID, byID: map[int]*TalentInfo{}, pairs: map[int]*TalentInfo{}}
	tree.ClassTree, tree.SpecTree = Trees(cls, specID)
	tree.Points = DefaultTalentPoints
	if cls != nil {
		tree.Points = cls.Points()
	}
	tree.Ranks = LearnedRanks(cls, specID, chosen)
	for _, t := range tree.all() {
		tree.byID[t.ID] = t
	}
	for _, pairs := range []map[int]*TalentInfo{ChoicePairs(tree.ClassTree), ChoicePairs(tree.SpecTree)} {
		for id, t := range pairs {
			tree.pairs[id] = t
		}
	}
	return tree
}

func (tree *TalentTree) all() []*TalentInfo {
	return append(slices.Clone(tree.ClassTree), tree.SpecTree...)
}

// Partner is the talent drawn in the same spot, learned instead of this one; nil when it has none.
func (tree *TalentTree) Partner(t *TalentInfo) *TalentInfo {
	return tree.pairs[t.ID]
}

// Rank is the character's rank of a talent; 0 when it hasn't it.
func (tree *TalentTree) Rank(t *TalentInfo) int {
	return tree.Ranks[t.ID]
}

func (tree *TalentTree) treeOf(t *TalentInfo) []*TalentInfo {
	if t.Spec == 0 {
		return tree.ClassTree
	}
	return tree.SpecTree
}

// Spent is the points spent in the class tree ("class") or the spec's ("spec").
func (tree *TalentTree) Spent(key string) int {
	if key == "class" {
		return SpentIn(tree.ClassTree, tree.Ranks)
	}
	return SpentIn(tree.SpecTree, tree.Ranks)
}

// MissingToUnlock is the points still to spend in the talent's tree before it unlocks; 0 once it
// has.
func (tree *TalentTree) MissingToUnlock(t *TalentInfo, ranks map[int]int) int {
	if t.Unlock == 0 {
		return 0
	}
	return max(0, t.Unlock-InvestedBelow(tree.treeOf(t), ranks, t.Unlock))
}

// MissingRowAbove says whether the talent's row still needs a point in the row above: a row behind
// a gate that isn't the gate's first opens only once the row above has a point spent in it.
func (tree *TalentTree) MissingRowAbove(t *TalentInfo, ranks map[int]int) bool {
	if t.Unlock == 0 || t.Row == nil {
		return false
	}
	var above []*TalentInfo
	for _, o := range tree.treeOf(t) {
		if o.Row != nil && *o.Row == *t.Row-1 && IsBought(o) {
			above = append(above, o)
		}
	}
	sameGate := false
	for _, o := range above {
		if o.Unlock == t.Unlock {
			sameGate = true
		}
	}
	if !sameGate {
		return false
	}
	for _, o := range above {
		if ranks[o.ID] > 0 {
			return false
		}
	}
	return true
}

func (tree *TalentTree) nameOf(id int) string {
	if t := tree.byID[id]; t != nil {
		return t.Name
	}
	return fmt.Sprintf("Talent %d", id)
}

// MissingRequired is the names of what the talent requires that isn't learned.
func (tree *TalentTree) MissingRequired(t *TalentInfo, ranks map[int]int) []string {
	var names []string
	for _, id := range t.Requires {
		if _, ok := ranks[id]; !ok {
			names = append(names, tree.nameOf(id))
		}
	}
	return names
}

// MissingParent is the names of the talents above that a line joins the talent to (a choice's,
// from either of its pair), when none of them is learned; empty once one is, or for a tree's top
// talents.
func (tree *TalentTree) MissingParent(t *TalentInfo, ranks map[int]int) []string {
	var ids []int
	for _, o := range []*TalentInfo{t, tree.Partner(t)} {
		if o == nil {
			continue
		}
		for _, id := range o.Connects {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	var parents []*TalentInfo
	for _, id := range ids {
		if p := tree.byID[id]; p != nil {
			parents = append(parents, p)
		}
	}
	learned := func(p *TalentInfo) bool {
		if _, ok := ranks[p.ID]; ok {
			return true
		}
		if other := tree.Partner(p); other != nil {
			_, ok := ranks[other.ID]
			return ok
		}
		return false
	}
	if len(parents) == 0 || slices.ContainsFunc(parents, learned) {
		return nil
	}
	var names []string
	for _, p := range parents {
		if !slices.Contains(names, p.Name) {
			names = append(names, p.Name)
		}
	}
	return names
}

// Problems are the rules the build breaks.
func (tree *TalentTree) Problems() []TalentProblem {
	ranks := tree.Ranks
	var out []TalentProblem
	for _, key := range []string{"class", "spec"} {
		spent, points := SpentIn(tree.ClassTree, ranks), tree.Points.Class
		if key == "spec" {
			spent, points = SpentIn(tree.SpecTree, ranks), tree.Points.Spec
		}
		if spent > points {
			out = append(out, TalentProblem{Kind: ProblemPoints, Tree: key, Spent: spent, Points: points})
		}
	}
	for _, t := range tree.all() {
		if _, ok := ranks[t.ID]; !IsBought(t) || !ok {
			continue
		}
		if names := tree.MissingRequired(t, ranks); len(names) > 0 {
			out = append(out, TalentProblem{Kind: ProblemRequires, Talent: t, Names: names})
		}
		if names := tree.MissingParent(t, ranks); len(names) > 0 {
			out = append(out, TalentProblem{Kind: ProblemParent, Talent: t, Names: names})
		}
		if missing := tree.MissingToUnlock(t, ranks); missing > 0 {
			out = append(out, TalentProblem{Kind: ProblemUnlock, Talent: t, Missing: missing})
		} else if tree.MissingRowAbove(t, ranks) {
			out = append(out, TalentProblem{Kind: ProblemRow, Talent: t})
		}
		if other := tree.Partner(t); other != nil && t.ID < other.ID {
			if _, ok := ranks[other.ID]; ok {
				out = append(out, TalentProblem{Kind: ProblemChoice, Talent: t, Other: other})
			}
		}
	}
	return out
}

// TrackTier is one tier of a track: the options of one free choice, of which the player picks at
// most one.
type TrackTier struct {
	Group   int
	Level   int
	Options []*TalentInfo
}

// TrackTiers are the tiers of the class's and spec's free choices, in level order.
func TrackTiers(cls *ClassInfo, specID int) []TrackTier {
	if cls == nil {
		return nil
	}
	var tiers []TrackTier
	index := map[int]int{}
	for _, t := range cls.Talents {
		if t.ChoiceGroup == 0 || (t.Spec != 0 && t.Spec != specID) {
			continue
		}
		i, ok := index[t.ChoiceGroup]
		if !ok {
			i = len(tiers)
			index[t.ChoiceGroup] = i
			tiers = append(tiers, TrackTier{Group: t.ChoiceGroup, Level: t.Level})
		}
		tiers[i].Options = append(tiers[i].Options, t)
	}
	sort.SliceStable(tiers, func(a, b int) bool {
		if tiers[a].Level != tiers[b].Level {
			return tiers[a].Level < tiers[b].Level
		}
		return tiers[a].Group < tiers[b].Group
	})
	return tiers
}

// LearnedTalent is a talent the character has, at a rank.
type LearnedTalent struct {
	Talent *TalentInfo
	Rank   int
}

// ActiveTalents are the character's talents and the rank of each: the ranks learned in the class
// tree and the spec's (bought, the signature, and those granted), then the option picked in each
// tier of the track (the first of the tier's options chosen, at the rank chosen). A build breaking
// the trees' rules still counts as it is (Masterwork's activeTalents).
func ActiveTalents(cls *ClassInfo, specID int, chosen map[int]int) []LearnedTalent {
	classTree, specTree := Trees(cls, specID)
	ranks := LearnedRanks(cls, specID, chosen)
	var out []LearnedTalent
	for _, t := range append(slices.Clone(classTree), specTree...) {
		if rank, ok := ranks[t.ID]; ok {
			out = append(out, LearnedTalent{t, rank})
		}
	}
	for _, tier := range TrackTiers(cls, specID) {
		for _, t := range tier.Options {
			if chosen[t.ID] > 0 {
				out = append(out, LearnedTalent{t, min(chosen[t.ID], len(t.Ranks))})
				break
			}
		}
	}
	return out
}

// FullTalents is every talent a spec can have, as a share link's t=: each bought talent of the class
// tree and the spec's at its top rank (the first of a choice pair), then the first option of each
// tier of the track. It spends past the trees' points on purpose, to try a spec's whole rotation;
// granted talents follow from what they need.
func FullTalents(cls *ClassInfo, specID int) string {
	classTree, specTree := Trees(cls, specID)
	taken := map[int]bool{}
	var parts []string
	for _, tree := range [][]*TalentInfo{classTree, specTree} {
		pairs := ChoicePairs(tree)
		for _, t := range tree {
			if !IsBought(t) || len(t.Ranks) == 0 {
				continue
			}
			if other := pairs[t.ID]; other != nil && taken[other.ID] {
				continue
			}
			taken[t.ID] = true
			parts = append(parts, fmt.Sprintf("%d-%d", t.ID, len(t.Ranks)))
		}
	}
	for _, tier := range TrackTiers(cls, specID) {
		if t := tier.Options[0]; len(t.Ranks) > 0 {
			parts = append(parts, fmt.Sprintf("%d-%d", t.ID, len(t.Ranks)))
		}
	}
	return strings.Join(parts, "_")
}
