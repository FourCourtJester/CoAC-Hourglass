package coac

import (
	"reflect"
	"testing"
)

// Masterwork's tests of the class's stances and buffs (talents.test.ts), in Go.
var testBuffs = []*ClassBuff{
	{ID: 100, Spell: 101, Name: "Battle Stance", Stance: true, Groups: []int{-1}, Effects: []TalentEffect{{Target: "critMelee", Value: 3}}},
	{ID: 200, Spell: 200, Name: "Defensive Stance", Stance: true, Groups: []int{-1}, Effects: []TalentEffect{{Target: "armor", Value: 10, Percent: true}}},
	{ID: 300, Spell: 300, Name: "Battle Shout",
		Effects: []TalentEffect{{Target: "strength", Value: 25}, {Target: "agility", Value: 15}, {Target: "block", Value: 50, NotCounted: "unmodelled"}},
		// Savagery: 10% more of everything a rank; and 5 more of the second effect.
		Boosts: []BuffBoost{{Talent: 1, Ranks: []float64{10, 20, 30}, Percent: true}, {Talent: 1, Ranks: []float64{5, 5, 5}, Effects: []int{1}}}},
}

func TestClassBuffsOnePerGroup(t *testing.T) {
	cls := &ClassInfo{Buffs: testBuffs}
	if got := cls.ClassBuffs(nil, nil); len(got) != 0 {
		t.Errorf("none switched on: %d buffs", len(got))
	}
	got := cls.ClassBuffs([]int{200, 100}, nil)
	if len(got) != 1 || got[0].ID != 100 {
		t.Errorf("two stances of a group: %v, want Battle Stance alone", got)
	}
	if got := ClassBuffEffects(got, nil); !reflect.DeepEqual(got, []SourcedEffect{{TalentEffect{Target: "critMelee", Value: 3}, SourceConditional, 101}}) {
		t.Errorf("Battle Stance: %+v", got)
	}
}

// A buff a talent teaches counts only while the talent is learned, and until then takes no group's place.
func TestClassBuffsTaughtByTalent(t *testing.T) {
	taught := &ClassBuff{ID: 400, Spell: 400, Name: "Taught Stance", Stance: true, Groups: []int{-1}, Talent: 7}
	cls := &ClassInfo{Buffs: append([]*ClassBuff{taught}, testBuffs...)}
	if got := cls.ClassBuffs([]int{400, 100}, nil); len(got) != 1 || got[0].ID != 100 {
		t.Errorf("talent not learned: %v, want Battle Stance alone", got)
	}
	if got := cls.ClassBuffs([]int{400, 100}, map[int]int{7: 1}); len(got) != 1 || got[0].ID != 400 {
		t.Errorf("talent learned: %v, want the taught stance alone", got)
	}
}

func TestClassBuffBoosts(t *testing.T) {
	shout := testBuffs[2]
	values := func(es []TalentEffect) []float64 {
		var out []float64
		for _, e := range es {
			out = append(out, e.Value)
		}
		return out
	}
	if got := values(shout.BoostedEffects(nil)); !reflect.DeepEqual(got, []float64{25, 15, 50}) {
		t.Errorf("no boosts: %v", got)
	}
	// Rank 2: 20% more of each, then 5 more of the second, in a step of its own.
	if got := values(shout.BoostedEffects(map[int]int{1: 2})); !reflect.DeepEqual(got, []float64{30, 23, 60}) {
		t.Errorf("rank 2: %v, want [30 23 60]", got)
	}
	// What Masterwork doesn't count, the sim leaves out.
	want := []SourcedEffect{
		{TalentEffect{Target: "strength", Value: 32}, SourceConditional, 300},
		{TalentEffect{Target: "agility", Value: 24}, SourceConditional, 300},
	}
	if got := ClassBuffEffects([]*ClassBuff{shout}, map[int]int{1: 3}); !reflect.DeepEqual(got, want) {
		t.Errorf("rank 3: %+v, want %+v", got, want)
	}
	if got := shout.boostAll(-10, map[int]int{1: 2}); got != -12 {
		t.Errorf("a cost cut boosted 20%%: %v, want -12", got)
	}
}

func TestLinkClassBuffs(t *testing.T) {
	l := ParseLink("#/?c=31&s=58&r=1&t=6298-2_800197s-1_500939s-1_29233d-1_1001b-1_42s-2")
	if got := l.ClassBuffs(); !reflect.DeepEqual(got, []int{500939, 800197}) {
		t.Errorf("class buffs %v, want [500939 800197]", got)
	}
	if got := l.Ranks(); !reflect.DeepEqual(got, map[int]int{6298: 2}) {
		t.Errorf("ranks %v, want only the talent", got)
	}
}
