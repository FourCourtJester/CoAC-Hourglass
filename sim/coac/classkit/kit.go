// Package classkit is what a CoAC class's code plays its spells with, on the generic player (coac/generic).
// The server plays every class by the same rules: how a spell's hit is rolled and what multiplies it, how
// damage over time keeps its pace, how charges come back and what a cooldown cut does. This holds those
// rules. What's a class's own, its talents and what they bring, stays in the class's package, which fills in
// the Kit's hooks.
package classkit

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
)

// Kit is one character's spells, as a class's code plays them. A class embeds it.
type Kit struct {
	G      *generic.Generic
	Spec   int
	Spells *coac.SpellData
	// Family is the class's spell family, which its spells and their modifiers share.
	Family int
	// Casts are the spells the character casts, by their first rank (RegisterAbilities).
	Casts map[int]*core.Spell
	// Coefficients are the shares of the character's stats that the server's scripts add to a spell's
	// effects. A spell that has none takes its own data's.
	Coefficients map[Effect]Coefficient
	// OwnChances is true when the class's scripts roll a talent's own chance, whatever its spell_proc row has.
	OwnChances bool

	// The hooks: what the moment makes of the class's spells. Each may be nil, for nothing.

	// MoreDamage is what multiplies the damage of a spell to a target, a tick's too if ticks.
	MoreDamage func(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64
	// MoreCrit is the crit chance, in percent, that the moment and the target give a spell.
	MoreCrit func(sim *core.Simulation, a *coac.Ability, target *core.Unit) float64
	// MoreCritDamage is the share added to the bonus of a spell's crits on the target, besides
	// what raises all the character's crits (Harder).
	MoreCritDamage func(a *coac.Ability, target *core.Unit) float64
	// ArmorLeft is the share of the target's armor that counts against a spell, besides what its data's modifiers
	// ignore of it.
	ArmorLeft func(a *coac.Ability, target *core.Unit) float64
	// MorePower is spell power that only the class's spells count.
	MorePower func(a *coac.Ability, spell *core.Spell) float64
	// Gate is what the server asks of a cast of the spell besides its cost and cooldown, when it's
	// registered; nil for nothing.
	Gate func(a *coac.Ability) core.CanCastCondition
	// CostShare is what the buffs on the character leave of the spell's cost.
	CostShare func(a *coac.Ability) float64
	// Modify changes a cast of the spell as it starts: its cast time, unhasted, and its GCD, which a buff can
	// shorten. Its cost is CostShare's.
	Modify func(a *coac.Ability, cast *core.Cast)
	// BeforeCast runs as a spell the character cast goes off, before its hits are worked out.
	BeforeCast func(sim *core.Simulation, target *core.Unit, a *coac.Ability)
	// AfterCast runs once a spell the character cast has landed.
	AfterCast func(sim *core.Simulation, target *core.Unit, a *coac.Ability)

	// The spells the character can cast and its talents' spells, by ID.
	known map[int]bool
	// What Value and Chance worked out, which a fight asks for at every hit.
	values map[Effect]float64
	// What Ability worked out, which a fight asks for too.
	abilities map[int]*coac.Ability
	chances   map[int]float64
	// The data behind each of the class's sim spells, and whether the character casts it itself.
	data   map[*core.Spell]*coac.Ability
	byHand map[*core.Spell]bool
	// What starts each fight afresh (Reset).
	resets []func()
	// What raises the damage of crits (Harder).
	harder []harder
	// What raises the damage of some schools (otherSchool).
	raises []schoolRaise
	// The buffs a cast uses up (Give).
	next nextCast
	// The stealths that attacks end (Stealth).
	stealths []*Stealth
	// offHand is the share of its weapon's damage that the off hand deals with a Physical strike.
	offHand float64
}

// Effect is one effect of a spell.
type Effect struct{ Spell, Index int }

// New is the Kit of the character, of the spec and of the class whose spells are of the family.
func New(g *generic.Generic, spec, family int) *Kit {
	_, spells := coac.SimData()
	k := &Kit{
		G: g, Spec: spec, Spells: spells, Family: family, Casts: map[int]*core.Spell{},
		known: map[int]bool{}, values: map[Effect]float64{}, chances: map[int]float64{},
		data: map[*core.Spell]*coac.Ability{}, byHand: map[*core.Spell]bool{},
		next: nextCast{map[*core.Aura]int{}, map[*core.Aura]int{}}, offHand: offHandShare,
	}
	for _, id := range g.Coac.LearnedSpells(spells) {
		k.known[id] = true
	}
	for _, id := range g.Coac.TalentSpells() {
		k.known[id] = true
	}
	k.raiseEnergy()
	k.passiveRaises()
	return k
}

// Counted is how much of the target, in Masterwork's keys, the character sheet already has from the spell.
func (k *Kit) Counted(id int, target string) float64 {
	sum := 0.0
	for _, e := range k.G.Coac.Effects {
		if e.Spell == id && e.Target == target && e.From == "" && !e.Percent {
			sum += e.Value
		}
	}
	return sum
}

// raiseEnergy gives the character the most Energy its passive talents let it have (MOD_INCREASE_ENERGY).
func (k *Kit) raiseEnergy() {
	if !k.G.HasEnergyBar() {
		return
	}
	most := k.G.MaxEnergy()
	for id := range k.known {
		s := k.Spells.Spell(id)
		if s == nil || !s.IsPassive() {
			continue
		}
		for _, e := range s.Effects() {
			if e.Aura == coac.AuraModIncreaseEnergy && e.Misc == coac.PowerEnergy {
				most += s.ValueAt(e, k.G.Coac.Level)
			}
		}
	}
	pace := k.G.EnergyTickMultiplier
	k.G.EnableEnergyBar(most)
	k.G.EnergyTickMultiplier = pace
}

// Has says whether the character has the spell or talent, by any of its ranks.
func (k *Kit) Has(id int) bool {
	if k.known[id] || k.G.Coac.Learned(id) {
		return true
	}
	for _, rank := range k.Spells.Chain(id) {
		if k.known[rank] {
			return true
		}
	}
	return false
}

// Rank is the talent rank the character has of those given, 0 for none. Give the highest first.
func (k *Kit) Rank(ids ...int) int {
	for _, id := range ids {
		if k.known[id] {
			return id
		}
	}
	return 0
}

// Ability is the spell as the character casts it. The tooltips' coefficients are left out for the class's
// own spells when it has the server's (Coefficients).
func (k *Kit) Ability(id int) *coac.Ability {
	if a := k.abilities[id]; a != nil {
		return a
	}
	a := k.ability(id)
	if k.Coefficients == nil {
		// The class may still be working them out, and a spell is another with them.
		return a
	}
	if k.abilities == nil {
		k.abilities = map[int]*coac.Ability{}
	}
	k.abilities[id] = a
	return a
}

// ability works out the spell with the character's modifiers.
func (k *Kit) ability(id int) *coac.Ability {
	a := k.G.AbilityOf(k.Spells.Spell(id))
	if a.SpellFamilyName == k.Family && k.Coefficients != nil {
		a.Tooltip = nil
	}
	return a
}

// First is the first rank of the ability's spell.
func (k *Kit) First(a *coac.Ability) int { return k.Spells.FirstRank(a.ID) }

// Value is the value of the spell's effect i, with the character's modifiers.
func (k *Kit) Value(id, i int) float64 {
	key := Effect{id, i}
	v, ok := k.values[key]
	if !ok {
		v = k.Ability(id).Value(i)
		k.values[key] = v
	}
	return v
}

// Whole is the value as the server keeps it on an aura: a whole number, its fraction dropped.
func (k *Kit) Whole(id, i int) float64 {
	v := k.Value(id, i)
	// The small margin keeps a whole number whole after float rounding.
	return math.Trunc(v + math.Copysign(1e-6, v))
}

// Duration is the spell's duration, with the character's modifiers, or forever for a spell that stays up.
func (k *Kit) Duration(id int) time.Duration { return Length(k.Ability(id)) }

// Length is the ability's duration, with its modifiers, or forever for one that stays up.
func Length(a *coac.Ability) time.Duration {
	if a.DurationMs() < 0 {
		return core.NeverExpires
	}
	return time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
}

// Chance is the talent's proc chance, 0 to 1, with the character's modifiers: its spell_proc row's, or the
// spell's own where the row has none or the class's scripts ask for that (OwnChances).
func (k *Kit) Chance(id int) float64 {
	chance, ok := k.chances[id]
	if !ok {
		a := k.Ability(id)
		base := float64(a.ProcChance)
		if row := k.Spells.Proc(id); !k.OwnChances && row != nil && row.Chance > 0 {
			base = row.Chance
		}
		chance = a.Mods.Apply(coac.SpellModChanceOfSuccess, base) / 100
		k.chances[id] = chance
	}
	return chance
}

// Rolls rolls the talent's chance, for a character that has it.
func (k *Kit) Rolls(sim *core.Simulation, id int) bool {
	return k.Has(id) && sim.Proc(k.Chance(id), k.Spells.Spell(id).SpellName)
}

// Masks says whether effect i of the spell id is for the ability's family.
func (k *Kit) Masks(id, i int, a *coac.Ability) bool {
	for _, e := range k.Spells.Spell(id).Effects() {
		if e.Index == i {
			return a.Affects(k.Family, e.ClassMask)
		}
	}
	return false
}

// Cut is how much time the spell's effect i takes off a cooldown (MODIFY_COOLDOWN).
func (k *Kit) Cut(id, i int) time.Duration {
	return time.Duration(-k.Value(id, i)) * time.Millisecond
}

// Data is the ability behind the sim's spell, nil for one that isn't the class's (an auto attack, a trinket).
func (k *Kit) Data(spell *core.Spell) *coac.Ability { return k.data[spell] }

// ByHand says whether the character casts the spell itself, rather than another spell or a talent.
func (k *Kit) ByHand(spell *core.Spell) bool { return k.byHand[spell] }

// RegisterAbilities registers each spell the character can cast that has a builder, by its first rank. The
// generic player registers the rest.
func (k *Kit) RegisterAbilities(builders map[int]func(*coac.Ability) *core.Spell) {
	for _, id := range k.G.Coac.LearnedSpells(k.Spells) {
		first := k.Spells.FirstRank(id)
		if build := builders[first]; build != nil {
			k.Casts[first] = build(k.Ability(id))
		}
	}
}

// OnReset has do run as each fight starts.
func (k *Kit) OnReset(do func()) { k.resets = append(k.resets, do) }

// Reset starts a fight afresh. A class's own Reset calls it.
func (k *Kit) Reset() {
	for _, do := range k.resets {
		do()
	}
	k.next.reset()
	k.Sharpen()
}

// Enemies are the spell's target and up to most-1 others (every other for 0).
func (k *Kit) Enemies(target *core.Unit, most int) []*core.Unit {
	out := []*core.Unit{target}
	for _, u := range k.G.Env.Encounter.TargetUnits {
		if most > 0 && len(out) >= most {
			break
		}
		if u != target {
			out = append(out, u)
		}
	}
	return out
}

// Armed says whether the character holds a weapon the spell is for, or a shield. A spell of no item class is for any,
// whatever its data says of the kind.
func (k *Kit) Armed(a *coac.Ability) bool {
	if a.EquippedItemClass < 0 {
		return true
	}
	wielded := coac.WieldedIn(k.G.Coac.Gear)
	if a.EquippedItemClass == itemClassArmor {
		return wielded.OffHand != nil && wielded.OffHand.InventoryType == inventoryShield
	}
	for _, item := range []*coac.ItemData{wielded.MainHand, wielded.OffHand, wielded.Ranged} {
		if item != nil && a.FitsWeapon(item) {
			return true
		}
	}
	return a.EquippedItemSubClassMask == 0
}

// What a spell for a shield asks for: the item class of armor, and a shield in the off hand.
const (
	itemClassArmor  = 4
	inventoryShield = 14
)

// Statuses are how a class plays each spec's talents: the spec's own table with the class tree's.
func Statuses(classTree map[int]generic.TalentCoverage, specs map[int]map[int]generic.TalentCoverage) map[int]coac.TalentStatus {
	out := map[int]coac.TalentStatus{}
	for spec, own := range specs {
		table := map[int]generic.TalentCoverage{}
		for id, cov := range classTree {
			table[id] = cov
		}
		for id, cov := range own {
			table[id] = cov
		}
		out[spec] = generic.SpecStatus(spec, table)
	}
	return out
}
