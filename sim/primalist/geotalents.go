package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Geomancy's proc talents (spec 95), and the spells and auras they cast.
const (
	ShamansMaskID        = 800185
	RockslideID          = 560154
	OneWithTheEarthID    = 704402
	OneWithTheEarthMana  = 524366
	VolcanicBlastID      = 680451
	VolcanicBlastHitID   = 681353
	EarthPummelingID     = 560182
	EarthPummelingDebuff = 504201
	JourneyID            = 560510
	CragID               = 302590
	GeomoldingID         = 560169
	GeomoldingBuffID     = 560170
	HeavyEarthID         = 706160
	HeavyEarthBuffID     = 560142
	HeavyEarthHitID      = 561198
	RupturerID           = 706208
	RupturerSoonerID     = 681354

	// rockslideAfter is how long a second Stoneshard takes to come.
	rockslideAfter = 500 * time.Millisecond
	// cragAfter is how long a crag takes to explode.
	cragAfter = 3 * time.Second
)

// geotalents are what the talents put up and cast, nil for one the character doesn't have.
type geotalents struct {
	Rockslide      *core.Spell
	Cracking       *core.Aura
	VolcanicBlast  *core.Spell
	EarthPummeling core.AuraArray
	Crag           *core.Spell
	CragDebuff     core.AuraArray
	Geomolding     *core.Aura
	HeavyEarth     *core.Aura
	HeavyEarthHit  *core.Spell

	// What each stack of Geomolding adds to Terrasurge's damage.
	geomold float64
	// What a crag has the target take more from Earthquake.
	cragQuake float64
	// rupturerSooner is what Rupturer has a Lithic Lance take off Terrasurge's cooldown.
	rupturerSooner time.Duration
	// lanceCost is Lithic Lance's cost as a share of Geode Barrage's.
	lanceCost float64
}

func (p *Primalist) registerGeotalents() {
	p.periodicCrits = p.Coac.Learned(EarthshakerID) || p.Coac.Learned(TherazanesBlessingID)
	p.registerShamansMask()
	p.registerStoneshardTalents()
	p.registerCracking()
	p.registerVolcanicBlast()
	p.registerEarthPummeling()
	p.registerJourney()
	p.registerGeomolding()
	p.registerHeavyEarth()
	p.registerRupturer()
}

// copySpell is one of the server's copies: a share of a hit that no modifier, crit, armor or resistance changes again
// (AscensionInheritsResolvedAmount).
func (p *Primalist) copySpell(id int) *core.Spell {
	config := p.SpellConfig(p.Ability(id))
	triggered(&config)
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
	return p.RegisterSpell(config)
}

// copyHit deals the copy's damage to the target.
func copyHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	if amount <= 0 {
		return
	}
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeAlwaysHit)
}

// resolvedHit is copyHit for a copy that PvE Power doesn't scale again (AscensionInheritsPowerScaling): Volcanic Blast,
// Heavy Earth's and Totem Warrior's hits, since live-2026-12-20.
func resolvedHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	copyHit(sim, spell, target, amount/core.PvePowerDamageMultiplier(spell.Unit, target))
}

// Primal Shaman's Mask: any direct damage of her own has a 10% chance to launch a Geode (804002), for 5 Rage.
func (p *Primalist) registerShamansMask() {
	if !p.Coac.Learned(ShamansMaskID) {
		return
	}
	proc := p.talentProc(ShamansMaskID)
	p.registerGeode()
	p.passive(core.Aura{
		Label: "Primal Shaman's Mask",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && result.Damage > 0 && proc.takes(spell) && proc.roll(sim, "Primal Shaman's Mask") {
				p.RockBarrierGeode.Cast(sim, result.Target)
			}
		},
	})
}

