package classkit

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// A spell of two schools, Holyfire say, takes on the server whatever raises the damage of either. The sim files such
// a spell under one of them and counts only what raises that one, so the Kit counts the other's itself.

// filed are the schools in the order the sim looks for a spell's.
var filed = [...]int{Physical, Arcane, Fire, Frost, Holy, Nature, Shadow}

// schoolRaise is something that raises the damage of the mask's schools: now is by how much, as a multiplier.
type schoolRaise struct {
	mask int
	now  func() float64
}

// passiveRaises keeps the character's passive talents that raise some schools' damage.
func (k *Kit) passiveRaises() {
	for _, e := range k.G.Coac.PassiveEffects(k.Spells) {
		if e.Aura == coac.AuraModDamagePercentDone && e.Lasts() && e.Misc&AllSchools != AllSchools {
			more := 1 + e.Value/100
			k.raises = append(k.raises, schoolRaise{e.Misc, func() float64 { return more }})
		}
	}
}

// otherSchool is what raises the damage of the spell's schools but not of the one the sim files it under.
func (k *Kit) otherSchool(a *coac.Ability) float64 {
	under := 0
	for _, school := range filed {
		if a.SchoolMask&school != 0 {
			under = school
			break
		}
	}
	more := 1.0
	if a.SchoolMask == under {
		return more
	}
	for _, r := range k.raises {
		if r.mask&a.SchoolMask != 0 && r.mask&under == 0 {
			more *= r.now()
		}
	}
	return more
}

// moreDamage is what multiplies the damage of a spell to a target, besides what the sim counts.
func (k *Kit) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	more := k.otherSchool(a)
	if k.MoreDamage != nil {
		more *= k.MoreDamage(sim, a, target, ticks)
	}
	return more
}
