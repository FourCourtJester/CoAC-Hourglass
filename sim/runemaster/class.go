package runemaster

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// class is what every Runemaster has.
type class struct {
	// turn says which weapon the next Weapon Engraving is for: the off hand's once the main hand has had one.
	turn bool
	// blades are Runeblade's charges.
	blades *classkit.Charges
	// blast is Primordial Blast's button, and blastAt when its own cooldown ends while another spell has its place.
	blast   *core.Spell
	blastAt time.Duration
	// recast is Primordial Blast again, for Primordial Echoes.
	recast *core.Spell

	zeniths    *core.Aura
	doubled    *classkit.Charges
	converging *core.Aura
	blasts     *core.Spell
	powers     *core.Aura
	shrouds    *core.Aura
	// shroud is Runeshroud as the stealth a fight can begin in.
	shroud      *classkit.Stealth
	breaks      *core.Aura
	steadied    *core.Aura
	rifting     *core.Aura
	warps       *core.Spell
	explosions  *core.Spell
	burnedHits  *core.Spell
	sigils      map[int]*core.Aura
	sigilCopies map[int]*core.Spell
	sigilShares map[int]float64
	// vanished is while Glyph of Disappearance lets Phase Out be cast once more.
	vanished   *core.Aura
	arcaneDots *classkit.Rolling
}

const (
	bladeCharges = 3
	bladeReturns = 5 * time.Second
	zenithMost   = 2
	zenithReturn = 45 * time.Second
	convergences = 10
	// glacialIn is how long Glacial Rune takes to explode.
	glacialIn = time.Second
	// warpIn is how long after its throw the character goes to its dagger, the GCD of the throw.
	warpIn = 500 * time.Millisecond
	// sigilTicks are the ticks of Palm Sigil: Arcane's damage over time.
	sigilTicks = 4
)

func (p *Runemaster) registerClass() {
	if p.tattoo(tattooFire) {
		p.Harder(classkit.AllSchools, p.heat(), nil)
	}
	p.zeniths = p.Buff(zenith)
	p.converging = p.Buff(convergence)
	p.converging.MaxStacks = convergences
	p.blasts = p.Around(converged, 0)
	p.blastAt = 0
	p.OnReset(func() { p.turn, p.blastAt = false, 0 })

	p.powers = p.Gives(p.Raised(p.Buff(powerRune), classkit.MagicSchools, p.Value(powerRune, 0)), classkit.CritChance(p.Value(powerRune, 1)))
	p.shrouds = p.Buff(phaseOut)
	p.shrouds.Duration = core.NeverExpires
	p.shroud = p.NewStealth(p.shrouds)
	if p.Has(breakout) {
		p.breaks = p.Buff(breaking)
	}
	if p.Has(primordialism) {
		p.steadied = p.Gives(p.Buff(primordialist), classkit.CritChance(p.Value(primordialist, 0)))
	}
	if p.Has(bladeRift) {
		p.rifting = p.Raised(p.Buff(rifted), classkit.MagicSchools, p.Value(rifted, 0))
	}
	p.warps = p.Around(warpHit, 0)
	p.explosions = p.Around(glacialHit, 1)

	if p.Has(disappearance) {
		p.vanished = p.Buff(vanishing)
	}

	p.sigils, p.sigilCopies, p.sigilShares = map[int]*core.Aura{}, map[int]*core.Spell{}, map[int]float64{}
	for _, id := range []int{fireSigil, frostSigil, arcaneSigil} {
		aura := p.Buff(p.known(id))
		aura.MaxStacks = 1
		if p.Has(fury) {
			aura.MaxStacks += int32(p.Value(fury, 0))
		}
		p.sigils[id], p.sigilShares[id] = aura, p.Value(p.known(id), 0)/100
	}
	p.sigilCopies[fireSigil], p.sigilCopies[frostSigil] = p.Copy(fireCopy), p.Copy(frostCopy)
	p.arcaneDots = p.NewRolling(arcaneTicks, sigilTicks*p.sigilShares[arcaneSigil])
}

