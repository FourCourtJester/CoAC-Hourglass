package runemaster

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// glyphic is Glyphic: the Glyphs that Elemental Burst and Primordial Blast grant, and that Glyphic Ruin and
// Thaumaturgy unleash (AscensionRunemasterGlyphs.cpp).
type glyphic struct {
	// glyphs are Frost, Flame and Arcane Glyph, payloads what each unleashes, and volleys their Primordial Salvos.
	glyphs    [3]*core.Aura
	payloads  [3]*core.Spell
	volleys   [3]*core.Spell
	flames    *classkit.Periodic
	burnings  *classkit.Periodic
	overloads *core.Aura
	scrolls   *core.Aura
	leyMarks  core.AuraArray

	colds    *core.Aura
	fusion   *gatherer
	slinged  *core.Aura
	beholds  *core.Aura
	leylines *core.Aura
	pulses   *core.Spell
	missiles *core.Spell
	// obliterates is Runic Obliteration in Primordial Blast's place.
	obliterates *blastVersion

	scribed  *classkit.Periodic
	scribing *core.Aura
	chapters []chapter
}

// chapter is a Chapter of Manuscription: the tattoo it goes with, its buff, and what it deals.
type chapter struct {
	tattoos []int
	buff    *core.Aura
	script  *core.Spell
}

// gatherer is a debuff that stores a share of what the character deals to its target, for when it ends.
type gatherer struct {
	share   float64
	long    time.Duration
	on      core.AuraArray
	stored  map[*core.Unit]float64
	ends    map[*core.Unit]time.Duration
	release func(sim *core.Simulation, target *core.Unit, amount float64)
}

const (
	pulseEvery = 499 * time.Millisecond
	pulseTimes = 4
	// missiles are Runic Obliteration's, and missileEvery the time between them.
	missileTimes = 3
	missileEvery = 300 * time.Millisecond
	// chapterCasts are the casts a Chapter lasts for, and fading what it deals to each enemy after the first.
	chapterCasts = 10
	fading       = 0.80
	// overloadedMost is how many enemies an overloaded Flame Glyph reaches.
	overloadedMost = 3
)

func (p *Runemaster) registerGlyphic() {
	if p.Has(unleashedPower) {
		p.leyMarks = p.Debuffs(leyMark, nil)
	}
	if p.Has(harnessing) || p.Has(leyPower) {
		p.leylines = p.Buff(harnessed)
	}
	if p.Has(runeslinger) {
		p.slinged = p.Hasted(p.Buff(slinging), classkit.SpeedCasts, p.Value(slinging, 0))
	}
	if p.Has(frostTalent) {
		p.registerGlyphs()
	}
	if p.Has(coldElements) {
		p.colds = p.Buff(coldReady)
	}
	if p.Has(frigidBlast) {
		share := 0.20
		if p.Has(frigidElements) {
			share += p.Value(frigidElements, 2) / 100
		}
		released := p.copyOf(fusionRelease)
		p.fusion = p.newGatherer(frigidFusion, share, func(sim *core.Simulation, target *core.Unit, amount float64) {
			p.copies(sim, released, target, amount)
		})
	}
	if p.Has(beholder) {
		p.beholds = p.Gives(p.Buff(beholder), stats.Stats{stats.SpellCrit: p.Value(beholder, 1) * core.CritRatingPerCritChance})
	}
	if p.Has(oblivionTalent) {
		p.registerOblivion()
	}
	if p.Has(manuscript) {
		p.registerChapters()
	}
}

// registerGlyphs registers the Glyphs and what they unleash.
func (p *Runemaster) registerGlyphs() {
	p.glyphs = [3]*core.Aura{p.Buff(frostGlyph), p.Buff(flameGlyph), p.Buff(arcaneGlyph)}
	if p.Has(overload) {
		p.overloads = p.Buff(overload)
	}
	if p.Has(scroll) {
		p.scrolls = p.Buff(scrolled)
	}

	frost, flame, arcane := p.Ability(frostUnleash), p.Ability(flameUnleash), p.Ability(arcaneUnleash)
	p.flames = p.NewPeriodic(flame).Triggered()
	// Its ticks crit, as the server has them do (CalcPeriodicCritChance).
	p.flames.Crits = true
	p.flames.Base = func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return flame.Value(1)*levelShare + p.Power(flame, 1, true, spell)
	}
	more := p.Ability(flameOverload)
	p.burnings = p.NewPeriodic(more).Triggered()
	p.burnings.Base = func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return more.Value(0)*levelShare + p.Power(more, 0, true, spell)
	}

	p.payloads = [3]*core.Spell{
		p.Free(classkit.Strike{A: frost, Base: p.inked(frost), Targets: one}),
		p.Free(classkit.Strike{A: flame, Base: p.inked(flame), Targets: p.flamed, Each: func(sim *core.Simulation, hit classkit.Blow) {
			if !hit.Landed {
				return
			}
			p.flames.Apply(sim, hit.Target)
			if classkit.Up(p.overloads) {
				p.burnings.Apply(sim, hit.Target)
			}
		}}),
		p.Free(classkit.Strike{A: arcane, Base: p.inked(arcane), Targets: all}),
	}
	if p.Has(salvos) {
		p.volleys = [3]*core.Spell{p.Around(frostSalvo, 0), p.Around(flameSalvo, 0), p.Around(arcaneSalvo, 0)}
	}
}

