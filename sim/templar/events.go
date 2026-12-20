package templar

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's casts and hits bring (AscensionTemplarAbilities.cpp, AscensionTemplarEvents.cpp).

// cast is what a cast of the character's brings once its hits are dealt, with how many Oaths the chain held
// as it began (templar_casts::OnSpellCast).
func (t *Templar) cast(sim *core.Simulation, target *core.Unit, a *coac.Ability, chained int32) {
	if grants(a) {
		t.grant(sim, t.oathOf(a))
		if t.dutiful != nil {
			stack(sim, t.dutiful)
		}
	}
	if t.breaker(a) {
		t.oathBroken(sim, target, a, chained)
	}
	if up(t.creed) && (t.breaker(a) || a.ID == divineFury) {
		t.spendCreed(sim)
	}
}

// oathBroken is what an Oath Breaker brings. Righteous Tempest takes the Oaths only once it's over. Blessing
// of Aggramar renews Blade of Faith with the Oaths still held, unless the Breaker is Blade of Faith itself.
func (t *Templar) oathBroken(sim *core.Simulation, target *core.Unit, a *coac.Ability, chained int32) {
	first := t.first(a)
	if t.has(blessingAggramar) && chained >= t.chain.MaxStacks && t.blade != nil && first != bladeOfFaith {
		for _, u := range t.g.Env.Encounter.TargetUnits {
			if t.blade.up(u) {
				t.blade.renew(sim, u)
			}
		}
	}
	if first != righteousTempest {
		t.breakOaths(sim)
	}
	if first == upheaval {
		t.triggered.Deactivate(sim)
	}
	if t.has(castigation) && (first == upheaval || first == bladeOfFaith) {
		t.grant(sim, oathRetribution)
	}
	if t.has(lorescribe) {
		t.librarySooner(sim, t.cut(lorescribeCut))
	}
	t.eternally(sim, target)
	if t.has(oneWithTheLight) {
		t.zeal(sim, target, true)
		for _, id := range []int{golganneth, divineForce} {
			sooner(sim, t.casts[id], time.Second)
		}
		t.librarySooner(sim, time.Second)
	}
}

// proc plays one of the talents' procs, whose own hits bring no other.
func (t *Templar) proc(do func()) {
	was := t.inProc
	t.inProc = true
	do()
	t.inProc = was
}

// derived says whether the spell is one the scripts have bring no procs: what a talent or another spell
// strikes with (AscensionTemplar::Derived).
func derived(id int) bool {
	switch id {
	case zealotry, scourgebane, pulverizingHit, consecrationHit, tempestRituals, faithGuardHit, eternalHit:
		return true
	}
	return false
}

// registerEvents has the character's damage bring what it brings (AscensionTemplarEvents.cpp). The server
// has the hits of triggered spells proc as much as those it casts (TRIGGERED_CAN_PROC in their spell_proc
// rows).
func (t *Templar) registerEvents() {
	core.MakePermanent(t.g.RegisterAura(core.Aura{
		Label: "Templar",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 {
				t.struck(sim, spell, result.Target, result.DidCrit(), result.Damage)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 {
				t.ticked(sim, spell, result.Target, result.DidCrit())
			}
		},
	}))
}

// struck is what a direct hit brings: an auto attack's, with no data, or a spell's.
func (t *Templar) struck(sim *core.Simulation, spell *core.Spell, target *core.Unit, crit bool, dealt float64) {
	a := t.data[spell]
	white := spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit)
	melee := white || a != nil && a.DmgClass == coac.DmgClassMelee
	if white {
		t.whiteHit(sim)
	}
	if melee && (white || t.byHand[spell]) {
		t.mighty(sim)
	}

	// Libram of Consecration answers Zealotry even in the middle of another proc.
	if a != nil && up(t.librams[consecration]) && (a.ID == zealotry || !t.inProc && !derived(a.ID)) {
		t.proc(func() { t.consecrated.Cast(sim, target) })
	}
	if t.inProc || a != nil && derived(a.ID) {
		return
	}
	t.crusade(sim, a, target, crit, melee, dealt)
	if spell.ProcMask.Matches(core.ProcMaskMeleeOHAuto) && t.has(zealotryTalent) {
		t.proc(func() { t.zeal(sim, target, true) })
	}
	if melee && t.has(chakraOfPower) {
		t.gainEnergy(sim, chakraEnergy(crit))
	}
	if a != nil && t.first(a) == holyCleave {
		t.condemnZealously(sim, target)
	}
	if a != nil {
		t.able(sim, a)
	}
}

// ticked is what a tick of damage over time brings.
func (t *Templar) ticked(sim *core.Simulation, spell *core.Spell, target *core.Unit, crit bool) {
	if t.has(warriorOfTyr) {
		t.gainEnergy(sim, t.value(warriorOfTyrEnergy, 0))
	}
	t.lighten(sim, target)
	if t.inProc || t.data[spell] == nil {
		return
	}
	if crit {
		t.champion(sim)
	}
	t.condemnZealously(sim, target)
	t.zealous(sim, target)
}
