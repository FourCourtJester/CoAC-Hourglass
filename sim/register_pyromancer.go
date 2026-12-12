package sim

import "github.com/wowsims/wotlk/sim/pyromancer"

func init() { classes = append(classes, pyromancer.RegisterAll) }
