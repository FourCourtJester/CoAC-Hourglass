package tinker

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// devices are the Sentry Turret, the mechanical pet, the Clockwork Guardians and the bombs that go off by themselves
// (AscensionTinkerSummons.cpp). Their spells count the character's own stats, and their swings their own.
type devices struct {
	// spells are the devices' spells and swings, by what casts them.
	spells map[deviceSpell]*core.Spell
	// synced is Machine Synergy on the turret and the pet, and geared Gear Grind's on every device.
	synced, geared *core.Aura
	created        *core.Aura
	// upgraded is the Molten Grenade Turret, bombarding whether its next shot brings a Rocket Bombardment, and shocked
	// Turret Upgrade Z-15 on it.
	upgraded    *core.Aura
	bombarding  bool
	shocked     *core.Aura
	technicians *core.Aura
	embers      *classkit.Periodic
	// tuned is Junker on the pet, haywires Haywired State!, zapped what its zaps leave, and overclocks Overclocked
	// Machine.
	tuned, haywires, overclocks *core.Aura
	zapped                      core.AuraArray
}

// kind is a kind of device.
type kind int

const (
	turret kind = iota
	pet
	guardianBot
	// A bomb, a drone or a ball.
	bomb
)

type deviceSpell struct {
	id int
	by kind
}

const (
	// How often the turret shoots and the pet and the guardians swing. The turret's is an estimate.
	turretEvery = 2 * time.Second
	swingEvery  = 2 * time.Second
	// A device's swing: from 1.3 to 1.9 times the character's level, and its attack power, which is the character's
	// ranged attack power and spell power (Scale).
	swingLow, swingHigh = 1.3, 1.9
	// deviceCrit is the crit chance a device has of its own, which the character's takes the place of for some.
	deviceCrit = 5.0
	// guardians are how many Clockwork Guardians come at once, and guardianHaymaker the chance of their Hardwired
	// Haymaker.
	guardians = 2
	// technicianAt is how many stacks bring the turret's beam.
	technicianAt = 10
	smashEvery   = 5 * time.Second
	// The pets' own abilities come back after so long.
	rustbiteEvery = 2 * time.Second
	drillEvery    = 30 * time.Second
	drillTicks    = 4
	swarmEvery    = 20 * time.Second
	swarmTicks    = 3
	tossEvery     = 2500 * time.Millisecond
)

func (p *Tinker) registerDevices() {
	p.spells = map[deviceSpell]*core.Spell{}
	p.OnReset(func() { p.bombarding = false })
	for _, s := range []deviceSpell{
		{sentryShot, turret}, {grenade, turret}, {turretShock, turret}, {flameHit, turret}, {hyperTurret, turret}, {bombardHit, turret},
		{technicalBeam, turret}, {rocketHit, turret}, {laserPet, pet}, {arcHit, pet}, {zap, pet}, {haymaker, pet}, {haymaker, guardianBot},
		{smash, pet}, {rustbite, pet}, {drillSmash, pet}, {missile, pet}, {gearToss, pet}, {spiderBlast, bomb}, {heavyBlast, bomb},
		{firepotHit, bomb}, {deathballHit, bomb}, {p.petBuild(), pet}, {guardian, guardianBot},
	} {
		p.spells[s] = p.Creature(s.id, int32(s.by)+1, p.Ability(s.id).School())
	}
	e := p.NewPeriodic(p.Ability(grenade))
	e.Base = func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return e.A.Roll(sim, 1) + p.Power(e.A, 1, true, spell)
	}
	p.embers = e.Triggered()

	p.geared = p.Buff(gearPets)
	if p.Has(synergy) {
		p.synced = p.Buff(synergized)
	}
	if p.Has(upgrade) {
		p.upgraded = p.Buff(grenadier)
	}
	if p.Has(turretUpgrade) {
		p.shocked = p.Buff(turretShocked)
	}
	if p.Has(technician) {
		p.technicians = p.Buff(technicalStack)
	}
	if p.Has(junker) {
		p.tuned = p.Buff(junked)
	}
	if p.Has(haywired) {
		p.haywires, p.zapped = p.Buff(haywire), p.Debuffs(zap, nil)
	}
	if p.Has(overclocked) {
		p.overclocks = p.Buff(overclocked)
	}
}

