package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// skulking is Skulk, the stealth of Spider Form, which a player can have the character begin the fight in, with what it
// gives: Tunneling for the next Venom Fang, and Bugging's damage (AscensionVenomancerAuras.cpp). It can't be entered in a
// fight.
type skulking struct {
	skulks        *classkit.Stealth
	tunnels, bugs *core.Aura
}

// bugsAfter is how long Bugging stays after Skulk, which the server sets by itself.
const bugsAfter = 4 * time.Second

func (p *Venomancer) registerSkulk() {
	if p.Spec != SpecStalking {
		return
	}
	p.tunnels = p.Buff(tunneling)
	p.skulks = p.NewStealth(p.Buff(skulk)).EndsWithAttacks()
	p.skulks.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { p.tunnels.Activate(sim) })
	if !p.Has(bugging) {
		return
	}
	p.bugs = p.Raised(p.Buff(bugged), classkit.MagicSchools, p.Value(bugged, 0))
	p.skulks.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		p.bugs.Duration = core.NeverExpires
		p.bugs.Activate(sim)
	})
	p.skulks.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		// An aura that never expires can't be given a time while it's up.
		p.bugs.Deactivate(sim)
		p.bugs.Duration = bugsAfter
		p.bugs.Activate(sim)
	})
}

// tunneled says whether a cast of the spell has Tunneling: no cost, and four times the damage.
func (p *Venomancer) tunneled(a *coac.Ability) bool {
	return p.is(a, bite, kiss) && classkit.Up(p.tunnels)
}

// emerges ends Skulk as Venom Fang is cast, which its data alone would let the character stay in.
func (p *Venomancer) emerges(sim *core.Simulation, a *coac.Ability) {
	if p.skulks != nil && p.is(a, bite, kiss) {
		p.skulks.Deactivate(sim)
	}
}

// surfaces has the Venom Fang that was cast use Tunneling up.
func (p *Venomancer) surfaces(sim *core.Simulation, a *coac.Ability) {
	if p.tunneled(a) {
		p.tunnels.Deactivate(sim)
	}
}
