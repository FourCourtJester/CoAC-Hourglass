package necromancer

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The server's minions (AscensionNecromancerSummons.cpp). A summon spell raises minions of an
// entry; each minion scales from the Necromancer every second (Scale), swings or shoots, and casts
// its spells on timers. All of a minion's casts are triggered: instant.

const (
	commandUndead  = 504868 // Command: Undead: each minion's command.
	commandHook    = 504316 // Command: Hook: the Abomination's pull, which does no damage.
	phylactery     = 500933 // Phylactery: a stationary minion that only keeps the Necromancer alive.
	unholyFrenzy   = 805029 // Unholy Frenzy: the minions' attack and cast speed.
	lifeForce      = 805011 // Life Force: its MAX_AURA_STACKS modifiers raise the minion capacity.
	zombiePlague   = 504022
	bonestorm      = 801412
	rogueStrikes   = 805938 // Command: Skeletal Rogue: its value in melee swings.
	bonestormTick  = 801411
	putridClaws    = 570050 // Putrid Claws' copy of a minion's hit.
	graveyardBolt  = 500365 // The Necromancer's spell at a tombstone.
	tombKing       = 50320
	plaguefather   = 50385
	tombstone      = 542064
	putridDuration = 20 * time.Second // Tomb King's 800027 on the minions.
	putridShare    = 0.1
	baseCapacity   = 2
	maxCapacity    = 48
)

// minionKind is what an entry does.
type minionKind struct {
	name string
	// melee swings its main hand; ranged has a ranged weapon for its shots; stationary doesn't
	// answer commands.
	melee, ranged, stationary bool
	// attack is its AttackSpell: at 2 sec, then every 3 sec.
	attack int
	// command is what it casts on Command: Undead.
	command int
	// timed is a spell it casts on its own timer.
	timed *timedSpell
	// ownerTimed is a spell the Necromancer casts on the minion's timer (a tombstone's).
	ownerTimed *timedSpell
}

type timedSpell struct {
	spell        int
	first, every time.Duration
}

var minionKinds = map[int]*minionKind{
	50076:        {name: "Skeletal Archer", ranged: true, attack: 800609, command: 800609},
	51065:        {name: "Greater Skeletal Warrior", melee: true, command: 570042},
	50073:        {name: "Ghoul", melee: true, command: 801514},
	tombKing:     {name: "Tomb King", melee: true, command: zombiePlague},
	plaguefather: {name: "Plaguefather", melee: true, command: zombiePlague},
	50309: {name: "Bone Wraith", melee: true, command: bonestorm,
		// At 1 sec, then again at twice Bonestorm's duration.
		timed: &timedSpell{spell: bonestorm, first: time.Second, every: 10 * time.Second}},
	50177: {name: "Frost Wyrm", ranged: true, command: zombiePlague,
		timed: &timedSpell{spell: 807339, first: 2 * time.Second, every: 2 * time.Second}},
	tombstone: {name: "Tombstone", stationary: true,
		ownerTimed: &timedSpell{spell: graveyardBolt, first: 2 * time.Second, every: 3 * time.Second}},
	500482: {name: "Gravebound Champion", melee: true, command: zombiePlague},
	500483: {name: "Spellbound Champion", melee: true, command: zombiePlague},
	500484: {name: "Icebound Champion", melee: true, attack: 801513, command: 801513},
	50078:  {name: "Skeletal Rogue", melee: true, command: rogueStrikes},
	50068:  {name: "Abomination", melee: true, command: zombiePlague},
}

// summon is a spell that raises minions: the NecromancerSummons row of the spell it casts (or
// triggers), and the minion capacity they take.
type summon struct {
	cast, spell int // the spell cast, and the summon spell (its trigger, for some)
	entry       int
	count       int
	cost        int
}

var summons = []summon{
	{805040, 500330, 50076, 3, 0},
	{504901, 504901, 51065, 1, 1},
	{500971, 500971, 50073, 1, 1},
	{805044, 805044, tombKing, 1, 0},
	{805048, 805048, plaguefather, 1, 0},
	{805032, 805032, 50309, 1, 0},
	{805428, 805428, 50177, 1, 0},
	{805197, 899900, tombstone, 1, 0},
	{805049, 805049, 500482, 1, 0},
	{807811, 807811, 500483, 1, 0},
	{807813, 807813, 500484, 1, 0},
	{500969, 500969, 50078, 1, 1},
	{500335, 500335, 50068, 1, 3},
}

