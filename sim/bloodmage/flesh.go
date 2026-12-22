package bloodmage

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// flesh is Fleshweaver, a healer, for the damage it deals: Pooled Vitality, its bleeds and Infuse.
type flesh struct {
	// pools is Pooled Vitality, and emptying whether the cast being made takes it all.
	pools    *core.Aura
	emptying bool
	kisses   *classkit.Periodic
	kissing  *core.Spell
	tides    *classkit.Periodic
	// sovereigns is Sovereignty, for the next Bloodbolt.
	sovereigns *core.Aura
	essences   *classkit.Rolling
	// powers is the attack and spell power of a Heartbreak that took all the Pooled Vitality, and viscerals
	// what Visceral Power adds for the character that cast it.
	powers, viscerals *core.Aura
	// infusions are what Infuse has gathered on each target, and unleashed what it ends with.
	infusions map[*core.Unit]float64
	unleashed *core.Spell
}

const (
	mostPooled = 10
	// tasted is how much Pooled Vitality Acquired Taste adds.
	tasted = 2
	// infuseShare is the share of the damage that Infuse gathers.
	infuseShare = 0.10
	// kissShare is the share of a tick that Vampyr's Kiss deals again.
	kissShare = 0.25
	// gorgeEvery is how often Gorge fills Pooled Vitality, and gorgeTimes how many times after the first.
	gorgeEvery = 5 * time.Second
	gorgeTimes = 3
)

func (p *Bloodmage) registerFlesh() {
	p.infusions = map[*core.Unit]float64{}
	p.OnReset(func() { clear(p.infusions); p.emptying = false })
	if p.Has(pooledTalent) {
		// It's the class's resource, whose aura a rotation's conditions read.
		p.pools = p.Raised(p.G.Resource.Aura, classkit.AllSchools, p.Value(pooled, 1))
		if orbs := p.Value(pooled, 2); orbs > 0 {
			p.Grows(p.pools, stats.Spirit, orbs)
		}
	}
	if p.Has(kiss) {
		p.kisses, p.kissing = p.NewPeriodic(p.Ability(p.known(kiss))), p.Copy(kissed)
	}
	if p.Has(tide) {
		p.tides = p.NewPeriodic(p.Ability(p.known(tide)))
	}
	if p.Has(sovereignty) {
		p.sovereigns = p.Buff(sovereign)
	}
	if p.Has(heartbreak) {
		// The buff has no value of its own: the rank cast gives it.
		power := func(id, i int) stats.Stats {
			v := p.Value(id, i)
			return stats.Stats{stats.AttackPower: v, stats.RangedAttackPower: v, stats.SpellPower: v}
		}
		p.powers = p.Gives(p.Buff(heartbroken), power(p.known(heartbreak), 1))
		p.viscerals = p.Gives(p.Buff(visceral), power(visceral, 0))
	}
	if p.Has(essenceTalent) {
		// Each tick deals the share of the hit, and a new one starts again (aura_ascension_bloodmage_sanguine_essence,
		// ADR 0043: 212 a tick off an 848).
		p.essences = p.NewRolling(essenceBleed, p.Value(essence, 0)/100)
		p.essences.PerTick, p.essences.Resolved = true, true
		bleed := p.Ability(essenceBleed)
		p.essences.OnDealt = func(sim *core.Simulation, target *core.Unit, dealt float64) {
			p.shadowTicked(sim, bleed, target, dealt, false)
		}
	}
	p.unleashed = p.Copy(infused)
}

// pool is so much more Pooled Vitality, with its Rage.
func (p *Bloodmage) pool(sim *core.Simulation, n int) {
	if p.pools == nil {
		return
	}
	p.pools.Activate(sim)
	p.pools.SetStacks(sim, int32(min(mostPooled, int(classkit.Stacks(p.pools))+n)))
	p.enrage(sim, p.Value(pooled, 0))
}

// brims says whether there's enough Pooled Vitality for a spell to take it all.
func (p *Bloodmage) brims() bool { return classkit.Stacks(p.pools) >= mostPooled }

// empties has a spell that costs Rage take all the Pooled Vitality, when it's full, and deal more for it.
func (p *Bloodmage) empties(sim *core.Simulation) {
	p.emptying = p.brims()
	if p.emptying {
		p.pools.Deactivate(sim)
	}
}

// registerKiss is Vampyr's Kiss, which deals a quarter of every tick on its target again.
func (p *Bloodmage) registerKiss(*coac.Ability) *core.Spell {
	return p.Afflict(p.kisses, classkit.Strike{Targets: one})
}

// registerInfuse is Infuse: for ten seconds it gathers a tenth of what the character deals, then deals that.
func (p *Bloodmage) registerInfuse(a *coac.Ability) *core.Spell {
	long := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.infusions[target] = 0
		classkit.After(sim, long, func(sim *core.Simulation) {
			stored := p.infusions[target]
			delete(p.infusions, target)
			classkit.CopyHit(sim, p.unleashed, target, stored)
		})
	})
}

// registerTide is Crimson Tide, on up to ten enemies, and Blood-Cursed Weapons' haste for the character.
func (p *Bloodmage) registerTide(a *coac.Ability) *core.Spell {
	spell := p.Afflict(p.tides, classkit.Strike{Targets: func() int { return a.MaxAffectedTargets }})
	if !p.Has(cursedWeapons) {
		return spell
	}
	hastes := p.Hasted(p.Buff(weaponsCursed), classkit.SpeedAll, p.Value(weaponsCursed, 0))
	plain := spell.ApplyEffects
	spell.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		plain(sim, target, spell)
		hastes.Activate(sim)
	}
	return spell
}

// registerThirst is Red Thirst, the raid's haste, for the character's own.
func (p *Bloodmage) registerThirst(a *coac.Ability) *core.Spell {
	hastes := p.Hasted(p.Buff(a.ID), classkit.SpeedAll, a.Value(0))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { hastes.Activate(sim) })
}

// registerGorge is Gorge, which fills Pooled Vitality every five seconds.
func (p *Bloodmage) registerGorge(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		fill := func(sim *core.Simulation) { p.pool(sim, mostPooled) }
		fill(sim)
		classkit.Every(sim, gorgeEvery, gorgeTimes, false, fill)
	})
}

// registerHeartbreak is Heartbreak. What it gives when it takes all the Pooled Vitality comes in beforeCast.
func (p *Bloodmage) registerHeartbreak(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one})
}

// woven is what Fleshweaver's talents bring for a cast, and the buffs it used up.
func (p *Bloodmage) woven(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	p.emptying = false
	switch {
	case p.is(a, kiss):
		if p.Has(blackHeart) {
			p.enrage(sim, mostRage*p.Value(blackRage, 0)/100)
		}
		if p.Has(acquired) {
			p.pool(sim, tasted)
		}
	case p.is(a, infuse) && p.Has(acquired):
		p.pool(sim, tasted)
	case p.is(a, bloodbolt) && classkit.Up(p.sovereigns):
		p.sovereigns.Deactivate(sim)
	}
}
