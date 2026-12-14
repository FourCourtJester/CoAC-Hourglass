package ranger

import (
	"slices"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Weapon Crafts: the coatings a Ranger puts on its weapons, its bow too, which go off from hits with the weapon
// they're on (Player::CastItemCombatSpell, AscensionRangerScaling.cpp).
type coatings struct {
	// oiled is Oil Dip's hold on the target, for the character's Fire damage, and jagged Jagged Edge's, for bleeds.
	oiled, jagged core.AuraArray
	// slots are the weapon each spell hits with, as weaponSlot works them out.
	slots map[*core.Spell]string
}

// The coatings' spells, and Polearm Craft with the buff it keeps up while the character holds a polearm.
const (
	nerveVenom       = 570244
	burningToxin     = 570245
	weaponOil        = 567737
	jaggedEdge       = 567592
	polearmCraft     = 707885
	polearmCraftBuff = 712481
)

// coatingPower is the share of attack power that the server's scripts add to a coating's damage.
var coatingPower = map[int]float64{nerveVenom: 0.05, burningToxin: 0.10}

func (r *Ranger) registerCoatings() {
	for _, use := range r.g.Coac.Consumables {
		if use.Dropped != "" || (use.Slot != "mainHand" && use.Slot != "offHand" && use.Slot != "ranged") {
			continue
		}
		for _, id := range sortedProcs(use.Item) {
			if goesOff := r.coating(id); goesOff != nil {
				r.coat(use.Item.Name+" ("+use.Slot+")", use.Slot, r.craftChance(id, use.Item.Procs[id].Chance), goesOff)
			}
		}
	}
}

// The spell attributes that keep a hit from setting off the weapon's coatings (Spell::DoAllEffectOnTarget), and a
// ranged spell's that has it use the ranged weapon (SpellInfo::IsRangedWeaponSpell).
const (
	cancelsAutoAttack   = 0x00100000 // SPELL_ATTR0_CANCELS_AUTO_ATTACK_COMBAT
	suppressWeaponProcs = 0x00800000 // SPELL_ATTR4_SUPPRESS_WEAPON_PROCS
	usesRangedSlot      = 0x00000002 // SPELL_ATTR0_USES_RANGED_SLOT
	familyHunter        = 9
	// Bows, guns, thrown weapons and crossbows (ITEM_SUBCLASS_MASK_WEAPON_RANGED).
	rangedWeapons = 1<<2 | 1<<3 | 1<<16 | 1<<18
)

// weaponSlot is the weapon a hit of the spell sets the coatings of off, "" for none, as the server's
// Spell::m_attackType: an auto attack's own weapon; a melee ability's main hand, or the off hand for one the sim
// strikes with it; a ranged ability's ranged weapon when it shoots with it, and the main hand when it doesn't
// (Hookshot, Falconstrike); and no weapon for a spell of no weapon class.
func (r *Ranger) weaponSlot(spell *core.Spell) string {
	slot, ok := r.slots[spell]
	if !ok {
		slot = r.attackSlot(spell)
		if r.slots == nil {
			r.slots = map[*core.Spell]string{}
		}
		r.slots[spell] = slot
	}
	return slot
}

func (r *Ranger) attackSlot(spell *core.Spell) string {
	switch {
	case spell.ProcMask.Matches(core.ProcMaskMeleeMHAuto):
		return "mainHand"
	case spell.ProcMask.Matches(core.ProcMaskMeleeOHAuto):
		return "offHand"
	case spell.ProcMask.Matches(core.ProcMaskRangedAuto):
		return "ranged"
	}
	var s *coac.Spell
	if id := spell.ActionID.SpellID; id != 0 {
		s = r.spells.Spell(int(id))
	}
	if s != nil && (s.Attributes&cancelsAutoAttack != 0 || s.AttributesEx4&suppressWeaponProcs != 0) {
		return ""
	}
	switch {
	case spell.ProcMask.Matches(core.ProcMaskMeleeOHSpecial):
		return "offHand"
	case spell.ProcMask.Matches(core.ProcMaskMeleeMHSpecial):
		return "mainHand"
	case spell.ProcMask.Matches(core.ProcMaskRangedSpecial):
		if s == nil || shootsRangedWeapon(s) {
			return "ranged"
		}
		return "mainHand"
	}
	return ""
}

// shootsRangedWeapon is SpellInfo::IsRangedWeaponSpell.
func shootsRangedWeapon(s *coac.Spell) bool {
	return (s.SpellFamilyName == familyHunter && s.SpellFamilyFlags[1]&0x10000000 == 0) ||
		s.EquippedItemSubClassMask&rangedWeapons != 0 || s.Attributes&usesRangedSlot != 0
}

// sortedProcs are the spells of a coating, in order, so every run registers them alike.
func sortedProcs(item *coac.ConsumableData) []int {
	var ids []int
	for id := range item.Procs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// coat has hits with the weapon in the slot set the coating off.
func (r *Ranger) coat(label, slot string, chance float64, goesOff func(*core.Simulation, *core.Unit)) {
	core.MakeProcTriggerAura(&r.g.Unit, core.ProcTrigger{
		Name: label, Callback: core.CallbackOnSpellHitDealt, ProcMask: core.ProcMaskMeleeOrRanged,
		ProcMaskExclude: core.ProcMaskSuppressedProc, Outcome: core.OutcomeLanded, Harmful: true,
		Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if r.weaponSlot(spell) == slot && sim.Proc(chance/100, label) {
				goesOff(sim, result.Target)
			}
		},
	})
}

// crafted says whether Polearm Craft makes more of the coating: the server has it do so for the two that deal damage.
func (r *Ranger) crafted(id int) bool {
	return r.has(polearmCraft) && r.polearm && coatingPower[id] > 0
}

// craftChance is the coating's chance, in percent.
func (r *Ranger) craftChance(id int, chance float64) float64 {
	if r.crafted(id) {
		chance += r.value(polearmCraftBuff, 0)
	}
	return chance
}

// coating is what the coating's spell does to the target when it goes off, nil for one that does nothing to a raid boss.
func (r *Ranger) coating(id int) func(*core.Simulation, *core.Unit) {
	switch id {
	case nerveVenom, burningToxin:
		return r.coatingHit(id)
	case weaponOil:
		if r.oiled == nil {
			more := 1 + r.value(weaponOil, 0)/100
			r.oiled = r.targetAuras("Weapon Oil", weaponOil, func(t *core.Unit, aura *core.Aura) {
				fire := &t.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexFire]
				aura.OnGain = func(*core.Aura, *core.Simulation) { *fire *= more }
				aura.OnExpire = func(*core.Aura, *core.Simulation) { *fire /= more }
			})
		}
		return func(sim *core.Simulation, t *core.Unit) { r.oiled.Get(t).Activate(sim) }
	case jaggedEdge:
		if r.jagged == nil {
			r.jagged = r.targetAuras("Jagged Edge", jaggedEdge, nil)
		}
		return func(sim *core.Simulation, t *core.Unit) { r.jagged.Get(t).Activate(sim) }
	}
	return nil
}

// coatingHit is Nerve Venom's or Burning Toxin's damage.
func (r *Ranger) coatingHit(id int) func(*core.Simulation, *core.Unit) {
	a := r.ability(id)
	spell := r.g.GetSpell(a.ActionID())
	if spell == nil {
		config := triggered(r.hitSpell(a))
		config.ApplyEffects = nil
		spell = r.g.RegisterSpell(config)
	}
	mult := 1.0
	if r.crafted(id) {
		mult += r.value(polearmCraftBuff, 1) / 100
	}
	return func(sim *core.Simulation, t *core.Unit) {
		spell.SpellMetrics[t.UnitIndex].Casts++
		r.hit(sim, spell, a, t, a.Roll(sim, 0)+coatingPower[id]*r.ap(), mult, 0, 0)
	}
}
