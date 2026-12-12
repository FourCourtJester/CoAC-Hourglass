package classkit

import (
	"slices"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
)

// Bare is the Kit of a level 60 character of the spec with no gear or sim, and only the talents that give one of
// the spells: enough for a class's tests to read what its spells and talents are worth. The caller loads the
// data.
func Bare(class, spec, family int, talents ...int) *Kit {
	data, spells := coac.SimData()
	c := &coac.Character{Class: data.Class(class), SpecID: spec, Level: 60}
	classTree, specTree := coac.Trees(c.Class, spec)
	for _, ti := range append(slices.Clone(classTree), specTree...) {
		for i, rank := range ti.Ranks {
			if slices.Contains(talents, rank.Spell) {
				c.Talents = append(c.Talents, coac.LearnedTalent{Talent: ti, Rank: i + 1})
			}
		}
	}
	g := &generic.Generic{}
	g.Caster = coac.NewCaster(nil, c)
	k := &Kit{
		G: g, Spec: spec, Spells: spells, Family: family,
		known: map[int]bool{}, values: map[Effect]float64{}, chances: map[int]float64{},
	}
	for _, id := range c.TalentSpells() {
		k.known[id] = true
	}
	return k
}
