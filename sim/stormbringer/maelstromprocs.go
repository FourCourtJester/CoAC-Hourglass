package stormbringer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Maelstrom's talents that answer hits and crits: Conduit, Unstable, the Electrified Water Elemental, the Thunder Orb and
// the Power Sphere (AscensionStormbringerStormflow.cpp, ...Drown.cpp, ...ThunderOrb.cpp and ...Sphere.cpp).
const (
	conduitTalent     = 806374
	conduit           = 806393
	unstableTalent    = 705723
	unstable          = 707222
	staticElectricity = 524954
	electrifiedWaters = 573436
	electrifiedRefund = 573442
	binderOfStorms    = 707542
	thunderOrb        = 801802
	orbShock          = 801868
	spheresOfPower    = 706434
	powerSphere       = 706433

	// waterLasts is how long an Electrified Water Elemental stands. It does nothing until it dissipates.
	waterLasts = 20 * time.Second
	// orbEvery is the time between a Thunder Orb's shocks, the first of which comes at once, and orbStatic the Static that
	// comes with it.
	orbEvery  = 2 * time.Second
	orbStatic = 10
	// binderCooldown is Binder of Storms' internal cooldown, and maxOrbs how many Thunder Orbs can stand at once: a fourth
	// takes the oldest's place (live-2026-12-17).
	binderCooldown = time.Second
	maxOrbs        = 3
	// sphereFlight is how long a Power Sphere takes to reach an enemy about 25 yards away, and spherePower its share of
	// spell power, which the server's script adds.
	sphereFlight = 3 * time.Second
	spherePower  = 0.485
)

// maelstromProcs are the talents' spells and auras, nil without them.
type maelstromProcs struct {
	conduits, shocked core.AuraArray
	unstable          *core.Aura
	orbShock, sphere  *core.Spell
	// flowLength is the time between Stormflow's ticks by itself, and flowFast what Unstable makes of it.
	flowLength, flowFast time.Duration
	// refund is how much sooner Drown is ready as a water elemental dissipates.
	refund time.Duration
	// sphereUp is whether a Power Sphere is on its way.
	sphereUp bool
	// sphereRolled is the cast Spheres of Power last rolled for, and when: it rolls once a cast, whatever it hits.
	sphereRolled   *core.Spell
	sphereRolledAt time.Duration
	// binderReady is when Binder of Storms can next summon, and orbs the Thunder Orbs standing, oldest first.
	binderReady time.Duration
	orbs        []standingOrb
	// more are what debuffs that only the caster's spells feel (MOD_DAMAGE_FROM_CASTER) add to them, per stack.
	more map[*core.Spell][]takenMore
}

// takenMore is a debuff's share of a spell's damage for each stack.
type takenMore struct {
	auras core.AuraArray
	each  float64
}

// registerProcs registers the talents, once the spec's spells are there.
func (m *Maelstrom) registerProcs() {
	g := m.g
	_, spells := coac.SimData()
	if m.has(conduitTalent) {
		m.conduits = m.debuff(conduit, "Conduit")
	}
	if m.has(unstableTalent) && m.stormflow != nil {
		s := spells.Spell(unstable)
		m.flowLength = m.stormflow.Dot(g.CurrentTarget).TickLength
		m.flowFast = time.Duration(float64(m.flowLength) * (1 + g.AbilityOf(s).Value(0)/100))
		m.unstable = g.RegisterAura(core.Aura{
			Label: "Unstable", ActionID: core.ActionID{SpellID: unstable}, Duration: time.Duration(s.DurationMs()) * time.Millisecond,
		})
	}
	if m.has(staticElectricity) || m.has(electrifiedWaters) {
		m.refund = -time.Duration(g.AbilityOf(spells.Spell(electrifiedRefund)).Value(0)) * time.Millisecond
	}
	if m.has(binderOfStorms) {
		m.shocked = m.debuff(orbShock, "Orb Shock")
		a := g.AbilityOf(spells.Spell(orbShock))
		m.orbShock = m.struckSpell(a, func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			for i, enemy := range sim.Encounter.TargetUnits {
				if i == a.MaxAffectedTargets {
					break
				}
				if spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, 0, false), spell.OutcomeMagicHit).Landed() {
					aura := m.shocked.Get(enemy)
					aura.Activate(sim)
					aura.AddStack(sim)
				}
			}
		})
	}
	if m.has(spheresOfPower) {
		a := g.AbilityOf(spells.Spell(powerSphere))
		m.sphere = m.struckSpell(a, func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			for i, enemy := range sim.Encounter.TargetUnits {
				if i == a.MaxAffectedTargets {
					break
				}
				spell.CalcAndDealDamage(sim, enemy, a.Roll(sim, 0)+spherePower*spell.SpellPower(), spell.OutcomeMagicHitAndCrit)
			}
		})
	}
	g.RegisterResetEffect(func(*core.Simulation) {
		m.sphereUp, m.sphereRolled, m.sphereRolledAt = false, nil, 0
		m.binderReady, m.orbs = 0, m.orbs[:0]
	})
	core.MakePermanent(g.RegisterAura(core.Aura{Label: "Maelstrom Procs", OnSpellHitDealt: m.procs}))
	m.feelDebuffs()
}

