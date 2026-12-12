package sim

import "github.com/wowsims/wotlk/sim/templar"

func init() { classes = append(classes, templar.RegisterAll) }
