package felsworn

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Slayer: strikes with both weapons, and Dancing Blades from their crits.
type slayer struct {
	champions *core.Aura
	fallen    *core.Aura
	instinct  *core.Aura
	oblivion  *core.Aura
	rushed    *core.Aura
	hoofed    *core.Aura

	armor   core.AuraArray
	scarred core.AuraArray
	whirled core.AuraArray

	dance    *core.Spell
	caked    *core.Spell
	machined *classkit.Rolling
	whirl    *core.Spell
	flames   *core.Spell
	// armed is whether the Azzinoth's Assault being cast can still bring A Thousand Cuts.
	armed   bool
	charges *classkit.Charges
	// main and off are Twin Slice's strikes with neither's extra damage, for Fury of the Illidari.
	main, off *core.Spell
}

func (p *Felsworn) registerSlayer() {
	if p.Has(dancingBlades) {
		a := p.Ability(dancingHit)
		p.dance = p.Free(classkit.Strike{A: a, Base: p.off1(a, nil), Targets: func() int { return a.MaxAffectedTargets },
			Each: func(sim *core.Simulation, hit classkit.Blow) {
				if spin := p.Casts[furyUnleashed]; hit.Dealt > 0 && spin != nil && p.Has(perpetualFury) {
					classkit.Sooner(sim, spin, p.Cut(perpetualCut, 0))
				}
			}})
	}
	if p.Has(netherChampion) {
		p.champions = p.Buff(champion)
	}
	if p.Has(legionfall) {
		p.fallen = p.Buff(legionfallen)
	}
	if p.Has(felInstincts) {
		p.instinct = p.Hasted(p.Buff(instinctive), classkit.SpeedMelee, p.Value(instinctive, 0))
	}
	if p.Has(oblivionTalent) {
		p.oblivion = p.Raised(p.Buff(oblivious), classkit.AllSchools, p.Value(oblivious, 0))
	}
	if p.Has(pitLordsRage) {
		p.rushed = p.Raised(p.BuffNamed("Pit Lord's Rage (Chaos Rush)", ragingRush), classkit.Physical, p.Value(ragingRush, 0))
		p.hoofed = p.Gives(p.BuffNamed("Pit Lord's Rage (Felhoof Charge)", ragingHoof), classkit.CritChance(p.Value(ragingHoof, 0)))
	}
	if p.Has(felBlades) {
		p.armor = p.ArmorCut(bladed, p.Value(bladed, 0))
	}
	if p.Has(scars) {
		p.scarred = p.weakened(scarredMark)
	}
	if p.Has(felcaked) {
		p.caked = p.Copy(felcakedHit)
	}
	if p.Has(machinations) {
		p.machined = p.NewRolling(machinedBleed, machinedShare)
	}
	if p.Has(youCheat) {
		p.cheats()
	}
	if p.Has(whirling) {
		h := p.Ability(whirlingHit)
		p.whirled = p.Debuffs(whirlingHit, nil)
		p.whirl = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets },
			Each: func(sim *core.Simulation, hit classkit.Blow) {
				if hit.Landed {
					p.whirled.Get(hit.Target).Activate(sim)
				}
			}})
	}
}

// machinedShare is what Demonic Machinations bleeds of a crit of Sargeron Smite, in all.
const machinedShare = 0.50

// weakened is a debuff that raises attack power against the target by a share of the character's Agility, and what
// the spell's data has besides.
func (p *Felsworn) weakened(id int) core.AuraArray {
	flat := p.Value(id, 0)
	if id == scarredMark {
		flat = 0
	}
	var up int
	return p.Debuffs(id, func(_ *core.Unit, aura *core.Aura) {
		given := 0.0
		// The attack power is against that target. The sim gives it to the character while any has the debuff.
		aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			if up++; up == 1 {
				given = float64(int(flat + p.Stat(stats.Agility)*scarAgility))
				p.G.AddStatDynamic(sim, stats.AttackPower, given)
			}
		})
		aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			if up--; up == 0 {
				p.G.AddStatDynamic(sim, stats.AttackPower, -given)
			}
		})
	})
}

// scarAgility is the share of Agility in the attack power of Scars of Suffering and Doomscarring.
const scarAgility = 0.15

