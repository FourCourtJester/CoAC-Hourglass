package templar

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Oaths (AscensionTemplar.cpp). A spell that grants one adds to the Oath Chain, which runs out a set
// time after its first Oath, however many follow, and takes them all with it. An Oath Breaker needs the
// chain, hits harder for each Oath and takes them too.

// oaths are the Oath Chain and the Oaths on the character, each with its stacks.
type oaths struct {
	chain *core.Aura
	held  map[int]*core.Aura
	// stacks is how many of the Oath the character holds.
	stacks func(oath int) float64
	// triggered is Righteous Upheaval's own bonus: how often Zealotry has struck during the chain.
	triggered *core.Aura
}

func (t *Templar) registerOaths() {
	// The generic player has the chain already, as the class's resource.
	t.chain = t.g.Resource.Aura
	t.chain.Duration = t.duration(oathChain)
	t.chain.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { t.dropOaths(sim) })

	crit := t.whole(oathCondemn, 0)
	onStacks := map[int]core.OnStacksChange{
		oathCondemn: func(_ *core.Aura, sim *core.Simulation, from, to int32) {
			t.g.AddStatsDynamic(sim, critChance(crit*float64(to-from)))
		},
		oathRetribution: func(_ *core.Aura, _ *core.Simulation, _, to int32) { t.whiteCrits(float64(to)) },
	}
	t.held = map[int]*core.Aura{}
	for _, id := range []int{oathCleave, oathLunge, oathCondemn, oathRetribution, oathVindication} {
		t.held[id] = t.g.RegisterAura(core.Aura{
			Label: t.spells.Spell(id).SpellName, ActionID: core.ActionID{SpellID: int32(id)},
			Duration: core.NeverExpires, MaxStacks: int32(t.spells.Spell(id).StackAmount),
			OnStacksChange: onStacks[id],
		})
	}
	t.stacks = func(oath int) float64 { return stacksOf(t.held[oath]) }
	t.triggered = t.buff(t.spells.Spell(upheavalStacks).SpellName, upheavalStacks)
}

// grant gives the character the Oath and a stack of the chain. A chain that's already there keeps its time, but
// under Keeping the Oath it starts again, until ten Oaths, when the character gains no more until it ends (ADR 1714).
func (t *Templar) grant(sim *core.Simulation, oath int) {
	keeping := t.has(keepingTheOath)
	if keeping && t.chain.IsActive() && t.chain.GetStacks() >= 10 {
		return
	}
	if !t.chain.IsActive() {
		t.chain.Activate(sim)
	} else if keeping && t.chain.RemainingDuration(sim) < t.chain.Duration {
		t.chain.Refresh(sim)
	}
	t.chain.AddStack(sim)
	t.held[oath].Activate(sim)
	t.held[oath].AddStack(sim)
}

// lengthen adds time to the chain (Titanstrike).
func (t *Templar) lengthen(sim *core.Simulation, by time.Duration) {
	if t.chain.IsActive() {
		// Refreshing it tells the sim's clock when it ends.
		full := t.chain.Duration
		t.chain.Duration = t.chain.RemainingDuration(sim) + by
		t.chain.Refresh(sim)
		t.chain.Duration = full
	}
}

// breakOaths is an Oath Breaker taking the Oaths, which Keeping the Oath leaves.
func (t *Templar) breakOaths(sim *core.Simulation) {
	if !t.has(keepingTheOath) {
		t.chain.Deactivate(sim)
	}
}

// dropOaths takes every Oath off the character, as the chain ends.
func (t *Templar) dropOaths(sim *core.Simulation) {
	for _, aura := range t.held {
		aura.Deactivate(sim)
	}
	t.triggered.Deactivate(sim)
}

func stacksOf(aura *core.Aura) float64 {
	if !up(aura) {
		return 0
	}
	return float64(aura.GetStacks())
}

// breaker says whether the spell is an Oath Breaker.
func (t *Templar) breaker(a *coac.Ability) bool {
	return a.Affects(familyTemplar, breakerMask) || t.first(a) == righteousTempest
}

// grants says whether the spell grants an Oath, which its family says, but for Divine Fury's.
func grants(a *coac.Ability) bool { return a.Affects(familyTemplar, grantMask) || a.ID == divineFury }

