package necromancer

import (
	"math"
	"slices"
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
	commandUndead      = 504868 // Command: Undead: each minion's command.
	commandHook        = 504316 // Command: Hook: the Abomination's pull, which does no damage.
	phylactery         = 500933 // Phylactery: a stationary minion that only keeps the Necromancer alive.
	unholyFrenzy       = 805029 // Unholy Frenzy: the minions' attack and cast speed.
	lifeForce          = 805011 // Life Force: its MAX_AURA_STACKS modifiers raise the minion capacity.
	apprenticeTraining = 680283 // Scourge Apprentice Training: one more Life Force.
	zombiePlague       = 504022
	bonestorm          = 801412
	rogueStrikes       = 805938 // Command: Skeletal Rogue: its value in melee swings.
	bonestormTick      = 801411
	putridClaws        = 570050 // Putrid Claws' copy of a minion's hit.
	graveyardBolt      = 500365 // The Necromancer's spell at a tombstone.
	tombKing           = 50320
	plaguefather       = 50385
	tombstone          = 542064
	putridDuration     = 20 * time.Second // Tomb King's 800027 on the minions.
	putridShare        = 0.1
	graveMarch         = 500991 // Grave March: the minions' order to attack.
	marching           = 707010 // March of the Dead's explosion.
	graveMages         = 807937 // Skeletal Mages take one Life Force, not two.
	crownsCall1        = 805429 // More Frost damage from the minions, by rank.
	crownsCall2        = 807924

	// The entries that talents name.
	skeletalArcher    = 50076
	greaterWarrior    = 51065
	skeletalRogue     = 50078
	skeletalMage      = 50075
	ghoul             = 50073
	abomination       = 50068
	colossus          = 50115
	gargoyle          = 50067
	cryptFiend        = 50323
	banshee           = 500650
	frostGiant        = 51275
	boneConstruct     = 503200
	corpses           = 523032
	lesserZombie      = 503030
	harvestZombie     = 503031
	greaterZombie     = 503032
	muckRotling       = 50133
	swarmRotling      = 50303
	rotlingExplodes   = 500585
	rotlingFuse       = 5 * time.Second
	zombiePlagueEvery = 3 * time.Second
	baseCapacity      = 2
	maxCapacity       = 48
)

// minionKind is what an entry does.
type minionKind struct {
	name string
	// melee swings its main hand; ranged has a ranged weapon for its shots; stationary doesn't
	// answer commands.
	melee, ranged, stationary bool
	// attack is its AttackSpell: at 2 sec, then every 3 sec.
	attack int
	// command is what it casts on Command: Undead (npc_ascension_necromancer::DoAction). The rest
	// only attack.
	command int
	// timed is a spell it casts on its own timer.
	timed *timedSpell
	// ownerTimed is a spell the Necromancer casts on the minion's timer (a tombstone's).
	ownerTimed *timedSpell
	// first is what its first swing that lands casts.
	first int
	// fuse is how long it takes to explode with the spell, and be gone.
	fuse    time.Duration
	explode int
}

type timedSpell struct {
	spell        int
	first, every time.Duration
	// times is how many casts it has: none means no end.
	times int
}

// plagued is the Zombie Plague that zombies spread by themselves.
var plagued = timedSpell{spell: zombiePlague, first: zombiePlagueEvery, every: zombiePlagueEvery}

