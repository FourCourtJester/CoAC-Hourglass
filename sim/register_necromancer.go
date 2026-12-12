package sim

import "github.com/wowsims/wotlk/sim/necromancer"

func init() { classes = append(classes, necromancer.RegisterAll) }
