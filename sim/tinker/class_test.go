package tinker_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/tinker"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	shot      = 500561
	sticky    = 502564
	blast     = 801009
	strike    = 801744
	struck    = 801745
	ground    = 806763
	balls     = 500236
	ball      = 806074
	recharger = 803552
	beacon    = 560750
	sentry    = 706689

	toss       = 547209
	rocket     = 573268
	rocketHit  = 500220
	spider     = 500535
	spiderBoom = 801982
	drone      = 500600
	firepot    = 500601
	pylon      = 707257
	rockadier  = 801827
	again      = 805979
	works      = 802052
	heavy      = 802477
	marks      = 653247
	barrage    = 801639
	spark      = 537247

	dynamite = 572888
	gear     = 505160
	wear     = 801384
	round    = 500577
	laser    = 807291
	upgrade  = 800349
	grenade  = 706694
	overload = 705798
	guardian = 806760
	mark     = 524903
	flame    = 504521
	beam     = 578335
	clocked  = 806757
	smash    = 806782
	scrapmaw = 500242
)

// per is what a hit of the spell deals.
func per(f Fight, id int32) float64 { return f.Damage[id] / f.Landed(id) }

// A Sticky Bomb goes off once, on five enemies at most.
func TestStickyBomb(t *testing.T) {
	build := Priority(class.Build(t, tinker.SpecDemolition, None), Cast(recharger), Cast(sticky))
	f := RunOn(t, build, 10, Enemies(6, proto.MobType_MobTypeHumanoid))
	if n := (f.Landed(blast) + f.Misses[blast]) / f.Casts[sticky]; n < 4.7 || n > 5.001 {
		t.Errorf("%.2f enemies struck by each, want five", n)
	}
}

// An Air Strike always crits, and burns the ground with Goblin Depravity six times.
func TestAirStrike(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(801744, 806762)), Cast(strike)), 20)
	if f.Hits[struck] != 0 || f.Crits[struck] == 0 {
		t.Errorf("%.1f hits and %.1f crits", f.Hits[struck], f.Crits[struck])
	}
	if n := f.Casts[ground] / f.Casts[struck]; n < 5.5 || n > 6 {
		t.Errorf("%.2f burns for each, want six", n)
	}
}

// Three Deathballs come at once.
func TestDeathball(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500236)), Cast(balls)), 10)
	if n := f.Casts[ball] / f.Casts[balls]; n != 3 {
		t.Errorf("%.2f balls, want three", n)
	}
}

// The turret shoots every two seconds, and a Replenishment Beacon pays for more than it costs.
func TestTurretAndBeacon(t *testing.T) {
	build := class.Build(t, tinker.SpecDemolition, Only(500235))
	with := Run(t, Priority(build, Cast(beacon), Cast(rocket)), 10)
	if n := with.Casts[sentry]; n < 145 || n > 151 {
		t.Errorf("%.1f shots of the turret's, want 150", n)
	}
	if without := Run(t, Priority(build, Cast(rocket)), 10); with.Casts[rocket] < 1.2*without.Casts[rocket] {
		t.Errorf("%.1f rockets with Beacons and %.1f without", with.Casts[rocket], without.Casts[rocket])
	}
}

// An Oil-Spill Pylon has Fire damage be more, and only while it's there.
func TestOilPylon(t *testing.T) {
	build := class.Build(t, tinker.SpecDemolition, Only(500235, 707257))
	plain, oiled := Run(t, Priority(build, Cast(rocket)), 200), Run(t, Priority(build, Cast(pylon), Cast(rocket)), 200)
	if more := per(oiled, rocketHit) + per(oiled, rocket) - per(plain, rocketHit) - per(plain, rocket); more <= 0 {
		t.Errorf("a rocket deals %.0f more on oil", more)
	}
}

// Napalm, which comes free, has the character's Fire damage be more for each stack. The gun has Tracer Augmentation here,
// whose marks leave none, where Explosive Augmentation would keep it up by itself.
func TestNapalm(t *testing.T) {
	build := class.Build(t, tinker.SpecDemolition, Only(801005, 500235, 653245))
	alone := Run(t, Priority(build, Cast(recharger), Cast(beacon), Cast(toss)), 200)
	among := Run(t, Priority(build, Cast(recharger), Cast(beacon), Cast(toss), Cast(rocket)), 200)
	if more := per(among, toss) / per(alone, toss); more < 1.05 || more > 1.35 {
		t.Errorf("a Bomb Toss deals %.3f times as much among rockets", more)
	}
}

// Duobombers sends a second Spider Bomb, and Bombastic a Bomb Toss for nothing.
func TestSpiderBombs(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(801005, 500535, 707258)), Cast(recharger), Cast(beacon), Cast(spider), Cast(toss)), 10)
	if n := f.Casts[spiderBoom] / f.Casts[spider]; n < 1.8 || n > 2 {
		t.Errorf("%.2f explosions for each Spider Bomb, want two", n)
	}
	if f.Casts[toss] < 300/8+0.5*f.Casts[spider] {
		t.Errorf("%.1f Bomb Tosses for %.1f Spider Bombs", f.Casts[toss], f.Casts[spider])
	}
}

