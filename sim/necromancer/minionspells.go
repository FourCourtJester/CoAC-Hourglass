package necromancer

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The minions' spells, and those the Necromancer casts for them.

// targets are the targets an area spell hits.
func targets(sim *core.Simulation, target *core.Unit, aoe bool) []*core.Unit {
	if !aoe {
		return []*core.Unit{target}
	}
	return sim.Encounter.TargetUnits
}

// among are the target and the enemies near it, up to most of them.
func among(sim *core.Simulation, target *core.Unit, most int) []*core.Unit {
	out := []*core.Unit{target}
	for _, enemy := range sim.Encounter.TargetUnits {
		if len(out) >= most {
			break
		}
		if enemy != target {
			out = append(out, enemy)
		}
	}
	return out
}

// The minions' spells that need more than their data.
const (
	boneSmash       = 505229 // A Decaying Colossus's command.
	gargoyleBile    = 707598 // A Gargoyle's.
	boneDeconstruct = 531132 // A Bone Construct's blow.
	pierced         = 570216 // What Command: Skeletal Warriors leaves on the enemy: less armor, in stacks.
	abominationMore = 505223 // What an Abomination's Zombie Plague deals more, its second effect.
)

// spellDamage is a minion spell's damage of effect i: its value, with the Necromancer's spell
// power and Intellect by the server's coefficients (with their BONUS_MULTIPLIER modifiers).
func (ms *minions) spellDamage(sim *core.Simulation, a *coac.Ability, i int) float64 {
	g := ms.n.g
	d := a.Roll(sim, i)
	if c, ok := coefficientOf(a.ID, i); ok {
		d += a.Mods.Apply(coac.SpellModBonusMultiplier, c.sp)*g.GetStat(stats.SpellPower) +
			c.intellect*g.GetStat(stats.Intellect) + c.ap*g.GetStat(stats.AttackPower)
	}
	return d
}

// spellDamage is a minion spell's damage: Zombie Plague's spell power is the minion's own (since live-2026-12-20), the
// others' the Necromancer's.
func (m *minion) spellDamage(sim *core.Simulation, a *coac.Ability) float64 {
	c, ok := coefficientOf(a.ID, 0)
	if a.ID != zombiePlague || !ok {
		return m.ms.spellDamage(sim, a, 0)
	}
	return a.Roll(sim, 0) + a.Mods.Apply(coac.SpellModBonusMultiplier, c.sp)*m.spellPower()
}

