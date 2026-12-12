package sim

import "github.com/wowsims/wotlk/sim/barbarian"

func init() { classes = append(classes, barbarian.RegisterAll) }
