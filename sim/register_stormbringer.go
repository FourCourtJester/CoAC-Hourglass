package sim

import "github.com/wowsims/wotlk/sim/stormbringer"

func init() { classes = append(classes, stormbringer.RegisterAll) }
