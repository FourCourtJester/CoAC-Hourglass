package sim

import "github.com/wowsims/wotlk/sim/suncleric"

func init() { classes = append(classes, suncleric.RegisterAll) }
