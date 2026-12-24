package necromancer

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Runic Harvest, and the mana of the Raised minions, which only it takes.

const (
	// A minion's mana is this for each level of the Necromancer's, and for each point of their Intellect by the Life Force
	// it takes (AscensionNecromancerSummons, Scale).
	minionManaPerLevel     = 30
	minionManaPerIntellect = 5
	// A minion has 27 Spirit, and the server gives it Spirit / 5 + 17 mana, without the fraction, every 2 sec
	// (Creature::Regenerate).
	minionManaRegen = 22
	minionManaEvery = 2 * time.Second
)

// raised says whether the server counts it as a Raised minion: one that takes Life Force.
func (m *minion) raised() bool { return m.summon.cost > 0 }

// maxMana is a minion's maximum mana, with the Necromancer's Intellect of the moment.
func (m *minion) maxMana() float64 {
	g := m.ms.n.g
	return minionManaPerLevel*float64(g.Coac.Level) + minionManaPerIntellect*m.weight*g.GetStat(stats.Intellect)
}

// drain takes up to that much of the minion's mana, after what it has regenerated, and is how much it took. The minion
// keeps its share of its maximum as that changes.
func (m *minion) drain(sim *core.Simulation, most float64) float64 {
	most, whole := math.Max(0, most), m.maxMana()
	regens := (sim.CurrentTime - m.manaAt) / minionManaEvery
	m.manaAt += regens * minionManaEvery
	m.mana = math.Min(1, m.mana+float64(regens)*minionManaRegen/whole)
	took := math.Min(most, math.Floor(m.mana*whole+1e-6))
	m.mana -= took / whole
	return took
}

// registerRunicHarvest is Runic Harvest: a channel that takes mana from every Raised minion each second, and gives the
// Necromancer half of it as Runic Power, in tenths. The rotation doesn't channel it with no Raised minion up.
func (n *necro) registerRunicHarvest(s *coac.Spell) {
	g := n.g
	a := g.AbilityOf(s)
	ticks, period, _ := a.Ticks(1)
	take := s.ValueAt(s.Effects()[1], g.Coac.Level)
	n.rpMetricsFor(int32(s.ID))
	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.Flags |= core.SpellFlagChanneled | core.SpellFlagNoMetrics
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), func(*core.Simulation, *core.Unit) bool {
		for _, m := range n.minions.all {
			if m.IsEnabled() && m.raised() {
				return true
			}
		}
		return false
	})
	config.Dot = core.DotConfig{
		Aura:                core.Aura{Label: "Runic Harvest"},
		NumberOfTicks:       ticks,
		TickLength:          period,
		AffectedByCastSpeed: s.AttributesEx5&attr5HasteAffectsDuration != 0,
		OnTick: func(sim *core.Simulation, _ *core.Unit, _ *core.Dot) {
			for _, m := range n.minions.all {
				if m.IsEnabled() && m.raised() {
					n.gainRP(sim, int32(s.ID), math.Floor(m.drain(sim, take)/2)/10)
				}
			}
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		dot := spell.Dot(target)
		dot.Apply(sim)
		g.WaitUntil(sim, dot.ExpiresAt())
	}
	g.RegisterSpell(config)
}
