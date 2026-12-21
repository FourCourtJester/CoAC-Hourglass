package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// rot is Rot: damage over time, Fungal Growth and what the ticks bring.
type rot struct {
	wilts, spores, webs *classkit.Periodic
	// spored is the count of Spores on each target: only the last one grows Mushrooms.
	spored map[*core.Unit]int
	// growths is Fungal Growth on each target, lethargies Lethargy, and prepares Necessary Preparations.
	growths, lethargies, prepares core.AuraArray
	again                         *core.Spell
	// riddled is Rot Lich, cycling Cycle of Decay, coiled A Pit of Snakes, and ringed Serpent Lord's Ring.
	riddled, cycling, coiled, ringed *core.Aura
	replenished                      *core.Aura
	// replenishing is whether Replenishment has a tick pending.
	replenishing bool
	// mold is Fungic on each target, two shares of damage at most.
	mold     map[*core.Unit]*moldy
	molds    *core.Spell
	blooming *core.Spell
}

// moldy is Fungic on a target: what its shares still deal, over the ticks left.
type moldy struct {
	shares [2]float64
	left   int
	next   *core.PendingAction
}

const (
	// sporeMushroom is how often Spore grows a Mushroom.
	sporeMushroom = 10 * time.Second
	// fungicShare is the share of a hit that Fungic deals again, over fungicTicks seconds.
	fungicShare = 0.20
	fungicTicks = 3
	// Intoxicating Venoms' extra enemy with Adrenal Venom, and what it adds to Spore with Blight Venom.
	sporeLonger = 4 * time.Second
)

func (p *Venomancer) registerRot() {
	p.spored, p.mold = map[*core.Unit]int{}, map[*core.Unit]*moldy{}
	p.OnReset(func() { clear(p.spored); clear(p.mold); p.replenishing = false })
	if p.Has(growth) {
		p.growths = p.Debuffs(grown, nil)
	}
	if p.Has(lethargy) {
		p.lethargies = p.Debuffs(lethargic, nil)
	}
	if p.Has(necessary) {
		p.prepares = p.Debuffs(prepared, func(_ *core.Unit, aura *core.Aura) {
			hit := stats.Stats{stats.SpellHit: p.Value(prepared, 0) * core.SpellHitRatingPerHitChance}
			aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { p.G.AddStatsDynamic(sim, hit) })
			aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.G.AddStatsDynamic(sim, hit.Invert()) })
		})
	}
	if p.Has(rottingAway) {
		p.again = p.Copy(rottingCopy)
	}
	if p.Has(rotLich) {
		p.riddled, p.replenished = p.Buff(rotted), p.Buff(replenishment)
	}
	if p.Has(cycle) {
		p.cycling = p.Buff(cycling)
	}
	if p.Has(snakes) {
		p.coiled = p.Buff(snaked)
	}
	if p.Has(fungic) {
		p.molds = p.Copy(fungicBurn)
	}
	if p.Has(coils) {
		p.webs = p.NewPeriodic(p.Ability(coil))
		p.webs.Effect = 1
		p.webs.Triggered()
		p.webs.OnEnd = func(sim *core.Simulation, target *core.Unit) {
			if sim.CurrentTime < sim.Duration && p.spores != nil && p.spores.Up(target) {
				p.sprout(sim, target, p.lesser)
			}
		}
	}
}

// rotDamage is what Rot's talents and the target's debuffs add to a spell's damage.
func (p *Venomancer) rotDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if ticks && p.growths != nil {
		mult *= 1 + p.Value(grown, 0)/100*classkit.Stacks(p.growths.Get(target))
	}
	if p.Has(saturation) {
		// The data has it for the damage over time of some, whatever the target's health.
		given, more := ticks && p.Masks(saturation, 0, a), 1+p.Value(saturation, 0)/100
		above := classkit.Above(sim, saturated) && p.poisons(a)
		switch {
		case above && !given:
			mult *= more
		case given && !above:
			mult /= more
		}
	}
	if a.SchoolMask&classkit.Nature != 0 && classkit.On(p.lethargies, target) {
		mult *= 1 + p.Value(lethargic, 2)/100
	}
	switch {
	case p.is(a, mycosis) && p.growths != nil:
		each := p.Value(grown, 1)
		if p.Has(captivation) && !p.Masks(captivation, 0, p.Ability(grown)) {
			each += p.Value(captivation, 0)
		}
		mult *= 1 + each/100*classkit.Stacks(p.growths.Get(target))
	case p.is(a, fang):
		if id := p.Rank(embrace2, embrace1); id != 0 {
			// The server has it for the damage, and the data for the healing.
			mult *= 1 + p.Value(id, 0)/100
		}
		mult *= 1 + p.Value(snaked, 0)/100*classkit.Stacks(p.coiled)
	}
	return mult
}

