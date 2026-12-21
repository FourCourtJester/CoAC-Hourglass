package suncleric

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What the character's damage brings (AscensionSunClericEvents.cpp). The hits of the spells another triggers bring as
// much as those it casts, but for the copies, which deal a share of another hit.

// physicalIndex is the sim's school of Physical damage.
const physicalIndex = stats.SchoolIndexPhysical

func (p *SunCleric) registerEvents() {
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Sun Cleric",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit)
			if result.Damage > 0 && (swing || a != nil) && !p.inProc {
				p.proc(func() { p.struck(sim, a, result.Target, swing, result.DidCrit(), result.Damage) })
			}
		},
	}))
}

// struck is what a hit brings: one of an ability's, or a swing's, which has none.
func (p *SunCleric) struck(sim *core.Simulation, a *coac.Ability, target *core.Unit, swing, crit bool, dealt float64) {
	if p.tallying {
		p.tallied += dealt
	}
	if swing {
		p.swung(sim, target, dealt)
	}
	// What a place or the Hammer of Kings deals over time brings no Vow.
	if !p.zoned {
		p.vow(sim, a, target, dealt)
		if a != nil {
			p.hit(sim, a, target, dealt)
		}
	}
	if crit {
		p.crit(sim, swing || a.DmgClass == coac.DmgClassMelee)
	}
}

// swung is what an auto attack brings.
func (p *SunCleric) swung(sim *core.Simulation, target *core.Unit, dealt float64) {
	if p.Has(odyn) && p.Rolls(sim, odyn) {
		classkit.Ready(sim, p.Casts[execution])
	}
	if p.Rolls(sim, sunsworn) {
		p.restore(sim, p.G.MaxMana()*p.Value(sunswornMana, 0)/100)
	}
	if classkit.Up(p.champs) {
		classkit.CopyHit(sim, p.double, target, dealt*p.Value(champion, 0)/100)
	}
	if p.first && p.Has(valiance) {
		p.first = false
		p.apart(func() { p.G.AutoAttacks.MHAuto().Cast(sim, target) })
	}
}

// hit is what an ability's direct hit brings.
func (p *SunCleric) hit(sim *core.Simulation, a *coac.Ability, target *core.Unit, dealt float64) {
	p.dual(sim, a.SchoolMask)
	if a.SchoolMask == classkit.Physical && p.Has(halberd) {
		p.sooner(sim, champion, p.Cut(halberdCut, 0))
	}
	switch {
	case p.is(a, valkyrMain, valkyrOff) && classkit.Up(p.champs):
		classkit.CopyHit(sim, p.double, target, dealt*p.Value(champion, 0)/100)
	case p.is(a, justiceMain, justiceOff) && p.Has(purity) && p.Rolls(sim, purity):
		classkit.Ready(sim, p.Casts[justice])
	case p.is(a, executionMain) && p.Has(knight) && p.Rolls(sim, knight):
		p.StrikeBoth(sim, target, p.main, p.off)
	case p.is(a, justicar) && p.share != nil:
		p.adjudicate(sim, target, dealt)
	}
}

// crit is what any crit brings, and a melee one besides.
func (p *SunCleric) crit(sim *core.Simulation, melee bool) {
	if p.drawn != nil && p.Has(pious) {
		p.drawn.Activate(sim)
	}
	if p.Has(kings) {
		p.sooner(sim, hammer, p.Cut(kingsCut, 0))
	}
	if p.hopes != nil {
		p.hopes.Activate(sim)
		p.restore(sim, p.Value(bastionBuff, 1)+bastionPower*p.G.GetStat(stats.SpellPower))
	}
	if melee {
		classkit.Stack(sim, p.hearted)
	}
}

// bastionPower is the share of spell power in the mana of Bastion of Hope.
const bastionPower = 0.15
