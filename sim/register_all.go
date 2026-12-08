package sim

import (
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
}