// debuff registers a stacking debuff of the character's on the enemies.
func (m *Maelstrom) debuff(id int, label string) core.AuraArray {
	_, spells := coac.SimData()
	s := spells.Spell(id)
	return m.g.NewEnemyAuraArray(func(t *core.Unit) *core.Aura {
		return t.GetOrRegisterAura(core.Aura{
			Label: label, ActionID: core.ActionID{SpellID: int32(id)},
			Duration: time.Duration(s.DurationMs()) * time.Millisecond, MaxStacks: int32(max(1, s.StackAmount)),
		})
	})
}

// struckSpell registers a spell that the Orb or the Sphere has the character cast: no cost, and nothing but the Power Sphere
// comes from it.
func (m *Maelstrom) struckSpell(a *coac.Ability, apply core.ApplySpellResults) *core.Spell {
	config := m.g.SpellConfig(a)
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.ProcMask = core.ProcMaskSpellDamage | core.ProcMaskSuppressedProc
	config.ApplyEffects = apply
	return m.g.RegisterSpell(config)
}

// feelDebuffs has the enemies take more from the character's spells that Conduit's and Orb Shock's debuffs name.
func (m *Maelstrom) feelDebuffs() {
	_, spells := coac.SimData()
	m.more = map[*core.Spell][]takenMore{}
	for id, auras := range map[int]core.AuraArray{conduit: m.conduits, orbShock: m.shocked} {
		if auras == nil {
			continue
		}
		a := m.g.AbilityOf(spells.Spell(id))
		for _, e := range a.Effects() {
			if e.Aura != coac.AuraModDamageFromCaster {
				continue
			}
			mask, more := e.ClassMask, takenMore{auras, a.Value(e.Index) / 100}
			m.g.OnSpellRegistered(func(spell *core.Spell) {
				if s := spells.Spell(int(spell.ActionID.SpellID)); s != nil && s.Affects(familyStormbringer, mask) {
					m.more[spell] = append(m.more[spell], more)
				}
			})
		}
	}
	for _, target := range m.g.Env.Encounter.TargetUnits {
		target.AddDynamicDamageTakenModifier(func(_ *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			for _, more := range m.more[spell] {
				if aura := more.auras.Get(result.Target); aura.IsActive() {
					result.Damage *= 1 + more.each*float64(aura.GetStacks())
				}
			}
		})
	}
}

// procs rolls what a hit brings. The Power Sphere comes from any of the character's Stormbringer hits, Binder of Storms from
// Conduction, and the rest only from the spells it casts.
func (m *Maelstrom) procs(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	if !result.Landed() || result.Damage <= 0 {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(int(spell.ActionID.SpellID))
	if s == nil || s.SpellFamilyName != familyStormbringer {
		return
	}
	if spell == m.conduction && m.orbShock != nil && sim.CurrentTime >= m.binderReady &&
		sim.Proc(m.chance(binderOfStorms), "Binder of Storms") {
		m.binderReady = sim.CurrentTime + binderCooldown
		m.summonOrb(sim)
	}
	if m.sphere != nil && m.sphereRolls(sim, spell) && sim.Proc(m.chance(spheresOfPower), "Spheres of Power") {
		m.sendSphere(sim, result.Target)
	}
	if spell.ProcMask.Matches(core.ProcMaskSuppressedProc) || spell == m.conduction || spell == m.geyser {
		return
	}
	if m.conduits != nil && spell.SpellSchool.Matches(core.SpellSchoolFrost) && sim.Proc(m.chance(conduitTalent), "Conduit") {
		aura := m.conduits.Get(result.Target)
		aura.Activate(sim)
		aura.AddStack(sim)
	}
	if !result.DidCrit() {
		return
	}
	if m.unstable != nil {
		m.unstable.Activate(sim)
	}
	drowned := m.drown != nil && m.drown.Dot(result.Target).IsActive()
	if spell == m.torrentialWrath && m.has(staticElectricity) || drowned && m.has(electrifiedWaters) {
		m.spawnWater(sim)
	}
}

// chance is the chance a talent's data has.
func (m *Maelstrom) chance(id int) float64 {
	_, spells := coac.SimData()
	return float64(spells.Spell(id).ProcChance) / 100
}

// spawnWater is an Electrified Water Elemental, which has Drown ready 2 sec sooner once it dissipates.
func (m *Maelstrom) spawnWater(sim *core.Simulation) {
	core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + waterLasts, OnAction: func(sim *core.Simulation) {
		if m.drown == nil {
			return
		}
		for _, timer := range []*core.Timer{m.drown.CD.Timer, m.drown.SharedCD.Timer} {
			if timer != nil && timer.ReadyAt() > sim.CurrentTime {
				timer.Set(max(sim.CurrentTime, timer.ReadyAt()-m.refund))
			}
		}
	}})
}