// builders are how each spell is registered, by its first rank.
func (p *Runemaster) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		engraveFire: p.registerEngraving, engraveWater: p.registerEngraving, engraveEarth: p.registerEngraving,
		engraveAir: p.registerEngraving, engraveIce: p.registerEngraving, engraveArcane: p.registerEngraving,

		runeblade:   p.registerRuneblade,
		primordial:  p.registerPrimordial,
		elemental:   p.registerElemental,
		warpdagger:  p.registerWarpdagger,
		glacial:     p.registerGlacial,
		zenith:      p.registerZenith,
		convergence: p.registerConvergence,
		powerRune:   p.registerPowerRune,
		phaseOut:    p.registerPhaseOut,
		fireSigil:   p.registerSigil,
		frostSigil:  p.registerSigil,
		arcaneSigil: p.registerSigil,

		ruin:        p.registerRuin,
		thaumaturgy: p.registerThaumaturgy,
		overload:    p.registerOverload,
		frigidBlast: p.registerFrigidBlast,
		pulse:       p.registerPulse,
		beholder:    p.registerBeholder,
		manuscript:  p.registerManuscript,

		brand:      p.registerBrand,
		ancients:   p.registerAncients,
		tempest:    p.registerTempest,
		earthFists: p.registerFists,
		leyPower:   p.registerLeyPower,

		smolder:        p.registerSmolder,
		hurricane:      p.registerHurricane,
		hoarfrost:      p.registerHoarfrost,
		primordialFury: p.registerFury,
		fracture:       p.registerFracture,
		genesis:        p.registerGenesis,
		turbulence:     p.registerTurbulence,

		// The planner switches on the tattoos and etchings that count.
		tattooFire: p.Nothing, tattooWater: p.Nothing, tattooEarth: p.Nothing, tattooArcane: p.Nothing, tattooFrost: p.Nothing,
		tattooAir: p.Nothing,
		561236:    p.Nothing, 561237: p.Nothing, 560295: p.Nothing, 561241: p.Nothing, 561242: p.Nothing,
		561243: p.Nothing, 561260: p.Nothing,
		// These guard, heal, carry, hide, hinder or scout, or take what a raid boss doesn't have.
		805382: p.Nothing, 807013: p.Nothing, 500639: p.Nothing, 807822: p.Nothing, 524930: p.Nothing,
		800995: p.Nothing, 520269: p.Nothing, 804674: p.Nothing, 807823: p.Nothing, 807828: p.Nothing, 803679: p.Nothing,
		560316: p.Nothing, 561265: p.Nothing, 801103: p.Nothing, 520229: p.Nothing, 804060: p.Nothing, 804232: p.Nothing,
		802631: p.Nothing, 500270: p.Nothing, 500464: p.Nothing,
	}
}

// tattoo says whether the character has the Runic Tattoos.
func (p *Runemaster) tattoo(id int) bool { return p.Kept(id) }

// heat is what Runic Tattoos: Fire adds to the damage of crits, in percent of their bonus.
func (p *Runemaster) heat() float64 { return p.Value(p.known(tattooFire), 1) }

// shrouded says whether the character can cast what needs Runeshroud: in it, or as Waveforged, Runic Breakout or Runic
// Tempest let it.
func (p *Runemaster) shrouded() bool {
	return classkit.Up(p.shrouds) || classkit.Up(p.breaks) || classkit.Up(p.waves) || classkit.Up(p.tempests)
}

// gate has the Palm Sigils need Runeshroud.
func (p *Runemaster) gate(a *coac.Ability) core.CanCastCondition {
	if a.CasterAuraSpell != shroudNeeded {
		return nil
	}
	return func(*core.Simulation, *core.Unit) bool { return p.shrouded() }
}