// inked is a Glyph's damage, which the server scales by level.
func (p *Runemaster) inked(a *coac.Ability) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Value(0)*levelShare + p.Power(a, 0, false, spell)
	}
}

// flamed is how many enemies Flame Glyph reaches: two more when it's overloaded.
func (p *Runemaster) flamed() int {
	if classkit.Up(p.overloads) {
		return overloadedMost
	}
	return 1
}

// inscribes grants the next Glyph: Frost, then Flame, then Arcane, for the talents the character has.
func (p *Runemaster) inscribes(sim *core.Simulation) {
	if p.glyphs[0] == nil {
		return
	}
	next := 0
	switch {
	case p.Has(arcaneTalent) && p.glyphs[1].IsActive():
		next = 2
	case p.Has(flameTalent) && p.glyphs[0].IsActive():
		next = 1
	}
	p.glyphs[next].Activate(sim)
}

// releases unleashes the Glyphs the character has on the target, once the spell that does it is cast, whether it hit or
// not (UnleashGlyphs, AscensionRunemasterGlyphs.cpp). An overload ends with it.
func (p *Runemaster) releases(sim *core.Simulation, target *core.Unit) {
	if p.glyphs[0] == nil {
		return
	}
	active, any := [3]bool{}, false
	for i, glyph := range p.glyphs {
		if glyph.IsActive() {
			active[i], any = true, true
			glyph.Deactivate(sim)
		}
	}
	for i, on := range active {
		if !on {
			continue
		}
		p.payloads[i].Cast(sim, target)
		if p.volleys[i] != nil {
			p.volleys[i].Cast(sim, target)
		}
		classkit.Stack(sim, p.scrolls)
	}
	if any && classkit.Up(p.overloads) {
		p.overloads.Deactivate(sim)
	}
}

// unleashedMore is what Scroll of Magic and an overload multiply a Glyph's damage by.
func (p *Runemaster) unleashedMore(a *coac.Ability) float64 {
	if !p.is(a, frostUnleash, flameUnleash, arcaneUnleash) {
		return 1
	}
	mult := 1 + p.Value(scrolled, 0)/100*classkit.Stacks(p.scrolls)
	if p.is(a, arcaneUnleash) && classkit.Up(p.overloads) {
		mult *= p.pct(overload, 0)
	}
	return mult
}

// registerRuin is Glyphic Ruin.
func (p *Runemaster) registerRuin(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Done: p.releases})
}

// registerThaumaturgy is Thaumaturgy.
func (p *Runemaster) registerThaumaturgy(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Done: p.releases})
}

// registerOverload is Glyphic Overload: every Glyph at once, and more from each.
func (p *Runemaster) registerOverload(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.overloads.Activate(sim)
		for _, glyph := range p.glyphs {
			if glyph != nil {
				glyph.Activate(sim)
			}
		}
	})
}

// registerFrigidBlast is Frigid Blast, which starts Frigid Fusion.
func (p *Runemaster) registerFrigidBlast(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one,
		Before: func(sim *core.Simulation, _ *core.Unit) {
			if classkit.Up(p.colds) {
				p.colds.Deactivate(sim)
			}
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed {
				p.fusion.starts(sim, hit.Target)
			}
		}})
}

// freshens is Cold Elements: a chance to have Frigid Blast ready, and its next cast instant.
func (p *Runemaster) freshens(sim *core.Simulation) {
	if p.colds != nil && p.Rolls(sim, coldElements) {
		p.colds.Activate(sim)
		classkit.Ready(sim, p.Casts[frigidBlast])
	}
}

// registerPulse is Primordial Pulse: four pulses on the enemies in its area. Each weapon with Earth makes it come back
// sooner and deal more with Bursting Pulses.
func (p *Runemaster) registerPulse(a *coac.Ability) *core.Spell {
	h := p.Ability(pulseHit)
	p.pulses = p.Free(classkit.Strike{A: h, Targets: func() int { return h.MaxAffectedTargets },
		Base: func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return a.Value(0) + p.Power(h, 0, false, spell)
		},
		Mult: func(*core.Simulation, *core.Unit) float64 {
			return 1 + p.Value(earthRune, 2)/100*float64(p.on(engraveEarth))
		}})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		if n := p.on(engraveEarth); n > 0 {
			p.sooner(sim, pulse, p.Cut(earthRune, 1)*time.Duration(n))
		}
		classkit.Every(sim, pulseEvery, pulseTimes, false, func(sim *core.Simulation) { p.pulses.Cast(sim, target) })
	})
}

// registerBeholder is Eye of the Beholder.
func (p *Runemaster) registerBeholder(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.beholds.Activate(sim) })
}

