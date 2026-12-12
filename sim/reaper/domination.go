package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// domination is Domination: waves of souls, scythes and wardens, for a tank.
type domination struct {
	// counts counts toward Decimate, and bargains is Hard Bargain.
	counts, bargains *core.Aura
	intimidates      core.AuraArray
	binds            *core.Aura
}

const (
	// decimateAfter is how many Reaps bring Decimate.
	decimateAfter = 6
	// willShare is the share of Strength that Jailer's Will adds to Soul Strike.
	willShare = 0.30
)

func (p *Reaper) registerDomination() {
	if p.Has(decimation) {
		p.counts = p.Buff(decimationCount)
	}
	if p.Has(hardBargain) {
		p.bargains = p.Hasted(p.Buff(bargained), classkit.SpeedMelee, p.Value(bargained, 0))
		p.bargains.Duration = p.Duration(tormentedBuff)
	}
	if p.Has(intimidating) {
		p.intimidates = p.Debuffs(intimidated, nil)
	}
	if p.Has(binder) {
		p.binds = p.Grows(p.Buff(bound), stats.Strength, p.Value(bound, 0))
	}
}

const (
	decimationCount = 573289
	tormentedBuff   = 500481
)

// will is what Jailer's Will adds to Soul Strike.
func (p *Reaper) will() float64 { return willShare * p.Stat(stats.Strength) }

// bargain is Hard Bargain, for as long as Tormented Souls is there: nothing takes its stacks.
func (p *Reaper) bargain(sim *core.Simulation) {
	if p.bargains != nil {
		p.bargains.Activate(sim)
	}
}

// registerDreadwake is Dreadwake, on every enemy in front, with a Reaped Soul.
func (p *Reaper) registerDreadwake(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Weapon(a, false), Targets: all}, func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && !p.split {
			p.split = true
			p.harvests(sim, 1)
			if p.Has(soultaker) {
				p.sooner(sim, tormented, time.Second)
			}
		}
	}))
}

// registerRequiem is Requiem, on every enemy near.
func (p *Reaper) registerRequiem(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets }}, nil))
}

// registerBolstered is Bolstered Form, for its Runic Power and what Intimidating Presence has the enemies take.
func (p *Reaper) registerBolstered(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.empower(sim, p.Value(power30, 0))
		if p.intimidates != nil {
			for _, enemy := range p.Enemies(target, 0) {
				p.intimidates.Get(enemy).Activate(sim)
			}
		}
	})
}

// dominated is what Domination's talents bring for a cast.
func (p *Reaper) dominated(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	if !p.landed {
		return
	}
	switch {
	case p.is(a, soulStrike):
		p.harvests(sim, 1)
		if p.binds != nil {
			p.binds.Activate(sim)
		}
	case p.is(a, requiem, soulrend) && p.Has(soulstorm) && p.Rolls(sim, soulstorm):
		p.harvests(sim, 1)
	}
	if p.is(a, soulStrike, murder) && p.Has(wellOfSouls) {
		p.sooner(sim, scythe, time.Second)
	}
}