var minionKinds = map[int]*minionKind{
	50076:        {name: "Skeletal Archer", ranged: true, attack: 800609},
	51065:        {name: "Greater Skeletal Warrior", melee: true, command: 570042},
	50073:        {name: "Ghoul", melee: true, command: 801514},
	tombKing:     {name: "Tomb King", melee: true},
	plaguefather: {name: "Plaguefather", melee: true},
	50309: {name: "Bone Wraith", melee: true,
		// At 1 sec, then again at twice Bonestorm's duration.
		timed: &timedSpell{spell: bonestorm, first: time.Second, every: 10 * time.Second}},
	50177: {name: "Frost Wyrm", ranged: true,
		timed: &timedSpell{spell: 807339, first: 2 * time.Second, every: 2 * time.Second}},
	tombstone: {name: "Tombstone", stationary: true,
		ownerTimed: &timedSpell{spell: graveyardBolt, first: 500 * time.Millisecond, every: 5 * time.Second, times: 5}},
	500482:        {name: "Gravebound Champion", melee: true},
	500483:        {name: "Spellbound Champion", melee: true},
	500484:        {name: "Icebound Champion", melee: true},
	50078:         {name: "Skeletal Rogue", melee: true, command: rogueStrikes},
	50068:         {name: "Abomination", melee: true, command: zombiePlague},
	colossus:      {name: "Decaying Colossus", melee: true, command: boneSmash},
	gargoyle:      {name: "Gargoyle", melee: true, attack: 805976, command: gargoyleBile},
	cryptFiend:    {name: "Crypt Fiend", ranged: true, attack: 803406, command: 822074},
	banshee:       {name: "Banshee", melee: true},
	skeletalMage:  {name: "Skeletal Mage", ranged: true, attack: 805955, command: 801513},
	frostGiant:    {name: "Rotting Frost Giant", melee: true},
	boneConstruct: {name: "Bone Construct", melee: true, first: boneDeconstruct},
	corpses:       {name: "March of the Dead", stationary: true, explode: marching},
	lesserZombie:  {name: "Lesser Zombie", melee: true, timed: &plagued},
	harvestZombie: {name: "Zombie", melee: true, timed: &plagued},
	greaterZombie: {name: "Greater Zombie", melee: true, timed: &plagued},
	muckRotling:   {name: "Muckworm", melee: true, fuse: rotlingFuse, explode: rotlingExplodes},
	swarmRotling:  {name: "Rotling", melee: true, fuse: rotlingFuse, explode: rotlingExplodes},
}

// summon is a spell that raises minions: the NecromancerSummons row of the spell it casts (or
// triggers), and the minion capacity they take.
type summon struct {
	cast, spell int // the spell cast, and the summon spell (its trigger, for some)
	entry       int
	count       int
	cost        int
	// when is a talent that brings them, and most how many of them may be up, for those that no button raises.
	when []int
	most int
}

var summons = []summon{
	{805040, 500330, 50076, 3, 0, nil, 0},
	{504901, 504901, 51065, 1, 1, nil, 0},
	{500971, 500971, 50073, 1, 1, nil, 0},
	{805044, 805044, tombKing, 1, 0, nil, 0},
	{805048, 805048, plaguefather, 1, 0, nil, 0},
	{805032, 805032, 50309, 1, 0, nil, 0},
	{805428, 805428, 50177, 1, 0, nil, 0},
	{805197, 899900, tombstone, 1, 0, nil, 0},
	{805049, 805049, 500482, 1, 0, nil, 0},
	{807811, 807811, 500483, 1, 0, nil, 0},
	{807813, 807813, 500484, 1, 0, nil, 0},
	{500969, 500969, 50078, 1, 1, nil, 0},
	{500335, 500335, 50068, 1, 3, nil, 0},
	{500989, 500989, colossus, 1, 3, nil, 0},
	{500329, 500329, gargoyle, 1, 3, nil, 0},
	{504859, 504859, cryptFiend, 1, 2, nil, 0},
	{504861, 504861, banshee, 1, 2, nil, 0},
	{500331, 500331, skeletalMage, 1, 2, nil, 0},
	{531130, 531130, boneConstruct, 1, 0, nil, 0},

	{harvestZombies, harvestZombies, harvestZombie, 1, 0, []int{705747, 707880}, 10},
	{erosionZombies, erosionZombies, lesserZombie, 1, 0, []int{807700}, 6},
	{greaterZombies, greaterZombies, greaterZombie, 1, 0, []int{underking, studyOfDeath}, 12},
	{giantBones, giantBones, frostGiant, 1, 0, []int{giantBonesTalent}, 3},
	{northGiants, northGiants, frostGiant, 1, 0, []int{armyOfTheNorth}, 12},
	{wormfoodRotling, wormfoodRotling, swarmRotling, 1, 0, []int{wormfood}, 4},
	{muckRotlings, muckRotlings, muckRotling, 2, 0, []int{muckSummoner}, 16},
	{marchOfTheDead, marchOfTheDead, corpses, 1, 0, []int{marchOfTheDead}, 1},
}

// minions is the spec's minions: a pool of them for each summon it knows.
type minions struct {
	n     *necro
	pools map[int][]*minion // by the spell cast
	// known are the summons the character has, at what they cost it.
	known    []summon
	all      []*minion
	capacity int
	// putrid is when Tomb King's Putrid Claws leave the minions.
	putridUntil time.Duration
	// boons are what all the minions have from talents, and spellCrit the crit rating their spells take from a talent of
	// the Necromancer's schools.
	boons     boons
	spellCrit float64
	pierced   core.AuraArray
	// frenzied is what Unholy Frenzy brings besides, and frenzyLasts how long it lasts.
	frenzied    []func(*core.Simulation)
	frenzyLasts time.Duration
}