// saturated is the share of its health above which Venom Saturation counts.
const saturated = 0.50

// registerBolt is Venom Bolt.
func (p *Venomancer) registerBolt(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: p.molding})
}

// registerFang is Serpent's Fang, which the talents have grow a Mushroom.
func (p *Venomancer) registerFang(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: p.molding})
}

// molding is Fungic, from Venom Bolt and Serpent's Fang on a target with Lethargy.
func (p *Venomancer) molding(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 || p.molds == nil || !classkit.On(p.lethargies, hit.Target) {
		return
	}
	m := p.mold[hit.Target]
	if m == nil {
		m = &moldy{}
		p.mold[hit.Target] = m
	}
	if m.left == 0 {
		m.shares = [2]float64{}
	}
	// A third share takes the first one's place.
	last := m.shares[1]
	if last == 0 {
		last = m.shares[0]
	}
	m.shares = [2]float64{last, hit.Dealt * fungicShare}
	m.left = fungicTicks
	if m.next != nil {
		m.next.Cancel(sim)
	}
	p.mildew(sim, hit.Target, m)
}

// mildew has Fungic tick a second from now.
func (p *Venomancer) mildew(sim *core.Simulation, target *core.Unit, m *moldy) {
	m.next = classkit.After(sim, time.Second, func(sim *core.Simulation) {
		dealt := 0.0
		for i, share := range m.shares {
			each := share / float64(m.left)
			m.shares[i] -= each
			dealt += each
		}
		m.left--
		classkit.CopyHit(sim, p.molds, target, dealt)
		if m.left > 0 {
			p.mildew(sim, target, m)
		}
	})
}

// registerWilt is Wilt.
func (p *Venomancer) registerWilt(a *coac.Ability) *core.Spell {
	p.wilts = p.NewPeriodic(a)
	p.wilts.Crits, p.wilts.Pace = p.Has(cycle), p.weaving
	return p.Afflict(p.wilts, classkit.Strike{})
}

// registerSpore is Spore, which every so often grows a Mushroom below its target.
func (p *Venomancer) registerSpore(a *coac.Ability) *core.Spell {
	p.spores = p.NewPeriodic(a)
	p.spores.Crits, p.spores.Pace = p.Has(cycle), p.weaving
	return p.Afflict(p.spores, classkit.Strike{Base: p.Rolled(a, 1), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.sown(sim, hit.Target)
		}
	}})
}

// sown has the Spore on the target grow a Mushroom every so often while it lasts, until another one takes its place.
func (p *Venomancer) sown(sim *core.Simulation, target *core.Unit) {
	p.spored[target]++
	mine := p.spored[target]
	var grow func(*core.Simulation)
	grow = func(sim *core.Simulation) {
		if p.spored[target] != mine || !p.spores.Up(target) {
			return
		}
		p.sprout(sim, target, p.bursts)
		classkit.After(sim, sporeMushroom, grow)
	}
	classkit.After(sim, sporeMushroom, grow)
}

// registerMycosis is Mycosis, with what Intoxicating Venoms makes of the Venoms the character has.
func (p *Venomancer) registerMycosis(a *coac.Ability) *core.Spell {
	reach := 1
	if p.Has(intoxicating) && p.active(adrenal) {
		reach++
	}
	spell := p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return reach }, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed && p.Has(intoxicating) && p.active(blight) && p.spores != nil && p.spores.Up(hit.Target) {
			p.spores.Extend(sim, hit.Target, sporeLonger)
		}
		if hit.Dealt > 0 && p.enragedFungi != nil {
			p.enragedFungi.Activate(sim)
		}
	}})
	return spell
}

// active says whether the character has the Venom active.
func (p *Venomancer) active(id int) bool {
	for _, v := range p.venoms {
		if v.id == id {
			return true
		}
	}
	return false
}

// registerDecay is Decay: Wilt, Spore and a Mushroom on five enemies, or ten.
func (p *Venomancer) registerDecay(a *coac.Ability) *core.Spell {
	reach := a.MaxAffectedTargets
	if p.Has(prophetic) {
		reach += int(p.Value(prophetic, 1))
	}
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for _, enemy := range p.Enemies(target, reach) {
			if p.wilts != nil {
				p.wilts.Apply(sim, enemy)
			}
			if p.spores != nil {
				p.spores.Apply(sim, enemy)
				p.sown(sim, enemy)
			}
			// A Mushroom under every enemy struck.
			p.sprout(sim, enemy, p.bursts)
		}
	})
}

// registerRing is Serpent Lord's Ring: mana, and Mycosis without cost or cooldown.
func (p *Venomancer) registerRing(a *coac.Ability) *core.Spell {
	p.ringed = p.Buff(ring)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.ringed.Activate(sim)
		p.restore(sim, p.Value(ring, 2))
		if spell := p.Casts[mycosis]; spell != nil {
			classkit.Ready(sim, spell)
		}
	})
}

