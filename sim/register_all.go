package sim

import (
	"github.com/wowsims/wotlk/sim/coac/generic"
	_ "github.com/wowsims/wotlk/sim/common"
	_ "github.com/wowsims/wotlk/sim/encounters"
	"github.com/wowsims/wotlk/sim/primalist/grovekeeper"
)

var registered = false

func RegisterAll() {
	if registered {
		return
	}
	registered = true

	grovekeeper.RegisterGrovekeeper()
	generic.RegisterGeneric()
}
