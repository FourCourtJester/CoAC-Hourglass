package necromancer

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// necro is what every Necromancer spec shares: Runic Power, and the class's spells (Lich Form,
// Death's Due, Glacial Tap, Harvest Plague, Runic Harvest).
type necro struct {
	g *generic.Generic
	answers
	cryptSwarm
	minions *minions
	// stance is the Undead command the minions are under: Undead: Assault, Pacify or Protect.
	stance int

	rpMetrics map[int32]*core.ResourceMetrics

	blight *core.Spell
}

// initClass sets up the class's Runic Power.
func (n *necro) initClass() {
	n.rpMetrics = map[int32]*core.ResourceMetrics{}
	n.registerRunicPower()
}

// registerClassSpell registers the class spell s, if it is one this file plays, and says whether it
// was.
func (n *necro) registerClassSpell(s *coac.Spell) bool {
	switch {
	case s.ID == glacialTap:
		n.registerGlacialTap(s)
	case s.ID == deathsDue:
		n.registerDeathsDue(s)
	case s.ID == lichForm:
		n.registerLichForm(s)
	case s.SpellName == "Crypt Swarm":
		n.registerCryptSwarm(s)
	case s.SpellName == "Runic Harvest":
		n.registerRunicHarvest(s)
	case isBlight(s):
		n.blight = n.registerBlight(s)
	case s.SpellName == "Harvest Plague":
		// The server makes its leech periodic damage, which the data's dummy beside it keeps the
		// generic player from playing.
		n.g.DamageSpell(withCoefficients(n.g.AbilityOf(s)))
	default:
		return false
	}
	return true
}

func (n *necro) has(id int) bool {
	for _, s := range n.g.Coac.TalentSpells() {
		if s == id {
			return true
		}
	}
	return n.g.Coac.Learned(id)
}

// knows says whether the Necromancer can cast id: a class spell learned by its level, a talent's or
// one a talent teaches.
func (n *necro) knows(id int) bool {
	_, spells := coac.SimData()
	return n.has(id) || slices.Contains(n.g.Coac.LearnedSpells(spells), id)
}

// registerRunicPower is the Necromancer's Runic Power: 100, more with Runic Reservoir. Mana stays
// the bar the sim shows.
func (n *necro) registerRunicPower() {
	g := n.g
	maxRP := 100.0
	_, spells := coac.SimData()
	for _, id := range []int{runicReservoir, runicReservoirLow} {
		if n.has(id) {
			maxRP += spells.Spell(id).ValueAt(spells.Spell(id).Effects()[0], g.Coac.Level) / 10
			break
		}
	}
	g.EnableRunicPowerBar(0, maxRP, 10*time.Second, nil, nil)
	if g.HasManaBar() {
		g.SetCurrentPowerBar(core.ManaBar)
	}
}

// gainRP gives the caster Runic Power, from the spell of the ID.
func (n *necro) gainRP(sim *core.Simulation, id int32, amount float64) {
	if amount <= 0 {
		return
	}
	m := n.rpMetrics[id]
	if m == nil {
		m = n.g.NewRunicPowerMetrics(core.ActionID{SpellID: id})
		n.rpMetrics[id] = m
	}
	n.g.AddRunicPower(sim, amount, m)
}

// rpMetricsFor registers the Runic Power metrics of a spell before the sim starts.
func (n *necro) rpMetricsFor(id int32) {
	if n.rpMetrics[id] == nil {
		n.rpMetrics[id] = n.g.NewRunicPowerMetrics(core.ActionID{SpellID: id})
	}
}

// hitSpell is a spell that only deals damage another spell's code computes: no cast, no cost, and
// not cast by the rotation. It procs as the spell it is.
func (n *necro) hitSpell(a *coac.Ability) core.SpellConfig {
	config := n.g.SpellConfig(a)
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.RuneCost = core.RuneCostOptions{}
	config.Flags = core.SpellFlagNoOnCastComplete
	config.ProcMask = core.ProcMaskSpellDamage
	config.BonusCritRating = 0
	return config
}

// registerGlacialTap is Glacial Tap: Runic Power, for mana.
func (n *necro) registerGlacialTap(s *coac.Spell) {
	g := n.g
	a := g.AbilityOf(s)
	rp := a.Value(0) / 10
	n.rpMetricsFor(int32(s.ID))
	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.Flags |= core.SpellFlagNoMetrics
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		n.gainRP(sim, int32(s.ID), rp)
	}
	g.RegisterSpell(config)
}

// registerDeathsDue is Death's Due: a curse that, at its end, deals its second effect's value and
// twice spell power in Shadowfrost to a target below 20% health.
func (n *necro) registerDeathsDue(s *coac.Spell) {
	g := n.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	hitA := withCoefficients(g.AbilityOf(spells.Spell(deathsDueHit)))
	value := a.Value(1)
	spCoef, _ := hitA.Coefficients(0, false)
	hc := n.hitSpell(hitA)
	hc.ActionID = core.ActionID{SpellID: int32(s.ID), Tag: 1}
	hc.SpellSchool = core.SpellSchoolShadow | core.SpellSchoolFrost
	hc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, value+spCoef*spell.SpellPower(), spell.OutcomeMagicHitAndCrit)
	}
	hit := g.RegisterSpell(hc)

	e := a.Effect(1)
	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Death's Due"},
		NumberOfTicks: 1,
		TickLength:    time.Duration(e.Amplitude) * time.Millisecond,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			if sim.IsExecutePhase20() {
				hit.Cast(sim, target)
			}
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.Dot(target).Apply(sim)
	}
	g.RegisterSpell(config)
}

// registerLichForm is Lich Form, up all fight (it lasts until cancelled): more Frost damage, and
// Runic Power every 5 sec.
func (n *necro) registerLichForm(s *coac.Spell) {
	g := n.g
	a := g.AbilityOf(s)
	e := a.Effect(0)
	rp := a.Value(0) / 10
	period := time.Duration(e.Amplitude) * time.Millisecond
	mult := 1 + a.Value(1)/100
	n.rpMetricsFor(int32(s.ID))
	var pa *core.PendingAction
	aura := g.RegisterAura(core.Aura{
		Label:    "Lich Form",
		ActionID: core.ActionID{SpellID: int32(s.ID)},
		Duration: core.NeverExpires,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFrost] *= mult
			pa = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				OnAction: func(sim *core.Simulation) { n.gainRP(sim, int32(s.ID), rp) },
			})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFrost] /= mult
			if pa != nil {
				pa.Cancel(sim)
			}
		},
	})
	core.MakePermanent(aura)
	// The form is up from the start: the rotation doesn't cast it.
	g.RegisterSpell(core.SpellConfig{
		ActionID:           core.ActionID{SpellID: int32(s.ID)},
		Flags:              core.SpellFlagNoMetrics,
		ProcMask:           core.ProcMaskEmpty,
		ExtraCastCondition: func(*core.Simulation, *core.Unit) bool { return false },
		ApplyEffects:       func(*core.Simulation, *core.Unit, *core.Spell) {},
	})
}
