package stormbringer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// wind is what Wind's tree gives the character itself. What it gives its Air Elemental is elemental's.
type wind struct {
	echoes   *core.Spell
	updrafts *classkit.Periodic
	drafts   *classkit.Charges
	gales    *classkit.Charges
	stormy   *core.Aura
	// empowered is while the next Gale deals three times as much (Aurat Scripts).
	empowered *core.Aura
	soothed   *core.Aura
}

const (
	galeCharges  = 3
	draftCharges = 2
	// windReturns is how long a charge of Gale or Updraft takes to come back.
	windReturns = 10 * time.Second
	// updraftPower is the share of spell power in each tick that the server's test runs measured, a little under the data's.
	updraftPower = 0.0672
)

func (p *Stormbringer) registerWind() {
	if p.Has(tempestCalling) {
		p.echoes = p.Copy(aeroblastEcho)
	}
	if p.Has(hurricanes) {
		p.stormy = p.Raised(p.Buff(unshackledSelf), classkit.AllSchools, p.Value(unshackledSelf, 0))
	}
	if p.Has(auratScripts) {
		p.empowered = p.Buff(auratGale)
	}
	if p.Has(comfortingWinds) {
		p.soothed = p.Hasted(p.Buff(comforted), classkit.SpeedCasts, p.Value(comforted, 0))
	}
	p.registerElemental()
}

// registerAeroblast is Aeroblast: a hit, and a share of it again a second later, which nothing changes, PvE Power
// included.
func (p *Stormbringer) registerAeroblast(a *coac.Ability) *core.Spell {
	share := p.Value(tempestCalling, 1) / 100
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: p.kingsTargets, Nth: chained(a), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		if p.Has(invigoration) {
			p.invigorates(sim)
		}
		classkit.After(sim, time.Second, func(sim *core.Simulation) {
			classkit.CopyHit(sim, p.echoes, hit.Target, hit.Dealt*share/core.PvePowerDamageMultiplier(&p.G.Unit, hit.Target))
		})
	}})
}

// registerUpdraft is Updraft on the ground beneath the target. A second one adds nothing while the first is there, so it
// only has it last longer.
func (p *Stormbringer) registerUpdraft(a *coac.Ability) *core.Spell {
	p.updrafts = p.NewPeriodic(a)
	p.updrafts.Base = powered(a, 0, updraftPower)
	p.drafts = p.NewCharges(draftCharges, windReturns)
	s := classkit.Strike{CD: windReturns, When: func(*core.Simulation, *core.Unit) bool { return p.drafts.Left() > 0 }}
	s.Before = func(sim *core.Simulation, _ *core.Unit) { p.drafts.Use(sim) }
	s.Done = func(sim *core.Simulation, target *core.Unit) {
		if p.Has(aeromancy) {
			p.elementalDraft(sim, target)
		}
	}
	p.drafts.Spell = p.Afflict(p.updrafts, s)
	return p.drafts.Spell
}

// registerGale is Gale. Its Static is the Resource's to give.
func (p *Stormbringer) registerGale(a *coac.Ability) *core.Spell {
	p.gales = p.NewCharges(galeCharges, windReturns)
	s := classkit.Strike{A: a, Base: p.Rolled(a, 0), CD: windReturns, When: func(*core.Simulation, *core.Unit) bool { return p.gales.Left() > 0 }}
	s.Before = func(sim *core.Simulation, _ *core.Unit) { p.gales.Use(sim) }
	s.Done = func(sim *core.Simulation, _ *core.Unit) { classkit.Spend(sim, p.empowered) }
	p.gales.Spell = p.Fire(s)
	return p.gales.Spell
}

// registerKiss is Kiss of the Clouds, which only counts for what Gift of Air has it give the Air Elemental.
func (p *Stormbringer) registerKiss(a *coac.Ability) *core.Spell {
	if p.gift == nil {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.gift.Activate(sim) })
}

// registerUnshackle is Unshackle, with Hurricanes.
func (p *Stormbringer) registerUnshackle(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.unshackled.Activate(sim)
		if p.stormy != nil {
			p.stormy.Activate(sim)
		}
	})
}

// registerSkyfall is Skyfall, which waits for the Air Elemental's next hit.
func (p *Stormbringer) registerSkyfall(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.falling.Activate(sim) })
}

// registerNimbus is Nimbus, which has Unshackle ready again.
func (p *Stormbringer) registerNimbus(a *coac.Ability) *core.Spell {
	return p.Use(a, func(sim *core.Simulation, _ *core.Unit) bool {
		return p.Casts[unshackle] != nil && classkit.CooldownLeft(sim, p.Casts[unshackle]) > 0
	}, func(sim *core.Simulation, _ *core.Unit) { classkit.Ready(sim, p.Casts[unshackle]) })
}

// airbent are the spells Master Airbender has ready sooner.
var airbent = []int{kissOfTheClouds, skyfall, bodyOfLightning}

// windCast is what a cast of the character's brings Wind.
func (p *Stormbringer) windCast(sim *core.Simulation, a *coac.Ability) {
	if p.Has(evergale) && p.is(a, aeroblast) && p.gales != nil {
		p.gales.Give(sim)
	}
	if p.Has(masterAirbender) && p.is(a, gale) {
		for _, id := range airbent {
			classkit.Sooner(sim, p.Casts[id], time.Second)
		}
	}
	if p.Has(cyclonesRecharge) && p.is(a, shock, gale, electrocute) {
		classkit.Sooner(sim, p.Casts[kissOfTheClouds], p.Cut(cyclonesCut, 0))
	}
	if p.Has(wrathOfAlAkir) && p.spends(a) {
		classkit.Lengthen(sim, p.unshackled, time.Duration(p.Value(unshackledLonger, 0))*time.Millisecond, 0)
	}
}
