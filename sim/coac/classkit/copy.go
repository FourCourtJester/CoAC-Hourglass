package classkit

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// Copy is one of the server's copies (IGNORE_CASTER_MODIFIERS): damage that's a share of another hit's, which
// no modifier, crit, armor or resistance changes again. CopyHit deals it.
func (k *Kit) Copy(id int) *core.Spell { return k.CopyAs(id, 0) }

// CopyAs is Copy with its own tag, for a copy that someone else, such as a pet, deals too.
func (k *Kit) CopyAs(id int, tag int32) *core.Spell {
	config := Triggered(k.HitSpell(k.Ability(id)))
	config.ActionID.Tag = tag
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	return k.G.RegisterSpell(config)
}

// CopyHit deals the copy's damage to the target, and returns what it dealt: PvE Power scales it again, as on
// the server.
func CopyHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	spell.SpellMetrics[target.UnitIndex].Casts++
	result := spell.CalcDamage(sim, target, amount, spell.OutcomeAlwaysHit)
	dealt := result.Damage
	spell.DealDamage(sim, result)
	return dealt
}

// ResolvedHit is CopyHit for a copy whose amount the server keeps as it is (AscensionInheritsPowerScaling): PvE
// Power doesn't scale it again.
func ResolvedHit(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) float64 {
	return CopyHit(sim, spell, target, amount/core.PvePowerDamageMultiplier(spell.Unit, target))
}

// Rolling is a debuff that deals a share of the hit that made it again, over its ticks. A new one starts its
// ticks again, with what the last one had left shared among them.
type Rolling struct {
	k     *Kit
	spell *core.Spell
	share float64
	count int
	every time.Duration
	// OnTick is what a tick brings besides its damage; nil for nothing.
	OnTick func(sim *core.Simulation, target *core.Unit)
	// OnDealt is what a tick's damage brings, with what it dealt; nil for nothing.
	OnDealt func(sim *core.Simulation, target *core.Unit, dealt float64)
	// Resolved says whether PvE Power leaves the ticks as they are (AscensionInheritsPowerScaling), as ResolvedHit.
	Resolved bool
	// PerTick says whether the share is what each tick deals, and a new hit's ticks take the place of what's left,
	// rather than the share in all with what's left shared among them again.
	PerTick bool
	// debuffs are its auras on the enemies, for a rotation to ask about.
	debuffs core.AuraArray
	on      []rollingTicks
}

// rollingTicks is what one target's debuff still deals.
type rollingTicks struct {
	each float64
	left int
	next *core.PendingAction
}

// NewRolling is the spell's debuff, which deals the share of the hit in all, as often as its first periodic
// effect and for as long as it lasts.
func (k *Kit) NewRolling(id int, share float64) *Rolling {
	a := k.Ability(id)
	every := period(a, periodicEffect(a))
	r := &Rolling{
		k: k, spell: k.Copy(id), share: share, every: every,
		count: max(1, int(Length(a)/every)), on: make([]rollingTicks, len(k.G.Env.AllUnits)),
		debuffs: k.Debuffs(id, nil),
	}
	k.OnReset(func() { clear(r.on) })
	return r
}

// Add puts the debuff up for a hit of that much.
func (r *Rolling) Add(sim *core.Simulation, target *core.Unit, dealt float64) {
	if r == nil || dealt <= 0 {
		return
	}
	st := &r.on[target.UnitIndex]
	if st.next != nil {
		st.next.Cancel(sim)
	}
	if r.PerTick {
		st.each = dealt * r.share
	} else {
		st.each = (dealt*r.share + st.each*float64(st.left)) / float64(r.count)
	}
	st.left = r.count
	r.debuffs.Get(target).Activate(sim)
	r.schedule(sim, target, st)
}

func (r *Rolling) schedule(sim *core.Simulation, target *core.Unit, st *rollingTicks) {
	st.next = After(sim, r.every, func(sim *core.Simulation) {
		st.next = nil
		st.left--
		hit := CopyHit
		if r.Resolved {
			hit = ResolvedHit
		}
		if dealt := hit(sim, r.spell, target, st.each); dealt > 0 && r.OnDealt != nil {
			r.OnDealt(sim, target, dealt)
		}
		if r.OnTick != nil {
			r.OnTick(sim, target)
		}
		if st.left > 0 {
			r.schedule(sim, target, st)
		} else {
			r.debuffs.Get(target).Deactivate(sim)
		}
	})
}

// Remaining is the damage the debuff still has to deal to the target.
func (r *Rolling) Remaining(target *core.Unit) float64 {
	if r == nil {
		return 0
	}
	st := r.on[target.UnitIndex]
	return st.each * float64(st.left)
}

// Full is all the debuff deals to the target since it was last put up: the whole pool it had then.
func (r *Rolling) Full(target *core.Unit) float64 {
	if !r.Up(target) {
		return 0
	}
	return r.on[target.UnitIndex].each * float64(r.count)
}

// End takes the debuff off the target.
func (r *Rolling) End(sim *core.Simulation, target *core.Unit) {
	if r == nil {
		return
	}
	st := &r.on[target.UnitIndex]
	if st.next != nil {
		st.next.Cancel(sim)
	}
	*st = rollingTicks{}
	r.debuffs.Get(target).Deactivate(sim)
}

// Up says whether the debuff is on the target. The nil Rolling of a talent the character doesn't have never is.
func (r *Rolling) Up(target *core.Unit) bool { return r != nil && r.on[target.UnitIndex].left > 0 }