// petBuild is the spell that builds the spec's pet: the one its default rotation builds.
func (p *Tinker) petBuild() int {
	switch p.Spec {
	case SpecMechanics:
		return scrapmaw
	case SpecInvention:
		return ziggi
	}
	return rusthound
}

// handles is the crit chance and the hit chance of a device with the spell, nil for a swing.
func (p *Tinker) handles(by kind, a *coac.Ability) classkit.Handled {
	h := classkit.Handled{}
	if p.Has(fineTuned) {
		h.Crit, h.Hit = p.Value(fineTuned, 1)/100, p.Value(fineTuned, 2)/100
	}
	if p.Has(fieldMedic) {
		h.Crit += p.Value(fieldMedic, 1) / 100
	}
	if p.Has(toolBelt) {
		h.Hit = 1
	}
	if by == turret {
		h.Crit += p.Value(turretShocked, 0) / 100 * classkit.Stacks(p.shocked)
	}
	switch {
	case by == pet || a != nil && (a.ID == firepotHit || a.ID == bombardHit):
		h.Crit += p.ownCrit(stats.MeleeCrit)
	case a != nil && (a.ID == spiderBlast || a.ID == heavyBlast):
		h.Crit += p.ownCrit(stats.SpellCrit)
	}
	if a == nil {
		return h
	}
	h.Crit += a.Mods.Apply(coac.SpellModCriticalChance, 0) / 100
	if a.DmgClass != coac.DmgClassMelee {
		h.Expertise = 1 // Only a melee attack is dodged.
	}
	bonus := a.Mods.Multiplier(coac.SpellModCritDamageBonus)
	if a.DmgClass == coac.DmgClassMagic {
		h.CritDamage = 0.5*bonus - 1
	} else {
		h.CritDamage = bonus - 1
	}
	return h
}

// ownCrit is what the character's crit chance gives some devices' blows, over the 5% they have of their own: its
// ranged crit for the pet, the Firepot Drone and Rocket Bombardment, its Fire spell crit for the Spider Bombs.
func (p *Tinker) ownCrit(stat stats.Stat) float64 {
	return max(0, p.Stat(stat)/core.CritRatingPerCritChance-deviceCrit) / 100
}

// stronger is what the buffs on the devices, and what's on the target, multiply the damage of one by.
func (p *Tinker) stronger(by kind, school int, target *core.Unit) float64 {
	mult := 1.0
	if id := p.Rank(cogs2, cogs1); id != 0 {
		mult *= 1 + p.Value(id, 1)/100
	}
	if p.Has(builder) && school&classkit.Fire != 0 {
		mult *= 1 + p.Value(builder, 1)/100
	}
	if classkit.On(p.zapped, target) {
		mult *= 1 + p.Value(zap, 1)/100
	}
	if classkit.Up(p.geared) {
		mult *= 1 + p.Value(gearPets, 0)/100
	}
	mult *= 1 + p.Value(synergized, 0)/100*classkit.Stacks(p.synced)
	if by == pet && classkit.Up(p.overclocks) {
		mult *= 1 + p.Value(overclocked, 0)/100
	}
	return mult
}

// device has a device hit the target with a spell, for more than its own damage, mult times.
func (p *Tinker) device(sim *core.Simulation, by kind, a *coac.Ability, target *core.Unit, more, mult float64) (landed bool, dealt float64) {
	return p.deviceFor(sim, by, a, target, p.base(a, 0)(sim, p.spells[deviceSpell{a.ID, by}], target)+more, mult)
}

// deviceFor is device, for that much damage.
func (p *Tinker) deviceFor(sim *core.Simulation, by kind, a *coac.Ability, target *core.Unit, base, mult float64) (landed bool, dealt float64) {
	mult *= a.DamageMultiplier(false) * p.stronger(by, a.SchoolMask, target) * p.oil(a, target) * p.droneStriker(a, target)
	if a.SchoolMask&classkit.Fire != 0 {
		mult *= 1 + p.Value(napalm, 0)/100*p.burning(target)
	}
	return p.blow(sim, by, a, p.spells[deviceSpell{a.ID, by}], target, base*mult)
}

// blow is a device's hit, with a spell or a swing, and what it brings.
func (p *Tinker) blow(sim *core.Simulation, by kind, a *coac.Ability, spell *core.Spell, target *core.Unit, base float64) (bool, float64) {
	landed, crit := p.handles(by, a).Strike(sim, spell, target, base)
	if landed {
		p.deviceHits(sim, by, a, target, crit)
	}
	return landed, base
}