// Rockslide has a Stoneshard 15% likely to be cast again for nothing half a second later, the second one too, and One With
// The Earth has each of them give 4% of maximum mana.
func (p *Primalist) registerStoneshardTalents() {
	var chance, manaShare float64
	if p.Coac.Learned(OneWithTheEarthID) {
		manaShare = p.Ability(OneWithTheEarthMana).Value(0) / 100
	}
	if p.Coac.Learned(RockslideID) {
		chance = p.talentProc(RockslideID).chance
		a := p.Ability(StoneshardID)
		config := p.SpellConfig(a)
		config.ActionID = config.ActionID.WithTag(1)
		triggered(&config)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			p.throwShard(sim, target, spell)
		}
		p.Rockslide = p.RegisterSpell(config)
	}
	mana := p.NewManaMetrics(core.ActionID{SpellID: OneWithTheEarthMana})
	p.threwShard = func(sim *core.Simulation, target *core.Unit) {
		if manaShare > 0 {
			p.AddMana(sim, p.MaxMana()*manaShare, mana)
		}
		if p.Rockslide != nil && sim.RandomFloat("Rockslide") < chance {
			core.StartDelayedAction(sim, core.DelayedActionOptions{
				DoAt:     sim.CurrentTime + rockslideAfter,
				OnAction: func(sim *core.Simulation) { p.Rockslide.Cast(sim, target) },
			})
		}
	}
}

// learnedRank is the spell of the rank she has of the talent whose first rank is the spell.
func (p *Primalist) learnedRank(first int) int {
	for _, lt := range p.Coac.Talents {
		if len(lt.Talent.Ranks) > 0 && lt.Talent.Ranks[0].Spell == first && lt.Rank > 0 {
			return lt.Talent.Ranks[lt.Rank-1].Spell
		}
	}
	return 0
}

// Volcanic Blast: a crit of her Physical or Nature damage, ticks and swings too, deals 40% of it again as Fire damage to its
// target and the enemies near.
func (p *Primalist) registerVolcanicBlast() {
	rank := p.learnedRank(VolcanicBlastID)
	if rank == 0 {
		return
	}
	proc := p.talentProc(rank)
	share, a := p.Ability(rank).Value(0)/100, p.Ability(VolcanicBlastHitID)
	p.VolcanicBlast = p.copySpell(VolcanicBlastHitID)
	blast := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if !result.DidCrit() || result.Damage <= 0 || !proc.takes(spell) ||
			!spell.SpellSchool.Matches(core.SpellSchoolPhysical|core.SpellSchoolNature) {
			return
		}
		dealt := result.Damage * share
		struck := enemies(sim, result.Target, a.MaxAffectedTargets)
		for _, enemy := range struck {
			resolvedHit(sim, p.VolcanicBlast, enemy, dealt)
		}
		if p.Cracking != nil && len(struck) >= crackingTargets {
			p.Cracking.Activate(sim)
			p.Cracking.AddStack(sim)
		}
	}
	p.passive(core.Aura{
		Label: "Volcanic Blast",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			blast(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			blast(sim, spell, result)
		},
	})
}

// Earth Pummeling: the stones of Geode Barrage, Lithic Lance and Geodes have their target 3% more likely to be crit for 12
// sec. Its own 3% crit is Masterwork's.
func (p *Primalist) registerEarthPummeling() {
	if !p.Coac.Learned(EarthPummelingID) {
		return
	}
	proc, a := p.talentProc(EarthPummelingID), p.Ability(EarthPummelingDebuff)
	crit := a.Value(0) * core.CritRatingPerCritChance
	p.EarthPummeling = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Earth Pummeling",
			ActionID: core.ActionID{SpellID: EarthPummelingDebuff},
			Duration: time.Duration(a.DurationMs()) * time.Millisecond,
			OnGain:   func(aura *core.Aura, _ *core.Simulation) { aura.Unit.PseudoStats.BonusCritRatingTaken += crit },
			OnExpire: func(aura *core.Aura, _ *core.Simulation) { aura.Unit.PseudoStats.BonusCritRatingTaken -= crit },
		})
	})
	p.passive(core.Aura{
		Label: "Earth Pummeling Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && result.Damage > 0 && proc.takes(spell) {
				p.EarthPummeling.Get(result.Target).Activate(sim)
			}
		},
	})
}

