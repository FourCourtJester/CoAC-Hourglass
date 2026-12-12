package suncleric

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Seraphim: light from the shield, and a hammer that circles the character.
type seraphim struct {
	arrived  *core.Aura
	bursting *core.Spell
	king     *core.Aura
	hopes    *core.Aura
	share    *core.Spell
	judging  core.AuraArray
	// first is whether the character's first auto attack of the fight is still to come, for Valiance.
	first bool
}

func (p *SunCleric) registerSeraphim() {
	p.OnReset(func() { p.first = true })
	if p.Has(arrival) {
		p.arrived = p.Buff(arrivalBuff)
	}
	if p.Has(eclipse) {
		h := p.Ability(eclipseBurst)
		p.bursting = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 1), Targets: func() int { return h.MaxAffectedTargets }})
	}
	if p.Has(chosenKing) {
		p.king = p.Gives(p.Buff(anointed), classkit.CritChance(p.Value(anointed, 0)))
	}
	if p.Has(bastion) {
		p.hopes = p.GivesNow(p.Buff(bastionBuff), func() stats.Stats { return p.Attributes(p.Value(bastionBuff, 0) / 100) })
	}
	if p.Has(adjudicator) {
		p.share = p.Copy(adjudicated)
	}
	more := 1 + p.Value(judged, 0)/100
	p.judging = p.Debuffs(judged, func(target *core.Unit, aura *core.Aura) {
		scale := func(by float64) {
			for school := range target.PseudoStats.SchoolDamageTakenMultiplier {
				if stats.SchoolIndex(school) != physicalIndex {
					target.PseudoStats.SchoolDamageTakenMultiplier[school] *= by
				}
			}
		}
		aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { scale(more) })
		aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { scale(1 / more) })
	})
}

// blockValue is the character's.
func (p *SunCleric) blockValue() float64 {
	return p.Stat(stats.BlockValue) * p.G.PseudoStats.BlockValueMultiplier
}

// registerDawnbreak is Dawnbreak, which adds the character's block value.
func (p *SunCleric) registerDawnbreak(a *coac.Ability) *core.Spell {
	base := p.Rolled(a, 0)
	return p.Fire(classkit.Strike{A: a, Targets: func() int { return a.MaxAffectedTargets },
		Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			return base(sim, spell, target) + p.blockValue()
		}})
}

// broke is what a cast of Dawnbreak brings: Solar Eclipse a second later, and the Gavels ready, the next one for no
// cooldown.
func (p *SunCleric) broke(sim *core.Simulation) {
	if p.bursting != nil {
		classkit.After(sim, time.Second, func(sim *core.Simulation) {
			p.proc(func() { p.bursting.Cast(sim, p.G.CurrentTarget) })
		})
	}
	if p.arrived != nil && p.Rolls(sim, arrival) {
		p.readyGavels(sim)
		p.Give(sim, p.arrived)
	}
}

// registerHammer is Hammer of Kings, which strikes every enemy near every 3 sec. Its ticks bring no Vow.
func (p *SunCleric) registerHammer(a *coac.Ability) *core.Spell {
	h := p.Ability(hammerHit)
	blow := p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 0 }})
	circling := p.Buff(hammer)
	ticks, every, _ := a.Ticks(0)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		circling.Activate(sim)
		if p.king != nil {
			p.king.Activate(sim)
		}
		classkit.Every(sim, every, int(ticks), false, func(sim *core.Simulation) {
			p.zoned = true
			p.apart(func() { blow.Cast(sim, target) })
			p.zoned = false
		})
	})
}

// registerNova is Solar Nova, which takes a second off the Solar Invocations for each enemy it strikes.
func (p *SunCleric) registerNova(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			for _, id := range invocations {
				p.sooner(sim, id, p.Cut(novaCut, 0))
			}
		}
	}})
}

// registerJusticar is Justicar's Wrath: the target takes more damage from spells after it.
func (p *SunCleric) registerJusticar(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return 1 },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed {
				p.judging.Get(hit.Target).Activate(sim)
			}
		}})
}

// adjudicate is Adjudicator: the target and those near take half of Justicar's Wrath again, and a lone one half as
// much more.
func (p *SunCleric) adjudicate(sim *core.Simulation, target *core.Unit, dealt float64) {
	enemies := p.Enemies(target, 0)
	dealt *= p.Value(adjudicator, 0) / 100
	if len(enemies) == 1 {
		dealt *= 1 + adjudicatedAlone
	}
	for _, enemy := range enemies {
		classkit.CopyHit(sim, p.share, enemy, dealt)
	}
}

const adjudicatedAlone = 0.50
