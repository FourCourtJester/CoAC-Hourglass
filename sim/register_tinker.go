package sim

import "github.com/wowsims/wotlk/sim/tinker"

func init() { classes = append(classes, tinker.RegisterAll) }