// cheats is You Cheat, Gul'dan!: crits hurt a healthy target more.
func (p *Felsworn) cheats() {
	high := true
	p.Harder(classkit.AllSchools, p.Value(youCheat, 1), func() bool { return high })
	p.OnReset(func() { high = true })
	p.G.RegisterResetEffect(func(sim *core.Simulation) {
		classkit.WhenBelow(sim, healthy, func(*core.Simulation) {
			high = false
			p.Sharpen()
		})
	})
}

// main1 is a strike of the main hand, and off1 one of the off hand, with what else it deals; nil for nothing.

func (p *Felsworn) main1(a *coac.Ability, pct, flat func() float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	normalized := classkit.Normalized(a)
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return strike(p.MainHand(sim, spell, normalized), pct, flat)
	}
}

func (p *Felsworn) off1(a *coac.Ability, flat func() float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return p.offPct(a, nil, flat)
}

// offPct is a strike of the off hand for a percent of its weapon's damage. What a Physical strike adds is cut as the
// off hand's damage is.
func (p *Felsworn) offPct(a *coac.Ability, pct, flat func() float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	normalized := classkit.Normalized(a)
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return strike(p.OffHand(sim, spell, normalized), pct, flat) * p.offHand
	}
}

func strike(roll float64, pct, flat func() float64) float64 {
	if pct != nil {
		roll *= pct() / 100
	}
	if flat != nil {
		roll += flat()
	}
	return roll
}

// both registers the button's cast as a strike with each hand: what each hit brings is each's, and done's once both
// are. Each hand lands or misses by itself.
func (p *Felsworn) both(button *coac.Ability, main, off *core.Spell, done func(sim *core.Simulation, target *core.Unit)) *core.Spell {
	config := p.Utility(button)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		p.begin(button)
		main.Cast(sim, target)
		if p.G.HasOHWeapon() {
			off.Cast(sim, target)
		}
		done(sim, target)
		p.AfterCast(sim, target, button)
	}
	return p.Register(config, classkit.Strike{A: button})
}

// agility is the share of Agility that a hand of Twin Slice has (agile). The server adds it to the strike with the
// main hand twice: to what the spell gives it, and to the strike itself.
func (p *Felsworn) agility(times float64) float64 {
	return p.agile(func(*core.Simulation, *core.Spell, *core.Unit) float64 { return 0 }, felbladeTwin, times)(nil, nil, nil)
}

// registerTwin is Twin Slice, worth a Felfury, and sometimes two.
func (p *Felsworn) registerTwin(a *coac.Ability) *core.Spell {
	mainHit, offHit := p.Ability(twinMain), p.Ability(twinOff)
	main := p.Free(classkit.Strike{A: mainHit, Base: p.main1(mainHit, nil, func() float64 { return a.Value(0) + p.agility(2) })})
	off := p.Free(classkit.Strike{A: offHit, Base: p.off1(offHit, func() float64 { return a.Value(1) + p.agility(1) })})
	p.main = p.Free(classkit.Strike{A: mainHit, Base: p.main1(mainHit, nil, func() float64 { return 1 + p.agility(1) })})
	p.off = p.Free(classkit.Strike{A: offHit, Base: p.off1(offHit, func() float64 { return 1 + p.agility(1) })})
	return p.both(a, main, off, func(sim *core.Simulation, _ *core.Unit) {
		p.gain(sim, 1)
		if p.Has(vengeance) && sim.Proc(vengeanceChance, "Vengeance") {
			p.gain(sim, 1)
		}
	})
}

// vengeanceChance is how often Twin Slice is worth one Felfury more with Vengeance. The resource's rules have
// Felrend's.
const vengeanceChance = 0.60

// registerAssault is Azzinoth's Assault.
func (p *Felsworn) registerAssault(a *coac.Ability) *core.Spell {
	mainHit, offHit := p.Ability(assaultMain), p.Ability(assaultOff)
	power := func() float64 { return p.AP() * p.Coefficients[classkit.Effect{Spell: assaultMain}].AP }
	main := p.Free(classkit.Strike{A: mainHit, Base: p.main1(mainHit, nil, func() float64 { return a.Value(0) + power() })})
	off := p.Free(classkit.Strike{A: offHit, Base: p.off1(offHit, func() float64 { return a.Value(1) + power() })})
	p.extraCut = p.Free(classkit.Strike{A: mainHit, Base: p.main1(mainHit, nil, func() float64 { return 1 + power() })})
	button := p.both(a, main, off, func(sim *core.Simulation, _ *core.Unit) {
		if p.inner() {
			p.extend(sim, assaultExtends)
		}
		if p.instinct != nil {
			p.instinct.Activate(sim)
		}
	})
	apply := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.armed = true
		apply(sim, target, spell)
	}
	return button
}