// minions is the spec's minions: a pool of them for each summon it knows.
type minions struct {
	n        *necro
	pools    map[int][]*minion // by the spell cast
	all      []*minion
	capacity int
	// putrid is when Tomb King's Putrid Claws leave the minions.
	putridUntil time.Duration
}

// buildMinions makes the minions of each summon the character knows: as many as can be up at
// once. It runs when the character is built, as pets must be added then.
func (n *necro) buildMinions() *minions {
	g := n.g
	_, spells := coac.SimData()
	ms := &minions{n: n, pools: map[int][]*minion{}}
	ms.capacity = baseCapacity
	if s := spells.Spell(lifeForce); s != nil {
		// The passives the class learns by level raise it too, as the talents do: Scourge
		// Apprentice Training (680283) adds 1 at level 10.
		learned, _ := spells.SpellMods(spells.ClassSpellsAt(g.Coac.Class.ID, g.Coac.Level), g.Coac.Level)
		mods := append(append(coac.SpellMods{}, g.Mods...), learned...).For(s)
		ms.capacity = int(mods.Apply(coac.SpellModMaxAuraStacks, baseCapacity))
	}
	ms.capacity = max(0, min(ms.capacity, maxCapacity))
	for _, sm := range summons {
		if !n.knows(sm.cast) || minionKinds[sm.entry] == nil {
			continue
		}
		cast, summoned := spells.Spell(sm.cast), spells.Spell(sm.spell)
		if cast == nil || summoned == nil {
			continue
		}
		var up int
		if dur := ms.duration(sm); dur > 0 {
			cd := g.AbilityOf(cast).Cooldown()
			sets := 1
			if cd > 0 {
				sets = int(math.Ceil(float64(dur) / float64(cd)))
			}
			up = ms.count(sm) * max(1, sets)
		} else {
			up = ms.count(sm) * ms.capacity / max(1, sm.cost)
		}
		for i := 0; i < up; i++ {
			m := newMinion(ms, sm)
			ms.pools[sm.cast] = append(ms.pools[sm.cast], m)
			ms.all = append(ms.all, m)
			g.AddPet(m)
		}
	}
	return ms
}

// duration is how long the summon's minions last, with its DURATION modifiers; 0 for always.
func (ms *minions) duration(sm summon) time.Duration {
	_, spells := coac.SimData()
	s := spells.Spell(sm.spell)
	ms0 := ms.n.g.AbilityOf(s).Mods.Apply(coac.SpellModDuration, float64(s.DurationMs()))
	if ms0 <= 0 {
		return 0
	}
	return time.Duration(ms0) * time.Millisecond
}

// count is how many minions the summon raises: its effect's value, with its EFFECT1 modifiers
// (Skeletal Artillery's archers), as the server's EffectSummonType.
func (ms *minions) count(sm summon) int {
	_, spells := coac.SimData()
	return max(1, int(ms.n.g.AbilityOf(spells.Spell(sm.spell)).Mods.Apply(coac.SpellModEffect1, float64(sm.count))))
}

// used is the capacity the minions up take.
func (ms *minions) used() int {
	used := 0
	for _, m := range ms.all {
		if m.IsEnabled() {
			used += m.summon.cost
		}
	}
	return used
}

