package classkit

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Damage over time. A new cast doesn't start its period again (Aura::RefreshTimers): the tick that was coming
// keeps its time. So the sim's dot is only the spell's debuff, with its snapshot, and Periodic deals the
// ticks.

// Periodic is a spell's damage over time.
type Periodic struct {
	// A is the ability, and Spell the sim's, which Afflict or Triggered register.
	A     *coac.Ability
	Spell *core.Spell
	// Effect is the index of its periodic effect.
	Effect int
	// Crits says whether the ticks can crit, with the crit chance of the spell's damage class.
	Crits bool
	// Most is how many times it stacks on a target.
	Most int
	// Base is what a tick deals with one stack, before modifiers.
	Base func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64
	// Mult is what the moment it's applied multiplies its ticks by, and Flat what it adds to each after every
	// modifier; nil for nothing.
	Mult func(sim *core.Simulation, target *core.Unit) float64
	Flat func(sim *core.Simulation, target *core.Unit) float64
	// Pace is what's left of the time between ticks, as it's applied; nil for all of it.
	Pace func() float64
	// Longer is what the moment adds to its time, as it's applied; nil for nothing.
	Longer func() time.Duration
	// OnTick is what a tick does besides its damage; nil for nothing.
	OnTick func(sim *core.Simulation, target *core.Unit)
	// OnEnd runs as the debuff ends by itself or is taken off; nil for nothing.
	OnEnd func(sim *core.Simulation, target *core.Unit)

	k    *Kit
	long time.Duration
	// The debuff on each target, by its index.
	on []ticks
}

// ticks is a debuff on one target: its next tick, nil when there's none to come, the time between them, when
// it was last given its full duration, when it ends and how many times it's stacked.
type ticks struct {
	next   *core.PendingAction
	every  time.Duration
	from   time.Duration
	ends   time.Duration
	stacks int
}

// NewPeriodic is the spell's first periodic effect as damage over time.
func (k *Kit) NewPeriodic(a *coac.Ability) *Periodic {
	i := periodicEffect(a)
	p := &Periodic{
		A: a, Effect: i, k: k, long: Length(a), on: make([]ticks, len(k.G.Env.AllUnits)),
		Most: max(1, int(a.Mods.Apply(coac.SpellModMaxAuraStacks, float64(a.StackAmount)))),
		Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return a.Roll(sim, i) + k.Power(a, i, true, spell)
		},
	}
	k.OnReset(func() { clear(p.on) })
	return p
}

// periodicEffect is the index of the spell's first effect with a period.
func periodicEffect(a *coac.Ability) int {
	for _, e := range a.Effects() {
		if e.Amplitude > 0 {
			return e.Index
		}
	}
	panic(fmt.Sprintf("coac: spell %d has no periodic effect", a.ID))
}

// period is the time between the ticks of the spell's effect i, with its modifiers.
func period(a *coac.Ability, i int) time.Duration {
	return time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(i).Amplitude))) * time.Millisecond
}

// dot is the sim's dot for the spell's config: the debuff, with a snapshot of the caster as it's applied
// (AuraEffect::CalculateAmount). Its own tick at the end deals nothing.
func (p *Periodic) dot() core.DotConfig {
	// The spell's multiplier holds the DAMAGE modifiers; ticks take the DOT ones.
	dots := p.A.DamageMultiplier(true) / p.A.DamageMultiplier(false)
	debuff := core.Aura{Label: fmt.Sprintf("%s (%d)", p.A.SpellName, p.A.ID)}
	if p.Most > 1 {
		debuff.MaxStacks = int32(p.Most)
	}
	if p.OnEnd != nil {
		debuff.OnExpire = func(aura *core.Aura, sim *core.Simulation) { p.OnEnd(sim, aura.Unit) }
	}
	return core.DotConfig{
		Aura:          debuff,
		NumberOfTicks: 1,
		TickLength:    time.Hour,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			table := p.k.G.AttackTables[target.UnitIndex]
			attacker := dot.Spell.AttackerDamageMultiplier(table)
			base := p.Base(sim, dot.Spell, target) * float64(p.on[target.UnitIndex].stacks) * dots
			if p.Flat != nil {
				base += p.Flat(sim, target) / attacker
			}
			if p.Mult != nil {
				base *= p.Mult(sim, target)
			}
			dot.SnapshotBaseDamage = base
			dot.SnapshotAttackerMultiplier = attacker
			if p.Crits {
				dot.SnapshotCritChance = p.critChance(sim, dot.Spell, target)
			}
		},
		OnTick: func(*core.Simulation, *core.Unit, *core.Dot) {},
	}
}