// A Firepot Drone has three charges that come back every ten seconds.
func TestFirepotDrone(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500600)), Cast(recharger), Cast(beacon), Cast(drone)), 10)
	if f.Casts[drone] < 25 || f.Casts[drone] > 33 || f.Casts[firepot] < f.Casts[drone]-1 {
		t.Errorf("%.1f drones and %.1f explosions", f.Casts[drone], f.Casts[firepot])
	}
}

// Rockadier copies six shots, and ten with Rocket Barrage.
func TestRockadier(t *testing.T) {
	for want, talents := range map[float64][]int{6: {801827}, 10: {801827, 805314}} {
		f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(talents...)), Cast(recharger), Cast(beacon), Cast(rockadier), Cast(shot)), 10)
		if n := f.Casts[again] / f.Casts[rockadier]; n < want-1.2 || n > want {
			t.Errorf("%.2f copies for each Rockadier, want %.0f", n, want)
		}
	}
}

// A Spider Bomb Factory sends three bombs for each Bomb Toss and rocket, and a heavy one with Explosive Inventor.
func TestFactory(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(801005, 802052, 300636)), Cast(works), Cast(toss)), 10)
	if n := f.Casts[spiderBoom] / f.Casts[works]; n < 6 || n > 9 {
		t.Errorf("%.2f Spider Bombs for each Factory, want three for each of two or three Bomb Tosses", n)
	}
	if f.Casts[heavy] != f.Casts[works] {
		t.Errorf("%.1f heavy ones for %.1f Factories", f.Casts[heavy], f.Casts[works])
	}
}

// Tracer Augmentation's marks go off once every time they end, and Rocket Barrage has them last longer, deal more and
// bring its rockets.
func TestTracerAndBarrage(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(801005, 653245)), Cast(recharger), Cast(toss), Cast(shot)), 10)
	more := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(801005, 653245, 805314)), Cast(recharger), Cast(toss), Cast(shot)), 10)
	if n := plain.Landed(marks); n < 40 || n > 60 {
		t.Errorf("%.1f explosions, want one every 5 sec and a bit", n)
	}
	if n := more.Landed(marks); n < 19 || n > 25 {
		t.Errorf("%.1f explosions with Rocket Barrage, want one every 12 sec and a bit", n)
	}
	if per(more, marks) < 1.3*per(plain, marks) || plain.Damage[barrage] != 0 {
		t.Errorf("a mark's explosion deals %.0f, and %.0f with Rocket Barrage", per(plain, marks), per(more, marks))
	}
}

// Sparked and Ready! makes a rocket instant.
func TestSparked(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500235, 801005, 653245)), Cast(recharger), Cast(beacon), Line{ID: rocket, Aura: spark}, Cast(toss), Cast(shot)), 20)
	if f.Casts[rocket] == 0 || f.Uptime[spark] > 8*f.Casts[rocket] {
		t.Errorf("%.1f rockets, with %.0f sec of Sparked and Ready!", f.Casts[rocket], f.Uptime[spark])
	}
}

// The Mechsuit turns Scrap Shot into the Gatling Gun, four rounds each, and raises damage.
func TestMechsuit(t *testing.T) {
	build := class.Build(t, tinker.SpecMechanics, Only(92141, 525039))
	out, in := Run(t, Priority(build, Cast(shot)), 100), Run(t, Priority(build, Cast(wear), Cast(shot)), 100)
	if out.Damage[round] != 0 || in.Damage[round] == 0 {
		t.Errorf("rounds deal %.0f out of the suit and %.0f in it", out.Damage[round], in.Damage[round])
	}
	if in.Uptime[wear] < 20 || in.Uptime[wear] > 150 {
		t.Errorf("%.0f sec in the suit, for 100 Scrap at five a second and what the shots bring", in.Uptime[wear])
	}
}

// Makeshift Dynamite has two charges that come back every eight seconds, and is Gear Grind's four gears at times.
func TestDynamite(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecMechanics, Only(504527)), Cast(recharger), Cast(beacon), Cast(dynamite), Cast(shot)), 20)
	if f.Damage[dynamite] == 0 || f.Damage[gear] == 0 {
		t.Errorf("Makeshift Dynamite deals %.0f and Gear Grind %.0f", f.Damage[dynamite], f.Damage[gear])
	}
	grinds := f.Casts[gear] / 4
	if thrown := f.Landed(dynamite) + f.Misses[dynamite]; thrown < 0.7*f.Casts[dynamite]-grinds {
		t.Errorf("%.1f dynamites and %.1f Gear Grinds for %.1f casts", thrown, grinds, f.Casts[dynamite])
	}
}

