package sim

import "github.com/wowsims/wotlk/sim/ranger"

func init() { classes = append(classes, ranger.RegisterAll) }
