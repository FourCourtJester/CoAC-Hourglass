package classkit

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Buff is an aura of the spell's on the character, labelled with its name, doing nothing on its own.
func (k *Kit) Buff(id int) *core.Aura { return k.BuffNamed(k.Spells.Spell(id).SpellName, id) }

// BuffNamed is Buff with a label of its own.
func (k *Kit) BuffNamed(label string, id int) *core.Aura {
	return k.G.GetOrRegisterAura(k.aura(labelOn(&k.G.Unit, label, id), id))
}

// labelOn is the label for the spell's aura on the unit: the one asked for, with the spell's ID after it when
// another spell's aura has that. A talent and what it brings often share their name.
func labelOn(unit *core.Unit, label string, id int) string {
	if other := unit.GetAura(label); other != nil && other.ActionID.SpellID != int32(id) {
		return fmt.Sprintf("%s (%d)", label, id)
	}
	return label
}

// aura is the config of the spell's aura: its label, duration and stacks.
func (k *Kit) aura(label string, id int) core.Aura {
	a := k.Ability(id)
	aura := core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: Length(a)}
	if aura.Duration == 0 {
		aura.Duration = core.NeverExpires
	}
	if n := int32(a.Mods.Apply(coac.SpellModMaxAuraStacks, float64(a.StackAmount))); n > 1 {
		aura.MaxStacks = n
	}
	return aura
}

// Debuffs are an aura of the spell's on each enemy. config, if not nil, says what it does to its unit.
func (k *Kit) Debuffs(id int, config func(*core.Unit, *core.Aura)) core.AuraArray {
	label := k.Spells.Spell(id).SpellName
	return k.G.NewEnemyAuraArray(func(u *core.Unit) *core.Aura {
		aura := k.aura(labelOn(u, label, id), id)
		if config != nil {
			config(u, &aura)
		}
		return u.RegisterAura(aura)
	})
}

// PerStack has the aura's config run set with how many stacks it has, 0 as it ends, or 1 for an aura that
// doesn't stack.
func PerStack(aura *core.Aura, set func(sim *core.Simulation, stacks float64)) {
	if aura.MaxStacks > 0 {
		before := aura.OnStacksChange
		aura.OnStacksChange = func(a *core.Aura, sim *core.Simulation, from, to int32) {
			if before != nil {
				before(a, sim, from, to)
			}
			set(sim, float64(to))
		}
		return
	}
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { set(sim, 1) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { set(sim, 0) })
}

// ArmorCut is a debuff that takes pct of the target's armor, a negative number, for each stack
// (MOD_RESISTANCE_PCT).
func (k *Kit) ArmorCut(id int, pct float64) core.AuraArray {
	if pct > 0 {
		panic(fmt.Sprintf("coac: the armor cut of %d is %g%%, which would add armor", id, pct))
	}
	return k.Debuffs(id, func(u *core.Unit, aura *core.Aura) {
		given := 1.0
		PerStack(aura, func(_ *core.Simulation, stacks float64) {
			u.PseudoStats.ArmorMultiplier /= given
			given = 1 + pct/100*stacks
			u.PseudoStats.ArmorMultiplier *= given
		})
	})
}

// schools are the sim's schools, by the server's mask.
var schools = map[int]stats.SchoolIndex{
	Physical: stats.SchoolIndexPhysical, Holy: stats.SchoolIndexHoly, Fire: stats.SchoolIndexFire, Nature: stats.SchoolIndexNature,
	Frost: stats.SchoolIndexFrost, Shadow: stats.SchoolIndexShadow, Arcane: stats.SchoolIndexArcane,
}

// The schools' masks, as the server has them: AllSchools is every one, and MagicSchools every one but Physical.
const (
	Physical = 1
	Holy     = 2
	Fire     = 4
	Nature   = 8
	Frost    = 16
	Shadow   = 32
	Arcane   = 64

	AllSchools   = 127
	MagicSchools = 126
)

// Raised has the aura raise the damage the character deals of the mask's schools by pct for every stack it
// has (MOD_DAMAGE_PERCENT_DONE).
func (k *Kit) Raised(aura *core.Aura, mask int, pct float64) *core.Aura {
	given := 1.0
	if mask&AllSchools != AllSchools {
		k.raises = append(k.raises, schoolRaise{mask, func() float64 { return given }})
	}
	scale := func(by float64) {
		if mask&AllSchools == AllSchools {
			k.G.PseudoStats.DamageDealtMultiplier *= by
			return
		}
		for bit, school := range schools {
			if mask&bit != 0 {
				k.G.PseudoStats.SchoolDamageDealtMultiplier[school] *= by
			}
		}
	}
	PerStack(aura, func(_ *core.Simulation, stacks float64) {
		now := 1 + pct/100*stacks
		scale(now / given)
		given = now
	})
	return aura
}

// Speed is what a haste speeds.
type Speed int

const (
	// SpeedMelee is melee attacks (MOD_MELEE_HASTE), SpeedAttacks melee and ranged ones
	// (MOD_MELEE_RANGED_HASTE), SpeedCasts spells (HASTE_SPELLS) and SpeedAll all of them.
	SpeedMelee Speed = iota
	SpeedAttacks
	SpeedCasts
	SpeedAll
)

