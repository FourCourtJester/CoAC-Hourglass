package ranger

import (
	"slices"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Weapon Crafts: the coatings a Ranger puts on its weapons, which go off from hits with the weapon they're on
// (Player::CastItemCombatSpell, AscensionRangerScaling.cpp). An archer's aren't on its bow, and never do.
type coatings struct {
	// oiled is Oil Dip's hold on the target, for the character's Fire damage, and jagged Jagged Edge's, for bleeds.
	oiled, jagged core.AuraArray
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
	masks := map[string]core.ProcMask{"mainHand": core.ProcMaskMeleeMH, "offHand": core.ProcMaskMeleeOH}
	for _, use := range r.g.Coac.Consumables {
		mask := masks[use.Slot]
		if use.Dropped != "" || mask == 0 {
			continue
		}
		for _, id := range sortedProcs(use.Item) {
			if goesOff := r.coating(id); goesOff != nil {
				r.coat(use.Item.Name+" ("+use.Slot+")", mask, r.craftChance(id, use.Item.Procs[id].Chance), goesOff)
			}
		}
	}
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

// coat has hits with the weapon set the coating off.
func (r *Ranger) coat(label string, mask core.ProcMask, chance float64, goesOff func(*core.Simulation, *core.Unit)) {
	core.MakeProcTriggerAura(&r.g.Unit, core.ProcTrigger{
		Name: label, Callback: core.CallbackOnSpellHitDealt, ProcMask: mask, ProcMaskExclude: core.ProcMaskSuppressedProc,
		Outcome: core.OutcomeLanded, Harmful: true, ProcChance: chance / 100,
		Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) { goesOff(sim, result.Target) },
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