// register registers the Necromancer's spells that raise and command the minions.
func (ms *minions) register() {
	g := ms.n.g
	_, spells := coac.SimData()
	for _, sm := range summons {
		sm := sm // go1.21: each spell's closures keep their own summon.
		pool := ms.pools[sm.cast]
		if len(pool) == 0 {
			// Known but never up (an Abomination wants more capacity than there is): the rotation
			// doesn't spend a GCD on it.
			if minionKinds[sm.entry] != nil && ms.n.knows(sm.cast) {
				ms.n.g.RegisterSpell(core.SpellConfig{
					ActionID:           core.ActionID{SpellID: int32(sm.cast)},
					Flags:              core.SpellFlagNoMetrics,
					ProcMask:           core.ProcMaskEmpty,
					ExtraCastCondition: func(*core.Simulation, *core.Unit) bool { return false },
					ApplyEffects:       func(*core.Simulation, *core.Unit, *core.Spell) {},
				})
			}
			continue
		}
		a := g.AbilityOf(spells.Spell(sm.cast))
		dur := ms.duration(sm)
		config := g.SpellConfig(a)
		config.ProcMask = core.ProcMaskEmpty
		if sm.cost > 0 {
			config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool {
				return ms.used()+sm.cost <= ms.capacity
			}
		}
		count := ms.count(sm)
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			raised := 0
			for _, m := range pool {
				if raised == count {
					break
				}
				if m.IsEnabled() {
					continue
				}
				if dur > 0 {
					m.EnableWithTimeout(sim, m, dur)
				} else {
					m.Enable(sim, m)
				}
				raised++
			}
			if sm.entry == tombKing {
				ms.putridUntil = sim.CurrentTime + putridDuration
			}
		}
		g.RegisterSpell(config)
	}
	for _, m := range ms.all {
		if t := m.kind.ownerTimed; t != nil {
			ms.ownerSpell(t.spell)
		}
	}
	if s := spells.Spell(commandUndead); s != nil && ms.n.knows(commandUndead) {
		config := g.SpellConfig(g.AbilityOf(s))
		config.ProcMask = core.ProcMaskEmpty
		config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return ms.commandable() }
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			for _, m := range ms.all {
				if m.IsEnabled() && m.command != nil {
					m.command.Cast(sim, target)
				}
			}
		}
		g.RegisterSpell(config)
	}
	if s := spells.Spell(unholyFrenzy); s != nil && ms.n.knows(unholyFrenzy) {
		ms.registerUnholyFrenzy(s)
	}
	// Spells that do nothing for the damage: the rotation doesn't spend a GCD on them.
	for _, id := range []int{commandHook, phylactery} {
		if ms.n.knows(id) {
			g.RegisterSpell(core.SpellConfig{
				ActionID:           core.ActionID{SpellID: int32(id)},
				Flags:              core.SpellFlagNoMetrics,
				ProcMask:           core.ProcMaskEmpty,
				ExtraCastCondition: func(*core.Simulation, *core.Unit) bool { return false },
				ApplyEffects:       func(*core.Simulation, *core.Unit, *core.Spell) {},
			})
		}
	}
}

// commandable says whether a minion up answers commands.
func (ms *minions) commandable() bool {
	for _, m := range ms.all {
		if m.IsEnabled() && m.command != nil {
			return true
		}
	}
	return false
}

// registerUnholyFrenzy is Unholy Frenzy: the minions up attack and cast faster for its duration.
func (ms *minions) registerUnholyFrenzy(s *coac.Spell) {
	g := ms.n.g
	a := g.AbilityOf(s)
	speed := 1.0
	if i := a.EffectIndex(coac.EffectAscensionApplyAuraToSummons, auraModMeleeRangedHaste); i >= 0 {
		speed = 1 + a.Value(i)/100
	}
	dur := time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(s.DurationMs()))) * time.Millisecond
	for _, m := range ms.all {
		m.frenzy = m.RegisterAura(core.Aura{
			Label:    "Unholy Frenzy",
			ActionID: core.ActionID{SpellID: int32(s.ID)},
			Duration: dur,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.MultiplyAttackSpeed(sim, speed)
				aura.Unit.MultiplyCastSpeed(speed)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.MultiplyAttackSpeed(sim, 1/speed)
				aura.Unit.MultiplyCastSpeed(1 / speed)
			},
		})
	}
	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		for _, m := range ms.all {
			if m.IsEnabled() && !m.kind.stationary {
				m.frenzy.Activate(sim)
			}
		}
	}
	g.RegisterSpell(config)
}

// The melee and ranged haste aura Unholy Frenzy puts on the minions.
const auraModMeleeRangedHaste = 192

