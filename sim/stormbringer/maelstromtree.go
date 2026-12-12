package stormbringer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
)

// The class tree for Maelstrom: what class.go and events.go have for Lightning and Wind, with Torrential Wrath where they
// have Call Lightning. The shared kit plays it beside Maelstrom's own code.

const (
	predictableWeather = 807233
	// weatherWindow is the buff that has the next Torrential Wrath cast at once, and weatherEvery how often it comes.
	weatherWindow = 807481
	weatherEvery  = 30 * time.Second
)

// maelstromTree are the class tree's spells and auras, nil without their talents.
type maelstromTree struct {
	kit *classkit.Kit

	ascended, king, raging, body, chasing, weather *core.Aura
	fists, bodyHits                                *core.Spell
	ascendedAt, bodyAt                             time.Duration
}

func (m *Maelstrom) registerTree() {
	k := classkit.New(m.g, SpecMaelstrom, familyStormbringer)
	m.kit = k
	m.body = k.Buff(bodyOfLightning)
	m.bodyHits = k.Around(bodyHit, 0)
	if k.Has(ascendance) {
		m.ascended = k.Raised(k.Buff(ascendance), classkit.MagicSchools, k.Value(ascendance, 1))
	}
	if k.Has(thunderKing) {
		m.king = k.Buff(thunderKing)
		fist := k.Ability(thunderFist)
		m.fists = k.Free(classkit.Strike{A: fist, Base: powered(fist, 0, thunderFistPower)})
		// The server never takes it off again, not even as Thunder King ends.
		m.raging = k.Hasted(k.Buff(ragingStorm), classkit.SpeedCasts, k.Value(ragingStorm, 0))
	}
	if k.Has(stormChaser) {
		m.chasing = k.Buff(stormChasing)
	}
	if k.Has(predictableWeather) {
		m.weather = k.Buff(weatherWindow)
	}
	k.RegisterAbilities(map[int]func(*coac.Ability) *core.Spell{
		ascendance: func(a *coac.Ability) *core.Spell {
			return k.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { m.ascended.Activate(sim) })
		},
		thunderKing: func(a *coac.Ability) *core.Spell {
			return k.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
				m.king.Activate(sim)
				classkit.Every(sim, time.Second, int(m.king.Duration/time.Second), false, func(sim *core.Simulation) { m.gains(sim, fiveStatic) })
			})
		},
		bodyOfLightning: m.registerBody,
	})

	k.OnReset(func() { m.ascendedAt, m.bodyAt = never, never })
	core.MakePermanent(m.g.RegisterAura(core.Aura{
		Label: "Maelstrom Class Tree",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && result.Damage > 0 && m.stormbringers(spell) {
				m.treeStruck(sim, spell, result)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && m.casts(spell) {
				m.dealsBody(sim, result.Target)
				if result.DidCrit() {
					m.falls(sim)
				}
			}
		},
	}))
}

// resetTree starts the class tree's part of a fight, Predictable Weather's windows among it.
func (m *Maelstrom) resetTree(sim *core.Simulation) {
	m.kit.Reset()
	if m.weather != nil {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: weatherEvery, TickImmediately: true, OnAction: func(sim *core.Simulation) { m.weather.Activate(sim) },
		})
	}
}

// registerBody is Body of Lightning on the character itself: mana, and a hit with all the damage it deals.
func (m *Maelstrom) registerBody(a *coac.Ability) *core.Spell {
	k := m.kit
	metrics := m.g.NewManaMetrics(a.ActionID())
	restores := func(sim *core.Simulation, pct float64) { m.g.AddMana(sim, m.g.MaxMana()*pct/100, metrics) }
	return k.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		m.body.Activate(sim)
		restores(sim, k.Value(a.ID, 2))
		classkit.Every(sim, time.Second, int(m.body.Duration/time.Second), false, func(sim *core.Simulation) { restores(sim, k.Value(a.ID, 1)) })
	})
}

// gains gives Static, just after the cast that brings it has spent its own.
func (m *Maelstrom) gains(sim *core.Simulation, amount int32) {
	classkit.After(sim, time.Millisecond, func(sim *core.Simulation) { m.g.Resource.Add(sim, amount) })
}

// stormbringers says whether the spell is one of the class's, and casts whether the character casts it itself, rather than
// another spell or a talent.
func (m *Maelstrom) stormbringers(spell *core.Spell) bool {
	s := m.kit.Spells.Spell(int(spell.ActionID.SpellID))
	return s != nil && s.SpellFamilyName == familyStormbringer
}