// Hasted has the aura speed the character by pct for every stack it has.
func (k *Kit) Hasted(aura *core.Aura, what Speed, pct float64) *core.Aura {
	given := 1.0
	PerStack(aura, func(sim *core.Simulation, stacks float64) {
		now := 1 + pct/100*stacks
		k.speed(sim, what, now/given)
		given = now
	})
	return aura
}

func (k *Kit) speed(sim *core.Simulation, what Speed, by float64) {
	switch what {
	case SpeedMelee:
		k.G.MultiplyMeleeSpeed(sim, by)
	case SpeedAttacks:
		k.G.MultiplyAttackSpeed(sim, by)
	case SpeedCasts:
		k.G.MultiplyCastSpeed(by)
	case SpeedAll:
		k.G.MultiplyAttackSpeed(sim, by)
		k.G.MultiplyCastSpeed(by)
	}
}

// Gives has the aura give stats for every stack it has.
func (k *Kit) Gives(aura *core.Aura, each stats.Stats) *core.Aura {
	given := 0.0
	PerStack(aura, func(sim *core.Simulation, stacks float64) {
		k.G.AddStatsDynamic(sim, each.Multiply(stacks-given))
		given = stacks
	})
	return aura
}

// GivesNow has the aura give stats that are worked out as it goes up.
func (k *Kit) GivesNow(aura *core.Aura, what func() stats.Stats) *core.Aura {
	given := stats.Stats{}
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		given = what()
		k.G.AddStatsDynamic(sim, given)
	})
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { k.G.AddStatsDynamic(sim, given.Multiply(-1)) })
	return aura
}

// CritChance is pct more chance to crit with attacks and spells.
func CritChance(pct float64) stats.Stats {
	return stats.Stats{stats.MeleeCrit: pct * core.CritRatingPerCritChance, stats.SpellCrit: pct * core.CritRatingPerCritChance}
}

// Attributes is a share of each of the character's attributes.
func (k *Kit) Attributes(share float64) stats.Stats {
	out := stats.Stats{}
	for _, s := range []stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit} {
		out[s] = k.G.GetStat(s) * share
	}
	return out
}

// Up says whether the aura is there and active.
func Up(aura *core.Aura) bool { return aura != nil && aura.IsActive() }

// On says whether the aura is there and on the target.
func On(auras core.AuraArray, target *core.Unit) bool { return auras != nil && Up(auras.Get(target)) }

// Stacks is how many stacks the aura has, 0 for none or no aura.
func Stacks(aura *core.Aura) float64 {
	if !Up(aura) {
		return 0
	}
	if aura.MaxStacks == 0 {
		return 1
	}
	return float64(aura.GetStacks())
}

// Stack gives a stack of the aura, at its full duration. Nothing for the nil aura of a talent the character
// doesn't have.
func Stack(sim *core.Simulation, aura *core.Aura) {
	if aura == nil {
		return
	}
	aura.Activate(sim)
	if aura.MaxStacks > 0 {
		aura.AddStack(sim)
	}
}

// Spend takes a stack of the aura, or the aura itself when it doesn't stack.
func Spend(sim *core.Simulation, aura *core.Aura) {
	if !Up(aura) {
		return
	}
	if aura.MaxStacks > 0 {
		aura.RemoveStack(sim)
	} else {
		aura.Deactivate(sim)
	}
}

// Lengthen adds time to what's left of the aura, most of it at most if not 0.
func Lengthen(sim *core.Simulation, aura *core.Aura, by, most time.Duration) {
	if !Up(aura) {
		return
	}
	left := aura.RemainingDuration(sim) + by
	if most > 0 {
		left = min(left, most)
	}
	if left <= 0 {
		aura.Deactivate(sim)
		return
	}
	// Refreshing it tells the sim's clock when it ends.
	full := aura.Duration
	aura.Duration = left
	aura.Refresh(sim)
	aura.Duration = full
}

// Grows has the aura raise one of the character's stats by pct for every stack it has
// (MOD_TOTAL_STAT_PERCENTAGE).
func (k *Kit) Grows(aura *core.Aura, stat stats.Stat, pct float64) *core.Aura {
	given := 1.0
	PerStack(aura, func(sim *core.Simulation, stacks float64) {
		now := 1 + pct/100*stacks
		more := stats.Stats{}
		more[stat] = k.G.GetStat(stat) * (now/given - 1)
		k.G.AddStatsDynamic(sim, more)
		given = now
	})
	return aura
}

// Kept says whether the class's long buff is on the character: switched on in the planner, or cast.
func (k *Kit) Kept(id int) bool {
	first := k.Spells.FirstRank(id)
	for _, buff := range k.G.Coac.ClassBuffs {
		if k.Spells.FirstRank(buff.ID) == first {
			return true
		}
	}
	return Up(k.G.GetAura(k.Spells.Spell(id).SpellName))
}

// Versus raises all the damage the character deals to creatures of the types by pct, its swings' too
// (MOD_DAMAGE_DONE_VERSUS). Call it as the spells are registered.
func (k *Kit) Versus(pct float64, types ...proto.MobType) {
	raised := false
	// The sim has no attack tables until it's all registered, and keeps them from one fight to the next.
	k.G.RegisterResetEffect(func(*core.Simulation) {
		if raised {
			return
		}
		raised = true
		for _, target := range k.G.Env.Encounter.TargetUnits {
			if slices.Contains(types, target.MobType) {
				k.G.AttackTables[target.UnitIndex].DamageDealtMultiplier *= 1 + pct/100
			}
		}
	})
}