// assaultExtends is what Azzinoth's Assault adds to Inner Demon.
const assaultExtends = 3 * time.Second

// registerAnnihilan is Annihilan Strike, worth two Felfury.
func (p *Felsworn) registerAnnihilan(a *coac.Ability) *core.Spell {
	mainHit, offHit := p.Ability(annihilanMain), p.Ability(annihilanOff)
	main := p.Free(classkit.Strike{A: mainHit, Base: p.main1(mainHit, func() float64 { return a.Value(0) }, nil)})
	off := p.Free(classkit.Strike{A: offHit, Base: p.offPct(offHit, func() float64 { return a.Value(1) }, nil)})
	return p.both(a, main, off, func(sim *core.Simulation, _ *core.Unit) { p.gain(sim, annihilanFury) })
}

const annihilanFury = 2

// registerImmolation is Immolation Aura, for health rather than Energy: a pulse every 3 sec for a minute.
func (p *Felsworn) registerImmolation(a *coac.Ability) *core.Spell {
	h := p.Ability(immolationHit)
	p.flames = p.Free(classkit.Strike{A: h, Base: p.Rolled(a, 0), Targets: func() int { return h.MaxAffectedTargets }})
	aura := p.Buff(a.ID)
	every := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(0).Amplitude))) * time.Millisecond
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !aura.IsActive() }, func(sim *core.Simulation, target *core.Unit) {
		aura.Activate(sim)
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) { p.flames.Cast(sim, target) })
	})
}

// registerFelhoof is Felhoof Charge, which can be cast in melee.
func (p *Felsworn) registerFelhoof(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1), Before: p.begins(a), Done: func(sim *core.Simulation, _ *core.Unit) {
		if p.hoofed != nil {
			p.hoofed.Activate(sim)
		}
	}})
}

// registerUnleashed is Fury Unleashed: both weapons on every enemy near, every second for five.
func (p *Felsworn) registerUnleashed(a *coac.Ability) *core.Spell {
	mainHit, offHit := p.Ability(unleashedMain), p.Ability(unleashedOff)
	pct := func() float64 { return unleashedPct }
	main := p.Free(classkit.Strike{A: mainHit, Base: p.main1(mainHit, pct, func() float64 { return mainHit.Value(1) }),
		Targets: func() int { return mainHit.MaxAffectedTargets }})
	off := p.Free(classkit.Strike{A: offHit, Base: p.offPct(offHit, pct, func() float64 { return offHit.Value(1) }),
		Targets: func() int { return offHit.MaxAffectedTargets }})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		spins := int(classkit.Length(a) / time.Second)
		classkit.Every(sim, time.Second, spins, false, func(sim *core.Simulation) {
			main.Cast(sim, target)
			if p.G.HasOHWeapon() {
				off.Cast(sim, target)
			}
		})
		if p.whirl != nil {
			classkit.After(sim, classkit.Length(a), func(sim *core.Simulation) { p.whirl.Cast(sim, target) })
		}
	})
}

// unleashedPct is the percent of each weapon's damage a spin deals (Fury Unleashed 806095, which the server takes it
// from).
const unleashedPct = 200

// registerIllidari is Fury of the Illidari, while Inner Demon is up: six strikes with both weapons, from enemy to
// enemy, each worth a Felfury.
func (p *Felsworn) registerIllidari(a *coac.Ability) *core.Spell {
	p.charges = p.NewCharges(illidariCharges, illidariRecharge)
	spell := p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.charges.Left() > 0 }, func(sim *core.Simulation, target *core.Unit) {
		p.begin(a)
		p.charges.Use(sim)
		enemies, n := p.Enemies(target, 0), 0
		classkit.Every(sim, 500*time.Millisecond, illidariStrikes, false, func(sim *core.Simulation) {
			enemy := enemies[n%len(enemies)]
			n++
			p.main.Cast(sim, enemy)
			if p.G.HasOHWeapon() {
				p.off.Cast(sim, enemy)
			}
			p.gain(sim, 1)
		})
	})
	spell.CD, p.charges.Spell = p.charges.Cooldown(p.Kit), spell
	return spell
}

const (
	illidariCharges  = 2
	illidariRecharge = 90 * time.Second
	illidariStrikes  = 6
)
