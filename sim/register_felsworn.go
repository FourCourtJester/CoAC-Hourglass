package sim

import "github.com/wowsims/wotlk/sim/felsworn"

func init() { classes = append(classes, felsworn.RegisterAll) }
