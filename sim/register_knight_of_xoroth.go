package sim

import "github.com/wowsims/wotlk/sim/xoroth"

func init() { classes = append(classes, xoroth.RegisterAll) }
