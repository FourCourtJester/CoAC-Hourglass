package pyromancer

import "github.com/wowsims/wotlk/sim/coac/generic"

var classTreeCoverage = map[int]generic.TalentCoverage{}

var specCoverage = map[int]map[int]generic.TalentCoverage{SpecFlameweaving: {}, SpecIncineration: {}, SpecDraconic: {}}
