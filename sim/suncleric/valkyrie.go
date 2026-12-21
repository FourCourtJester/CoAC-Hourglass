package suncleric

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Valkyrie: strikes with both weapons, and more of them for every Vow fulfilled.
type valkyrie struct {
	fervors *core.Aura
	// chain is Solar Empowerment.
	chain *core.Spell
	// main and off are Glorious Execution's strikes.
	main, off *core.Spell
	champs    *core.Aura
	double    *core.Spell

	// tallied is the damage dealt since Divine Retribution went up on the target, while tallying.
	tallied  float64
	tallying bool
	payback  *core.Spell
}

func (p *SunCleric) registerValkyrie() {
	p.OnReset(func() { p.tallied, p.tallying = 0, false })
	if p.Has(fervor) {
		p.fervors = p.Buff(fervent)
	}
	if p.Has(empowerment) {
		a := p.Ability(empowered)
		p.chain = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 0)})
	}
	p.payback = p.Copy(retributed)
}

// registerExecution is Glorious Execution, a strike with each hand.
func (p *SunCleric) registerExecution(a *coac.Ability) *core.Spell {
	m, o := p.Ability(executionMain), p.Ability(executionOff)
	flat := func(i int) func(*core.Spell) float64 {
		return func(*core.Spell) float64 { return a.Value(i) }
	}
	p.main = p.Free(classkit.Strike{A: m, Base: p.MainStrike(m, nil, flat(0)), Each: p.executed})
	p.off = p.Free(classkit.Strike{A: o, Base: p.OffStrike(o, nil, flat(2)), Each: p.executed})
	return p.Both(a, p.main, p.off, nil)
}

// executed is the mana Glorious Execution gives for its damage.
func (p *SunCleric) executed(sim *core.Simulation, hit classkit.Blow) {
	share := p.Value(executionMana, 0)
	if p.Has(arbiterGrace) && p.vowed(vowOfGrace) {
		share += p.Value(arbiterShare, 2)
	}
	p.restore(sim, hit.Dealt*share/100)
}

// justices are the two strikes of a cast of Justice: the main hand's Physical, and the off hand's Fire.
func (p *SunCleric) justices(a *coac.Ability) (main, off *core.Spell) {
	m, o := p.Ability(a.Effect(0).Trigger), p.Ability(a.Effect(1).Trigger)
	parts := func(h *coac.Ability) (pct, flat func(*core.Spell) float64) {
		return func(*core.Spell) float64 { return h.Value(0) },
			func(spell *core.Spell) float64 { return h.Value(1) + p.Power(h, 1, false, spell) }
	}
	reach := func() int { return a.MaxAffectedTargets }
	pct, flat := parts(m)
	main = p.Free(classkit.Strike{A: m, Base: p.MainStrike(m, pct, flat), Targets: reach})
	pct, flat = parts(o)
	off = p.Free(classkit.Strike{A: o, Base: p.OffStrike(o, pct, flat), Targets: reach})
	return main, off
}

func (p *SunCleric) registerJustice(a *coac.Ability) *core.Spell {
	main, off := p.justices(a)
	return p.Both(a, main, off, nil)
}

// registerSunstorm is Sunstorm: Justice at once and every second, while the character casts nothing else.
func (p *SunCleric) registerSunstorm(a *coac.Ability) *core.Spell {
	main, off := p.justices(p.Ability(a.Effect(0).Trigger))
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	long := classkit.Length(a)
	return p.busy(a, long, func(sim *core.Simulation, target *core.Unit) {
		classkit.Every(sim, every, 1+int(long/every), true, func(sim *core.Simulation) {
			p.apart(func() { p.StrikeBoth(sim, target, main, off) })
		})
	})
}

// busy is a spell that keeps the character from casting another for so long.
func (p *SunCleric) busy(a *coac.Ability, long time.Duration, do func(*core.Simulation, *core.Unit)) *core.Spell {
	config := p.Utility(a)
	config.Cast.DefaultCast.GCD = max(config.Cast.DefaultCast.GCD, long)
	config.Cast.IgnoreHaste = true
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		p.Begin(sim, target, a)
		do(sim, target)
		p.AfterCast(sim, target, a)
	}
	return p.Register(config, classkit.Strike{A: a})
}

// registerSunslam is Sunslam: blows of Holy damage while the character channels, and swings no weapon. The cast and
// each wave of blows use a charge of Dawn, which each fulfils the Vow without waiting out the second between, and a wave
// brings its Fulfillment, Solar Power and Vow of the Valkyr's attacks once (ADR 0047). Vow of Dawn has it land on more
// enemies, and each of its blows chain to as many more, a tenth less each, instead of bouncing.
func (p *SunCleric) registerSunslam(a *coac.Ability) *core.Spell {
	h := p.Ability(sunslamHit)
	blow := p.Free(classkit.Strike{A: h, Base: func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Value(0) + p.Power(h, 0, false, spell)
	}, Targets: func() int { return 1 + p.chained() }, Nth: func(n int) float64 { return math.Pow(dawnsShare, float64(n)) }})
	ticks, every, _ := a.Ticks(0)
	long := classkit.Length(a)
	return p.busy(a, long, func(sim *core.Simulation, target *core.Unit) {
		p.G.AutoAttacks.StopMeleeUntil(sim, sim.CurrentTime+long, false)
		struck := p.Enemies(target, 1+p.chained())
		if p.moment.fulfils && p.swornOut() {
			if p.vowed(vowOfValkyr) {
				p.valkyr(sim, h, target)
			} else {
				p.fulfil(sim, target)
			}
		}
		classkit.Every(sim, every, int(ticks), false, func(sim *core.Simulation) {
			was := p.moment
			p.spend(sim, a)
			p.moment.wave = true
			for _, on := range struck {
				blow.Cast(sim, on)
			}
			p.moment = was
		})
	})
}

// registerChampion is Champion of the Sun: for a while, auto attacks deal as much again.
func (p *SunCleric) registerChampion(a *coac.Ability) *core.Spell {
	p.champs = p.Buff(champion)
	p.champs.Duration = classkit.Length(a)
	p.double = p.Copy(championCopy)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.champs.Activate(sim) })
}

// registerCall is Valkyr's Calling: the character is away in the air, then lands on its enemies.
func (p *SunCleric) registerCall(a *coac.Ability) *core.Spell {
	h := p.Ability(valkyrsLand)
	land := p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 0 }})
	long := classkit.Length(a)
	return p.busy(a, long, func(sim *core.Simulation, target *core.Unit) {
		p.G.AutoAttacks.StopMeleeUntil(sim, sim.CurrentTime+long, false)
		of := p.moment
		classkit.After(sim, long, func(sim *core.Simulation) {
			was := p.moment
			p.moment = of
			land.Cast(sim, target)
			p.moment = was
		})
	})
}

// registerRetribution is Divine Retribution: a share of the damage the target takes from the character for a while,
// all at once after it, to the enemies near.
func (p *SunCleric) registerRetribution(a *coac.Ability) *core.Spell {
	debuff := p.Debuffs(retribution, nil)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		debuff.Get(target).Activate(sim)
		p.tallied, p.tallying = 0, true
		classkit.After(sim, classkit.Length(a), func(sim *core.Simulation) {
			p.tallying = false
			for _, enemy := range p.Enemies(target, p.Ability(retributed).MaxAffectedTargets) {
				classkit.CopyHit(sim, p.payback, enemy, p.tallied*retributionShare)
			}
		})
	})
}

// retributionShare is what Divine Retribution deals again of the damage it has counted.
const retributionShare = 0.25
