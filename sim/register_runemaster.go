package sim

import "github.com/wowsims/wotlk/sim/runemaster"

func init() { classes = append(classes, runemaster.RegisterAll) }
