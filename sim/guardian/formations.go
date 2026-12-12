package guardian

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// formations are Assault, Tower and Line Formation. A Guardian is in one at a time, which many spells ask for:
// the one switched on in the planner as the fight begins, and those the rotation changes to.
type formations struct {
	// first is the formation the fight begins in, 0 for none.
	first int
	// in is each formation's aura, by its spell.
	in map[int]*core.Aura
}

// leaveFormation takes off what the character sheet counts of the formation switched on, which its aura gives
// instead, as the character may change it.
func (p *Guardian) leaveFormation() {
	for _, id := range []int{assaultFormation, towerFormation, lineFormation} {
		if p.Kept(id) {
			p.first = id
		}
	}
	if p.first == assaultFormation {
		p.G.AddStats(classkit.CritChance(-p.Value(assaultFormation, 0)))
	}
}

func (p *Guardian) registerFormations() {
	p.in = map[int]*core.Aura{}
	for _, id := range []int{assaultFormation, towerFormation, lineFormation} {
		aura := p.Buff(id)
		aura.Duration = core.NeverExpires
		p.in[id] = aura
	}
	p.Gives(p.in[assaultFormation], classkit.CritChance(p.Value(assaultFormation, 0)))
	p.HarderWith(p.in[assaultFormation], classkit.AllSchools, p.Value(assaultCrits, 0))
	p.Raised(p.in[towerFormation], classkit.AllSchools, p.Value(towerFormation, 2))
}

// form puts the character in the formation, out of any other.
func (p *Guardian) form(sim *core.Simulation, id int) {
	for other, aura := range p.in {
		if other != id {
			aura.Deactivate(sim)
		}
	}
	if aura := p.in[id]; aura != nil {
		aura.Activate(sim)
	}
}

func (p *Guardian) registerFormation(a *coac.Ability) *core.Spell {
	id := p.First(a)
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !p.in[id].IsActive() },
		func(sim *core.Simulation, _ *core.Unit) { p.form(sim, id) })
}

// formed has a spell of a formation ask for it.
func (p *Guardian) formed(a *coac.Ability) core.CanCastCondition {
	aura := p.in[a.CasterAuraSpell]
	if aura == nil {
		return nil
	}
	return func(*core.Simulation, *core.Unit) bool { return aura.IsActive() }
}

// blockRating and blockValue are the character's, which Shield Combat and Ram count.
func (p *Guardian) blockRating() float64 { return p.Stat(stats.Block) }
func (p *Guardian) blockValue() float64 {
	return p.Stat(stats.BlockValue) * p.G.PseudoStats.BlockValueMultiplier
}
