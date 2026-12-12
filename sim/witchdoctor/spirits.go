package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// spirits are the Spirits about the character: up to five, for mana and for what its talents make of them.
type spirits struct {
	about *core.Aura
	// truth is The True Spirit, for the next Spirit Glaive or Spirit Eclipse.
	truth *core.Aura
}

// spiritEvery is how often each Spirit gives its mana, before Strength of Da Loa.
const spiritEvery = 4 * time.Second

func (p *WitchDoctor) registerSpirits() {
	p.about = p.Buff(spirit)
	if id := p.Rank(loaSpirits2, loaSpirits1); id != 0 {
		p.Grows(p.about, stats.Spirit, p.Value(id, 1))
	}
	every := spiritEvery
	if p.Has(daLoa) {
		every = time.Duration(float64(every) * (1 + p.Value(daLoa, 2)/100))
	}
	var gives *core.PendingAction
	p.about.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		gives = classkit.Every(sim, every, 0, false, func(sim *core.Simulation) { p.restore(sim, p.Value(spirit, 0)*p.count()) })
	})
	p.about.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { gives.Cancel(sim) })
	if p.Has(trueSpirit) {
		p.truth = p.Buff(trueSpirits)
	}
}

// count is how many Spirits the character has.
func (p *WitchDoctor) count() float64 { return classkit.Stacks(p.about) }

// collect gives the character a Spirit (AscensionWitchDoctor::GainSpirit).
func (p *WitchDoctor) collect(sim *core.Simulation) {
	classkit.Stack(sim, p.about)
	p.Give(sim, p.truth)
	if p.Has(devotee) {
		p.restore(sim, p.G.MaxMana()*p.Value(devoteeMana, 0)/100)
	}
}
