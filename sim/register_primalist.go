package sim

import "github.com/wowsims/wotlk/sim/primalist"

func init() { classes = append(classes, primalist.RegisterAll) }
