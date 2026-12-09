package sim

import (
	"github.com/wowsims/wotlk/sim/coac/generic"
	_ "github.com/wowsims/wotlk/sim/common"
	_ "github.com/wowsims/wotlk/sim/encounters"
	"github.com/wowsims/wotlk/sim/primalist"
)

var registered = false

func RegisterAll() {
	if registered {
		return
	}
	registered = true

	primalist.RegisterAll()
	generic.RegisterGeneric()
}
