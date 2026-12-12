package sim

import "github.com/wowsims/wotlk/sim/witchdoctor"

func init() { classes = append(classes, witchdoctor.RegisterAll) }