// summonOrb is a Thunder Orb at the target: its Static, and a shock at once and every 2 sec for as long as it stands. A
// fourth orb takes the oldest's place.
func (m *Maelstrom) summonOrb(sim *core.Simulation) {
	m.g.Resource.Add(sim, orbStatic)
	_, spells := coac.SimData()
	lasts := time.Duration(spells.Spell(thunderOrb).DurationMs()) * time.Millisecond
	standing := m.orbs[:0]
	for _, orb := range m.orbs {
		if orb.ends > sim.CurrentTime {
			standing = append(standing, orb)
		}
	}
	m.orbs = standing
	for len(m.orbs) >= maxOrbs {
		m.orbs[0].shocks.Cancel(sim)
		m.orbs = m.orbs[1:]
	}
	m.orbs = append(m.orbs, standingOrb{ends: sim.CurrentTime + lasts, shocks: core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period: orbEvery, NumTicks: int(lasts/orbEvery) + 1, TickImmediately: true,
		OnAction: func(sim *core.Simulation) { m.orbShock.Cast(sim, m.g.CurrentTarget) },
	})})
}

// standingOrb is a Thunder Orb's shocks and when it goes.
type standingOrb struct {
	ends   time.Duration
	shocks *core.PendingAction
}

// sphereRolls is whether a hit of spell's may send a Power Sphere (AscensionStormbringerSphere.cpp, from live-2026-12-17):
// not while one is on its way, not from a triggered spell or Stormflow, and once a cast however many it hits.
func (m *Maelstrom) sphereRolls(sim *core.Simulation, spell *core.Spell) bool {
	if m.sphereUp || spell == m.sphere || spell == m.stormflow || spell.ProcMask.Matches(core.ProcMaskSuppressedProc) {
		return false
	}
	if spell == m.sphereRolled && sim.CurrentTime == m.sphereRolledAt {
		return false
	}
	m.sphereRolled, m.sphereRolledAt = spell, sim.CurrentTime
	return true
}

// sendSphere is a Power Sphere on its way to the enemy. There's only one at a time.
func (m *Maelstrom) sendSphere(sim *core.Simulation, target *core.Unit) {
	m.sphereUp = true
	core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + sphereFlight, OnAction: func(sim *core.Simulation) {
		m.sphereUp = false
		m.sphere.Cast(sim, target)
	}})
}

// startFlow sets how fast a Stormflow that begins ticks, and paceFlow how fast the one under way goes on after a tick: the
// server works that out again as Unstable comes and goes, and lets the tick it's waiting for come as it was.
func (m *Maelstrom) startFlow(sim *core.Simulation, dot *core.Dot) {
	if m.unstable != nil && m.unstable.IsActive() {
		dot.TickLength = m.flowFast
		dot.RescheduleNextTick(sim)
	}
}

func (m *Maelstrom) paceFlow(sim *core.Simulation, dot *core.Dot) {
	if m.unstable == nil || !dot.IsActive() || dot.RemainingDuration(sim) <= 0 {
		// Its last tick comes as it ends.
		return
	}
	length := m.flowLength
	if m.unstable.IsActive() {
		length = m.flowFast
	}
	if dot.TickLength != length {
		dot.TickLength = length
		dot.RescheduleNextTick(sim)
	}
}