// leaves ends Runeshroud, with what its talents give then.
func (p *Runemaster) leaves(sim *core.Simulation) {
	if !classkit.Up(p.shrouds) {
		return
	}
	p.shrouds.Deactivate(sim)
	for _, aura := range []*core.Aura{p.breaks, p.steadied} {
		if aura != nil {
			aura.Activate(sim)
		}
	}
}

// costShare is what the buffs on the character leave of a spell's cost.
func (p *Runemaster) costShare(a *coac.Ability) float64 {
	switch {
	case p.is(a, runeblade) && p.slashes():
		return p.costOf(surging, a)
	case p.is(a, runeblade) && classkit.Up(p.winds):
		return max(0, p.pct(windsage, 1))
	case p.is(a, primordial):
		if v := p.version(); v != nil {
			return p.costOf(v.blast, a)
		}
	case p.is(a, ruin) && p.Has(unleashedInk) && p.tattoo(tattooWater):
		return p.pct(inkWater, 0)
	}
	return 1
}

// costOf is the cost of the spell that has the button's place, as a share of the button's own.
func (p *Runemaster) costOf(id int, button *coac.Ability) float64 {
	return float64(p.Ability(id).ManaCostPercentage) / float64(button.ManaCostPercentage)
}

// modify is what the buffs on the character make of a spell's cast.
func (p *Runemaster) modify(a *coac.Ability, cast *core.Cast) {
	switch {
	case p.is(a, fireSigil, frostSigil, arcaneSigil) && classkit.Up(p.breaks),
		p.is(a, frigidBlast) && classkit.Up(p.colds):
		cast.CastTime = 0
	case p.is(a, hurricane):
		// The character can cast nothing else while it strikes.
		cast.GCD = classkit.Length(a)
	}
}

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by.
func (p *Runemaster) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if a.SchoolMask&classkit.MagicSchools != 0 && classkit.On(p.leyMarks, target) {
		mult *= p.pct(leyMark, 0)
	}
	if classkit.Up(p.lords) && p.is(a, firebrand, iceHit, earthHit, arcaneHit, brandHit) {
		mult *= p.pct(runelordBuff, 0)
	}
	if ticks {
		return mult
	}
	if classkit.Up(p.beholds) && p.is(a, ruin, primordial, ignis, lithos, hydros, stratus, oblivionHit) {
		mult *= p.pct(beholder, 0)
	}
	if p.is(a, runeblade, elemental) {
		mult *= 1 + p.Value(harnessed, 0)/100*classkit.Stacks(p.leylines)
	}
	return mult * p.unleashedMore(a) * p.brandedMore(a) * p.riftedMore(sim, a)
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *Runemaster) moreCrit(_ *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if a.DmgClass == coac.DmgClassMagic && classkit.On(p.exposed, target) {
		crit += p.Value(runicPowerCrit, 0)
	}
	if p.Has(elementalStrikes) && a.DmgClass == coac.DmgClassMagic && a.SchoolMask&(classkit.Fire|classkit.Frost|classkit.Nature) != 0 {
		crit += p.Value(elementalStrikes, 0)
	}
	if p.is(a, ruin) && p.Has(arcaneStudent) && classkit.Up(p.overloads) {
		crit += 100
	}
	if p.Has(glyphMaster) && p.is(a, frostUnleash, flameUnleash, arcaneUnleash) {
		crit += p.Value(glyphMaster, 0) * classkit.Stacks(p.scrolls)
	}
	if p.freezes(a) {
		crit += p.Value(p.Rank(frostSpectre2, frostSpectre1), 0)
	}
	return crit
}

// moreCritDamage is the share added to the bonus of a spell's crits.
func (p *Runemaster) moreCritDamage(a *coac.Ability, _ *core.Unit) float64 {
	more := 0.0
	if p.is(a, hurricaneHit) && p.Has(heedMyCall) {
		// The server has the talent count the strikes too, which its data leaves out.
		more += p.Value(heedMyCall, 0) / 100
	}
	if p.is(a, ruin) && p.Has(unleashedInk) && p.tattoo(tattooFire) {
		more += p.Value(inkFire, 0) / 100
	}
	if p.Has(glyphMaster) && p.is(a, frostUnleash, flameUnleash, arcaneUnleash) {
		more += p.Value(glyphMaster, 1) / 100 * classkit.Stacks(p.scrolls)
	}
	if p.freezes(a) {
		more += p.Value(p.Rank(frostSpectre2, frostSpectre1), 1) / 100
	}
	return more
}

