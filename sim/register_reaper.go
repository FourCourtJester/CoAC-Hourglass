package sim

import "github.com/wowsims/wotlk/sim/reaper"

func init() { classes = append(classes, reaper.RegisterAll) }