var (
	grantMask   = [3]uint32{0, 0, 0x1}
	breakerMask = [3]uint32{0, 0, 0x80}
	// The spells Oath: Righteous Lunge strengthens besides Oath Breakers, which add it to the rest.
	lungeMask = [3]uint32{0x2010, 0x2000000, 0x21}
	// The spells Oath: Holy Cleave has strike more enemies.
	cleaveMask = [3]uint32{0x404a2018, 0x84400800, 0xa1}
)

// oathOf is the Oath the spell grants.
func (t *Templar) oathOf(a *coac.Ability) int {
	switch t.first(a) {
	case righteousLunge:
		return oathLunge
	case holyCleave:
		return oathCleave
	case condemn:
		return oathCondemn
	}
	return oathVindication
}

// broken is what each Oath held adds to an Oath Breaker's damage, as a share, with its own part of an
// Oath that strengthens every spell (SyncBreakerDamageMods). Oath: Holy Cleave's part is its hidden
// companion's (OathHolyCleaveBreakerBonus).
func (t *Templar) broken(oaths ...int) float64 {
	share := 0.0
	for _, id := range oaths {
		part := t.whole(id, 2)
		if id == oathCleave {
			part = t.whole(cleaveBreaker, 0)
		}
		share += part / 100 * t.stacks(id)
	}
	return share
}

// breakers is what every Oath held adds to an Oath Breaker or Righteous Tempest, as a share.
func (t *Templar) breakers() float64 {
	return t.broken(oathCleave, oathLunge, oathCondemn, oathRetribution, oathVindication)
}

// sworn is what the Oaths multiply the direct damage of the spell by.
func (t *Templar) sworn(a *coac.Ability) float64 {
	lunge := t.whole(oathLunge, 0) / 100 * t.stacks(oathLunge)
	if !a.Affects(familyTemplar, breakerMask) {
		if a.Affects(familyTemplar, lungeMask) {
			return 1 + lunge
		}
		return 1
	}
	share := lunge + t.breakers()
	if t.first(a) == upheaval {
		share += t.upheavalBonus() * stacksOf(t.triggered)
	}
	return 1 + share
}

// upheavalBonus is what each Zealotry during the chain adds to Righteous Upheaval.
func (t *Templar) upheavalBonus() float64 { return t.whole(upheavalStacks, 0) / 100 }

// cleaves is how many more enemies Oath: Holy Cleave has the spell strike.
func (t *Templar) cleaves(a *coac.Ability) int {
	if !a.Affects(familyTemplar, cleaveMask) {
		return 0
	}
	return int(t.whole(oathCleave, 0) * t.stacks(oathCleave))
}

// chained is how many enemies a spell that jumps from its target strikes, with Oath: Holy Cleave.
func (t *Templar) chained(a *coac.Ability) int {
	n := max(1, a.Targets(0)) + t.cleaves(a)
	if a.MaxAffectedTargets > 0 {
		n = min(n, a.MaxAffectedTargets)
	}
	return n
}

// critDamage is what's added to the bonus of a crit of the school (MOD_CRIT_DAMAGE_BONUS): Oath:
// Retribution for every one and Chivalric for Holy.
func (t *Templar) critDamage(school core.SpellSchool) float64 {
	more := t.whole(oathRetribution, 0) / 100 * t.stacks(oathRetribution)
	if t.has(chivalric) && school.Matches(core.SpellSchoolHoly) {
		more += t.value(chivalric, 0) / 100
	}
	return more
}

// whiteCrits has so many of Oath: Retribution raise the crits of auto attacks as well.
func (t *Templar) whiteCrits(oaths float64) {
	mult := 1 + (t.g.DefaultMeleeCritMultiplier()-1)*(1+t.whole(oathRetribution, 0)/100*oaths)
	for _, swing := range []*core.Spell{t.g.AutoAttacks.MHAuto(), t.g.AutoAttacks.OHAuto()} {
		if swing != nil {
			swing.CritMultiplier = mult
		}
	}
}

// critChance is pct more chance to crit with attacks and spells.
func critChance(pct float64) stats.Stats {
	return stats.Stats{stats.MeleeCrit: pct * core.CritRatingPerCritChance, stats.SpellCrit: pct * core.CritRatingPerCritChance}
}
