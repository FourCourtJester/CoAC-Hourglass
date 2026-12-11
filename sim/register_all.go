package sim

import (
	"github.com/wowsims/wotlk/sim/coac/generic"
	_ "github.com/wowsims/wotlk/sim/common"
	"github.com/wowsims/wotlk/sim/cultist"
	_ "github.com/wowsims/wotlk/sim/encounters"
	"github.com/wowsims/wotlk/sim/primalist"
	"github.com/wowsims/wotlk/sim/stormbringer"
)

var registered = false

func RegisterAll() {
	if registered {
		return
	}
	registered = true

	cultist.RegisterAll()
	primalist.RegisterAll()
	stormbringer.RegisterAll()
	generic.RegisterGeneric()
}
