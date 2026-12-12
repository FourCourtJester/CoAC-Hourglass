// Package barbarian is the Barbarian's code on the generic player (coac/generic): the class tree, which
// its specs share, and the specs. The data plays the spells it can alone; this plays the rest, as the
// server's scripts do (AscensionBarbarian*.cpp and the Barbarian's part of AscensionClassMechanics12To17.cpp;
// see each spec's notes in docs, brutality-notes.md first).
package barbarian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Barbarian's class and its specs, by ID.
const (
	ClassBarbarian  = 12
	SpecHeadhunting = 1
	SpecBrutality   = 2
	SpecAncestry    = 3

	familyBarbarian = 18
)

func RegisterAll() {
	for _, spec := range []int{SpecHeadhunting, SpecBrutality, SpecAncestry} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newBarbarian(g, spec) })
	}
}

// Barbarian is a Barbarian of any spec. Everything is gated on the talents and spells the character has,
// so the specs share one type: a spec's own spells are nil for the others.
type Barbarian struct {
	g      *generic.Generic
	spec   int
	spells *coac.SpellData
	// The spells the character can cast and its talents' spells, by ID.
	known map[int]bool
	// What value and chance worked out, which a fight asks for at every hit.
	values  map[[2]int]float64
	chances map[int]float64
	// The spells the character casts, by their first rank.
	casts map[int]*core.Spell
	// Every damage over time spell and rolling bleed, to start each fight with none ticking.
	periodics []*periodic
	rolling   []*rolling
	// maxEnergy is the most Energy the character can have.
	maxEnergy float64
	// Every Energy the talents give, as one line of the results.
	energy *core.ResourceMetrics

	rage
	class
	brutality
	headhunting
	ancestry
}

// newBarbarian puts what the generic player doesn't read onto the character, before its stats are worked
// out.
func newBarbarian(g *generic.Generic, spec int) *Barbarian {
	_, spells := coac.SimData()
	b := &Barbarian{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{}, casts: map[int]*core.Spell{},
	}
	for _, id := range g.Coac.LearnedSpells(spells) {
		b.known[id] = true
	}
	for _, id := range g.Coac.TalentSpells() {
		b.known[id] = true
	}
	b.energyBar()
	b.throws()
	b.weaponPassives()
	return b
}

// energyBar sets the character's most Energy and how fast it comes back (MOD_POWER_REGEN_PERCENT).
func (b *Barbarian) energyBar() {
	pace := b.g.EnergyTickMultiplier
	b.maxEnergy = 100
	if b.has(excessivePower) {
		b.maxEnergy += b.value(excessivePower, 0)
	}
	b.g.EnableEnergyBar(b.maxEnergy)
	if b.has(athleticism) {
		pace *= 1 + b.value(athleticism, 0)/100
	}
	b.g.EnergyTickMultiplier = pace
}

// throws has Headhunting stand back and throw its weapon, over and over (Throw), rather than swing: its
// heaviest spells can't be cast in melee reach. See the notes. The others swing, and hold a thrown weapon
// for the Spears they can throw from where they stand.
func (b *Barbarian) throws() {
	crit := b.g.DefaultMeleeCritMultiplier()
	aa := core.AutoAttackOptions{
		MainHand: b.g.WeaponFromMainHand(crit), OffHand: b.g.WeaponFromOffHand(crit), Ranged: b.g.WeaponFromRanged(crit),
		AutoSwingMelee: !b.afar(), AutoSwingRanged: b.afar() && b.g.HasRangedWeapon(),
	}
	b.g.EnableAutoAttacks(b.g, aa)
}

// afar says whether the spec fights from out of melee reach.
func (b *Barbarian) afar() bool { return b.spec == SpecHeadhunting }

// weaponPassives are the passives that ask what's in hand: Battering Ram and Thane's Guard, and what two
// two-handed weapons cost (Titan's Grip, 49152).
func (b *Barbarian) weaponPassives() {
	mh, oh := b.g.GetMHWeapon(), b.g.GetOHWeapon()
	if id := b.rank(batteringRam2, batteringRam1); id != 0 && twoHanded(mh) {
		b.g.AddStat(stats.ArmorPenetration, armorPenetration(b.value(id, 0)))
	}
	if b.has(thanesGrip) && twoHanded(oh) {
		b.g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= 1 + b.value(titansGrip, 0)/100
	}
	if wielded := coac.WieldedIn(b.g.Coac.Gear).OffHand; b.has(thanesGuard) && wielded != nil && wielded.InventoryType == inventoryShield {
		b.g.PseudoStats.MeleeSpeedMultiplier *= 1 + b.value(thanesGuard, 0)/100
	}
}

