package necromancer

import "github.com/wowsims/wotlk/sim/coac/generic"

// talentCoverages is how Rime plays each talent of its spec tree, by the spell of its first rank,
// and the class-tree talents its own code plays. The class tree's others are the spec map's.
var talentCoverages = map[int]generic.TalentCoverage{}
