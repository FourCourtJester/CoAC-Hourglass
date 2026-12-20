package stormbringer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Lightning and Wind, as the server's scripts play them (AscensionStormbringer*.cpp; see docs/lightning-notes.md and
// docs/wind-notes.md). Maelstrom has its own code, in maelstrom.go.

// The class and its other specs, by ID.
const (
	ClassStormbringer = 16
	SpecWind          = 13
	SpecLightning     = 15
)

// Stormbringer is a Lightning or Wind Stormbringer. Everything is gated on the talents and spells the character has,
// so the two share one type: a spec's own spells are nil for the other.
type Stormbringer struct {
	*classkit.Kit
	mana *core.ResourceMetrics

	class
	lightning
	wind
	elemental
}

func newStormbringer(g *generic.Generic, spec int) *Stormbringer {
	p := &Stormbringer{Kit: classkit.New(g, spec, familyStormbringer)}
	p.MoreDamage, p.MoreCrit = p.moreDamage, p.moreCrit
	p.Modify, p.AfterCast = p.modify, p.afterCast
	return p
}

// Initialize registers the auras the spells read, the spells, then what their hits do.
func (p *Stormbringer) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: discharge})
	p.registerClass()
	p.registerLightning()
	p.registerWind()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Stormbringer) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	if p.startPressure != 0 {
		p.pressures[p.startPressure].Activate(sim)
	}
	p.electrify(sim)
	p.elementalFights(sim)
}

// talentStatuses are how the sim plays Lightning's and Wind's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Stormbringer) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Stormbringer) is(a *coac.Ability, roots ...int) bool {
	if a == nil {
		return false
	}
	first := p.First(a)
	for _, root := range roots {
		if first == root || a.ID == root {
			return true
		}
	}
	return false
}

// static is how much Static the character has, and gains gives it more.
func (p *Stormbringer) static() float64 { return float64(p.G.Resource.Stacks()) }

func (p *Stormbringer) gains(sim *core.Simulation, amount int) {
	p.G.Resource.Add(sim, int32(amount))
}

// refunds gives Static back just after the cast that brings it, which spends its own first (CastOnSelfAfterSpend).
func (p *Stormbringer) refunds(sim *core.Simulation, amount int) {
	classkit.After(sim, time.Millisecond, func(sim *core.Simulation) { p.gains(sim, amount) })
}

// spends says whether the spell counts as one that uses Static up: any with a Static cost, Discharge
// and Stormflow too, whose own effects spend it (SpendsStatic, rule.Amount > 0).
func (p *Stormbringer) spends(a *coac.Ability) bool {
	cost := p.G.Resource.Cost(int32(a.ID))
	return cost != nil && cost.Amount > 0
}

// restores gives the character so many percent of its most mana.
func (p *Stormbringer) restores(sim *core.Simulation, pct float64) {
	if p.G.HasManaBar() && pct > 0 {
		p.G.AddMana(sim, p.G.MaxMana()*pct/100, p.mana)
	}
}

// staticRolls rolls a talent's chance, which each Static raises by a twentieth of itself.
func (p *Stormbringer) staticRolls(sim *core.Simulation, id int) bool {
	if !p.Has(id) {
		return false
	}
	chance := p.Chance(id) * (1 + p.Value(staticCharge, 1)/100*p.static())
	return sim.Proc(chance, p.Spells.Spell(id).SpellName)
}

// powered is a hit of the spell's effect i with a share of the character's spell power, for a spell whose share is only
// in what the server's test runs measured.
func powered(a *coac.Ability, i int, share float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, i) + share*spell.SpellPower()
	}
}

// once says whether this is the first time it's asked at this moment, for what a cast brings once however many it
// strikes.
func once(sim *core.Simulation, at *time.Duration) bool {
	if *at == sim.CurrentTime {
		return false
	}
	*at = sim.CurrentTime
	return true
}

// never is a time no fight reaches, for once.
const never = time.Duration(-1) << 62