// Journey To The Core: Seismic Tremor's damage, ticks too, has a 20% chance to form a crag that explodes 3 sec later on up
// to 5 enemies, who then take 20% more from Earthquake for 5 sec.
func (p *Primalist) registerJourney() {
	if !p.Coac.Learned(JourneyID) {
		return
	}
	proc, a := p.talentProc(JourneyID), p.Ability(CragID)
	p.cragQuake = a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModDamageFromCaster)) / 100
	p.CragDebuff = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Crag",
			ActionID: core.ActionID{SpellID: CragID},
			Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		})
	})
	config := p.SpellConfig(a)
	triggered(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, cragTargets) {
			if spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit).Landed() {
				p.CragDebuff.Get(enemy).Activate(sim)
			}
		}
	}
	p.Crag = p.RegisterSpell(config)

	forms := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.Damage <= 0 || !proc.takes(spell) || !proc.roll(sim, "Journey To The Core") {
			return
		}
		target := result.Target
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt:     sim.CurrentTime + cragAfter,
			OnAction: func(sim *core.Simulation) { p.Crag.Cast(sim, target) },
		})
	}
	p.passive(core.Aura{
		Label: "Journey To The Core",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			forms(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			forms(sim, spell, result)
		},
	})
}

// cragTargets is how many enemies a crag hits (primalist_journey_metadata).
const cragTargets = 5

// Geomolding: Seismic Tremor's ticks, and Rupturer's hits, each have the next Terrasurge cost 3 Rage more and deal 10% more,
// up to 10 times.
func (p *Primalist) registerGeomolding() {
	if !p.Coac.Learned(GeomoldingID) && !p.Coac.Learned(RupturerID) || p.Terrasurge == nil {
		return
	}
	a := p.Ability(GeomoldingBuffID)
	p.geomold = a.Value(1) / 100
	cost := a.Value(0) / float64(p.Ability(TerrasurgeID).ManaCost)
	p.Geomolding = p.RegisterAura(core.Aura{
		Label:     "Geomolding",
		ActionID:  a.ActionID(),
		Duration:  time.Duration(a.DurationMs()) * time.Millisecond,
		MaxStacks: int32(a.StackAmount),
		OnStacksChange: func(_ *core.Aura, _ *core.Simulation, oldStacks, newStacks int32) {
			p.Terrasurge.CostMultiplier += cost * float64(newStacks-oldStacks)
		},
	})
	if !p.Coac.Learned(GeomoldingID) {
		return
	}
	proc := p.talentProc(GeomoldingID)
	p.passive(core.Aura{
		Label: "Geomolding Talent",
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && proc.takes(spell) {
				p.geomolds(sim)
			}
		},
	})
}

func (p *Primalist) geomolds(sim *core.Simulation) {
	if p.Geomolding != nil {
		p.Geomolding.Activate(sim)
		p.Geomolding.AddStack(sim)
	}
}

// geomolded is what Geomolding multiplies a Terrasurge by.
func (p *Primalist) geomolded() float64 {
	if p.Geomolding == nil || !p.Geomolding.IsActive() {
		return 1
	}
	return 1 + p.geomold*float64(p.Geomolding.GetStacks())
}

// surged is what a Terrasurge uses up once it's cast: Geomolding and, with Heavy Earth, all the Earthshaping.
func (p *Primalist) surged(sim *core.Simulation) {
	if p.Geomolding != nil {
		p.Geomolding.Deactivate(sim)
	}
	if p.HeavyEarth == nil || !p.Earthshaping.IsActive() {
		return
	}
	stacks := p.Earthshaping.GetStacks()
	p.Earthshaping.Deactivate(sim)
	p.HeavyEarth.Activate(sim)
	p.HeavyEarth.SetStacks(sim, min(stacks, p.HeavyEarth.MaxStacks))
	if p.GolemFormAura != nil && p.GolemFormAura.IsActive() {
		p.GolemFormAura.Refresh(sim)
	}
}