// whenFrenzied has do run as the Necromancer casts Unholy Frenzy.
func (n *necro) whenFrenzied(do func(*core.Simulation)) {
	n.minions.frenzied = append(n.minions.frenzied, do)
}

// trained is the Life Force of Scourge Apprentice Training, which every Necromancer learns at level 10. The character's
// modifiers are its talents' and buffs', and not those of the passives it learns by level.
func trained(c *coac.Character) int {
	_, spells := coac.SimData()
	if !slices.Contains(spells.ClassSpellsAt(c.Class.ID, c.Level), apprenticeTraining) {
		return 0
	}
	return int(spells.Spell(apprenticeTraining).Effects()[0].Value())
}

// buildMinions makes the minions of each summon the character knows: as many as can be up at
// once. It runs when the character is built, as pets must be added then.
func (n *necro) buildMinions() *minions {
	g := n.g
	_, spells := coac.SimData()
	n.stance = stance(g.Coac, spells)
	ms := &minions{n: n, pools: map[int][]*minion{}}
	ms.capacity = baseCapacity
	if s := spells.Spell(lifeForce); s != nil {
		ms.capacity = int(g.AbilityOf(s).Mods.Apply(coac.SpellModMaxAuraStacks, baseCapacity)) + trained(g.Coac)
	}
	ms.capacity = max(0, min(ms.capacity, maxCapacity))
	for _, sm := range summons {
		if minionKinds[sm.entry] == nil || !ms.brings(sm) {
			continue
		}
		if sm.entry == skeletalMage && n.has(graveMages) {
			sm.cost = 1
		}
		cast, summoned := spells.Spell(sm.cast), spells.Spell(sm.spell)
		if cast == nil || summoned == nil {
			continue
		}
		ms.known = append(ms.known, sm)
		up := sm.most
		if up > 0 {
			// Those that a talent brings.
		} else if dur := ms.duration(sm); dur > 0 {
			cd := g.AbilityOf(cast).Cooldown()
			sets := 1
			if cd > 0 {
				// Command spells may have it ready sooner (Forbidden Technique, Underking).
				sets = int(math.Ceil(float64(dur)/float64(cd))) + 1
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

// brings says whether the character has the summon: its button, or the talent that brings it.
func (ms *minions) brings(sm summon) bool {
	for _, talent := range sm.when {
		if ms.n.has(talent) {
			return true
		}
	}
	return len(sm.when) == 0 && ms.n.knows(sm.cast)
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

// stand has the fight start with the army that was raised before it. A Raised minion stays until it dies, so those that
// the rotation raises are up already, in its order, until they fill the Life Force, and their mana is back. The rest are
// for the fight: they last some seconds. It runs once the rotation is built.
func (ms *minions) stand() {
	used, up := 0, map[*minion]bool{}
	for _, spell := range ms.n.g.Rotation.CastSpells() {
		for _, m := range ms.pools[int(spell.SpellID)] {
			if m.summon.cost > 0 && !up[m] && used+m.summon.cost <= ms.capacity {
				used, up[m] = used+m.summon.cost, true
				m.EnableOnStart()
			}
		}
	}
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
	ms.musters()
	ms.registerPierced()
	g := ms.n.g
	g.Env.RegisterPostFinalizeEffect(ms.stand)
	_, spells := coac.SimData()
	for _, sm := range ms.known {
		sm := sm // go1.21: each spell's closures keep their own summon.
		if len(sm.when) > 0 {
			// A talent brings them.
			continue
		}
		pool := ms.pools[sm.cast]
		if len(pool) == 0 {
			// Known but never up (an Abomination wants more capacity than there is): the rotation
			// doesn't spend a GCD on it.
			ms.n.idle(sm.cast)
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
	ms.registerCommands()
	ms.registerMarch()
	if s := spells.Spell(unholyFrenzy); s != nil && ms.n.knows(unholyFrenzy) {
		ms.registerUnholyFrenzy(s)
	}
	// Spells that do nothing for the damage: the rotation doesn't spend a GCD on them.
	for _, id := range []int{commandHook, phylactery} {
		if ms.n.knows(id) {
			ms.n.idle(id)
		}
	}
}

// stance is the Undead command switched on in the planner. With none, the minions are in Undead: Assault, the one for a
// fight: Protect only makes them hold the enemy's attention.
func stance(c *coac.Character, spells *coac.SpellData) int {
	for _, b := range c.ClassBuffs {
		if id := spells.FirstRank(b.ID); id == undeadAssault || id == undeadPacify || id == undeadProtect {
			return id
		}
	}
	return undeadAssault
}

// pacified says whether the minions are under Undead: Pacify: they don't fight.
func (n *necro) pacified() bool { return n.stance == undeadPacify }

// commandable says whether a Command does anything: a minion up that isn't stationary answers it (Responds), or a talent
// does. The server lets Command: Undead be cast without either.
func (ms *minions) commandable() bool {
	if ms.n.pacified() {
		// Under Undead: Pacify, no Command can be cast (OnSpellCheckCast).
		return false
	}
	if len(ms.n.commands) > 0 {
		return true
	}
	for _, m := range ms.all {
		if m.IsEnabled() && !m.kind.stationary {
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
	ms.frenzyLasts = dur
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
		for _, do := range ms.frenzied {
			do(sim)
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
	// weight is what Scale multiplies its attack power and weapon damage by: its Life Force.
	weight float64

	attack, command, timed, ownerTimed, plague, putrid, explodes, first *core.Spell
	// emits is the Zombie Plague that Plague Horde has it spread, and cloud Foul Invocation's.
	emits, cloud *core.Spell
	// derivedSpells and copies are what the talents have it deal damage with.
	derivedSpells map[int]*derivedSpell
	copies        map[int]*core.Spell
	frenzy        *core.Aura
	// listens hears the minion's hits, while it's up.
	listens        *core.Aura
	bonestormTicks *core.PendingAction
	actions        []*core.PendingAction

	// own are the boons that this minion alone has, and given all that it was given so far.
	own, given boons
	// struck is whether its first swing has landed.
	struck bool
	// mana is the share it has of its maximum mana, as of its regeneration at manaAt.
	mana   float64
	manaAt time.Duration
	// rolled is the spell whose cast, at rolledAt, Plague Horde rolled for.
	rolled   *core.Spell
	rolledAt time.Duration
}

// attackTime is a minion's base attack time in seconds: 3 for a Decaying Colossus (IsSummonedBy, since
// live-2026-12-20), 2 for the others.
func attackTime(entry int) float64 {
	if entry == colossus {
		return 3
	}
	return 2
}

func newMinion(ms *minions, sm summon) *minion {
	g := ms.n.g
	kind := minionKinds[sm.entry]
	weight := float64(max(1, sm.cost))
	speed := attackTime(sm.entry)
	m := &minion{ms: ms, summon: sm, kind: kind, weight: weight, own: noBoons, given: noBoons}
	m.Pet = core.NewPet(kind.name, &g.Character, stats.Stats{}, m.inherit, false, false)
	// Scale gives it weapon damage of level × weight to 1.5 times that. A minion is a Creature to the
	// server (Guardian::UpdateDamagePhysical, for 805015), so Creature::CalculateMinMaxDamage multiplies
	// its weapon damage and AP/14 both by its attack time, normalized or not (Unit::GetAPMultiplier).
	lo := float64(g.Coac.Level) * weight * speed
	weapon := core.Weapon{
		BaseDamageMin:        lo,
		BaseDamageMax:        lo * 1.5,
		SwingSpeed:           speed,
		NormalizedSwingSpeed: speed,
		AttackPowerPerDPS:    core.DefaultAttackPowerPerDPS,
		CritMultiplier:       m.DefaultMeleeCritMultiplier(),
		SpellSchool:          core.SpellSchoolPhysical,
	}
	aa := core.AutoAttackOptions{}
	if kind.melee {
		aa.MainHand = weapon
		aa.AutoSwingMelee = !ms.n.pacified()
	}
	if kind.ranged {
		aa.Ranged = weapon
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
		stats.SpellCrit:         owner[stats.SpellCrit] + m.ms.spellCrit,
		stats.Expertise: owner[stats.MeleeHit] / core.MeleeHitRatingPerHitChance *
			4 * core.ExpertisePerQuarterPercentReduction,
		stats.SpellHaste: owner[stats.SpellHaste],
		stats.MeleeHaste: owner[stats.SpellHaste] / core.HasteRatingPerHastePercent *
			core.MeleeHasteRatingPerHastePercent,
	}
}

// spellPower is the spell power that Scale gives a minion (805015): a fifth of the Necromancer's Intellect and spell
// power, times its weight for it (SpellPowerWeight, since live-2026-12-20). Only its Zombie Plague takes it.
func (m *minion) spellPower() float64 {
	g := m.ms.n.g
	return (g.GetStat(stats.Intellect) + max(0, g.GetStat(stats.SpellPower))) * 0.2 * spellPowerWeight(m.summon.entry, m.weight)
}

// spellPowerWeight is the server's SpellPowerWeight: by the minion, or else its Life Force.
func spellPowerWeight(entry int, weight float64) float64 {
	switch entry {
	case tombstone, 500482, 500483, 500484:
		return 0
	case greaterZombie:
		return 0.55
	case lesserZombie, harvestZombie, skeletalArcher:
		return 1
	case greaterWarrior:
		return 1.45
	case 50309: // Bone Wraith
		return 1.5
	case tombKing, frostGiant:
		return 1.9
	case plaguefather, 50177: // Frost Wyrm
		return 2.15
	}
	return weight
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
	m.explodes, m.first = m.spell(k.explode), m.spell(k.first)
	m.registerDerived()
	if m.ms.n.has(plagueHorde) {
		m.emits = m.spell(zombiePlague)
	}
	if m.ms.n.knows(foulInvocation) {
		m.cloud = m.spell(foulCloud)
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
	m.listens = m.RegisterAura(core.Aura{
		Label:    "Minion Hits",
		Duration: core.NeverExpires,
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			m.onHit(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			m.onHit(sim, spell, result, true)
		},
	})
}

// onHit is what a hit of the minion's brings: Plaguefather's Zombie Plague on each of its hits but the plague's, Putrid
// Claws' share of it while Tomb King's claws are on the minion, a Bone Construct's blow, then the talents.
func (m *minion) onHit(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, dot bool) {
	h, ok := m.ms.n.dealt(spell, result, dot)
	if !ok {
		return
	}
	m.ms.n.answer(func() {
		if m.plague != nil && spell != m.plague {
			m.plague.Cast(sim, h.target)
		}
		if m.putrid != nil && sim.CurrentTime < m.ms.putridUntil {
			m.putrid.CalcAndDealDamage(sim, h.target, h.damage*putridShare, m.putrid.OutcomeAlwaysHit)
		}
		if m.first != nil && h.swing && !m.struck {
			m.struck = true
			m.first.Cast(sim, h.target)
		}
		for _, do := range m.ms.n.minionHits {
			do(sim, m, h)
		}
	})
}

// Reset takes away what the minion had in the last fight.
func (m *minion) Reset(_ *core.Simulation) { m.own, m.given, m.rolled = noBoons, noBoons, nil }

// ExecuteCustomRotation: a minion's casts are on its timers, not its GCD.
func (m *minion) ExecuteCustomRotation(sim *core.Simulation) {
	m.WaitUntil(sim, core.NeverExpires)
}

// start starts the minion's timers when it's raised.
func (m *minion) start(sim *core.Simulation) {
	m.struck = false
	m.mana, m.manaAt = 1, sim.CurrentTime
	m.listens.Activate(sim)
	m.sync(sim)
	m.actions = m.actions[:0]
	if m.ms.n.pacified() {
		// It follows, and neither attacks nor casts (npc_ascension_necromancer::Pacified).
		return
	}
	every := func(first, period time.Duration, times int, spell *core.Spell, caster *core.Unit) {
		if spell == nil {
			return
		}
		cast := func(sim *core.Simulation) { spell.Cast(sim, caster.CurrentTarget) }
		// The first cast comes at first, then one every period.
		m.actions = append(m.actions, core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt: sim.CurrentTime + first,
			OnAction: func(sim *core.Simulation) {
				cast(sim)
				if times == 1 {
					return
				}
				m.actions = append(m.actions, core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:   period,
					NumTicks: max(0, times-1),
					OnAction: cast,
				}))
			},
		}))
	}
	every(2*time.Second, 3*time.Second, 0, m.attack, &m.Unit)
	if m.kind.fuse > 0 {
		m.actions = append(m.actions, core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt:     sim.CurrentTime + m.kind.fuse,
			OnAction: func(sim *core.Simulation) { m.explodes.Cast(sim, m.CurrentTarget) },
		}))
	}
	if t := m.kind.timed; t != nil {
		every(t.first, t.every, t.times, m.timed, &m.Unit)
	}
	if t := m.kind.ownerTimed; t != nil {
		every(t.first, t.every, t.times, m.ownerTimed, &m.ms.n.g.Unit)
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