// physical says whether the ticks crit as attacks do, rather than as spells.
func (p *Periodic) physical() bool { return p.A.DmgClass >= coac.DmgClassMelee }

// Remaining is the damage the debuff still has to deal to the target, its crits and what the target's debuffs
// make of it left out.
func (p *Periodic) Remaining(sim *core.Simulation, target *core.Unit) float64 {
	_, ticks := p.Left(sim, target)
	if ticks == 0 {
		return 0
	}
	dot := p.Spell.Dot(target)
	return dot.SnapshotBaseDamage * dot.SnapshotAttackerMultiplier * float64(ticks)
}

// Full is the damage the debuff deals to the target over the whole of its time, as long as it lasts now, its
// crits and what the target's debuffs make of it left out: a tick's damage times its ticks
// (AuraEffect::GetTotalTicks).
func (p *Periodic) Full(target *core.Unit) float64 {
	if !p.Up(target) {
		return 0
	}
	st := p.on[target.UnitIndex]
	if st.every <= 0 {
		return 0
	}
	ticks := int((st.ends - st.from) / st.every)
	if p.A.AttributesEx5&coac.SpellAttr5StartPeriodicAtApply != 0 {
		ticks++
	}
	dot := p.Spell.Dot(target)
	return dot.SnapshotBaseDamage * dot.SnapshotAttackerMultiplier * float64(ticks)
}

// critChance is a tick's chance to crit, 0 to 1.
func (p *Periodic) critChance(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
	more := 0.0
	if p.k.MoreCrit != nil {
		more = p.k.MoreCrit(sim, p.A, target) / 100
	}
	if p.physical() {
		return spell.PhysicalCritChance(p.k.G.AttackTables[target.UnitIndex]) + more
	}
	return spell.SpellCritChance(target) + more
}

// Up says whether the debuff is on the target. The nil Periodic of a spell the character doesn't have never is.
func (p *Periodic) Up(target *core.Unit) bool {
	return p != nil && p.Spell != nil && p.Spell.Dot(target).IsActive()
}

// Stacks is how many times the debuff is stacked on the target.
func (p *Periodic) Stacks(target *core.Unit) int {
	if !p.Up(target) {
		return 0
	}
	return p.on[target.UnitIndex].stacks
}

// Left is how much of the debuff's time is left on the target, and how many ticks come in it.
func (p *Periodic) Left(sim *core.Simulation, target *core.Unit) (time.Duration, int) {
	if !p.Up(target) {
		return 0, 0
	}
	st := p.on[target.UnitIndex]
	left := st.ends - sim.CurrentTime
	if st.next == nil || st.every <= 0 || st.next.NextActionAt > st.ends {
		return left, 0
	}
	return left, 1 + int((st.ends-st.next.NextActionAt)/st.every)
}

// Apply puts the debuff up, or up again with one more stack: a new snapshot and its full duration.
func (p *Periodic) Apply(sim *core.Simulation, target *core.Unit) {
	p.ApplyStacks(sim, target, min(p.Stacks(target)+1, p.Most))
}

// Restart reapplies an aura whose server cast resets its periodic timer. A pending
// tick (even one scheduled just beyond an expired aura) must not survive the refresh.
func (p *Periodic) Restart(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	if st.next != nil {
		st.next.Cancel(sim)
		st.next = nil
	}
	p.Apply(sim, target)
}

