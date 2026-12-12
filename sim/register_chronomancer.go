package sim

import "github.com/wowsims/wotlk/sim/chronomancer"

func init() { classes = append(classes, chronomancer.RegisterAll) }