// Overload strikes twice more, for three tenths of the Laser Beam each. PvE Power, which the test character has some of,
// scales the copies again, as on the server.
func TestOverload(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecMechanics, Only(92141, 525039, 805372, 707403)), Cast(recharger), Cast(wear), Cast(laser), Cast(shot)), 200)
	if n := f.Casts[overload] / f.Landed(laser); n < 0.6 || n > 1 {
		t.Errorf("%.2f strikes for each Laser Beam, want two for four in ten", n)
	}
	if share := per(f, overload) / per(f, laser); share < 0.30 || share > 0.30*1.495 {
		t.Errorf("each deals %.2f of a Laser Beam, want 0.30 and what PvE Power adds", share)
	}
}

// Upgrade! has the turret throw grenades, and the devices' own talents follow.
func TestDevices(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecMechanics, Every), Cast(recharger), Cast(wear), Cast(upgrade), Cast(clocked), Cast(laser), Cast(dynamite), Cast(shot)), 10)
	for name, id := range map[string]int32{
		"Molten Grenade": grenade, "Clockwork Guardians": guardian, "Arclight Core": mark, "Living Flame": flame, "Master Technician": beam,
		"Overclocked Smash": smash,
	} {
		if f.Damage[id] == 0 {
			t.Errorf("%s deals nothing", name)
		}
	}
	if n := f.Casts[smash] / f.Casts[clocked]; n < 3 || n > 4 {
		t.Errorf("%.2f smashes for each Overclocked Machine, want four", n)
	}
}

// The pet's blows have the character's ranged crit over 5% besides their own, where the guardians' have only theirs.
func TestDevicesCritWithTheCharacter(t *testing.T) {
	build := class.Build(t, tinker.SpecMechanics, Every)
	f := Run(t, Priority(build, Cast(recharger), Cast(wear), Cast(upgrade), Cast(clocked), Cast(laser), Cast(dynamite), Cast(shot)), 30)
	own := (Stat(t, build, proto.Stat_StatMeleeCrit)/core.CritRatingPerCritChance - 5) / 100
	pet, guardians := f.Crits[scrapmaw]/f.Landed(scrapmaw), f.Crits[guardian]/f.Landed(guardian)
	if !Near(pet-guardians, own, 0.3) {
		t.Errorf("the pet crits %.3f and the guardians %.3f, want %.3f more for the pet", pet, guardians, own)
	}
}

// The devices' Fire deals more for the Napalm on the target, which Explosive Augmentation keeps up and Tracer
// Augmentation leaves none of.
func TestNapalmOnDevices(t *testing.T) {
	explosive := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500600)), Cast(recharger), Cast(beacon), Cast(drone)), 50)
	tracer := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500600, 653245)), Cast(recharger), Cast(beacon), Cast(drone)), 50)
	if more := per(explosive, firepot) / per(tracer, firepot); more < 1.1 {
		t.Errorf("a firepot deals %.3f times as much in the Napalm", more)
	}
}

// The devices' Fire rolls for Sparked and Ready! as the character's does.
func TestDevicesSpark(t *testing.T) {
	alone := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(653245)), Cast(recharger), Cast(beacon)), 50)
	among := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500535, 707258, 500600, 653245)), Cast(recharger), Cast(beacon), Cast(spider), Cast(drone)), 50)
	if among.Uptime[spark] < 1.4*alone.Uptime[spark] {
		t.Errorf("%.0f sec of Sparked and Ready! among Spider Bombs and drones, and %.0f sec without", among.Uptime[spark], alone.Uptime[spark])
	}
}

// Machine Synergy is on every device, the Firepot Drone's too.
func TestSynergyOnDrones(t *testing.T) {
	without := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500600)), Cast(recharger), Cast(beacon), Cast(drone), Cast(shot)), 50)
	with := Run(t, Priority(class.Build(t, tinker.SpecDemolition, Only(500600, 707277)), Cast(recharger), Cast(beacon), Cast(drone), Cast(shot)), 50)
	if more := per(with, firepot) / per(without, firepot); more < 1.05 {
		t.Errorf("a firepot deals %.3f times as much with Machine Synergy", more)
	}
}

// Each of the Gatling Gun's rounds is a shot to the devices: a stack of Master Technician, whose tenth brings the beam.
func TestRoundsBringTheBeam(t *testing.T) {
	f := Run(t, Priority(class.Build(t, tinker.SpecMechanics, Only(92141, 525039, 520022)), Cast(recharger), Cast(beacon), Cast(wear), Cast(shot)), 30)
	if f.Casts[beam] < f.Casts[round]/10 {
		t.Errorf("%.1f beams for %.1f rounds and %.1f shots", f.Casts[beam], f.Casts[round], f.Casts[shot])
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }
