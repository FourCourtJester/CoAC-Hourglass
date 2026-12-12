package primalist

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Earthshaping, Geomancy's resource (AscensionPrimalistEarthshaping.cpp).
const (
	EarthshapingTalentID = 92149
	EarthshapingID       = 680441 // The stacks: spell haste and Terrasurge's damage.
	ShapedStoneshardID   = 680846 // What the stacks do for Stoneshard, Earthquake and Eruption.
	ShapedEarthquakeID   = 532562
	ShapedEruptionID     = 680450
	TherazaneBlessingID  = 680439 // Blessing of Therazane: crit damage a stack.
	DreamID              = 680452
	DreamBuffID          = 578255
	CataclysmID          = 680444
	LithicLanceTalentID  = 706159
	LithicLanceReadyID   = 807048
	NaturesWillID        = 560140
	NaturesWillExtendID  = 536256

	// Dream needs this many stacks before the gain.
	dreamStacks = 10
	// The gains of the Seismic spells' casts, by the server's rules, and of a Lithic Lance.
	crashShapes, spikeShapes, tremorShapes, lanceShapes = 2, 1, 2, 2
)

// earthshaping is the resource and what generating it can bring, nil for a spec without it.
type earthshaping struct {
	Earthshaping *core.Aura
	Dream        *core.Aura
	LithicReady  *core.Aura

	// What each stack adds to the damage of Terrasurge, Stoneshard and Earthquake, and to how long Eruption lasts.
	shapedSurge, shapedShard, shapedQuake float64
	shapedEruption                        time.Duration
	// generated runs as Earthshaping is generated, before the stacks are, below their most if full is false.
	generated []func(sim *core.Simulation, full bool)
}

// shaped is what Earthshaping's stacks multiply damage by, at so much a stack.
func (p *Primalist) shaped(each float64) float64 {
	if p.Earthshaping == nil || !p.Earthshaping.IsActive() {
		return 1
	}
	return 1 + each*float64(p.Earthshaping.GetStacks())
}

// registerEarthshaping builds the stacks: up to 15 for 20 sec, which more of them don't refresh. Each gives 1% spell haste
// and, with Blessing of Therazane, 5% more crit damage.
func (p *Primalist) registerEarthshaping() {
	p.registerCrushingTheEarth()
	if !p.Coac.Learned(EarthshapingTalentID) {
		return
	}
	a := p.Ability(EarthshapingID)
	haste := a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraHasteSpells)) / 100
	p.shapedSurge = a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraAddPctModifier)) / 100
	p.shapedShard = p.Ability(ShapedStoneshardID).Value(1) / 100
	p.shapedQuake = p.Ability(ShapedEarthquakeID).Value(2) / 100
	p.shapedEruption = time.Duration(p.Ability(ShapedEruptionID).Value(2)) * time.Millisecond
	critDamage := p.Ability(ShapedEarthquakeID).Value(1) / 100

	// The crit multipliers the spells have with no stacks, taken as the fight starts.
	crits := map[*core.Spell]float64{}
	p.RegisterResetEffect(func(*core.Simulation) {
		for _, s := range p.Spellbook {
			if was, ok := crits[s]; ok {
				s.CritMultiplier = was
			} else {
				crits[s] = s.CritMultiplier
			}
		}
	})

	p.Earthshaping = p.RegisterAura(core.Aura{
		Label:     "Earthshaping",
		ActionID:  a.ActionID(),
		Duration:  time.Duration(a.DurationMs()) * time.Millisecond,
		MaxStacks: int32(a.StackAmount),
		OnStacksChange: func(_ *core.Aura, _ *core.Simulation, oldStacks, newStacks int32) {
			p.MultiplyCastSpeed((1 + haste*float64(newStacks)) / (1 + haste*float64(oldStacks)))
			if critDamage == 0 {
				return
			}
			for s, was := range crits {
				s.CritMultiplier = 1 + (was-1)*(1+critDamage*float64(newStacks))
			}
		},
	})

	p.registerDream()
	p.registerCataclysm()
	p.registerLithicReady()
	p.registerNaturesWill()
}

// earthshape generates n stacks. Under Heavy Earth there are none, and nothing that generating them brings.
func (p *Primalist) earthshape(sim *core.Simulation, n int32) {
	if p.Earthshaping == nil || p.HeavyEarth != nil && p.HeavyEarth.IsActive() {
		return
	}
	stacks := int32(0)
	if p.Earthshaping.IsActive() {
		stacks = p.Earthshaping.GetStacks()
	} else {
		p.Earthshaping.Activate(sim)
	}
	for _, do := range p.generated {
		do(sim, stacks >= p.Earthshaping.MaxStacks)
	}
	p.Earthshaping.SetStacks(sim, min(stacks+n, p.Earthshaping.MaxStacks))
}

