package sim

import (
	"github.com/wowsims/wotlk/sim/chronomancer"
	"github.com/wowsims/wotlk/sim/coac/generic"
	_ "github.com/wowsims/wotlk/sim/common"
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

	chronomancer.RegisterAll()
	primalist.RegisterAll()
	stormbringer.RegisterAll()
	generic.RegisterGeneric()
}
