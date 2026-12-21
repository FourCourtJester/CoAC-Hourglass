package reaper

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// underwalking is Underwalk, the Reaper's stealth, which a player can have the character begin the fight in, and what it
// gives (AscensionReaperTalents.cpp, AscensionReaperSpellContracts.cpp). It can't be entered in a fight but with Soul's Shade.
type underwalking struct {
	hidden *classkit.Stealth
	// shadows is From the Shadows' crit chance, sworn Sinister Litany's damage for the next spell, and ghosted Ghost, in
	// which Spectre Stride can be cast as if from Underwalk.
	shadows, sworn, ghosted *core.Aura
	// ambushes is Anima Ambusher's damage over time.
	ambushes *classkit.Rolling
}

const (
	// underwalkForm is the bit of Underwalk's form in the stances a spell is for.
	underwalkForm = 1 << 29
	// animaTicks is how many ticks Anima Ambush has, each the talent's share of Spectre Stride's hit.
	animaTicks = 5
)

func (p *Reaper) registerUnderwalk() {
	p.hidden = p.NewStealth(p.Buff(underwalk)).EndsWithAttacks()
	if p.Has(fromShadows) {
		p.shadows = p.Gives(p.Buff(shadowCrit), classkit.CritChance(p.Value(shadowCrit, 0)))
		p.hidden.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.shadows.Activate(sim) })
	}
	if p.Has(ghost) {
		p.sworn, p.ghosted = p.Buff(litany), p.BuffNamed("Ghost", ghostProc)
	}
	if p.Has(animaAmbusher) {
		p.ambushes = p.NewRolling(animaAmbush, animaTicks*p.Value(animaAmbusher, 0)/100)
	}
}

// needsUnderwalk says whether the character can cast what's for Underwalk alone. Ghost lets it cast Spectre Stride.
func (p *Reaper) needsUnderwalk(a *coac.Ability) core.CanCastCondition {
	strides := p.is(a, stride)
	return func(*core.Simulation, *core.Unit) bool {
		return p.hidden.IsActive() || strides && classkit.Up(p.ghosted)
	}
}

// registerLitany is Sinister Litany: three Reaped Souls, and with Ghost more damage for the next spell. It can't be cast
// again during Ghost, and the sim doesn't cast it with every Reaped Soul there already. Its
// half second of global cooldown plays as a whole one, the least the sim has.
func (p *Reaper) registerLitany(a *coac.Ability) *core.Spell {
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !classkit.Up(p.ghosted) && p.count() < soulsFor }, func(sim *core.Simulation, _ *core.Unit) {
		p.harvests(sim, soulsFor)
		p.Give(sim, p.sworn)
		if p.ghosted != nil {
			p.ghosted.Activate(sim)
		}
	})
}

// registerStride is Spectre Stride: its hit, whose roll is the stride's own, with its Runic Power, and Between Shadows'
// Reaped Soul for the cast.
func (p *Reaper) registerStride(a *coac.Ability) *core.Spell {
	h := p.Ability(strideHit)
	s := p.hits(classkit.Strike{A: h, Cast: a, Targets: one, Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0) + p.Power(h, 1, false, spell)
	}}, func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.empower(sim, p.Ability(power20).Value(0))
		}
		// The ticks hold the PvE Power of the hit, and get none of their own (AscensionInheritsPowerScaling).
		p.ambushes.Add(sim, hit.Target, hit.Dealt/core.PvePowerDamageMultiplier(&p.G.Unit, hit.Target))
	})
	s.Done = func(sim *core.Simulation, _ *core.Unit) {
		if p.Has(betweenShadows) {
			p.harvests(sim, 1)
		}
	}
	return p.Fire(s)
}

// registerShade is Shade: Underwalk again, in the middle of the fight.
func (p *Reaper) registerShade(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.hidden.Activate(sim) })
}

// swears is what Sinister Litany multiplies the damage of the character's next spell by.
func (p *Reaper) swears() float64 {
	if p.inProc || !classkit.Up(p.sworn) {
		return 1
	}
	return 1 + p.Value(litany, 2)/100
}

// forswears has a cast that dealt damage use Sinister Litany up.
func (p *Reaper) forswears(sim *core.Simulation) {
	if p.landed && p.sworn != nil {
		p.UseUp(sim, p.sworn)
	}
}