// spell registers a minion spell on the minion; nil for none.
func (m *minion) spell(id int) *core.Spell {
	if id == 0 {
		return nil
	}
	if sp := m.GetSpell(core.ActionID{SpellID: int32(id)}); sp != nil {
		return sp
	}
	g := m.ms.n.g
	_, spells := coac.SimData()
	s := spells.Spell(id)
	if s == nil {
		return nil
	}
	// The Necromancer's talents modify their minions' spells (the server's spell mod owner).
	a := g.AbilityOf(s)
	config := m.spellConfig(a)
	switch id {
	case boneSmash: // Normalized weapon damage and more, to all in front of it: twice it, split among them (ScaleAreaSplit).
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			split := 2 * coac.TargetSplit(len(sim.Encounter.TargetUnits))
			for _, enemy := range sim.Encounter.TargetUnits {
				d := (m.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + a.Value(1)) * split
				spell.CalcAndDealDamage(sim, enemy, d, spell.OutcomeMeleeSpecialHitAndCrit)
			}
		}
	case rotlingExplodes, marching: // All around it, and it's gone.
		crits := id != marching // March of the Dead's has SPELL_ATTR2_CANT_CRIT (AscensionNecromancerContracts.cpp).
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			outcome := spell.OutcomeMagicHit
			if crits {
				outcome = spell.OutcomeMagicHitAndCrit
			}
			for _, enemy := range sim.Encounter.TargetUnits {
				spell.CalcAndDealDamage(sim, enemy, m.ms.spellDamage(sim, a, 0), outcome)
			}
		}
	case 800609: // Skeletal Arrow: the ranged weapon's normalized damage, and its bonus.
		config.ProcMask = core.ProcMaskRangedSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = m.DefaultMeleeCritMultiplier()
		pct := a.Value(0) / 100
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			w := m.AutoAttacks.Ranged()
			d := (w.CalculateNormalizedWeaponDamage(sim, spell.RangedAttackPower(target)) + a.Value(1)) * pct
			spell.CalcAndDealDamage(sim, target, d, spell.OutcomeRangedHitAndCrit)
		}
	case 570042: // Command: Skeletal Warriors: 200% weapon damage (the server's contract), and its
		// Physical damage.
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			d := 2*m.MHWeaponDamage(sim, spell.MeleeAttackPower()) + m.ms.spellDamage(sim, a, 1)
			if spell.CalcAndDealDamage(sim, target, d, spell.OutcomeMeleeSpecialHitAndCrit).Damage > 0 {
				stack(sim, m.ms.pierced.Get(target))
			}
		}
	case rogueStrikes: // Command: Skeletal Rogue (the server's event 6): its value in melee swings, or
		// 5 below 35% health.
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			strikes := int(a.Roll(sim, 0))
			if target.CurrentHealthPercent() < 0.35 {
				strikes = 5
			}
			for i := 0; i < strikes; i++ {
				m.AutoAttacks.MHAuto().Cast(sim, target)
			}
		}
	case bonestorm: // Bonestorm: its tick's Physical damage around the Bone Wraith, every 0.5 sec.
		tick := m.spell(bonestormTick)
		n, period, _ := a.Ticks(0)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			if m.bonestormTicks != nil {
				m.bonestormTicks.Cancel(sim)
			}
			m.bonestormTicks = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				NumTicks: int(n),
				OnAction: func(sim *core.Simulation) { tick.Cast(sim, target) },
			})
		}
	default: // Spell damage of its first effect, to its target or all around it.
		aoe := s.IsAffectingArea()
		more := 0.0
		if id == zombiePlague && m.summon.entry == abomination {
			more = g.AbilityOf(spells.Spell(abominationMore)).Value(1)
		}
		chain := max(1, s.EffectChainTarget[0])
		// Bonestorm's ticks are split among the enemies they hit (ScaleAreaSplit).
		split := id == bonestormTick
		outcome := core.OutcomeApplier(nil)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if outcome == nil {
				outcome = spell.OutcomeMagicHitAndCrit
				if a.Melee() {
					outcome = spell.OutcomeMeleeSpecialHitAndCrit
				}
			}
			struck := targets(sim, target, aoe)
			if chain > 1 {
				struck = among(sim, target, chain)
			} else if aoe && s.MaxAffectedTargets > 0 && len(struck) > s.MaxAffectedTargets {
				struck = among(sim, target, s.MaxAffectedTargets)
			}
			factor := 1.0
			if split {
				factor = coac.TargetSplit(len(struck))
			}
			for _, t := range struck {
				spell.CalcAndDealDamage(sim, t, (m.spellDamage(sim, a)+more)*factor, outcome)
			}
		}
	}
	return m.RegisterSpell(config)
}

// registerPutridClaws is Putrid Claws' copy of a minion's hit: no crit, no modifiers.
func (m *minion) registerPutridClaws() *core.Spell {
	if !m.ms.n.knows(805044) {
		return nil
	}
	_, spells := coac.SimData()
	s := spells.Spell(putridClaws)
	if s == nil {
		return nil
	}
	a := m.ms.n.g.AbilityOf(s)
	return m.RegisterSpell(core.SpellConfig{
		ActionID:         a.ActionID(),
		SpellSchool:      a.School(),
		ProcMask:         core.ProcMaskProc,
		Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	})
}

