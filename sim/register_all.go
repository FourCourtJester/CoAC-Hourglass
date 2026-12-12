package sim

import (
	"github.com/wowsims/wotlk/sim/coac/generic"
	_ "github.com/wowsims/wotlk/sim/common"
	_ "github.com/wowsims/wotlk/sim/encounters"
)

var registered = false

// classes holds each class's RegisterAll. Each class adds its own, in its own file
// register_<class>.go, so no two classes edit the same line.
var classes []func()

func RegisterAll() {
	if registered {
		return
	}
	registered = true

	for _, register := range classes {
		register()
	}
	// The generic player fights every other CoAC spec, with the spec code the classes above gave it.
	generic.RegisterGeneric()
}
