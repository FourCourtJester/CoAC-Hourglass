package stormbringer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// lightning is what Lightning's tree gives (AscensionStormbringerLightning.cpp, AscensionStormbringerTalents.cpp).
type lightning struct {
	// ready is Electrocutioner, and electrocutes Electrocute again (Never Strikes Twice?).
	ready        *core.Aura
	electrocutes *core.Spell

	// armed is the Static there was as Arm of Thorim's cast began.
	armed    float64
	patches  *classkit.Rolling
	volts    *classkit.Periodic
	caged    *core.Aura
	cagedAt  time.Duration
	circuit  time.Duration
	sparkles core.AuraArray
	lords    *core.Aura
	// shaken is what Eye of the Storm leaves on its target with Thundershocker.
	shaken  core.AuraArray
	dark    *core.Aura
	marks   core.AuraArray
	flux    *core.Spell
	waves   *core.Spell
	wavedAt time.Duration

	// charges are Electrical Charge's, and conduit what twenty of them bring.
	charges, conduit *core.Aura
}

const (
	// Arm of Thorim takes 20 ms longer to cast, and deals 0.12% more, for each Static (stormbringer_arm_of_thorim_static).
	armSlower = 20 * time.Millisecond
	armMore   = 0.0012

	// cageGain is the Static each damaging spell brings in Lightning Cage.
	cageGain = 20
	// waveOnVolt is what Thunder Wave deals to a target with Volt, which the sim's data doesn't have (504900).
	waveOnVolt = 1.5
	// wavePower and ridePower are the shares of spell power the server's test runs measured.
	wavePower = 0.6406
	ridePower = 0.4928
	// mostFlux is how many enemies Flux Arc reaches, and patchTicks how often Thorim's Gift's ground burns.
	mostFlux   = 5
	patchTicks = 3
)

func (p *Stormbringer) registerLightning() {
	p.OnReset(func() { p.armed, p.cagedAt, p.circuit, p.wavedAt = 0, never, never, never })
	if p.Has(thunderous) {
		p.Harder(classkit.MagicSchools, p.Value(thunderous, 0), nil)
	}
	if p.Has(electrocutioner) {
		p.ready = p.Buff(electrocuting)
	}
	if p.Has(thorimsGift) {
		p.patches = p.NewRolling(thorimsPatch, patchTicks*p.Value(thorimsGift, 0)/100)
	}
	if p.Has(lightningCage) {
		p.caged = p.Buff(lightningCage)
	}
	if p.Has(sparks) {
		p.sparkles = p.Debuffs(sparked, nil)
	}
	if p.Has(thundershocker) {
		// The root itself does nothing to a raid boss, but the damage is an effect of its own.
		p.shaken = p.Debuffs(stormRooted, nil)
	}
	if p.Has(lordOfLightning) {
		p.lords = p.Buff(lordly)
	}
	if p.Has(darkSkies) {
		p.dark = p.Gives(p.Buff(darkened), classkit.CritChance(p.Value(darkened, 0)))
	}
	if p.Has(fluxArc) {
		p.marks = p.Debuffs(fluxMark, nil)
		p.flux = p.Copy(fluxHit)
	}
	if p.Has(thunderWave) {
		p.registerThunderWave()
	}
	if p.Has(electricCharge) {
		p.registerElectricalCharge()
	}
}

// gathersStatic notes the Static there is as Arm of Thorim's cast begins, and returns what it adds to its cast time.
func (p *Stormbringer) gathersStatic() time.Duration {
	p.armed = p.static()
	return time.Duration(p.armed) * armSlower
}

// registerArmOfThorim is Arm of Thorim: all the Static for a hit that grows with it.
func (p *Stormbringer) registerArmOfThorim(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Mult: func(*core.Simulation, *core.Unit) float64 {
		mult := 1 + p.armed*armMore
		if p.Has(superconductor) {
			mult *= 1 + p.static()*p.Value(superconductor, 0)/100
		}
		return mult
	}, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.sparkled(sim, hit)
		p.fluxes(sim, hit)
		p.patches.Add(sim, hit.Target, hit.Dealt)
	}})
}

// registerForkedLightning is Forked Lightning, which can strike again as Thunder Wave.
func (p *Stormbringer) registerForkedLightning(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		p.fluxes(sim, hit)
		if p.volts.Up(hit.Target) && p.staticRolls(sim, lightningRod) {
			p.spreads(sim, hit.Target)
		}
		if p.waves != nil && p.Rolls(sim, thunderWave) && once(sim, &p.wavedAt) {
			p.waves.Cast(sim, hit.Target)
		}
	}})
}

