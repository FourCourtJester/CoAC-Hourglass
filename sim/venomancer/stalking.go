package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// stalking is Stalking: a spider with Energy, whose bites leave Brood Marks for three spells to take.
type stalking struct {
	marks *core.Aura
	// spent is how many Brood Marks the spell being cast took, and strength what they multiply it by.
	spent    int
	strength float64

	withers, stings, rots, melts, clouds *classkit.Periodic
	corrodes                             *core.Spell
	// ticked is how many ticks of Withering Venom each target has had, which the next one counts.
	ticked  []int
	kissing *core.Spell
	// counts counts toward Widow's Kiss, and hurried is its haste.
	counts, hurried *core.Aura
	// acids is Acidfang, and acidic how much of it the spell being cast took.
	acids  *core.Aura
	acidic float64
	// spraying is Death Spray, from sprays on; biting is Corrosive Bile.
	spraying, biting *core.Aura
	sprays           time.Duration
	enraged          *core.Aura
	potents, hurts   core.AuraArray
	nets             core.AuraArray
	spreads          *core.Spell
	spreading        *core.Aura
	toxins           *core.Spell
	biles            *core.Spell
	brood            *core.Spell
	hatches          *core.Spell
}

// markStrength is what a spell that takes Brood Marks is multiplied by, for how many it took
// (AscensionVenomancer::BroodMultiplier).
var markStrength = [...]float64{1, 1.25, 1.60, 2.05, 2.60, 3.50}

const (
	// mostTaken is how many Brood Marks a spell takes at most.
	mostTaken = 5
	// kissAfter is how many Venom Fangs come before Widow's Kiss.
	kissAfter = 2
	// growsTo is how many times its first tick Withering Venom deals at most.
	growsTo = 15
	// sprayEvery is how often Death Spray can come.
	sprayEvery = 2 * time.Second
	// spiderEvery is how often a Spiderling bites.
	spiderEvery = 2 * time.Second
	// broodLow and broodHigh are the shares of power in a Spiderling's or a Scarab's least and most bite.
	broodLow, broodHigh = 0.05, 0.075
	// spiderFloor is a Spiderling's bite before level scaling and power, and spiderSP what its spell power counts for
	// against attack power.
	spiderFloor, spiderSP = 15.0, 1.4
)

func (p *Venomancer) registerStalking() {
	p.OnReset(func() { p.spent, p.strength, p.acidic, p.sprays = 0, 1, 0, 0 })
	p.marks = p.Buff(broodMark)
	p.BeforeCast = p.takes
	if p.Has(kissTalent) {
		p.counts = p.Buff(kissCount)
		p.hurried = p.Hasted(p.Buff(kissHaste), classkit.SpeedAll, p.Value(kissHaste, 0))
	}
	if p.Has(acidfang) {
		p.acids = p.Buff(acid)
	}
	if p.Has(deathSpray) {
		p.spraying = p.Buff(sprayed)
	}
	if p.Has(bile) {
		p.biting = p.Buff(biled)
		p.biles = p.Copy(bileCopy)
	}
	if p.Has(potency) {
		p.potents = p.Debuffs(potent, nil)
	}
	if p.Has(vulnerability) {
		p.hurts = p.Debuffs(vulnerable, nil)
	}
	if p.Has(corrosive) {
		h := p.Ability(corrosiveHit)
		less := (1 - venomLevel(p.G.Level)) * h.Value(0)
		base := p.Rolled(h, 0)
		p.corrodes = p.Free(classkit.Strike{A: h, Targets: one, Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			return base(sim, spell, target) - less
		}})
	}
	if p.Has(neurotoxins) {
		p.toxins = p.Copy(bileCopy)
	}
	if p.Has(cunning) && p.form == spiderForm {
		p.G.PseudoStats.DamageDealtMultiplier *= 1 + cunningShare
	}
	if p.Has(broodLord) {
		p.nets = p.Debuffs(webbed, nil)
	}
	p.brood = p.Creature(spiderlings, 1, core.SpellSchoolPhysical)
}

// cunningShare is what Cunning of the Nerub'ar adds to the spider's damage.
const cunningShare = 0.10

// mark leaves a Brood Mark.
func (p *Venomancer) mark(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 {
		classkit.Stack(sim, p.marks)
	}
}

// spends says whether the spell takes Brood Marks.
func (p *Venomancer) spends(a *coac.Ability) bool { return p.is(a, widowmaker, rotfang, facemelter) }

