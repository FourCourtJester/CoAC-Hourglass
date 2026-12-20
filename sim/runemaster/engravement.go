package runemaster

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// engravement is Engravement: Runic Brand, whose mark Runeblade blows up, and fists that set the engravings off.
type engravement struct {
	brandings *gatherer
	branding  *core.Spell
	// offBrand marks Runic Brand's second hit, the off hand's (spell_ascension_runemaster_brand_weapons).
	offBrand bool
	// marked is what each target's mark has left.
	marked  core.AuraArray
	bursts  *core.Spell
	steam   *core.Spell
	steamAt time.Duration
	offHits *core.Spell

	uncovers *core.Aura
	carving  []*core.Aura
	// versions are the spells that can take Primordial Blast's place, and ignition what Ignis leaves.
	versions  []*blastVersion
	elements  []*blastVersion
	ignition  *core.Aura
	etched    core.AuraArray
	lords     *core.Aura
	lordly    *core.Spell
	tempests  *core.Aura
	fistsUp   *core.Aura
	earthens  *core.Aura
	airborne  *core.Aura
	harvests  *core.Aura
	harvested *core.Spell
	// extra is true while the swings Stone Savant gives play, which give no more.
	extra bool
}

const (
	// steamEvery is the time between two Wild Steams of Steam Conjurer's, and steamFor the enemies that Earth, Wind,
	// and Fire needs.
	steamEvery = 3 * time.Second
	steamFor   = 5
	// skyAttacks are the attacks Sky and Stone lasts for.
	skyAttacks = 10
	// mostHarvest is the most enemies Ley Power draws from.
	mostHarvest = 10
)

func (p *Runemaster) registerEngravement() {
	p.OnReset(func() { p.steamAt, p.extra = 0, false })
	if p.Has(brand) {
		p.registerMarks()
	}
	if p.Has(fistsTalent) {
		p.offHits = p.copyOf(fistsCopy)
	}
	if p.Has(uncovered) {
		p.uncovers = p.Buff(uncovering)
	}
	if p.Has(carvings) {
		p.registerCarvings()
	}
	if p.Has(mastery) {
		p.registerElements()
	}
	if p.Has(magicEtchings) {
		p.etched = p.ArmorCut(leybreaker, p.Value(leybreaker, 0))
	}
	if p.Has(runelord) {
		p.lords = p.Buff(runelordBuff)
		p.lordly = p.Around(runelordHit, 0)
	}
	if p.Has(tempest) {
		p.tempests = p.Buff(tempest)
	}
	if p.Has(earthFists) {
		p.fistsUp = p.Buff(earthFists)
		p.earthens = p.Hasted(p.Buff(earthenFists), classkit.SpeedMelee, p.Value(earthenFists, 0))
	}
	if p.Has(skyAndStone) {
		p.airborne = p.Hasted(p.Buff(skyHaste), classkit.SpeedMelee, p.Value(skyHaste, 0))
		p.airborne.MaxStacks = 0
	}
	if p.Has(leyPower) {
		p.harvests = p.Buff(leyHarvest)
		p.harvests.MaxStacks = mostHarvest
		p.harvested = p.copyOf(leyCopy)
	}
	if p.Has(steamTalent) || p.Has(steamConjurer) {
		p.steam = p.Around(wildSteam, 0)
	}
}

// registerMarks registers Runic Brand's hit, its mark, and the explosion.
func (p *Runemaster) registerMarks() {
	h, b := p.Ability(brandHit), p.Ability(p.known(brand))
	value := func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return b.Roll(sim, 0) + p.Power(h, 0, false, spell)
	}
	p.branding = p.Free(classkit.Strike{A: h, Base: value, Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && len(p.elements) > 0 && p.Rolls(sim, mastery) {
			p.replaces(sim, p.elements[int(sim.RandomFloat("Elemental Mastery")*float64(len(p.elements)))])
		}
	}})
	marks := 1
	if p.Has(leyborn) {
		marks += int(p.Value(leyborn, 0))
	}
	p.marked = p.Debuffs(brandMark, func(_ *core.Unit, aura *core.Aura) { aura.MaxStacks = int32(marks) })
	p.bursts = p.Free(classkit.Strike{A: p.Ability(explosion), Base: p.Rolled(p.Ability(explosion), 0), Targets: all})
}

// registerBrand is Runic Brand: a hit with each weapon, and the mark.
func (p *Runemaster) registerBrand(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.branding.Cast(sim, target)
		if p.G.HasOHWeapon() {
			p.offBrand = true
			p.branding.Cast(sim, target)
			p.offBrand = false
		}
		mark := p.marked.Get(target)
		mark.Activate(sim)
		mark.SetStacks(sim, mark.MaxStacks)
	})
}

// detonates has a Runeblade blow the target's mark up.
func (p *Runemaster) detonates(sim *core.Simulation, target *core.Unit) {
	if !classkit.On(p.marked, target) {
		return
	}
	classkit.Spend(sim, p.marked.Get(target))
	p.bursts.Cast(sim, target)
	if p.Has(steamTalent) && len(p.Enemies(target, 0)) >= steamFor {
		p.steam.Cast(sim, target)
	}
}

// brandedMore is what Engravement's talents multiply a spell's damage by.
func (p *Runemaster) brandedMore(a *coac.Ability) float64 {
	switch {
	case p.is(a, brandHit) && p.Has(tempo):
		// The server has the talent count each weapon's hit, which its data leaves out.
		return p.pct(tempo, 0)
	case p.is(a, ancients) && p.on(engraveFire) > 0:
		return p.pct(fireRune, 1)
	}
	return 1
}