// ApplyStacks puts the debuff up, or up again, with so many stacks.
func (p *Periodic) ApplyStacks(sim *core.Simulation, target *core.Unit, stacks int) {
	st := &p.on[target.UnitIndex]
	st.stacks = stacks
	st.every = period(p.A, p.Effect)
	if p.Pace != nil {
		st.every = time.Duration(float64(st.every) * p.Pace())
	}
	dot := p.Spell.Dot(target)
	dot.ApplyOrRefresh(sim)
	p.Last(sim, target)
	if p.Most > 1 {
		dot.SetStacks(sim, int32(stacks))
	}
	if st.next != nil {
		return
	}
	p.schedule(sim, target)
	if p.A.AttributesEx5&coac.SpellAttr5StartPeriodicAtApply != 0 {
		p.tick(sim, target)
	}
}

// Last gives the debuff its full duration again, with the damage it had.
func (p *Periodic) Last(sim *core.Simulation, target *core.Unit) {
	long := p.long
	if p.Longer != nil {
		long += p.Longer()
	}
	p.on[target.UnitIndex].from = sim.CurrentTime
	p.LastFor(sim, target, long)
}

// Extend has the debuff last longer, if it's up.
func (p *Periodic) Extend(sim *core.Simulation, target *core.Unit, by time.Duration) {
	if p.Up(target) {
		p.LastFor(sim, target, p.on[target.UnitIndex].ends-sim.CurrentTime+by)
	}
}

// LastFor has the debuff last so long from now.
func (p *Periodic) LastFor(sim *core.Simulation, target *core.Unit, long time.Duration) {
	dot := p.Spell.Dot(target)
	p.on[target.UnitIndex].ends = sim.CurrentTime + long
	// Refreshing it tells the sim's clock when it ends, which the dot's own hour would hide.
	dot.Aura.Duration = long
	dot.Aura.Refresh(sim)
}

// End takes the debuff off the target.
func (p *Periodic) End(sim *core.Simulation, target *core.Unit) {
	if !p.Up(target) {
		return
	}
	st := &p.on[target.UnitIndex]
	if st.next != nil {
		st.next.Cancel(sim)
	}
	*st = ticks{}
	p.Spell.Dot(target).Aura.Deactivate(sim)
}

// schedule has the target's next tick come, if the debuff is still up then. A tick at its very end counts, as
// on the server.
func (p *Periodic) schedule(sim *core.Simulation, target *core.Unit) {
	st := &p.on[target.UnitIndex]
	st.next = After(sim, st.every, func(sim *core.Simulation) {
		st.next = nil
		if sim.CurrentTime > st.ends {
			return
		}
		p.schedule(sim, target)
		p.tick(sim, target)
	})
}

// tick deals a tick, and brings what it brings.
func (p *Periodic) tick(sim *core.Simulation, target *core.Unit) {
	p.Deal(sim, target, 1)
	if p.OnTick != nil {
		p.OnTick(sim, target)
	}
}

// Deal deals so many ticks of the debuff at once, with what the target's debuffs make of them now.
func (p *Periodic) Deal(sim *core.Simulation, target *core.Unit, times float64) {
	dot, spell := p.Spell.Dot(target), p.Spell
	outcome := dot.OutcomeTick
	if p.Crits {
		// The chance is the one the debuff was cast with (AuraEffect::SetCritChance).
		outcome = dot.OutcomeSnapshotCrit
	}
	snapshot, crits := dot.SnapshotAttackerMultiplier, spell.CritMultiplier
	dot.SnapshotAttackerMultiplier *= times
	dot.SnapshotAttackerMultiplier *= p.k.moreDamage(sim, p.A, target, true)
	spell.CritMultiplier = p.k.critMultiplier(p.A, target, crits)
	dot.CalcAndDealPeriodicSnapshotDamage(sim, target, outcome)
	dot.SnapshotAttackerMultiplier, spell.CritMultiplier = snapshot, crits
}