// takes has a cast take the Brood Marks, and the Acidfang, before its hits are worked out.
func (p *Venomancer) takes(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	p.emerges(sim, a)
	if p.is(a, rotfang, withering, facemelter) {
		p.acidic = classkit.Stacks(p.acids)
		if p.acids != nil {
			p.acids.Deactivate(sim)
		}
	}
	if !p.spends(a) {
		return
	}
	have := int(classkit.Stacks(p.marks))
	p.spent = min(have, mostTaken)
	more := markStrength[p.spent] - 1
	if p.Has(resonance) {
		more *= 1 + p.Value(resonance, 0)/100
	}
	p.strength = 1 + more
	if have == p.spent {
		p.marks.Deactivate(sim)
	} else {
		p.marks.SetStacks(sim, int32(have-p.spent))
	}
}

// marked says whether there are Brood Marks to take.
func (p *Venomancer) marked(*core.Simulation, *core.Unit) bool { return p.marks.IsActive() }

// kisses says whether Venom Fang's button is Widow's Kiss.
func (p *Venomancer) kisses() bool { return p.counts != nil && classkit.Stacks(p.counts) >= kissAfter }

// broodDamage is what the Brood Marks taken, the target's debuffs and Stalking's talents add to a spell's damage.
func (p *Venomancer) broodDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if classkit.On(p.hurts, target) && a.SchoolMask&classkit.MagicSchools != 0 {
		mult *= 1 + p.Value(vulnerable, 0)/100
	}
	if ticks && p.Has(opening) && p.is(a, facemelter, rotfang) && classkit.Above(sim, openingAbove) {
		mult *= 1 + p.Value(opening, 0)/100
	}
	switch {
	case p.is(a, widowmaker):
		mult *= p.strength
		if p.Has(blackWidow) && !classkit.Above(sim, executes) {
			mult *= 1 + p.Value(blackWidow, 1)/100
		}
		if p.Seen(p.biting) {
			mult *= 1 + p.Value(biled, 0)/100
		}
	case p.is(a, bite, kiss) && p.Seen(p.spraying):
		mult *= 1 + p.Value(sprayed, 1)/100
	case p.is(a, withering):
		if ticks {
			mult *= float64(min(p.ticked[target.UnitIndex]+1, growsTo))
		}
		if p.Has(serpentLord) {
			mult *= 1 + p.Value(serpentLord, 2)/100
		}
	}
	if p.Has(against) && p.is(a, widowmaker, bite, kiss) && p.stings != nil {
		mult *= 1 + p.Value(against, 0)/100*float64(p.stings.Stacks(target))
	}
	return mult
}

// openingAbove is the share of its health above which Virulent Opening counts.
const openingAbove = 0.75

// poisoned and diseased say whether the target has a poison or a disease of the character's.
func (p *Venomancer) poisoned(target *core.Unit) bool {
	return p.any(target, p.withers, p.melts, p.blights, p.stings)
}

func (p *Venomancer) diseased(target *core.Unit) bool { return p.any(target, p.rots) }

func (p *Venomancer) any(target *core.Unit, debuffs ...*classkit.Periodic) bool {
	for _, d := range debuffs {
		if d != nil && d.Up(target) {
			return true
		}
	}
	return false
}

// registerBite is Venom Fang, or Widow's Kiss in its place after two of them.
func (p *Venomancer) registerBite(a *coac.Ability) *core.Spell {
	each := func(sim *core.Simulation, hit classkit.Blow) {
		p.mark(sim, hit)
		if hit.Dealt > 0 && p.potents != nil {
			p.potents.Get(hit.Target).Activate(sim)
		}
		p.poisonAgain(sim, hit)
	}
	button := p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: each})
	if p.counts == nil {
		return button
	}
	h := p.Ability(kiss)
	p.kissing = p.Turned(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		each(sim, hit)
		if hit.Dealt > 0 {
			p.hurried.Activate(sim)
			if hit.Crit && p.Has(essence) {
				classkit.Stack(sim, p.marks)
			}
		}
	}})
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if p.kisses() {
			p.counts.Deactivate(sim)
			classkit.Becomes(sim, target, button, p.kissing)
			return
		}
		plain(sim, target, spell)
		classkit.Stack(sim, p.counts)
	}
	return button
}

// poisonAgain is Deadly Neurotoxins, from the crits of Venom Fang, Widow's Kiss and Nerubian Sting.
func (p *Venomancer) poisonAgain(sim *core.Simulation, hit classkit.Blow) {
	if p.toxins == nil || !hit.Crit || hit.Dealt <= 0 {
		return
	}
	classkit.CopyHit(sim, p.toxins, hit.Target, hit.Dealt*p.Value(neurotoxins, 0)/100)
	if p.rots != nil && p.rots.Up(hit.Target) && p.Rolls(sim, neurotoxins) {
		p.rots.Extend(sim, hit.Target, time.Second)
	}
}

