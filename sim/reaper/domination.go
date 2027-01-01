package reaper

import (
	"math"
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
	// decimateAfter is how many Soul Strikes bring Decimate.
	decimateAfter = 6
	// willShare is the share of Strength that Jailer's Will adds to Soul Strike and Decimate.
	willShare = 0.40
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

// will is what Jailer's Will adds to Soul Strike and Decimate.
func (p *Reaper) will() float64 {
	if !p.Has(jailersWill) {
		return 0
	}
	return math.Floor(willShare * p.Stat(stats.Strength))
}

// decimates says whether Soul Strike's button is Decimate.
func (p *Reaper) decimates() bool {
	return p.counts != nil && classkit.Stacks(p.counts) >= decimateAfter
}

// decimator is Decimate: Soul Strike's damage on every enemy near, as Shadow and with what changes Soul Strike, where
// the data's row has damage of its own. It gives a Reaped Soul, a Soul Fragment, and Runic Power for each enemy.
func (p *Reaper) decimator(strike *coac.Ability, base func(*core.Simulation, *core.Spell, *core.Unit) float64) *core.Spell {
	d := p.altered(p.Ability(decimate), func(row *coac.Spell) {
		row.SchoolMask, row.SpellFamilyFlags = strike.SchoolMask, strike.SpellFamilyFlags
	})
	split := p.fragmented()
	return p.Turned(p.hits(classkit.Strike{A: d, Base: base, Targets: func() int { return d.MaxAffectedTargets }}, func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && !p.split {
			p.harvests(sim, 1)
		}
		split(sim, hit)
		if hit.Dealt > 0 {
			p.empower(sim, p.Value(power5, 0))
		}
	}))
}

// altered is the ability with its data's row as the server's scripts have it.
func (p *Reaper) altered(a *coac.Ability, change func(row *coac.Spell)) *coac.Ability {
	row := *a.Spell
	change(&row)
	b := p.G.AbilityOf(&row)
	b.Tooltip = a.Tooltip
	return b
}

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

// bolsteredCD is Bolstered Form's cooldown, in milliseconds, as the server has it: the data's row has a minute.
const bolsteredCD = 90000

// registerBolstered is Bolstered Form, for its Runic Power and what Intimidating Presence has the enemies take.
func (p *Reaper) registerBolstered(a *coac.Ability) *core.Spell {
	a = p.altered(a, func(row *coac.Spell) { row.RecoveryTime = bolsteredCD })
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
	switch {
	case p.counts == nil:
	case p.is(a, soulStrike):
		classkit.Stack(sim, p.counts)
	case p.is(a, decimate):
		p.counts.Deactivate(sim)
	}
	if !p.landed {
		return
	}
	if p.is(a, soulStrike, decimate) && p.binds != nil {
		p.binds.Activate(sim)
	}
	switch {
	case p.is(a, soulStrike):
		p.harvests(sim, 1)
	case p.is(a, requiem, soulrend) && p.Has(soulstorm) && p.Rolls(sim, soulstorm):
		p.harvests(sim, 1)
	}
	if p.is(a, soulStrike, murder) && p.Has(wellOfSouls) {
		p.sooner(sim, scythe, time.Second)
	}
}
