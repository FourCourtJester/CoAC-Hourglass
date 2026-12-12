package sim

import "github.com/wowsims/wotlk/sim/starcaller"

func init() { classes = append(classes, starcaller.RegisterAll) }