// Afflict registers the spell as one of the rotation's that puts up its debuff on those it reaches. s is its
// strike, for its gate, cost and targets; with a Base, each enemy is struck first, and afflicted if that lands.
func (k *Kit) Afflict(p *Periodic, s Strike) *core.Spell {
	s.A = p.A
	config := k.HitSpell(p.A)
	config.Dot = p.dot()
	if s.CD > 0 {
		config.Cast.CD = core.Cooldown{Timer: k.G.NewTimer(), Duration: s.CD}
	}
	config.ExtraCastCondition = k.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.spread(sim, target, spell, s, true)
	}
	p.Spell = k.Register(config, s)
	return p.Spell
}

// Triggered registers the damage over time as a spell of its own, which another one or a talent puts up with
// Apply, or with a cast that rolls to hit.
func (p *Periodic) Triggered() *Periodic {
	config := Triggered(p.k.HitSpell(p.A))
	config.Dot = p.dot()
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.spread(sim, target, spell, Strike{A: p.A}, false)
	}
	p.Spell = p.k.named(p.k.G.RegisterSpell(config), p.A)
	return p
}

// spread is a cast of the spell: its strike, if it has one, and its debuff on those it lands on.
func (p *Periodic) spread(sim *core.Simulation, target *core.Unit, spell *core.Spell, s Strike, cast bool) {
	if s.Base != nil {
		each := s.Each
		s.Each = func(sim *core.Simulation, hit Blow) {
			if hit.Landed {
				p.Apply(sim, hit.Target)
			}
			if each != nil {
				each(sim, hit)
			}
		}
		p.k.Play(sim, target, spell, s, cast)
		return
	}
	if s.Before != nil {
		s.Before(sim, target)
	}
	most := p.reach()
	if s.Targets != nil {
		most = s.Targets()
	}
	for _, u := range p.k.Enemies(target, most) {
		landed := Lands(sim, u, spell, p.A)
		if landed {
			p.Apply(sim, u)
		}
		if s.Each != nil {
			s.Each(sim, Blow{Target: u, Cast: cast, Landed: landed})
		}
	}
	if s.Done != nil {
		s.Done(sim, target)
	}
	if cast && p.k.AfterCast != nil {
		p.k.AfterCast(sim, target, p.A)
	}
}

// reach is how many enemies the data has the debuff go on.
func (p *Periodic) reach() int {
	if p.A.EffectChainTarget[p.Effect] > 0 {
		return p.A.Targets(p.Effect)
	}
	if coac.AreaEffect(p.A.Spell, p.Effect) {
		return p.A.MaxAffectedTargets
	}
	return 1
}

// Lands rolls the hit of a spell that deals no damage itself.
func Lands(sim *core.Simulation, target *core.Unit, spell *core.Spell, a *coac.Ability) bool {
	roll := spell.OutcomeMagicHit
	switch a.DmgClass {
	case coac.DmgClassNone:
		roll = spell.OutcomeAlwaysHit
	case coac.DmgClassMelee:
		roll = spell.OutcomeMeleeSpecialHit
	case coac.DmgClassRanged:
		roll = spell.OutcomeRangedHit
	}
	result := spell.CalcOutcome(sim, target, roll)
	landed := result.Landed()
	spell.DealOutcome(sim, result)
	return landed
}

// CopyTo puts the debuff on another enemy as it is on the first: its damage, its stacks and the time it has
// left. One that already lasts as long stays as it is. It says whether it went over.
func (p *Periodic) CopyTo(sim *core.Simulation, from, to *core.Unit) bool {
	if !p.Up(from) || p.Up(to) && p.on[to.UnitIndex].ends >= p.on[from.UnitIndex].ends {
		return false
	}
	was := p.Spell.Dot(from)
	p.ApplyStacks(sim, to, p.on[from.UnitIndex].stacks)
	now := p.Spell.Dot(to)
	now.SnapshotBaseDamage, now.SnapshotAttackerMultiplier = was.SnapshotBaseDamage, was.SnapshotAttackerMultiplier
	now.SnapshotCritChance = was.SnapshotCritChance
	p.LastFor(sim, to, p.on[from.UnitIndex].ends-sim.CurrentTime)
	return true
}
