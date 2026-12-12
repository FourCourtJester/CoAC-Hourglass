package sim

import "github.com/wowsims/wotlk/sim/bloodmage"

func init() { classes = append(classes, bloodmage.RegisterAll) }
