package bloodmage

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// eternity is Eternal, a tank: Rotclaw, the Howls and the bats they call.
type eternity struct {
	// curse is Eternal Curse, on all along, with the damage it takes off.
	curse  *core.Aura
	rots   *classkit.Periodic
	rotted core.AuraArray
	// howls is Monstrous Howl, whose stacks are the Bloodfang Bites it's left with, and raised Enraging Howls.
	howls, raised *core.Aura
	bats          *core.Spell
	// screechedAt and calledAt are when Screech of the Darkwing and Shadow Strength last counted a call.
	screechedAt, calledAt time.Duration
	forces, woundings     *core.Spell
	infections            *core.Aura
}

const (
	rotCharges = 2
	rotReturns = 6 * time.Second
	howlBites  = 6
	// callApart is the time between two calls that Screech of the Darkwing doubles, or Shadow Strength counts.
	callApart = time.Second
	// dodgeShare is the share of dodge rating that Bloodmoon Strength adds.
	dodgeShare = 0.25
	// howlCut is what a call takes off the Howls with Shadow Strength.
	howlCut = time.Second
)

// howlIDs are the Howls.
var howlIDs = []int{howl, shadowHowl, wickedHowl, bloodHowl, monstrous}

// isPrey says whether the target is a Humanoid or a Beast.
func isPrey(target *core.Unit) bool {
	return isType(target, proto.MobType_MobTypeHumanoid, proto.MobType_MobTypeBeast)
}

func (p *Bloodmage) registerEternity() {
	p.OnReset(func() { p.screechedAt, p.calledAt = -callApart, -callApart })
	if p.Has(eternalTalent) {
		p.curse = p.Raised(p.Buff(eternal), classkit.AllSchools, p.Value(eternalStance, 0))
		p.curse.Duration = core.NeverExpires
	}
	p.bats = p.Creature(batBite, 1, core.SpellSchoolPhysical)
	if p.Has(rotclaw) {
		p.rots = p.NewPeriodic(p.Ability(p.known(rotclaw)))
		if p.Has(ironClaws) {
			p.rotted = p.ArmorCut(rotclaw, -p.rots.A.Value(2))
		}
	}
	if p.Has(monstrous) {
		p.howls = p.Buff(monstrous)
		p.howls.MaxStacks = howlBites
	}
	if p.Has(enragingHowls) {
		p.raised = p.Raised(p.Buff(howling), classkit.AllSchools, p.Value(howling, 0))
	}
	if p.Has(shadowStrength) {
		h := p.Ability(shadowForce)
		p.forces = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: all})
	}
	if p.Has(enragingWounds) {
		h := p.Ability(enragedWound)
		p.woundings = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one})
	}
	if p.Has(infection) {
		p.infections = p.Gives(p.Buff(infected), classkit.CritChance(p.Value(infected, 0)))
	}
}

// dodgy is a spell's damage with the dodge rating that Bloodmoon Strength adds.
func (p *Bloodmage) dodgy(base func(*core.Simulation, *core.Spell, *core.Unit) float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	if !p.Has(moonStrength) {
		return base
	}
	return func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return base(sim, spell, target) + dodgeShare*p.Stat(stats.Dodge)
	}
}

// calls is a Call of the Darkwing: one or two bats, each of which bites once.
func (p *Bloodmage) calls(sim *core.Simulation, target *core.Unit) {
	h := p.Ability(batBite)
	call := func() {
		n := 1
		if sim.RandomFloat("Shadow Bats") < 0.5 {
			n++
		}
		for i := 0; i < n; i++ {
			classkit.CreatureHit(sim, p.bats, target, h.Roll(sim, 0)+p.Power(h, 0, false, p.strikes))
		}
	}
	call()
	if p.Has(screech) && sim.CurrentTime >= p.screechedAt+callApart {
		p.screechedAt = sim.CurrentTime
		call()
	}
	if p.Has(shadowStrength) && sim.CurrentTime >= p.calledAt+callApart {
		p.calledAt = sim.CurrentTime
		for _, id := range howlIDs {
			p.sooner(sim, id, howlCut)
		}
	}
}

// registerRotclaw is Rotclaw, with its two charges: a strike on every enemy near, which bleeds.
func (p *Bloodmage) registerRotclaw(a *coac.Ability) *core.Spell {
	charges := p.NewCharges(rotCharges, rotReturns)
	first := false
	energize := p.Ability(rotclawRage)
	spell := p.Afflict(p.rots, classkit.Strike{
		Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets },
		When:   func(*core.Simulation, *core.Unit) bool { return charges.Left() > 0 },
		Before: func(sim *core.Simulation, _ *core.Unit) { charges.Use(sim); first = true },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if !hit.Landed {
				return
			}
			if first {
				first = false
				p.enrage(sim, energize.Roll(sim, 0))
			}
			if p.rotted != nil {
				classkit.Stack(sim, p.rotted.Get(hit.Target))
			}
		},
	})
	spell.CD, charges.Spell = charges.Cooldown(p.Kit), spell
	return spell
}

// registerResolve is Eternal Resolve, for its melee haste.
func (p *Bloodmage) registerResolve(a *coac.Ability) *core.Spell {
	buff := p.Hasted(p.Buff(a.ID), classkit.SpeedMelee, a.Value(0))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { buff.Activate(sim) })
}

// registerHowl is Night Hunter's Howl, on every enemy near.
func (p *Bloodmage) registerHowl(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets }})
}

// registerCry is a Howl that deals no damage itself, for what the talents make of it.
func (p *Bloodmage) registerCry(a *coac.Ability) *core.Spell {
	if !p.Has(shadowStrength) && !p.Has(grimOmen) && !p.Has(enragingHowls) {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(*core.Simulation, *core.Unit) {})
}

// registerMonstrous is Monstrous Howl: the next six Bloodfang Bites are quick, cheap, and call the Darkwing.
func (p *Bloodmage) registerMonstrous(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.howls.Activate(sim)
		p.howls.SetStacks(sim, howlBites)
	})
}

// howled is what Eternal's talents bring for a cast, and the buffs it used up.
func (p *Bloodmage) howled(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.is(a, bloodfang) && classkit.Up(p.howls) {
		p.howls.RemoveStack(sim)
		p.calls(sim, target)
	}
	if !p.is(a, howlIDs...) {
		return
	}
	if p.forces != nil {
		p.forces.Cast(sim, target)
	}
	if p.Has(grimOmen) {
		p.calls(sim, target)
	}
	classkit.Stack(sim, p.raised)
	classkit.Stack(sim, p.packed)
}