// spreads puts the target's Volt on the first enemy near it that takes it (SpreadVolt).
func (p *Stormbringer) spreads(sim *core.Simulation, from *core.Unit) {
	for _, u := range p.Enemies(from, 0)[1:] {
		if p.volts.CopyTo(sim, from, u) {
			return
		}
	}
}

// registerThunderWave is Thunder Wave: a hit on those near that gives Volt its full time again.
func (p *Stormbringer) registerThunderWave() {
	s := p.powered(thunderWaveHit, 0, wavePower)
	s.Mult = func(_ *core.Simulation, target *core.Unit) float64 {
		if p.volts.Up(target) {
			return waveOnVolt
		}
		return 1
	}
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed && p.volts.Up(hit.Target) {
			p.volts.Last(sim, hit.Target)
		}
	}
	p.waves = p.Free(s)
}

// registerVolt is Volt. Its ticks bring Static by the server's own rules, which the Resource plays.
func (p *Stormbringer) registerVolt(a *coac.Ability) *core.Spell {
	p.volts = p.NewPeriodic(a)
	return p.Afflict(p.volts, classkit.Strike{})
}

// registerLightningCage is Lightning Cage, whose own Static the Resource gives.
func (p *Stormbringer) registerLightningCage(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.caged.Activate(sim) })
}

// registerRideTheLightning is Ride the Lightning, through the target. Concentrated Static has it restore mana too.
func (p *Stormbringer) registerRideTheLightning(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: powered(a, 2, ridePower), Done: func(sim *core.Simulation, _ *core.Unit) {
		p.restores(sim, p.Value(a.ID, 1))
	}}
	return p.Fire(s)
}

// registerElectricalCharge is Electrical Charge: haste for each second the character stands still, and at the most of
// it ten seconds whose casts use up no Static.
func (p *Stormbringer) registerElectricalCharge() {
	p.charges = p.Hasted(p.Buff(electricCharges), classkit.SpeedCasts, p.Value(electricCharges, 0))
	p.conduit = p.Hasted(p.Buff(chargedConduit), classkit.SpeedCasts, p.Value(chargedConduit, 1))
	p.conduit.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.charges.Deactivate(sim) })
	p.G.Resource.Keep = func(*core.Simulation) bool { return p.conduit.IsActive() }
}

// electrify has Electrical Charge build up from the start of the fight.
func (p *Stormbringer) electrify(sim *core.Simulation) {
	if p.charges == nil {
		return
	}
	classkit.Every(sim, time.Second, 0, false, func(sim *core.Simulation) {
		if p.conduit.IsActive() {
			return
		}
		classkit.Stack(sim, p.charges)
		if p.charges.GetStacks() >= p.charges.MaxStacks {
			p.conduit.Activate(sim)
		}
	})
}

// lightningMore is what the moment multiplies the damage of Lightning's spells by.
func (p *Stormbringer) lightningMore(a *coac.Ability) float64 {
	mult := 1.0
	if classkit.Up(p.ready) && p.Masks(electrocuting, 2, a) {
		mult *= 1 + p.Value(electrocuting, 2)/100
	}
	if classkit.Up(p.lords) && p.Masks(lordly, 0, a) {
		mult *= 1 + p.Value(lordly, 0)/100
	}
	return mult
}

// sparkled is Sparks, from Electrocute and Arm of Thorim.
func (p *Stormbringer) sparkled(sim *core.Simulation, hit classkit.Blow) {
	if p.sparkles != nil && hit.Dealt > 0 {
		p.sparkles.Get(hit.Target).Activate(sim)
	}
}

// fluxes is Flux Arc's mark, from Forked Lightning and Arm of Thorim.
func (p *Stormbringer) fluxes(sim *core.Simulation, hit classkit.Blow) {
	if p.marks != nil && hit.Dealt > 0 {
		p.marks.Get(hit.Target).Activate(sim)
	}
}

// arcs is Flux Arc: a share of a Call Lightning on a marked enemy again, to it and the other marked ones.
func (p *Stormbringer) arcs(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 || !classkit.On(p.marks, hit.Target) {
		return
	}
	struck := 0
	for _, u := range p.Enemies(hit.Target, 0) {
		if struck < mostFlux && classkit.On(p.marks, u) {
			classkit.CopyHit(sim, p.flux, u, hit.Dealt*p.Value(fluxArc, 0)/100)
			struck++
		}
	}
}
