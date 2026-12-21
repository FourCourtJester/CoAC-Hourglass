package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// guardians are the Spectral Scythes, the Spectral Wardens and the character's double (reaper_spectral_guardian_stats).
type guardians struct {
	slashes, sweeps, wards, spirits *core.Spell
	sings, kills, swings            *core.Spell
	// scythes is how many Spectral Scythes there are.
	scythes int
}

const (
	// guardianScale is what the server makes of a creature's damage for these, which each swing rolls up to half as much
	// again of, and guardianSwing how often they swing.
	guardianScale = 1.3
	guardianSwing = 2 * time.Second
	// sweepEvery is how long a Spectral Scythe takes for a Scythe Sweep, which strikes two enemies.
	sweepEvery   = 1300 * time.Millisecond
	sweepEnemies = 2
	// cullingTime is how long a scythe of Spirit Culling stays.
	cullingTime = 10 * time.Second
	// doubleAP is the share of its own attack power in the Murder of the character's double.
	doubleAP = 0.18
	// sweepAP and spiritAP are the shares of the character's attack power in Scythe Sweep and Spectral Sweep.
	sweepAP  = 0.08
	spiritAP = 0.085
	// dualMiss is what more a creature with two weapons misses with its swings, and offHandShare what its off hand deals.
	dualMiss     = 0.19
	offHandShare = 0.5
)

func (p *Reaper) registerGuardians() {
	p.OnReset(func() { p.scythes = 0 })
	p.slashes = p.Creature(scythe, 1, core.SpellSchoolPhysical)
	p.sweeps = p.Creature(scytheSweep, 1, core.SpellSchoolPhysical)
	p.spirits = p.Creature(spiritSweep, 1, core.SpellSchoolShadow)
	p.wards = p.Creature(warden, 1, core.SpellSchoolPhysical)
	p.sings = p.Creature(doubleDirge, 1, core.SpellSchoolShadow)
	p.kills = p.Creature(doubleMurder, 1, core.SpellSchoolShadow)
	p.swings = p.Creature(doubleCall, 1, core.SpellSchoolPhysical)
}

// owned is the chance to hit the guardians take from the character: its melee hit, and its spell hit with what Reaper
// Passive gives Shadow (reaper_spectral_guardian_stats). Its expertise and its crit they don't take.
func (p *Reaper) owned() (melee, spell classkit.Handled) {
	melee.Hit = p.Stat(stats.MeleeHit) / core.MeleeHitRatingPerHitChance / 100
	spell.Hit = p.Stat(stats.SpellHit)/core.SpellHitRatingPerHitChance/100 + p.Value(passive, 0)/100
	return melee, spell
}

// swing is what a guardian's swing deals.
func swing(sim *core.Simulation) float64 {
	return classkit.CreatureDamage*guardianScale*(1+0.5*sim.RandomFloat("Guardian's swing")) + classkit.CreatureAttackPower/14*guardianSwing.Seconds()
}

// conjure has so many Spectral Scythes fight the target for so long.
func (p *Reaper) conjure(sim *core.Simulation, target *core.Unit, n int, long time.Duration) {
	p.scythes += n
	classkit.After(sim, long, func(sim *core.Simulation) { p.scythes -= n })
	sweep := p.Ability(scytheSweep)
	melee, spell := p.owned()
	// Scythe Sweep is magic, for all that it's Physical, and never crits.
	spell.Crit = -1
	for i := 0; i < n; i++ {
		classkit.Every(sim, guardianSwing, int(long/guardianSwing), false, func(sim *core.Simulation) {
			if landed, _ := melee.Strike(sim, p.slashes, target, swing(sim)); landed {
				p.lost(sim)
			}
		})
		classkit.Every(sim, sweepEvery, int(long/sweepEvery), false, func(sim *core.Simulation) {
			for _, enemy := range p.Enemies(target, sweepEnemies) {
				if landed, _ := spell.Bolt(sim, p.sweeps, enemy, sweep.Roll(sim, 0)+sweepAP*p.AP()); landed {
					p.lost(sim)
				}
			}
		})
	}
}

// spirited is Spectral Sweep: each Spectral Scythe's, at the enemy Soul Strike hits. It never crits
// (SendAscensionReaperScythesToSoulStrikeTarget).
func (p *Reaper) spirited(sim *core.Simulation, hit classkit.Blow) {
	if !hit.Landed || p.scythes == 0 {
		return
	}
	melee, _ := p.owned()
	melee.Crit = -1
	base := p.Value(spiritSweep, 0) + spiritAP*p.AP()
	for i := 0; i < p.scythes; i++ {
		if landed, _ := melee.Strike(sim, p.spirits, hit.Target, base); landed {
			p.lost(sim)
		}
	}
}