// acidPace and acidLess are what the Acidfang the cast took makes of the time between ticks, and of how long it lasts.
func (p *Venomancer) acidPace() float64 { return 1 + p.Value(acid, 1)/100*p.acidic }

func (p *Venomancer) acidLess(a *coac.Ability) func() time.Duration {
	return func() time.Duration { return scaled(classkit.Length(a), p.Value(acid, 0)/100*p.acidic) }
}

// registerWithering is Withering Venom, each of whose ticks deals as much more as the first.
func (p *Venomancer) registerWithering(a *coac.Ability) *core.Spell {
	w := p.NewPeriodic(a)
	w.Pace, w.Longer = p.acidPace, p.acidLess(a)
	p.withers, p.ticked = w, make([]int, len(p.G.Env.AllUnits))
	p.OnReset(func() { clear(p.ticked) })
	w.OnTick = func(_ *core.Simulation, target *core.Unit) { p.ticked[target.UnitIndex]++ }
	if p.corrodes != nil {
		w.OnEnd = func(sim *core.Simulation, target *core.Unit) {
			if sim.CurrentTime < sim.Duration {
				p.apart(func() { p.corrodes.Cast(sim, target) })
			}
		}
	}
	if p.Has(serpentLord) {
		p.clouds = p.NewPeriodic(p.Ability(miasma)).Triggered()
	}
	return p.Afflict(w, classkit.Strike{Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		p.ticked[hit.Target.UnitIndex] = 0
		classkit.Stack(sim, p.marks)
		if p.clouds != nil {
			p.clouds.Apply(sim, hit.Target)
		}
	}})
}

// registerSting is Nerubian Sting: a hit, and damage over time that stacks.
func (p *Venomancer) registerSting(a *coac.Ability) *core.Spell {
	p.stings = p.NewPeriodic(a)
	if p.Has(cunning) {
		p.stings.Most++
	}
	return p.Afflict(p.stings, classkit.Strike{Base: p.Rolled(a, 1), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.mark(sim, hit)
		p.poisonAgain(sim, hit)
	}})
}

// registerWidowmaker is Widowmaker, on two more enemies after Facemelter with Corrosive Bile.
func (p *Venomancer) registerWidowmaker(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, When: p.marked, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.web(sim, hit)
		if hit.Dealt > 0 && p.Seen(p.biting) {
			for _, enemy := range p.Enemies(hit.Target, 3)[1:] {
				classkit.CopyHit(sim, p.biles, enemy, hit.Dealt)
			}
		}
	}})
}

// taken is what the Brood Marks a cast took multiply its damage over time by.
func (p *Venomancer) taken(*core.Simulation, *core.Unit) float64 { return p.strength }

// registerRotfang is Rotfang.
func (p *Venomancer) registerRotfang(a *coac.Ability) *core.Spell {
	p.rots = p.NewPeriodic(a)
	p.rots.Mult, p.rots.Pace, p.rots.Longer = p.taken, p.acidPace, p.acidLess(a)
	p.rots.Crits = p.Has(sores)
	return p.Afflict(p.rots, classkit.Strike{Targets: one, When: p.marked, Each: p.web})
}

const sores = 807601

// registerFacemelter is Facemelter, on every enemy near.
func (p *Venomancer) registerFacemelter(a *coac.Ability) *core.Spell {
	p.melts = p.NewPeriodic(a)
	p.melts.Mult, p.melts.Pace, p.melts.Longer = p.taken, p.acidPace, p.acidLess(a)
	return p.Afflict(p.melts, classkit.Strike{Targets: all, When: p.marked, Each: p.web})
}

// web is Brood Lord's web, on what a spell that takes Brood Marks strikes.
func (p *Venomancer) web(sim *core.Simulation, hit classkit.Blow) {
	if hit.Landed && p.nets != nil {
		p.nets.Get(hit.Target).Activate(sim)
	}
}

// registerContagion is Contagion: for a while, ticks burst on eight enemies.
func (p *Venomancer) registerContagion(a *coac.Ability) *core.Spell {
	h := p.Ability(contagious)
	p.spreads = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets }})
	p.spreading = p.Buff(contagion)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.spreading.Activate(sim) })
}

// registerNoxious is Noxious Empowerment: damage, Energy twice as fast, and the Venoms more often.
func (p *Venomancer) registerNoxious(a *coac.Ability) *core.Spell {
	p.enraged = p.Raised(p.Buff(noxious), classkit.AllSchools, p.Value(noxious, 1))
	faster := 1 + p.Value(noxious, 2)/100
	p.enraged.ApplyOnGain(func(*core.Aura, *core.Simulation) { p.G.EnergyTickMultiplier *= faster })
	p.enraged.ApplyOnExpire(func(*core.Aura, *core.Simulation) { p.G.EnergyTickMultiplier /= faster })
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.enraged.Activate(sim) })
}