func (m *Maelstrom) casts(spell *core.Spell) bool {
	return m.stormbringers(spell) && spell.Flags.Matches(core.SpellFlagAPL) && !spell.ProcMask.Matches(core.ProcMaskSuppressedProc)
}

// treeStruck is what a direct hit brings.
func (m *Maelstrom) treeStruck(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	if classkit.Up(m.ascended) && sim.CurrentTime-m.ascendedAt >= ascendedEvery {
		m.ascendedAt = sim.CurrentTime
		m.gains(sim, tenStatic)
	}
	if !m.casts(spell) {
		return
	}
	m.dealsBody(sim, result.Target)
	if m.kit.Rolls(sim, stormChaser) {
		classkit.Stack(sim, m.chasing)
	}
	if !result.DidCrit() {
		return
	}
	if m.kit.Has(eyeOfTheTornado) {
		m.gains(sim, fiveStatic)
	}
	if classkit.Up(m.king) {
		m.fists.Cast(sim, result.Target)
		classkit.Stack(sim, m.raging)
	}
	m.falls(sim)
}

// dealsBody is Body of Lightning's hit.
func (m *Maelstrom) dealsBody(sim *core.Simulation, target *core.Unit) {
	if m.body.IsActive() && sim.CurrentTime-m.bodyAt >= bodyEvery {
		m.bodyAt = sim.CurrentTime
		m.bodyHits.Cast(sim, target)
	}
}

// falls is Waterfall: time off every cooldown of the class's spells.
func (m *Maelstrom) falls(sim *core.Simulation) {
	if !m.kit.Rolls(sim, waterfall) {
		return
	}
	cut := m.kit.Cut(waterfalls, 0)
	done := map[*core.Timer]bool{nil: true}
	for _, spell := range m.g.Spellbook {
		if !m.stormbringers(spell) {
			continue
		}
		for _, timer := range []*core.Timer{spell.CD.Timer, spell.SharedCD.Timer} {
			if !done[timer] && timer.ReadyAt() > sim.CurrentTime {
				timer.Set(max(sim.CurrentTime, timer.ReadyAt()-cut))
			}
			done[timer] = true
		}
	}
}

// hurries is what Storm Chaser and Predictable Weather make of Torrential Wrath's cast time.
func (m *Maelstrom) hurries(cast *core.Cast) {
	if classkit.Up(m.weather) {
		cast.CastTime = 0
		return
	}
	if classkit.Up(m.chasing) {
		cast.CastTime = time.Duration(float64(cast.CastTime) * (1 + m.kit.Value(stormChasing, 0)/100*classkit.Stacks(m.chasing)))
	}
}

// spreads has Torrential Wrath strike the enemies near its target during Thunder King.
func (m *Maelstrom) spreads(a *coac.Ability, config *core.SpellConfig) {
	apply, left := config.ApplyEffects, chained(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		struck := 1
		if classkit.Up(m.king) {
			struck = kingTargets
		}
		for n, enemy := range m.kit.Enemies(target, struck) {
			mult := left(n)
			spell.DamageMultiplier *= mult
			apply(sim, enemy, spell)
			spell.DamageMultiplier /= mult
		}
	}
}

// treeCast is what a cast brings: the Static that Conjure Storm gives back, and the end of Predictable Weather's window.
func (m *Maelstrom) treeCast(sim *core.Simulation, spell *core.Spell) {
	if spell == m.torrentialWrath && classkit.Up(m.weather) {
		m.weather.Deactivate(sim)
	}
	if m.kit.Has(conjurationMastery) && m.kit.Spells.FirstRank(int(spell.ActionID.SpellID)) == conjureStorm {
		m.gains(sim, tenStatic)
	}
}

// maelstromStatuses are how the sim plays Maelstrom's talents: its own table, then the class tree's.
func maelstromStatuses() map[int]generic.TalentCoverage {
	all := map[int]generic.TalentCoverage{
		predictableWeather: generic.Modeled("The next Torrential Wrath is instant, at the start of the fight and every 30 sec."),
		conjurationMastery: generic.Modeled("The Static, for Conjure Storm."),
		thunderKing:        generic.Modeled("The Static, the Thunder Fists and Raging Storm, which the server keeps after it ends, and two more enemies for Torrential Wrath: the server counts the target among its three."),
	}
	for _, table := range []map[int]generic.TalentCoverage{talentCoverages, classTreeCoverage} {
		for id, coverage := range table {
			if _, ok := all[id]; !ok {
				all[id] = coverage
			}
		}
	}
	return all
}