// afterCast is what a cast of the character's brings once its hits are dealt.
func (p *Runemaster) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.is(a, primordial, ignis, lithos, hydros, stratus, oblivion) {
		p.blasted(sim, target, a)
	}
	if p.is(a, runeblade) {
		p.struckBlade(sim)
	}
	if p.is(a, primordial, elemental) {
		p.inscribes(sim)
	}
	if p.is(a, elemental) {
		p.prepares(sim)
	}
	p.transcribes(sim, target, a)
}

// blasted is what a cast of Primordial Blast brings, in any of its versions.
func (p *Runemaster) blasted(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	switch {
	case p.Has(eternalMagic):
		for i := 0; i < bladeCharges; i++ {
			p.blades.Give(sim)
		}
	case p.Has(riftTalent):
		p.blades.Give(sim)
	}
	p.overwhelms(sim)
	if p.Has(ancientWarrior) {
		p.sooner(sim, ancients, p.Cut(ancientCut, 0))
	}
	if p.Has(leylineMage) {
		p.sooner(sim, pulse, p.Cut(leylineCut, 0))
	}
	if p.is(a, primordial) && (p.tattoo(tattooWater) || p.tattoo(tattooFrost)) {
		// The server counts Frost's tattoos as Water's here.
		p.restore(sim, p.G.MaxMana()*p.Value(tattooMana, 0)/100)
	}
	p.UseUp(sim, p.frosts)
}

// struckBlade is what a cast of Runeblade brings.
func (p *Runemaster) struckBlade(sim *core.Simulation) {
	p.overwhelms(sim)
	if p.Has(ancientWarrior) {
		p.sooner(sim, ancients, p.Cut(ancientCut, 0))
	}
	p.counts(sim)
}

// registerRuneblade is Runeblade, or Surging Slash when that has its place.
func (p *Runemaster) registerRuneblade(a *coac.Ability) *core.Spell {
	p.blades = p.NewCharges(bladeCharges, bladeReturns)
	targets := func() int {
		if classkit.Up(p.furies) {
			return 1 + int(p.Value(primordialFury, 2))
		}
		return 1
	}
	struck := false
	s := classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: targets, CD: bladeReturns, When: func(*core.Simulation, *core.Unit) bool {
		return p.blades.Left() > 0
	}}
	s.Before = func(sim *core.Simulation, _ *core.Unit) {
		struck = false
		p.blades.Use(sim)
	}
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed || hit.Dealt <= 0 {
			return
		}
		if !struck {
			struck = true
			p.fists(sim, hit)
		}
		p.blows(sim, hit)
		p.decodes(sim, hit.Target)
		p.detonates(sim, hit.Target)
	}
	spell := p.Fire(s)
	p.blades.Spell = spell
	p.surges(spell)
	return spell
}

// decodes is Decoder: a chance for Runeblade and Elemental Burst to set the engravings off.
func (p *Runemaster) decodes(sim *core.Simulation, target *core.Unit) {
	if p.Rolls(sim, decoder) {
		p.unleashes(sim, target)
	}
}

// primed is what a hit of any version of Primordial Blast brings.
func (p *Runemaster) primed(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 {
		return
	}
	if hit.Crit && p.Rolls(sim, primordialEchoes) {
		target := hit.Target
		classkit.After(sim, time.Duration(p.Value(547525, 0))*time.Millisecond, func(sim *core.Simulation) {
			p.recast.Cast(sim, target)
		})
	}
	if p.etched != nil {
		classkit.Stack(sim, p.etched.Get(hit.Target))
	}
	if p.exposed != nil {
		p.exposed.Get(hit.Target).Activate(sim)
	}
	p.freshens(sim)
}

