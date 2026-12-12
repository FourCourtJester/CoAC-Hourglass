package pyromancer

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What the character's damage brings (AscensionPyromancerEvents.cpp). The server has the hits of triggered spells
// proc as much as those it casts (TRIGGERED_CAN_PROC in their spell_proc rows), but for those derived leaves out.

// derived says whether the spell is one the scripts have bring no procs.
func derived(a *coac.Ability) bool {
	switch a.ID {
	case emberheartHit, dragonsWrath, sulfuronBlast:
		return true
	}
	return false
}

func (p *Pyromancer) registerEvents() {
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Pyromancer",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 {
				p.struck(sim, p.Data(spell), result.Target, result.DidCrit(), result.Damage)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil && result.Damage > 0 {
				p.ticked(sim, a, result.Target, result.DidCrit())
			}
		},
	}))
}

// struck is what a direct hit brings, of the class's or anything else's, which has no ability.
func (p *Pyromancer) struck(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool, dealt float64) {
	if p.inProc || a != nil && derived(a) {
		return
	}
	p.proc(func() {
		if crit {
			p.critical(sim, a, target)
			if p.Has(dragonsEdge) {
				p.gainHeat(sim, edgeHeat)
			}
		}
		if a != nil && p.burning != nil && a.SchoolMask&classkit.Fire != 0 {
			classkit.Stack(sim, p.burning.Get(target))
		}
		if classkit.Up(p.heart) {
			p.heartHit.Cast(sim, target)
		}
		if a == nil {
			return
		}
		if crit && p.spender(a) {
			p.scorch.Add(sim, target, dealt)
		}
		if p.Has(draconicTalent) {
			p.wrath.Cast(sim, target)
		}
		if classkit.Up(p.volcanic) {
			p.volcanic.Deactivate(sim)
			for _, t := range p.Enemies(target, 0) {
				p.erupting.Apply(sim, t)
			}
		}
	})
}

// edgeHeat is the Heat a direct crit gives with Dragon's Edge.
const edgeHeat = 20

// critical is what any crit brings, a tick's too.
func (p *Pyromancer) critical(sim *core.Simulation, a *coac.Ability, target *core.Unit) {
	if p.Has(toAshes) {
		p.gainHeat(sim, toAshesHeat)
		p.restore(sim, p.Value(toAshesMana, 0)/100*p.G.BaseMana)
	}
	if p.melting != nil && a != nil && a.SchoolMask&classkit.Fire != 0 {
		p.melting.Get(target).Activate(sim)
	}
}

// toAshesHeat is the Heat a crit gives with To Ashes.
const toAshesHeat = 10

// ticked is what a tick of damage over time brings.
func (p *Pyromancer) ticked(sim *core.Simulation, a *coac.Ability, target *core.Unit, crit bool) {
	if p.inProc {
		return
	}
	p.proc(func() {
		if crit {
			p.critical(sim, a, target)
		}
		if p.Kept(ashenSkin) {
			p.restore(sim, p.Value(ashenSkinMana, 0)/100*p.G.BaseMana)
		}
		if p.Rolls(sim, firelord) {
			p.erupt(sim, p.eruptionsTime())
		}
		if classkit.Up(p.magma) && sim.Proc(p.Chance(magmaticBuff), "Magmatic") {
			p.erupter.Cast(sim, target)
		}
		if p.Rolls(sim, wreath) {
			if crit {
				p.gainFlames(sim, 2)
			} else {
				p.gainFlames(sim, 1)
			}
		}
		if !crit {
			return
		}
		if p.fumed != nil && p.is(a, ignite, blaze) {
			classkit.Stack(sim, p.fumed.Get(target))
		}
		if p.Has(stokeTalent) {
			switch {
			case p.is(a, ignite):
				p.stoke(sim, p.ignited, target)
			case p.is(a, infernus):
				p.stoke(sim, p.infernal, target)
			}
		}
	})
}

// spellCrit is pct more chance to crit with spells.
func spellCrit(pct float64) stats.Stats {
	return stats.Stats{stats.SpellCrit: pct * core.CritRatingPerCritChance}
}