const inventoryShield = 14

func twoHanded(w *core.Item) bool { return w != nil && w.HandType == proto.HandType_HandTypeTwoHand }

// armorPenetration is pct of the target's armor ignored, as rating.
func armorPenetration(pct float64) float64 { return pct * core.ArmorPenPerPercentArmor }

// has says whether the character has the spell or talent, by any of its ranks.
func (b *Barbarian) has(id int) bool {
	if b.known[id] || b.g.Coac.Learned(id) {
		return true
	}
	for _, rank := range b.spells.Chain(id) {
		if b.known[rank] {
			return true
		}
	}
	return false
}

// rank is the talent rank the character has of those given, 0 for none.
func (b *Barbarian) rank(ids ...int) int {
	for _, id := range ids {
		if b.known[id] {
			return id
		}
	}
	return 0
}

// ability is the spell as the character casts it.
func (b *Barbarian) ability(id int) *coac.Ability {
	a := b.g.AbilityOf(b.spells.Spell(id))
	if a.SpellFamilyName == familyBarbarian {
		// The tooltips' coefficients are all in the server's tables or its scripts.
		a.Tooltip = nil
	}
	return a
}

// value is the value of the spell's effect i, with the character's modifiers.
func (b *Barbarian) value(id, i int) float64 {
	key := [2]int{id, i}
	v, ok := b.values[key]
	if !ok {
		v = b.ability(id).Value(i)
		b.values[key] = v
	}
	return v
}

// duration is the spell's duration, with the character's modifiers.
func (b *Barbarian) duration(id int) time.Duration { return length(b.ability(id)) }

// length is the spell's duration, with its modifiers, or forever for a spell that stays up.
func length(a *coac.Ability) time.Duration {
	if a.DurationMs() < 0 {
		return core.NeverExpires
	}
	return time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
}

// chance is the talent's proc chance, 0 to 1, with the character's modifiers: its spell_proc row's, or
// the spell's own where the row has none.
func (b *Barbarian) chance(id int) float64 {
	chance, ok := b.chances[id]
	if !ok {
		a := b.ability(id)
		base := float64(a.ProcChance)
		if row := b.spells.Proc(id); row != nil && row.Chance > 0 {
			base = row.Chance
		}
		chance = a.Mods.Apply(coac.SpellModChanceOfSuccess, base) / 100
		b.chances[id] = chance
	}
	return chance
}

// Initialize registers the auras the Barbarian's spells read, the spells, then what its hits do.
func (b *Barbarian) Initialize(_ *generic.Generic) {
	b.energy = b.g.NewEnergyMetrics(core.ActionID{SpellID: bornInBlood})
	b.registerRage()
	b.registerClass()
	b.registerBrutality()
	b.registerHeadhunting()
	b.registerAncestry()
	b.registerAbilities()
	b.registerEvents()
}

func (b *Barbarian) Reset(sim *core.Simulation) {
	for _, p := range b.periodics {
		p.reset()
	}
	for _, r := range b.rolling {
		r.reset()
	}
	b.resetRage()
	b.resetClass(sim)
	b.resetHeadhunting()
	b.resetAncestry(sim)
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = func() map[int]coac.TalentStatus {
	out := map[int]coac.TalentStatus{}
	for spec, table := range specCoverage {
		out[spec] = generic.SpecStatus(spec, withClassTree(table))
	}
	return out
}()

func (b *Barbarian) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[b.spec](t, spell)
}

// registerAbilities registers each spell the character can cast that has a builder, by its first rank.
func (b *Barbarian) registerAbilities() {
	builders := b.builders()
	for _, id := range b.g.Coac.LearnedSpells(b.spells) {
		first := b.spells.FirstRank(id)
		if build := builders[first]; build != nil {
			b.casts[first] = build(b.ability(id))
		}
	}
}

// enemies are the spell's target and up to most-1 others (every other for 0).
func (b *Barbarian) enemies(target *core.Unit, most int) []*core.Unit {
	out := []*core.Unit{target}
	for _, u := range b.g.Env.Encounter.TargetUnits {
		if most > 0 && len(out) >= most {
			break
		}
		if u != target {
			out = append(out, u)
		}
	}
	return out
}