// version is the spell that has the place of Primordial Blast now, nil for none.
func (p *Runemaster) version() *blastVersion {
	for _, v := range p.versions {
		if classkit.Up(v.ready) {
			return v
		}
	}
	return nil
}

// blastVersion is a spell that can take Primordial Blast's place, and the buff that says it has.
type blastVersion struct {
	ready *core.Aura
	blast int
	spell *core.Spell
}

// replaces puts another spell in the place of Primordial Blast. It has no cooldown of the blast's, so it can be cast
// at once; the blast has the rest of its own afterwards.
func (p *Runemaster) replaces(sim *core.Simulation, v *blastVersion) {
	if p.blast == nil {
		return
	}
	if p.version() == nil {
		p.blastAt = classkit.ReadyAt(p.blast)
	}
	for _, other := range p.versions {
		if other != v && classkit.Up(other.ready) {
			other.ready.Deactivate(sim)
		}
	}
	v.ready.Activate(sim)
	classkit.Ready(sim, p.blast)
}

// returns gives Primordial Blast its place back.
func (p *Runemaster) returns(sim *core.Simulation) {
	if sim.CurrentTime < sim.Duration && p.version() == nil && p.blastAt > sim.CurrentTime {
		p.blastTo(p.blastAt)
	}
}

// blastTo has Primordial Blast be ready at a time.
func (p *Runemaster) blastTo(at time.Duration) {
	for _, cd := range []core.Cooldown{p.blast.CD, p.blast.SharedCD} {
		if cd.Timer != nil {
			cd.Set(at)
		}
	}
}

// addVersion registers a spell that can take Primordial Blast's place.
func (p *Runemaster) addVersion(ready, blast int, spell *core.Spell) *blastVersion {
	v := &blastVersion{ready: p.Buff(ready), blast: blast, spell: spell}
	v.ready.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.returns(sim) })
	p.versions = append(p.versions, v)
	return v
}

// registerPrimordial is Primordial Blast, or the spell that has its place.
func (p *Runemaster) registerPrimordial(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: p.primed}
	if p.Has(primordialEchoes) {
		p.recast = p.Free(s)
	}
	button := p.Fire(s)
	p.blast = button
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		v := p.version()
		if v == nil {
			plain(sim, target, spell)
			return
		}
		at := p.blastAt
		p.blastAt = 0
		v.ready.Deactivate(sim)
		classkit.Becomes(sim, target, button, v.spell)
		p.blastTo(max(at, sim.CurrentTime))
	}
	return button
}

// registerElemental is Elemental Burst.
func (p *Runemaster) registerElemental(a *coac.Ability) *core.Spell {
	if p.Has(burnedEtching) {
		p.burnedHits = p.copyOf(burnedCopy)
	}
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		if p.leyMarks != nil {
			p.leyMarks.Get(hit.Target).Activate(sim)
		}
		if p.burnedHits != nil && p.on(engraveFire) > 0 {
			p.copies(sim, p.burnedHits, hit.Target, hit.Dealt*p.Value(burning, 0)/100)
		}
		p.freshens(sim)
		p.decodes(sim, hit.Target)
	}})
}

// registerWarpdagger is Warpdagger. From range the character goes to its dagger at once, for the damage around it; a
// melee Runemaster's flies thirty yards past the boss, so it only throws it.
func (p *Runemaster) registerWarpdagger(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		if classkit.Up(p.shrouds) && p.rifting != nil {
			p.rifting.Activate(sim)
		}
		if classkit.Up(p.shrouds) && p.Has(shroudwalker) {
			classkit.Ready(sim, p.Casts[warpdagger])
		}
		if p.Has(spellfire) {
			p.ignite(sim)
		}
		if p.Spec == SpecGlyphic {
			classkit.After(sim, warpIn, func(sim *core.Simulation) { p.warps.Cast(sim, target) })
		}
	})
}