// area has a device strike so many enemies around the target.
func (p *Tinker) area(sim *core.Simulation, by kind, a *coac.Ability, target *core.Unit, reach int, more, mult float64) {
	for _, enemy := range p.Enemies(target, reach) {
		p.device(sim, by, a, enemy, more, mult)
	}
}

// deviceHits is what a device's hit brings (DeviceEvent): Napalm and Sparked and Ready! from its Fire, and the rest
// but from its own hits.
func (p *Tinker) deviceHits(sim *core.Simulation, by kind, a *coac.Ability, target *core.Unit, crit bool) {
	if a != nil && a.SchoolMask&classkit.Fire != 0 {
		p.burns(sim, target)
		p.sparkle(sim)
	}
	if p.inProc {
		return
	}
	p.proc(func() {
		if classkit.Up(p.worn) && p.Has(crafter) && p.Rolls(sim, crafter) {
			p.gather(sim, crafterScrap)
			p.restores(sim, p.Value(crafterMana, 0))
		}
		if p.created != nil && p.Rolls(sim, creator) {
			classkit.Stack(sim, p.created)
		}
		if crit && a != nil && p.Has(expert) {
			p.restores(sim, p.Value(energizedMana, 0))
		}
		switch by {
		case turret:
			if p.shocked != nil && p.Rolls(sim, turretChance) {
				p.device(sim, turret, p.Ability(turretShock), target, 0, 1)
				classkit.Stack(sim, p.shocked)
			}
			if p.bombarding {
				p.bombarding = false
				h := p.Ability(bombardHit)
				p.area(sim, turret, h, target, h.MaxAffectedTargets, 0, 1)
			}
		case pet:
			p.petHits(sim, a, target)
		case guardianBot:
			p.haymakes(sim, guardianBot, a, target)
		}
	})
}

// petHits is what the pet's hits bring besides.
func (p *Tinker) petHits(sim *core.Simulation, a *coac.Ability, target *core.Unit) {
	if a != nil && classkit.On(p.arcs, target) {
		p.arcs.Get(target).Deactivate(sim)
		h := p.Ability(arcHit)
		p.area(sim, pet, h, target, h.MaxAffectedTargets, 0, 1)
	}
	if a == nil && classkit.Up(p.haywires) {
		h := p.Ability(zap)
		for _, enemy := range p.Enemies(target, h.EffectChainTarget[0]) {
			p.device(sim, pet, h, enemy, 0, 1)
			p.zapped.Get(enemy).Activate(sim)
		}
	}
	if classkit.Up(p.overclocks) {
		p.haymakes(sim, pet, a, target)
	}
}

// haymakes rolls for a Hardwired Haymaker.
func (p *Tinker) haymakes(sim *core.Simulation, by kind, a *coac.Ability, target *core.Unit) {
	if h := p.Ability(haymaker); (a == nil || a.ID != haymaker) && p.Rolls(sim, haymakerChance) {
		p.device(sim, by, h, target, 0, 1)
	}
}

// deploy has the turret and the pet fight from the start.
func (p *Tinker) deploy(sim *core.Simulation) {
	p.repeats(sim, func() time.Duration { return p.turretPace() }, func(sim *core.Simulation) { p.shoot(sim, p.G.CurrentTarget) })
	p.repeats(sim, func() time.Duration { return p.petPace() }, func(sim *core.Simulation) { p.swings(sim, pet, p.petBuild()) })
	switch p.petBuild() {
	case rusthound:
		p.uses(sim, rustbite, rustbiteEvery, 1, 0)
	case scrapmaw:
		p.uses(sim, drillSmash, drillEvery, drillTicks, time.Second)
		p.uses(sim, missile, swarmEvery, swarmTicks, time.Second)
	case ziggi:
		p.uses(sim, gearToss, tossEvery, 1, 0)
	}
}

// repeats does something over and over, as far apart as every says then.
func (p *Tinker) repeats(sim *core.Simulation, every func() time.Duration, do func(*core.Simulation)) {
	var again func(*core.Simulation)
	again = func(sim *core.Simulation) {
		do(sim)
		classkit.After(sim, every(), again)
	}
	classkit.After(sim, every(), again)
}