// registerBroodTrap is Brood Trap under the target: the egg's burst.
func (p *Venomancer) registerBroodTrap(a *coac.Ability) *core.Spell {
	h := p.Ability(broodTrapHit)
	p.hatches = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, classkit.DamageEffect(h)), Targets: one})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, trapTime, func(sim *core.Simulation) {
			p.hatches.Cast(sim, target)
			p.hatch(sim, target, p.brood, trapSpiders, p.Duration(broodTrapHit), p.venoms)
		})
	})
}

const (
	trapTime = 200 * time.Millisecond
	// trapSpiders is how many Spiderlings an egg holds.
	trapSpiders = 2
)

// bites is the least and the most a Spiderling's bite deals, or a Scarab's, for the character's level, attack power
// and spell power.
func bites(level int, ap, sp float64, spider bool) (low, high float64) {
	low, high = broodLow*ap, broodHigh*ap
	if spider {
		floor, power := spiderFloor*summonScale(level), max(ap, spiderSP*max(0, sp))
		low, high = floor+broodLow*power, floor*1.25+broodHigh*power
	}
	return max(1, low), max(2, high)
}

// hatch has so many Spiderlings or Scarabs bite the target for so long, each bite with what the Venoms bring.
func (p *Venomancer) hatch(sim *core.Simulation, target *core.Unit, spell *core.Spell, n int, long time.Duration, venoms []venom) {
	// A creature's weapon is set as it comes: a Scarab's from attack power, a Spiderling's from its level and the more of
	// attack power and spell power.
	low, high := bites(p.G.Coac.Level, p.AP(), p.Stat(stats.SpellPower), spell == p.brood)
	for i := 0; i < n; i++ {
		classkit.Every(sim, spiderEvery, int(long/spiderEvery), false, func(sim *core.Simulation) {
			dealt := (low + (high-low)*sim.RandomFloat("Spiderling")) * (1 + p.swarm())
			if classkit.CreatureHit(sim, spell, target, dealt) {
				for _, v := range venoms {
					v.brings(sim, target)
				}
			}
		})
	}
}

// brooded is what Stalking's talents bring for a cast, and the buffs it used up.
func (p *Venomancer) brooded(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, bite, kiss):
		p.UseUp(sim, p.spraying)
	case p.is(a, widowmaker):
		p.UseUp(sim, p.biting)
	case p.is(a, facemelter):
		p.Give(sim, p.biting)
	}
	if !p.spends(a) {
		return
	}
	if p.Has(refund) && sim.RandomFloat("One Man's Poison...") < -p.Value(refund, 0)/100 {
		for i := 0; i < p.spent; i++ {
			classkit.Stack(sim, p.marks)
		}
	}
	if p.spent >= mostTaken && p.Has(blistering) {
		p.invigorate(sim, p.Value(blisterEnergy, 0))
	}
	p.spent = 0
}

// stalked is what any damage brings with Stalking's talents.
func (p *Venomancer) stalked(sim *core.Simulation, e damageEvent) {
	if e.periodic {
		if p.Rolls(sim, vile) {
			classkit.Stack(sim, p.marks)
		}
		if p.spraying != nil && sim.CurrentTime >= p.sprays && p.Rolls(sim, deathSpray) {
			p.sprays = sim.CurrentTime + sprayEvery
			p.Give(sim, p.spraying)
		}
		if classkit.Up(p.spreading) && sim.Proc(p.Chance(contagion), "Contagion") {
			p.spreads.Cast(sim, e.target)
		}
	}
	if p.acids != nil && (e.crit || e.periodic && p.Rolls(sim, acidfang)) {
		classkit.Stack(sim, p.acids)
	}
	if p.hurts != nil {
		if e.crit {
			p.hurts.Get(e.target).Activate(sim)
		}
		if e.a == nil && p.active(blight) && p.Rolls(sim, vulnerability) {
			p.blights.Apply(sim, e.target)
		}
	}
	if p.Has(blackWidow) && !classkit.Above(sim, executes) {
		p.sooner(sim, noxious, p.Cut(widowCut, 0))
	}
	if e.crit && p.nets != nil && classkit.On(p.nets, e.target) {
		n := 1 + int(sim.RandomFloat("Spiderlings")*2)
		p.hatch(sim, e.target, p.brood, n, p.Duration(spiderlings), p.venoms)
	}
}