// minion is one of the Necromancer's minions.
type minion struct {
	core.Pet
	ms     *minions
	summon summon
	kind   *minionKind
	weight float64

	attack, command, timed, ownerTimed, plague, putrid *core.Spell
	frenzy                                             *core.Aura
	bonestormTicks                                     *core.PendingAction
	actions                                            []*core.PendingAction
}

func newMinion(ms *minions, sm summon) *minion {
	g := ms.n.g
	kind := minionKinds[sm.entry]
	weight := float64(max(1, sm.cost))
	m := &minion{ms: ms, summon: sm, kind: kind, weight: weight}
	m.Pet = core.NewPet(kind.name, &g.Character, stats.Stats{}, m.inherit, false, false)
	// Scale: weapon damage of level × weight to 1.5 times that, and a 2 sec attack time.
	lo := float64(g.Coac.Level) * weight
	weapon := core.Weapon{
		BaseDamageMin:        lo,
		BaseDamageMax:        lo * 1.5,
		SwingSpeed:           2,
		NormalizedSwingSpeed: 2.4,
		AttackPowerPerDPS:    core.DefaultAttackPowerPerDPS,
		CritMultiplier:       m.DefaultMeleeCritMultiplier(),
		SpellSchool:          core.SpellSchoolPhysical,
	}
	aa := core.AutoAttackOptions{}
	if kind.melee {
		aa.MainHand = weapon
		aa.AutoSwingMelee = true
	}
	if kind.ranged {
		ranged := weapon
		ranged.NormalizedSwingSpeed = 2.8
		aa.Ranged = ranged
	}
	if kind.melee || kind.ranged {
		m.EnableAutoAttacks(m, aa)
	}
	melee, cast := summonHaste(g)
	m.PseudoStats.MeleeSpeedMultiplier *= melee
	m.PseudoStats.RangedSpeedMultiplier *= melee
	m.PseudoStats.CastSpeedMultiplier *= cast
	m.OnPetEnable = m.start
	m.OnPetDisable = m.stop
	return m
}

// The haste auras the Necromancer's passive talents put on their summons.
const (
	auraModMeleeHaste = 138
	auraModCastSpeed  = 216
)

// summonHaste is the attack and cast speed the Necromancer's passive talents give their minions
// (Grave Mastery, Depravity), with the server's EffectAscensionApplyAuraToSummons.
func summonHaste(g *generic.Generic) (melee, cast float64) {
	_, spells := coac.SimData()
	melee, cast = 1, 1
	for _, id := range g.Coac.TalentSpells() {
		s := spells.Spell(id)
		if s == nil || !s.IsPassive() {
			continue
		}
		for _, e := range s.Effects() {
			if e.Type != coac.EffectAscensionApplyAuraToSummons {
				continue
			}
			v := 1 + s.ValueAt(e, g.Coac.Level)/100
			switch e.Aura {
			case auraModMeleeHaste, auraModMeleeRangedHaste:
				melee *= v
			case auraModCastSpeed:
				cast *= v
			}
		}
	}
	return melee, cast
}

// inherit is what Scale gives a minion from the Necromancer: attack power of their Intellect and
// spell power, their hit (melee hit as expertise too) and crit, and their cast speed as its
// attack speed. Its spells take the Necromancer's spell power and Intellect themselves.
func (m *minion) inherit(owner stats.Stats) stats.Stats {
	ap := (owner[stats.Intellect] + owner[stats.SpellPower]) * 0.4 * m.weight
	return stats.Stats{
		stats.AttackPower:       ap,
		stats.RangedAttackPower: ap,
		stats.MeleeHit:          owner[stats.MeleeHit],
		stats.SpellHit:          owner[stats.SpellHit],
		stats.MeleeCrit:         owner[stats.MeleeCrit],
		stats.SpellCrit:         owner[stats.SpellCrit],
		stats.Expertise: owner[stats.MeleeHit] / core.MeleeHitRatingPerHitChance *
			4 * core.ExpertisePerQuarterPercentReduction,
		stats.SpellHaste: owner[stats.SpellHaste],
		stats.MeleeHaste: owner[stats.SpellHaste] / core.HasteRatingPerHastePercent *
			core.MeleeHasteRatingPerHastePercent,
	}
}

