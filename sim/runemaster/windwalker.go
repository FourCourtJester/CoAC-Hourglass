package runemaster

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// windEvery is how often Wind Walker takes from the Runes' cooldowns, and windShare how much of what's left of them.
const (
	windEvery = 5 * time.Second
	windShare = 0.05
)

// windRunes are the Runes it counts (807746, 807529 and 807991): Glacial, Warding, Ice, Guarding, Speed and Permafrost Rune.
// Its data names Resonance Rune too, for none of its cooldown.
var windRunes = [...]int{glacial, 804232, 524930, 500464, 801103, 804060}

// walksWind starts Wind Walker, which needs Runic Tattoos: Air on.
func (p *Runemaster) walksWind(sim *core.Simulation) {
	if !p.Has(windWalker) || !p.tattoo(tattooAir) {
		return
	}
	classkit.Every(sim, windEvery, 0, false, func(sim *core.Simulation) {
		for _, id := range windRunes {
			if rune := p.Casts[id]; rune != nil {
				classkit.Sooner(sim, rune, time.Duration(float64(classkit.CooldownLeft(sim, rune))*windShare))
			}
		}
	})
}
