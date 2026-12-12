package sim

import "github.com/wowsims/wotlk/sim/venomancer"

func init() { classes = append(classes, venomancer.RegisterAll) }