// Heavy Earth: a Terrasurge takes all the Earthshaping and, for 8 sec, Stoneshard and the stones of Geode Barrage deal 5% of
// their damage again as Nature damage for each. There's no Earthshaping meanwhile. It refreshes Golem Form too.
func (p *Primalist) registerHeavyEarth() {
	if !p.Coac.Learned(HeavyEarthID) || p.Earthshaping == nil {
		return
	}
	a := p.Ability(HeavyEarthBuffID)
	share := a.Value(0) / 100
	p.HeavyEarthHit = p.copySpell(HeavyEarthHitID)
	p.HeavyEarth = p.RegisterAura(core.Aura{
		Label:     "Heavy Earth",
		ActionID:  a.ActionID(),
		Duration:  time.Duration(a.DurationMs()) * time.Millisecond,
		MaxStacks: int32(a.StackAmount),
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && (spell == p.Stoneshard || spell == p.Rockslide && p.Rockslide != nil || spell == p.GeodeStone) {
				resolvedHit(sim, p.HeavyEarthHit, result.Target, result.Damage*share*float64(aura.GetStacks()))
			}
		},
	})
}

// Rupturer: Seismic Spike's and Seismic Crash's damage gives Geomolding, and a crit of theirs one more and Earthshaping.
func (p *Primalist) registerRupturer() {
	if !p.Coac.Learned(RupturerID) {
		return
	}
	proc := p.talentProc(RupturerID)
	p.rupturerSooner = time.Duration(-p.Ability(RupturerSoonerID).Value(0)) * time.Millisecond
	ruptures := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.Damage <= 0 || !proc.takes(spell) {
			return
		}
		p.geomolds(sim)
		if result.DidCrit() {
			p.geomolds(sim)
			p.earthshape(sim, 1)
		}
	}
	p.passive(core.Aura{
		Label: "Rupturer",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			ruptures(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			ruptures(sim, spell, result)
		},
	})
}

// ruptured is what a Lithic Lance does for Terrasurge with Rupturer.
func (p *Primalist) ruptured(sim *core.Simulation) {
	if p.rupturerSooner == 0 || p.Terrasurge == nil {
		return
	}
	for _, cd := range []core.Cooldown{p.Terrasurge.CD, p.Terrasurge.SharedCD} {
		if cd.Timer != nil && !cd.IsReady(sim) {
			cd.Set(max(sim.CurrentTime, cd.ReadyAt()-p.rupturerSooner))
		}
	}
}

// cragged is what a crag has the target take from Earthquake.
func (p *Primalist) cragged(target *core.Unit) float64 {
	if p.CragDebuff == nil || !p.CragDebuff.Get(target).IsActive() {
		return 1
	}
	return 1 + p.cragQuake
}

// Cracking the Earth: a Volcanic Blast that strikes at least 5 enemies has Seismic Spike strike one more for 10 sec, up to 5
// times.
func (p *Primalist) registerCracking() {
	if !p.Coac.Learned(CrackingID) {
		return
	}
	a := p.Ability(CrackingBuffID)
	p.Cracking = p.RegisterAura(core.Aura{
		Label:     "Cracking the Earth",
		ActionID:  a.ActionID(),
		Duration:  time.Duration(a.DurationMs()) * time.Millisecond,
		MaxStacks: int32(a.StackAmount),
	})
}

// cracks is how many more enemies Seismic Spike strikes.
func (p *Primalist) cracks() int {
	if p.Cracking == nil || !p.Cracking.IsActive() {
		return 0
	}
	return int(p.Cracking.GetStacks())
}

const (
	CrackingID     = 560145
	CrackingBuffID = 560146
	// crackingTargets is how many enemies a Volcanic Blast strikes for it.
	crackingTargets = 5
)
