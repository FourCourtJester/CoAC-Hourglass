package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// souls are the Soul Fragments, three of which make a Reaped Soul, and the Reaped Souls, three of which bring Soul
// Infusion (AscensionCompat.cpp, ConsumeReaperSouls and the resource rules).
type souls struct {
	reaped, fragments, infused *core.Aura
	// had is how many Reaped Souls the character had as the cast being made began, and landed whether any of it did.
	had    int
	landed bool
	// low is whether the cast began with less Runic Power than Backswing's Reap needs.
	low bool
	// purging is Purgatory, and raging Masochistic Rage.
	purging, raging *core.Aura
	// reaps is Soul Harvest's blast, and splintering Soul Splinters.
	reaps       *core.Spell
	splintering *classkit.Periodic
}

// soulsFor is how many Soul Fragments make a Reaped Soul, and Reaped Souls Soul Infusion.
const soulsFor = 3

func (p *Reaper) registerSouls() {
	p.OnReset(func() { p.had, p.landed = 0, false })
	p.reaped, p.fragments, p.infused = p.Buff(soul), p.Buff(fragment), p.Buff(infusion)
	for _, aura := range []*core.Aura{p.reaped, p.infused} {
		aura.Duration = core.NeverExpires
	}
	if p.Has(purgatory) {
		p.purging = p.Buff(purgatorial)
	}
	p.raging = p.Raised(p.Buff(masochistic), classkit.AllSchools, p.Value(masochistic, 1))
	if p.Has(harvestSoul) {
		h := p.Ability(harvestHit)
		p.reaps = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one})
	}
	if p.Has(splinters) {
		p.splintering = p.NewPeriodic(p.Ability(splinter)).Triggered()
	}
}

// count is how many Reaped Souls the character has.
func (p *Reaper) count() int { return int(classkit.Stacks(p.reaped)) }

// harvests gives the character so many Reaped Souls, and what its talents bring for having more.
func (p *Reaper) harvests(sim *core.Simulation, n int) {
	was := p.count()
	p.reaped.Activate(sim)
	p.reaped.SetStacks(sim, int32(min(soulsFor, was+n)))
	if p.count() > was {
		p.reapedMore(sim)
	}
	if p.count() >= soulsFor && !p.infused.IsActive() {
		p.infused.Activate(sim)
		classkit.Stack(sim, p.purging)
	}
}

// splits gives the character so many Soul Fragments.
func (p *Reaper) splits(sim *core.Simulation, n int) {
	for i := 0; i < n; i++ {
		if classkit.Stacks(p.fragments) >= soulsFor-1 {
			p.fragments.Deactivate(sim)
			p.harvests(sim, 1)
		} else {
			classkit.Stack(sim, p.fragments)
		}
	}
}

// reapedMore is what the talents bring for a Reaped Soul (ApplyHarvestedSoulTalents).
func (p *Reaper) reapedMore(sim *core.Simulation) {
	target := p.G.CurrentTarget
	if p.splintering != nil {
		for _, enemy := range p.Enemies(target, 0) {
			p.splintering.Apply(sim, enemy)
		}
	}
	if p.Rolls(sim, painbringer) {
		if p.raging.IsActive() {
			classkit.Lengthen(sim, p.raging, millis(p.Value(painLonger, 0)), 0)
		} else {
			p.enrages(sim, millis(p.Value(painShort, 0)))
		}
	}
	if p.reaps != nil && p.Rolls(sim, harvestSoul) {
		p.apart(func() { p.reaps.Cast(sim, target) })
	}
	if p.Has(culling) && p.Rolls(sim, culling) {
		p.conjure(sim, target, 1, cullingTime)
	}
}

// enrages is Masochistic Rage, for so long.
func (p *Reaper) enrages(sim *core.Simulation, long time.Duration) {
	p.raging.Duration = long
	p.raging.Activate(sim)
}

// millis is a number of the data's as a time.
func millis(ms float64) time.Duration { return time.Duration(ms) * time.Millisecond }

// infuses says whether the spell needs Soul Infusion.
func (p *Reaper) infuses(a *coac.Ability) bool { return a.CasterAuraSpell == infusion }

// gate has the spells that take Reaped Souls need them, and those for Underwalk need that.
func (p *Reaper) gate(a *coac.Ability) core.CanCastCondition {
	if a.Stances&underwalkForm != 0 {
		return p.needsUnderwalk(a)
	}
	switch a.CasterAuraSpell {
	case infusion:
		return func(*core.Simulation, *core.Unit) bool { return p.infused.IsActive() }
	case soul:
		return func(*core.Simulation, *core.Unit) bool { return p.reaped.IsActive() }
	}
	return nil
}

// harvestKeeps is the chance that Harvest Time leaves Soul Infusion.
const harvestKeeps = 0.50

// takes has the cast take the Reaped Souls it needs, unless no enemy was hit or Harvest Time leaves them.
func (p *Reaper) takes(sim *core.Simulation, a *coac.Ability) {
	needs := p.infuses(a)
	if !needs && a.CasterAuraSpell != soul {
		return
	}
	if needs && classkit.Up(p.harvesting) && sim.RandomFloat("Harvest Time") < harvestKeeps {
		return
	}
	if needs && !p.landed && !p.is(a, withering) {
		return
	}
	p.reaped.Deactivate(sim)
	p.infused.Deactivate(sim)
	if needs && p.Has(tormentor) {
		p.sooner(sim, tormented, p.Cut(tormentorCut, 0))
	}
}

const (
	// spenderLow and spenderHigh are the Runic Power, in tenths, that a spell which takes Soul Infusion gives.
	spenderLow, spenderHigh = 200, 300
)

// gains is the Runic Power that a hit of a cast gives (reaper_runic_power_gains).
func (p *Reaper) gains(sim *core.Simulation, a *coac.Ability) {
	switch {
	case p.is(a, reap, dirge):
		more := 0.0
		if p.Has(backswing) {
			more = p.Value(backswing, 0)
		}
		p.empower(sim, p.Ability(power7).Roll(sim, 0)+more)
	case p.is(a, thresh, bloodshatter):
		p.empower(sim, p.Ability(power7).Roll(sim, 0))
	case p.is(a, doomrend, soulrend, requiem, withering):
		p.empower(sim, spenderLow+(spenderHigh-spenderLow)*sim.RandomFloat("Runic Power"))
	case p.is(a, soulslam):
		p.empower(sim, spenderLow)
	case p.is(a, deathchaser):
		p.empower(sim, p.Ability(power14).Roll(sim, 0))
	}
}