// fists is Fists of Power: half of a Runeblade's hit again with the off hand.
func (p *Runemaster) fists(sim *core.Simulation, hit classkit.Blow) {
	if p.offHits != nil && p.G.HasOHWeapon() {
		p.copies(sim, p.offHits, hit.Target, hit.Dealt*p.Value(fistsAmount, 0)/100)
	}
}

// overwhelms is Power Overwhelming: a chance to have Runic Brand ready. The crit chance it names is gone before the
// next cast, as the server's buff has no duration.
func (p *Runemaster) overwhelms(sim *core.Simulation) {
	if p.Rolls(sim, overwhelming) {
		classkit.Ready(sim, p.Casts[brand])
	}
}

// registerAncients is Fist of the Ancients, on two enemies, with one of four carvings.
func (p *Runemaster) registerAncients(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Done: func(sim *core.Simulation, _ *core.Unit) {
		if p.uncovers != nil {
			p.uncovers.Activate(sim)
		}
		if len(p.carving) > 0 {
			if aura := p.carving[int(sim.RandomFloat("Elemental Carvings")*float64(len(p.carving)))]; aura != nil {
				aura.Activate(sim)
			}
		}
	}})
}

// registerCarvings registers the four carvings. Earth's, the nil one, heals.
func (p *Runemaster) registerCarvings() {
	fire := p.Gives(p.Buff(fireCarving), stats.Stats{stats.ArmorPenetration: p.Value(fireCarving, 0) * core.ArmorPenPerPercentArmor})
	water := p.Buff(waterCarving)
	water.ApplyOnGain(func(aura *core.Aura, sim *core.Simulation) {
		classkit.Every(sim, time.Second, int(aura.Duration/time.Second), false, func(sim *core.Simulation) { p.restore(sim, p.Value(waterCarving, 0)) })
	})
	air := p.Hasted(p.Buff(airCarving), classkit.SpeedMelee, p.Value(airCarving, 0))
	p.carving = []*core.Aura{fire, water, nil, air}
}

// registerElements registers Primordial Blast's four elemental versions.
func (p *Runemaster) registerElements() {
	p.ignition = p.Buff(ignited)
	quick := p.Hasted(p.Buff(stratused), classkit.SpeedAll, p.Value(stratused, 0))
	for _, v := range []struct {
		ready, blast int
		leaves       *core.Aura
	}{{ignisReady, ignis, p.ignition}, {lithosReady, lithos, nil}, {hydrosReady, hydros, nil}, {stratusReady, stratus, quick}} {
		a, leaves := p.Ability(v.blast), v.leaves
		spell := p.Turned(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
			if leaves != nil && hit.Landed {
				leaves.Activate(sim)
			}
			p.primed(sim, hit)
		}})
		p.elements = append(p.elements, p.addVersion(v.ready, v.blast, spell))
	}
}

// registerTempest is Runic Tempest: Fist of the Ancients at once, and what needs Runeshroud for a while.
func (p *Runemaster) registerTempest(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.tempests.Activate(sim)
		classkit.Ready(sim, p.Casts[ancients])
	})
}

// registerFists is Fists of Power, whose swings bring Earthen Fists.
func (p *Runemaster) registerFists(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.fistsUp.Activate(sim) })
}

// registerLeyPower is Ley Power: a share of all damage again for each enemy near.
func (p *Runemaster) registerLeyPower(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.harvests.Activate(sim)
		p.harvests.SetStacks(sim, int32(len(p.Enemies(target, mostHarvest))))
	})
}

// harvest is Ley Power's share of some damage, which has PvE Power's already.
func (p *Runemaster) harvest(sim *core.Simulation, e damageEvent) {
	if !classkit.Up(p.harvests) {
		return
	}
	share := p.Value(leyHarvest, 0) / 100 * classkit.Stacks(p.harvests)
	p.copies(sim, p.harvested, e.target, e.dealt*share/core.PvePowerDamageMultiplier(&p.G.Unit, e.target))
	if !e.periodic && (e.a == nil || e.a.DmgClass == coac.DmgClassMelee) {
		p.harnesses(sim)
	}
}

// gusty is what a hit of Air or Earth brings: Sky and Stone's haste.
func (p *Runemaster) gusty(sim *core.Simulation) {
	if p.airborne != nil && p.Rolls(sim, skyAndStone) {
		p.airborne.Activate(sim)
	}
}

// quakes is what a hit of Earth brings.
func (p *Runemaster) quakes(sim *core.Simulation, e damageEvent) {
	p.gusty(sim)
	if p.Has(steamConjurer) && sim.CurrentTime >= p.steamAt && p.Rolls(sim, steamConjurer) {
		p.steamAt = sim.CurrentTime + steamEvery
		p.steam.Cast(sim, e.target)
	}
	if e.crit && p.Has(stoneSavant) && classkit.Up(p.earthens) && !p.extra {
		target := e.target
		classkit.After(sim, 0, func(sim *core.Simulation) {
			p.extra = true
			for i := 0; i < int(p.Value(stoneSwings, 0)); i++ {
				p.G.AutoAttacks.MHAuto().Cast(sim, target)
			}
			p.extra = false
		})
	}
}