// lost is Warden of the Lost, from the guardians' hits.
func (p *Reaper) lost(sim *core.Simulation) {
	if p.Has(wardenOfLost) {
		p.sooner(sim, warden, lostCut)
	}
}

// lostCut is what Warden of the Lost takes off Spectral Warden's cooldown.
const lostCut = 500 * time.Millisecond

// registerScythe is Spectral Scythe: one for each Reaped Soul it takes.
func (p *Reaper) registerScythe(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.conjure(sim, target, p.had, classkit.Length(a))
	})
}

// registerWarden is Spectral Warden: one, or three for less long with Spirit Army.
func (p *Reaper) registerWarden(a *coac.Ability) *core.Spell {
	n := int(a.Value(0))
	long := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		melee, _ := p.owned()
		for i := 0; i < n; i++ {
			classkit.Every(sim, guardianSwing, int(long/guardianSwing), false, func(sim *core.Simulation) {
				if landed, _ := melee.Strike(sim, p.wards, target, swing(sim)); landed {
					p.lost(sim)
				}
			})
		}
	})
}

// double is the character's double, Spectral Reaper: it takes the character's attack power, its weapons, its chance to hit
// and its Shadow spell crit, swings both weapons, and casts Dirge and Murder in turn until it's gone
// (reaper_spectral_guardian_stats, npc_ascension_reaper_spectral_reaper).
func (p *Reaper) double(sim *core.Simulation, target *core.Unit) {
	long := p.Duration(doubleCall)
	melee, spell := p.owned()
	spell.Crit = p.Stat(stats.SpellCrit)/(core.CritRatingPerCritChance*100) - 0.05
	power := max(classkit.CreatureAttackPower, p.AP())
	kill := p.Spells.Spell(lastMurder)
	low, high := kill.Effects()[0].Range()

	// Dirge as the character knows it strikes with each hand; Spectral Dirge's two strikes are the main hand's, and
	// deal what Dirge's strike's own data does (spell_ascension_reaper_dirge_weapons).
	pct, both := [2]float64{p.Value(dirgeHit, 0), p.Value(dirgeHit, 0)}, false
	if p.Has(dirge) {
		pct, both = [2]float64{p.Value(dirge, 0), p.Value(dirge, 1)}, true
	}
	if p.dagger() {
		pct[0], pct[1] = pct[0]*daggerMore, pct[1]*daggerMore
	}
	hand := func(sim *core.Simulation, off bool) float64 {
		if off {
			return p.OffHand(sim, p.sings, false)
		}
		if roll := p.MainHand(sim, p.sings, false); roll > 0 {
			return roll
		}
		return swing(sim)
	}
	dual := p.G.HasOHWeapon()
	n := 0
	classkit.Every(sim, doubleEvery, int(long/doubleEvery), true, func(sim *core.Simulation) {
		if n++; n%2 == 1 {
			for i := 0; i < 2; i++ {
				off := both && i == 1
				if off && !dual {
					continue
				}
				melee.Strike(sim, p.sings, target, hand(sim, off)*pct[i]/100)
			}
			return
		}
		dealt := float64(low) + float64(high-low)*sim.RandomFloat("Murder") + doubleAP*power
		spell.Bolt(sim, p.kills, target, dealt)
	})

	// Its own swings, which miss more with two weapons, and of which the off hand's deal half.
	white := melee
	if dual {
		white.Hit -= dualMiss
	}
	speed := func(off bool) time.Duration {
		weapon := p.G.AutoAttacks.MH()
		if off {
			weapon = p.G.AutoAttacks.OH()
		}
		if weapon.SwingSpeed <= 0 {
			return guardianSwing
		}
		return max(500*time.Millisecond, time.Duration(weapon.SwingSpeed*float64(time.Second)))
	}
	every := speed(false)
	classkit.Every(sim, every, int(long/every), true, func(sim *core.Simulation) {
		white.Strike(sim, p.swings, target, hand(sim, false))
	})
	if dual {
		every := speed(true)
		classkit.Every(sim, every, int(long/every), true, func(sim *core.Simulation) {
			white.Strike(sim, p.swings, target, hand(sim, true)*offHandShare)
		})
	}
}

// lastMurder is Murder's rank at level 60, which the double casts as the character knows it.
const lastMurder = 504622