func (m *minion) GetPet() *core.Pet { return &m.Pet }

func (m *minion) Initialize() {
	k := m.kind
	m.attack = m.spell(k.attack)
	if !k.stationary {
		m.command = m.spell(k.command)
	}
	if k.timed != nil {
		m.timed = m.spell(k.timed.spell)
	}
	if k.ownerTimed != nil {
		m.ownerTimed = m.ms.n.g.GetSpell(core.ActionID{SpellID: int32(k.ownerTimed.spell)})
	}
	if m.summon.entry == plaguefather {
		m.plague = m.spell(zombiePlague)
	}
	if m.summon.entry != tombKing {
		m.putrid = m.registerPutridClaws()
	}
	if m.plague != nil || m.putrid != nil {
		core.MakePermanent(m.RegisterAura(core.Aura{
			Label: "Minion Hits",
			OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				m.onHit(sim, spell, result)
			},
			OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				m.onHit(sim, spell, result)
			},
		}))
	}
}

// onHit is Plaguefather's Zombie Plague on each of its hits but the plague's, and Putrid Claws'
// share of a minion's hit while Tomb King's claws are on it.
func (m *minion) onHit(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	if !result.Landed() || result.Damage <= 0 {
		return
	}
	if m.plague != nil && spell != m.plague {
		m.plague.Cast(sim, result.Target)
	}
	if m.putrid != nil && spell != m.putrid && sim.CurrentTime < m.ms.putridUntil {
		m.putrid.CalcAndDealDamage(sim, result.Target, result.Damage*putridShare, m.putrid.OutcomeAlwaysHit)
	}
}

func (m *minion) Reset(_ *core.Simulation) {}

// ExecuteCustomRotation: a minion's casts are on its timers, not its GCD.
func (m *minion) ExecuteCustomRotation(sim *core.Simulation) {
	m.WaitUntil(sim, core.NeverExpires)
}

// start starts the minion's timers when it's raised.
func (m *minion) start(sim *core.Simulation) {
	m.actions = m.actions[:0]
	every := func(first, period time.Duration, spell *core.Spell, caster *core.Unit) {
		if spell == nil {
			return
		}
		cast := func(sim *core.Simulation) { spell.Cast(sim, caster.CurrentTarget) }
		// The first cast comes at first, then one every period.
		m.actions = append(m.actions, core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt: sim.CurrentTime + first,
			OnAction: func(sim *core.Simulation) {
				cast(sim)
				m.actions = append(m.actions, core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:   period,
					OnAction: cast,
				}))
			},
		}))
	}
	every(2*time.Second, 3*time.Second, m.attack, &m.Unit)
	if t := m.kind.timed; t != nil {
		every(t.first, t.every, m.timed, &m.Unit)
	}
	if t := m.kind.ownerTimed; t != nil {
		every(t.first, t.every, m.ownerTimed, &m.ms.n.g.Unit)
	}
}

// stop stops its timers when it's gone.
func (m *minion) stop(sim *core.Simulation) {
	for _, pa := range m.actions {
		pa.Cancel(sim)
	}
	m.actions = m.actions[:0]
	if m.bonestormTicks != nil {
		m.bonestormTicks.Cancel(sim)
		m.bonestormTicks = nil
	}
}

// targets are the targets an area spell hits.
func targets(sim *core.Simulation, target *core.Unit, aoe bool) []*core.Unit {
	if !aoe {
		return []*core.Unit{target}
	}
	return sim.Encounter.TargetUnits
}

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
	switch id {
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
			spell.CalcAndDealDamage(sim, target, d, spell.OutcomeMeleeSpecialHitAndCrit)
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
		outcome := core.OutcomeApplier(nil)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if outcome == nil {
				outcome = spell.OutcomeMagicHitAndCrit
				if a.Melee() {
					outcome = spell.OutcomeMeleeSpecialHitAndCrit
				}
			}
			for _, t := range targets(sim, target, aoe) {
				spell.CalcAndDealDamage(sim, t, m.ms.spellDamage(sim, a, 0), outcome)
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