// registerOblivion is Runic Obliteration, which has Primordial Blast's place for a while: three missiles, each with a
// Glyph.
func (p *Runemaster) registerOblivion() {
	h, a := p.Ability(oblivionHit), p.Ability(oblivion)
	p.missiles = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.inscribes(sim)
		p.primed(sim, hit)
	}})
	config := classkit.Triggered(p.Utility(a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		p.Begin(sim, target, a)
		classkit.Every(sim, missileEvery, missileTimes, false, func(sim *core.Simulation) { p.missiles.Cast(sim, target) })
		p.afterCast(sim, target, a)
	}
	p.obliterates = p.addVersion(oblivionReady, oblivion, p.Register(config, classkit.Strike{A: a}))
}

// prepares is Elemental Burst's chance to put Runic Obliteration in Primordial Blast's place.
func (p *Runemaster) prepares(sim *core.Simulation) {
	if p.obliterates != nil && p.Rolls(sim, oblivionTalent) {
		p.replaces(sim, p.obliterates)
	}
}

// registerChapters registers Manuscription's damage over time and its Chapters.
func (p *Runemaster) registerChapters() {
	p.scribed = p.NewPeriodic(p.Ability(manuscribed)).Triggered()
	p.scribing = p.BuffNamed("Transcribing", transcribing)
	for _, c := range []struct {
		tattoos      []int
		buff, script int
	}{
		{[]int{tattooFire}, flameChapter, flameScript},
		{[]int{tattooWater, tattooFrost}, frostChapter, frostScript},
		{[]int{tattooEarth, tattooAir}, natureChapter, natureScript},
		{[]int{tattooArcane}, arcaneChapter, arcaneScript},
	} {
		h, buff := p.Ability(c.script), p.Buff(c.buff)
		buff.MaxStacks = chapterCasts
		p.chapters = append(p.chapters, chapter{c.tattoos, buff, p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0),
			Targets: func() int { return h.MaxAffectedTargets }, Nth: func(n int) float64 { return math.Pow(fading, float64(n)) }})})
	}
}

// registerManuscript is Manuscription.
func (p *Runemaster) registerManuscript(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.scribed.Spell.Cast(sim, target)
		p.scribing.Activate(sim)
	})
}

// transcribes has a direct spell read from the Chapter the character has, and the next Glyphic Ruin or Thaumaturgy
// after Manuscription grant the one that goes with its tattoos.
func (p *Runemaster) transcribes(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.scribed == nil || !p.is(a, runeblade, primordial, elemental, ruin, thaumaturgy, frigidBlast) {
		return
	}
	for _, c := range p.chapters {
		if classkit.Up(c.buff) {
			classkit.Spend(sim, c.buff)
			c.script.Cast(sim, target)
		}
	}
	if !p.is(a, ruin, thaumaturgy) || !classkit.Up(p.scribing) {
		return
	}
	for _, c := range p.chapters {
		for _, id := range c.tattoos {
			if p.tattoo(id) {
				p.scribing.Deactivate(sim)
				c.buff.Activate(sim)
				c.buff.SetStacks(sim, chapterCasts)
				return
			}
		}
	}
}

// startsLeylines has Harnessing Leylines give its stack every second.
func (p *Runemaster) startsLeylines(sim *core.Simulation) {
	if p.Has(harnessing) {
		classkit.Every(sim, time.Second, 0, false, p.harnesses)
	}
}

// harnesses is one more Harnessed Leylines. The first one's time isn't renewed.
func (p *Runemaster) harnesses(sim *core.Simulation) {
	if !p.leylines.IsActive() {
		p.leylines.Activate(sim)
		p.leylines.SetStacks(sim, 1)
		return
	}
	p.leylines.AddStack(sim)
}

// newGatherer is a debuff that stores the share of the damage the character deals to its target, and releases it as it
// ends.
func (p *Runemaster) newGatherer(id int, share float64, release func(*core.Simulation, *core.Unit, float64)) *gatherer {
	g := &gatherer{
		share: share, long: p.Duration(id), on: p.Debuffs(id, nil), release: release,
		stored: map[*core.Unit]float64{}, ends: map[*core.Unit]time.Duration{},
	}
	p.OnReset(func() {
		clear(g.stored)
		clear(g.ends)
	})
	return g
}

// starts puts the debuff on the target, or up again with what it has stored.
func (g *gatherer) starts(sim *core.Simulation, target *core.Unit) {
	g.ends[target] = sim.CurrentTime + g.long
	g.on.Get(target).Activate(sim)
	classkit.After(sim, g.long, func(sim *core.Simulation) {
		if ends, ok := g.ends[target]; !ok || sim.CurrentTime < ends {
			return
		}
		amount := g.stored[target] * g.share
		delete(g.ends, target)
		delete(g.stored, target)
		g.on.Get(target).Deactivate(sim)
		g.release(sim, target, amount)
	})
}

// adds has the debuff store some damage.
func (g *gatherer) adds(target *core.Unit, dealt float64) {
	if g == nil {
		return
	}
	if _, ok := g.ends[target]; ok {
		g.stored[target] += dealt
	}
}

// gathers is what the character deals to the target, for what stores it.
func (p *Runemaster) gathers(target *core.Unit, dealt float64) {
	p.fusion.adds(target, dealt)
	p.brandings.adds(target, dealt)
}