// Dream: generating Earthshaping at 10 stacks or more gives the Seismic spells and Lithic Lance 10% more chance to crit
// for 3 sec.
func (p *Primalist) registerDream() {
	if !p.Coac.Learned(DreamID) {
		return
	}
	a := p.Ability(DreamBuffID)
	crit := a.Value(0) * core.CritRatingPerCritChance
	affected := &procSpells{spells: p.procCandidates, family: a.SpellFamilyName, mask: a.Effects()[0].ClassMask}
	raise := func(by float64) {
		for _, s := range p.procCandidates() {
			if s != nil && affected.has(s) {
				s.BonusCritRating += by
			}
		}
	}
	p.Dream = p.RegisterAura(core.Aura{
		Label:    "Dream",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain:   func(*core.Aura, *core.Simulation) { raise(crit) },
		OnExpire: func(*core.Aura, *core.Simulation) { raise(-crit) },
	})
	p.generated = append(p.generated, func(sim *core.Simulation, _ bool) {
		if p.Earthshaping.IsActive() && p.Earthshaping.GetStacks() >= dreamStacks {
			p.Dream.Activate(sim)
		}
	})
}

// resetSeismics has the Seismic spells ready again (680445 and 681380).
func (p *Primalist) resetSeismics() {
	for _, s := range []*core.Spell{p.SeismicCrash, p.SeismicSpike, p.SeismicTremor} {
		if s == nil {
			continue
		}
		if s.CD.Timer != nil {
			s.CD.Reset()
		}
		if s.SharedCD.Timer != nil {
			s.SharedCD.Reset()
		}
	}
}

// Cataclysm: generating Earthshaping below its most, or casting Stoneshard, has a 10% chance to ready the Seismic spells.
func (p *Primalist) registerCataclysm() {
	if !p.Coac.Learned(CataclysmID) {
		return
	}
	proc := p.talentProc(CataclysmID)
	p.generated = append(p.generated, func(sim *core.Simulation, full bool) {
		if !full && proc.roll(sim, "Cataclysm") {
			p.resetSeismics()
		}
	})
	p.passive(core.Aura{
		Label: "Cataclysm",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if proc.takes(spell) && proc.roll(sim, "Cataclysm") {
				p.resetSeismics()
			}
		},
	})
}

// Lithic Lance: generating Earthshaping below its most has a 20% chance to turn the next Geode Barrage within 8 sec into
// one (geomancy.go).
func (p *Primalist) registerLithicReady() {
	if !p.Coac.Learned(LithicLanceTalentID) {
		return
	}
	_, data := coac.SimData()
	ready, chance := data.Spell(LithicLanceReadyID), float64(data.Spell(LithicLanceTalentID).ProcChance)/100
	p.LithicReady = p.RegisterAura(core.Aura{
		Label:    "Lithic Lance",
		ActionID: core.ActionID{SpellID: LithicLanceReadyID},
		Duration: time.Duration(ready.DurationMs()) * time.Millisecond,
		OnGain: func(*core.Aura, *core.Simulation) {
			p.hurry(p.GeodeBarrage, 1)
			p.GeodeBarrage.CostMultiplier -= 1 - p.lanceCost
		},
		OnExpire: func(*core.Aura, *core.Simulation) {
			p.hurry(p.GeodeBarrage, -1)
			p.GeodeBarrage.CostMultiplier += 1 - p.lanceCost
		},
	})
	p.generated = append(p.generated, func(sim *core.Simulation, full bool) {
		if !full && sim.RandomFloat("Lithic Lance") < chance {
			p.LithicReady.Activate(sim)
		}
	})
}

// hurry makes the spell instant for one more reason, or one fewer.
func (p *Primalist) hurry(spell *core.Spell, by int) {
	if spell == nil {
		return
	}
	was := p.hurried[spell]
	p.hurried[spell] = was + by
	switch {
	case was == 0 && by > 0:
		spell.CastTimeMultiplier -= 1
	case was > 0 && was+by == 0:
		spell.CastTimeMultiplier += 1
	}
}

// Nature's Will: casting a Seismic spell has Earthshaping last 4 sec longer.
func (p *Primalist) registerNaturesWill() {
	if !p.Coac.Learned(NaturesWillID) {
		return
	}
	proc := p.talentProc(NaturesWillID)
	longer := time.Duration(p.Ability(NaturesWillExtendID).Value(0)) * time.Millisecond
	p.passive(core.Aura{
		Label: "Nature's Will",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if p.Earthshaping.IsActive() && proc.takes(spell) {
				p.Earthshaping.UpdateExpires(p.Earthshaping.ExpiresAt() + longer)
			}
		},
	})
}

// Crushing the Earth: half of the armor penetration rating as spell power. The server works it out again every 2 sec.
func (p *Primalist) registerCrushingTheEarth() {
	if !p.Coac.Learned(CrushingTheEarthID) {
		return
	}
	p.RegisterResetEffect(func(sim *core.Simulation) {
		given := 0.0
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: crushingEvery, TickImmediately: true,
			OnAction: func(sim *core.Simulation) {
				if now := math.Floor(p.GetStat(stats.ArmorPenetration) * crushingShare); now != given {
					p.AddStatDynamic(sim, stats.SpellPower, now-given)
					given = now
				}
			},
		})
	})
}

const (
	CrushingTheEarthID = 300697
	crushingShare      = 0.5
	crushingEvery      = 2 * time.Second
)
