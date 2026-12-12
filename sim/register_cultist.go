package sim

import "github.com/wowsims/wotlk/sim/cultist"

func init() { classes = append(classes, cultist.RegisterAll) }