// uses has the pet cast one of its abilities whenever it's back, whose hits are so many, so far apart.
func (p *Tinker) uses(sim *core.Simulation, id int, every time.Duration, hits int, apart time.Duration) {
	a := p.Ability(id)
	p.repeats(sim, func() time.Duration { return every }, func(sim *core.Simulation) {
		hit := func(sim *core.Simulation) {
			p.area(sim, pet, a, p.G.CurrentTarget, max(1, a.EffectChainTarget[0]), 0, 1)
		}
		if hits == 1 {
			hit(sim)
			return
		}
		classkit.Every(sim, apart, hits, false, hit)
	})
}

// quick is how much faster the turret and the pet are with Machine Synergy.
func (p *Tinker) quick() float64 { return 1 + p.Value(synergized, 2)/100*classkit.Stacks(p.synced) }

func (p *Tinker) turretPace() time.Duration {
	speed := p.quick()
	if classkit.Up(p.upgraded) {
		speed *= 1 + p.Value(grenadier, 0)/100
	}
	return time.Duration(float64(turretEvery) / speed)
}

func (p *Tinker) petPace() time.Duration { return time.Duration(float64(swingEvery) / p.quick()) }

// shoot is one of the turret's shots, or a grenade on every enemy near once it's upgraded.
func (p *Tinker) shoot(sim *core.Simulation, target *core.Unit) {
	if !classkit.Up(p.upgraded) {
		p.device(sim, turret, p.Ability(sentryShot), target, 0, 1)
		return
	}
	h := p.Ability(grenade)
	for _, enemy := range p.Enemies(target, 0) {
		if landed, _ := p.device(sim, turret, h, enemy, 0, 1); landed {
			p.embers.Mult = func(_ *core.Simulation, target *core.Unit) float64 { return p.stronger(turret, h.SchoolMask, target) }
			p.embers.Apply(sim, enemy)
		}
	}
}

// deviceAP is a device's own attack power.
func (p *Tinker) deviceAP() float64 {
	return p.RAP() + max(0, p.Stat(stats.SpellPower))
}

// petSwing is what a swing of the pet's deals.
func (p *Tinker) petSwing(sim *core.Simulation) float64 {
	power := p.deviceAP() * (1 + p.Value(junked, 0)/100*classkit.Stacks(p.tuned))
	return float64(p.G.Level)*(swingLow+(swingHigh-swingLow)*sim.RandomFloat("Device's swing")) + power/14*swingEvery.Seconds()
}

// swings is a swing of the pet's, or of a guardian's.
func (p *Tinker) swings(sim *core.Simulation, by kind, id int) {
	target := p.G.CurrentTarget
	p.blow(sim, by, nil, p.spells[deviceSpell{id, by}], target, p.petSwing(sim)*p.stronger(by, classkit.Physical, target))
}

// guard has two Clockwork Guardians fight for a while.
func (p *Tinker) guard(sim *core.Simulation) {
	for i := 0; i < guardians; i++ {
		classkit.Every(sim, swingEvery, int(p.Duration(guardian)/swingEvery), false, func(sim *core.Simulation) { p.swings(sim, guardianBot, guardian) })
	}
}

// registerUpgrade is Upgrade!, for the turret.
func (p *Tinker) registerUpgrade(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.upgraded.Activate(sim)
		if p.Has(guardianTalent) {
			p.guard(sim)
		}
	})
}

// registerOverclocked is Overclocked Machine, with a smash every five seconds.
func (p *Tinker) registerOverclocked(a *coac.Ability) *core.Spell {
	h := p.Ability(smash)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.overclocks.Activate(sim)
		classkit.Every(sim, smashEvery, int(classkit.Length(a)/smashEvery), false, func(sim *core.Simulation) {
			p.area(sim, pet, h, target, h.MaxAffectedTargets, 0, 1)
		})
		if p.Has(guardianTalent) {
			p.guard(sim)
		}
	})
}

// technical is Master Technician: the turret's beam, at ten stacks.
func (p *Tinker) technical(sim *core.Simulation, target *core.Unit) {
	if p.technicians == nil {
		return
	}
	classkit.Stack(sim, p.technicians)
	if classkit.Stacks(p.technicians) < technicianAt {
		return
	}
	p.technicians.Deactivate(sim)
	h := p.Ability(technicalBeam)
	p.area(sim, turret, h, target, h.MaxAffectedTargets, 0, 1)
}
