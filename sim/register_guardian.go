package sim

import "github.com/wowsims/wotlk/sim/guardian"

func init() { classes = append(classes, guardian.RegisterAll) }