// registerSepsis is Sepsis Bloom: it takes the character's poisons off the target, and deals what they had left.
func (p *Venomancer) registerSepsis(a *coac.Ability) *core.Spell {
	p.blooming = p.Copy(sepsisBurst)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		stored := 0.0
		for _, poison := range []*classkit.Periodic{p.wilts, p.spores, p.blights} {
			if poison != nil && poison.Up(target) {
				stored += poison.Remaining(sim, target)
				poison.End(sim, target)
			}
		}
		classkit.After(sim, classkit.Length(a), func(sim *core.Simulation) { classkit.CopyHit(sim, p.blooming, target, stored) })
	})
}

const (
	// Replenishment gives replenishShare percent of the character's mana every replenishEvery.
	replenishEvery = 5 * time.Second
	replenishShare = 5
)

// replenish is Replenishment, which a new one has last its whole time again. A refresh keeps the
// pending tick, and so does one that comes back before that tick: its ticks go on, never twice.
func (p *Venomancer) replenish(sim *core.Simulation) {
	p.replenished.Activate(sim)
	if p.replenishing {
		return
	}
	p.replenishing = true
	var tick func(*core.Simulation)
	tick = func(sim *core.Simulation) {
		if !p.replenished.IsActive() && p.replenished.ExpiresAt() < sim.CurrentTime {
			p.replenishing = false
			return
		}
		p.restore(sim, replenishShare)
		if p.replenished.IsActive() {
			classkit.After(sim, replenishEvery, tick)
		} else {
			p.replenishing = false
		}
	}
	classkit.After(sim, replenishEvery, tick)
}

// rotted is what Rot's talents bring for a cast, and the buffs it used up.
func (p *Venomancer) rotted(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.cycling != nil && p.Rolls(sim, cycle) {
		p.cycling.Activate(sim)
	}
	switch {
	case p.is(a, fang):
		p.UseUp(sim, p.riddled)
		classkit.Stack(sim, p.coiled)
		if p.Has(blightfang) {
			p.sprout(sim, target, p.lesser)
		}
	case p.is(a, mycosis) && classkit.Up(p.ringed):
		classkit.Ready(sim, p.Casts[mycosis])
	}
}

// festered is what damage over time brings.
func (p *Venomancer) festered(sim *core.Simulation, e damageEvent) {
	if p.Has(weaverTalent) && p.Rolls(sim, weaverForm) {
		p.G.AddMana(sim, p.G.BaseMana*weaverShare, p.mana)
	}
	if p.is(e.a, wilt) && p.again != nil && p.Rolls(sim, rottingAway) {
		classkit.CopyHit(sim, p.again, e.target, e.dealt)
	}
	if p.Has(infestation) && p.Rolls(sim, infestation) {
		for _, id := range []int{fang, assailant} {
			if spell := p.Casts[id]; spell != nil {
				p.sooner(sim, id, scaled(classkit.CooldownLeft(sim, spell), p.Value(infested, 0)/100))
			}
		}
	}
	if p.webs != nil && !p.is(e.a, coil) && p.Rolls(sim, coils) {
		p.webs.Apply(sim, e.target)
	}
}

// weaverShare is the share of its base mana that Weaver Form gives back.
const weaverShare = 0.05

// decayed is what any damage brings with Rot's talents.
func (p *Venomancer) decayed(sim *core.Simulation, e damageEvent) {
	if p.riddled != nil && !e.periodic && !p.is(e.a, mushroom) && p.Rolls(sim, rotLich) {
		if spell := p.Casts[fang]; spell != nil {
			classkit.Ready(sim, spell)
		}
		p.Give(sim, p.riddled)
		p.replenish(sim)
	}
	if p.is(e.a, wilt) {
		if p.prepares != nil {
			p.prepares.Get(e.target).Activate(sim)
		}
		if p.lethargies != nil {
			p.lethargies.Get(e.target).Activate(sim)
		}
	}
	if p.is(e.a, miasma) && p.lethargies != nil {
		p.lethargies.Get(e.target).Activate(sim)
	}
	if p.is(e.a, spore) && p.Has(fromDeath) {
		p.sooner(sim, decay, time.Second)
	}
	if e.crit && p.Has(trauma) && p.wilts != nil && p.wilts.Up(e.target) {
		p.wilts.Extend(sim, e.target, traumaTime)
	}
	if p.growths != nil && e.school()&(classkit.Nature|classkit.Shadow) != 0 && p.Rolls(sim, growth) {
		classkit.Stack(sim, p.growths.Get(e.target))
	}
}

// traumaTime is how much longer Septic Trauma has Wilt last.
const traumaTime = 2 * time.Second
