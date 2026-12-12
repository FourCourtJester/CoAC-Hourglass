package suncleric

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Blessings heals. What it deals is the Gavels', and the Blessing of Absolution it gives itself.
type blessings struct {
	hearted *core.Aura
}

const (
	// ancientEvery is how often Ancient Rites gives its mana, and emptyCut what Empowered Holy Form takes off that.
	ancientEvery = 15 * time.Second
	emptyCut     = 5 * time.Second
	// blessEvery is how often Bless gives its mana.
	blessEvery = 10 * time.Second
)

func (p *SunCleric) registerBlessings() {
	if p.Has(pureHeart) {
		p.hearted = p.Hasted(p.Buff(pureHearted), classkit.SpeedAll, p.Value(pureHearted, 0))
	}
	if p.Has(bless) {
		// It lasts five minutes, and is on the character as the fight begins.
		share := p.Value(blessMana, 1)
		if p.Has(astray) {
			share *= 2
		}
		p.drawnEvery(blessEvery, share)
	}
	if id := p.Rank(ancient3, ancient2, ancient1); id != 0 {
		every := ancientEvery
		if p.Has(emptyForm) {
			every -= emptyCut
		}
		p.drawnEvery(every, p.Value(id, 0))
	}
}

// drawnEvery gives the character a percent of its maximum mana every so often, the whole fight.
func (p *SunCleric) drawnEvery(every time.Duration, pct float64) {
	p.G.RegisterResetEffect(func(sim *core.Simulation) {
		classkit.Every(sim, every, 0, false, func(sim *core.Simulation) { p.restore(sim, p.G.MaxMana()*pct/100) })
	})
}

// registerAbsolution is Blessing of Absolution on the character itself, which Bless is on too: a burst in front of it.
func (p *SunCleric) registerAbsolution(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: p.Ability(absolutionOf), Cast: a, Base: p.Rolled(a, 0), Targets: func() int { return 0 }})
}