// registerGlacial is Glacial Rune, for its damage: raid bosses can't be frozen.
func (p *Runemaster) registerGlacial(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, glacialIn, func(sim *core.Simulation) { p.explosions.Cast(sim, target) })
	})
}

// registerZenith is Zenith, with Runelord's blow and, with Echoes of Eternity, two charges.
func (p *Runemaster) registerZenith(a *coac.Ability) *core.Spell {
	when := core.CanCastCondition(nil)
	if p.Has(echoes) {
		p.doubled = p.NewCharges(zenithMost, zenithReturn)
		// The second charge waits for the first one's time to end.
		when = func(*core.Simulation, *core.Unit) bool { return p.doubled.Left() > 0 && !classkit.Up(p.zeniths) }
	}
	spell := p.Use(a, when, func(sim *core.Simulation, target *core.Unit) {
		if p.doubled != nil {
			p.doubled.Use(sim)
		}
		p.zeniths.Activate(sim)
		if p.lords != nil {
			p.lords.Activate(sim)
			p.lordly.Cast(sim, target)
		}
	})
	if p.doubled != nil {
		p.doubled.Spell = spell
	}
	return spell
}

// registerConvergence is Convergence.
func (p *Runemaster) registerConvergence(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.converging.Activate(sim)
		p.converging.SetStacks(sim, convergences)
	})
}

// registerPowerRune is Power Engraving, which the character stands in.
func (p *Runemaster) registerPowerRune(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.powers.Activate(sim) })
}

// registerPhaseOut is Phase Out, for the Runeshroud it gives. The character's next hit ends it. With Glyph of
// Disappearance it can be cast once more in a while before its cooldown counts, from the first cast on.
func (p *Runemaster) registerPhaseOut(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.shrouds.Activate(sim)
		if p.vanished == nil {
			return
		}
		if p.vanished.IsActive() {
			p.vanished.Deactivate(sim)
			return
		}
		p.vanished.Activate(sim)
		p.holds(sim, p.Casts[phaseOut], p.vanished)
	})
}

// holds lets the spell be cast again while the aura is up. If it isn't, its cooldown runs on as if it had all along.
func (p *Runemaster) holds(sim *core.Simulation, spell *core.Spell, while *core.Aura) {
	at := classkit.ReadyAt(spell)
	classkit.Ready(sim, spell)
	classkit.After(sim, while.Duration, func(sim *core.Simulation) {
		if classkit.ReadyAt(spell) <= sim.CurrentTime {
			spell.CD.Set(max(at, sim.CurrentTime))
		}
	})
}

// registerSigil is a Palm Sigil: a share of the next hit again.
func (p *Runemaster) registerSigil(a *coac.Ability) *core.Spell {
	aura := p.sigils[p.First(a)]
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		aura.Activate(sim)
		aura.SetStacks(sim, aura.MaxStacks)
		if p.codices != nil {
			p.codices.Activate(sim)
			p.codices.SetStacks(sim, p.codices.MaxStacks)
		}
	})
}

// takes has a direct hit of any spell of the character's use the Palm Sigils, whether it cast the spell itself or not.
func (p *Runemaster) takes(sim *core.Simulation, target *core.Unit, dealt float64, school int) {
	for _, id := range []int{fireSigil, frostSigil, arcaneSigil} {
		aura := p.sigils[id]
		if !classkit.Up(aura) || id != fireSigil && school&classkit.MagicSchools == 0 {
			continue
		}
		classkit.Spend(sim, aura)
		if id == arcaneSigil {
			p.arcaneDots.Add(sim, target, p.resolved(target, dealt))
			continue
		}
		// A sigil's own hit is none that another takes, but it rolls the engravings.
		if copied := classkit.CopyHit(sim, p.sigilCopies[id], target, p.resolved(target, dealt*p.sigilShares[id])); copied > 0 {
			p.gathers(target, copied)
			p.rolls(sim, damageEvent{target: target, dealt: copied})
		}
	}
}