// ownerSpell is a spell the Necromancer casts for a minion (a tombstone's): their own crit and
// modifiers, around the minion.
func (ms *minions) ownerSpell(id int) *core.Spell {
	g := ms.n.g
	if sp := g.GetSpell(core.ActionID{SpellID: int32(id)}); sp != nil {
		return sp
	}
	_, spells := coac.SimData()
	a := g.AbilityOf(spells.Spell(id))
	i := 1 // Graveyard's damage
	config := ms.n.hitSpell(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range sim.Encounter.TargetUnits {
			spell.CalcAndDealDamage(sim, t, ms.spellDamage(sim, a, i), spell.OutcomeMagicHitAndCrit)
		}
	}
	return g.RegisterSpell(config)
}

// derived is a spell of the minion's that a talent has it deal damage with, to as many enemies as most, which starts
// nothing itself.
func (m *minion) derived(id, most int) *core.Spell {
	return m.derivedSpells[id].on(most)
}

// derivedSpell is such a spell, and how many enemies its next cast strikes.
type derivedSpell struct {
	spell *core.Spell
	most  int
}

func (d *derivedSpell) on(most int) *core.Spell {
	d.most = most
	return d.spell
}

// registerDerived registers the talents' spells of the minion: those with damage of their own, and the copies of a hit.
func (m *minion) registerDerived() {
	m.derivedSpells, m.copies = map[int]*derivedSpell{}, map[int]*core.Spell{}
	g := m.ms.n.g
	_, spells := coac.SimData()
	for talent, id := range map[int]int{chomp: chompHit, m.ms.n.rankOf(putricide2, putricide1): putricideHit} {
		if talent == 0 || !m.ms.n.has(talent) {
			continue
		}
		a := g.AbilityOf(spells.Spell(id))
		d := &derivedSpell{most: 1}
		config := m.spellConfig(a)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			outcome := spell.OutcomeMagicHitAndCrit
			if a.Melee() {
				outcome = spell.OutcomeMeleeSpecialHitAndCrit
			}
			for _, enemy := range among(sim, target, d.most) {
				spell.CalcAndDealDamage(sim, enemy, m.ms.spellDamage(sim, a, 0), outcome)
			}
		}
		d.spell = m.ms.n.derive(m.RegisterSpell(config))
		m.derivedSpells[id] = d
	}
	for talent, id := range map[int]int{depravity: boneClub, parasitePlague: parasitesHit} {
		if !m.ms.n.has(talent) {
			continue
		}
		a := g.AbilityOf(spells.Spell(id))
		m.copies[id] = m.ms.n.derive(m.RegisterSpell(core.SpellConfig{
			ActionID: a.ActionID(), SpellSchool: a.School(), ProcMask: core.ProcMaskProc,
			Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers,
			DamageMultiplier: 1, ThreatMultiplier: 1,
		}))
	}
}

// copy deals damage with one of the copies, which can't crit and which nothing raises.
func (m *minion) copy(sim *core.Simulation, id int, target *core.Unit, damage float64) {
	spell := m.copies[id]
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeAlwaysHit)
}

// spellConfig is a minion's spell as its data has it, with no cast of its own: their casts are all triggered.
func (m *minion) spellConfig(a *coac.Ability) core.SpellConfig {
	config := core.SpellConfig{
		ActionID:         a.ActionID(),
		SpellSchool:      a.School(),
		ProcMask:         core.ProcMaskSpellDamage,
		Flags:            core.SpellFlagNoOnCastComplete,
		DamageMultiplier: a.DamageMultiplier(false),
		ThreatMultiplier: 1,
		CritMultiplier:   m.DefaultSpellCritMultiplier(),
		BonusCritRating:  a.Mods.Apply(coac.SpellModCriticalChance, 0) * core.CritRatingPerCritChance,
	}
	if a.Melee() {
		config.ProcMask = core.ProcMaskMeleeMHSpecial
		config.Flags |= core.SpellFlagMeleeMetrics
		config.CritMultiplier = m.DefaultMeleeCritMultiplier()
	}
	return config
}
