package necromancer_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/necromancer"
)

const (
	death, animation, rimeSpec = necromancer.SpecDeath, necromancer.SpecAnimation, necromancer.SpecRime

	raiseWarrior, raiseGhoul, raiseMage, raiseAbomination = 504901, 500971, 500331, 500335
	commandUndead, frenzy                                 = 504868, 805029
	cryptSwarm, swarmHit, lichfrost                       = 501886, 800343, 501978
	worms, undeath, harvest, plague                       = 501861, 503640, 583256, 570131
	iceBarrage, barrageHit                                = 501997, 803779
	zombiePlague                                          = 504022
)

var class = Class{ID: 23, Gear: map[int]string{death: Cloth + Wand, animation: Cloth + Wand, rimeSpec: Cloth + Wand}}

// battle is what a fight's spells did, the Necromancer's own and all the minions', by spell (0 for swings), and the
// minions' by their name too.
type battle struct {
	own, minions tally
	by           map[string]tally
	army         map[string]int // how many minions of the name fought
	uptime       map[int32]float64
}

type tally struct{ casts, hits, crits, damage map[int32]float64 }

func newTally() tally {
	return tally{map[int32]float64{}, map[int32]float64{}, map[int32]float64{}, map[int32]float64{}}
}

func (t tally) add(actions []*proto.ActionMetrics, n float64) {
	for _, a := range actions {
		id := a.Id.GetSpellId()
		for _, tg := range a.Targets {
			t.casts[id] += float64(tg.Casts) / n
			t.hits[id] += float64(tg.Hits+tg.Crits+tg.Glances) / n
			t.crits[id] += float64(tg.Crits) / n
			t.damage[id] += tg.Damage / n
		}
	}
}

// each is what a hit of the spell deals.
func (t tally) each(id int32) float64 { return t.damage[id] / t.hits[id] }

// fightOn has a Necromancer with the talents fight so many enemies for five minutes with the priority.
func fightOn(t *testing.T, enemies int, spec int, take Take, lines ...Line) battle {
	t.Helper()
	return fightIn(t, Enemies(enemies, proto.MobType_MobTypeUndead), spec, take, lines...)
}

// brief is a fight of 100 sec against one enemy, for which the mana lasts.
func brief(t *testing.T, spec int, take Take, lines ...Line) battle {
	t.Helper()
	encounter := Enemies(1, proto.MobType_MobTypeUndead)
	encounter.Duration = 100
	return fightIn(t, encounter, spec, take, lines...)
}

func fightIn(t *testing.T, encounter *proto.Encounter, spec int, take Take, lines ...Line) battle {
	t.Helper()
	const iterations = 40
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(Priority(class.Build(t, spec, take), lines...), nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	m := result.RaidMetrics.Parties[0].Players[0]
	b := battle{own: newTally(), minions: newTally(), by: map[string]tally{}, army: map[string]int{}, uptime: map[int32]float64{}}
	b.own.add(m.Actions, iterations)
	for _, pet := range m.Pets {
		if _, ok := b.by[pet.Name]; !ok {
			b.by[pet.Name] = newTally()
		}
		b.by[pet.Name].add(pet.Actions, iterations)
		if pet.Dps.Avg > 0 {
			b.army[pet.Name]++
		}
		b.minions.add(pet.Actions, iterations)
	}
	for _, a := range m.Auras {
		b.uptime[a.Id.GetSpellId()] += a.UptimeSecondsAvg
	}
	return b
}

func fightOne(t *testing.T, spec int, take Take, lines ...Line) battle {
	t.Helper()
	return fightOn(t, 1, spec, take, lines...)
}

func near(t *testing.T, what string, got, want, share float64) {
	t.Helper()
	if !Near(got, want, share) {
		t.Errorf("%s: %.4g, want about %.4g", what, got, want)
	}
}

func missing(id int32) Line { return Line{ID: id, Missing: true} }

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// basics are the talents that give each spec the spells the tests cast, beside Glacial Tap.
var basics = map[int][]int{
	death:     {805369, 500338, 801945, 801938},
	animation: {805369, raiseGhoul, 805048},
	rimeSpec:  {805369, 801760},
}

// with is the spec's basics and the talents.
func with(spec int, talents ...int) Take { return Only(append(talents, basics[spec]...)...) }

// always are the talents every Necromancer of the spec has.
var always = map[int]bool{704724: true, 704723: true, 574138: true, 807700: true, 92122: true}

// What each talent brings is there with it, and not without it, but for the ones a Necromancer has anyway (always).
func TestTalentsBring(t *testing.T) {
	army := []Line{Cast(805428), Cast(frenzy), Cast(805048), Cast(805040), Cast(raiseAbomination), Cast(raiseGhoul), Cast(raiseWarrior)}
	undead := func(lines ...Line) []Line { return append(append([]Line{}, army...), lines...) }
	for _, c := range []struct {
		name         string
		spec, talent int
		needs        []int
		own, minion  int32 // the spell or the buff it brings, of the Necromancer's or of the minions'
		lines        []Line
	}{
		{"Frost Runes", death, 705750, nil, 705751, 0, undead(Cast(lichfrost))},
		{"Foul Invocation", death, 804371, nil, 520891, 520891, undead(Cast(804371))},
		{"Study of Death", rimeSpec, 704721, nil, 0, zombiePlague, []Line{Cast(frenzy)}},
		{"Deadly Bond", animation, 704724, nil, 572777, 0, undead(Cast(commandUndead), Cast(lichfrost))},
		{"Bone King", animation, 707175, nil, 707176, 0, undead(Cast(commandUndead), Cast(cryptSwarm))},
		{"Underking", animation, 704701, nil, 302516, 0, undead(Cast(805369), Cast(commandUndead))},
		{"Mindless Fury", animation, 805674, nil, 805786, 0, undead(Cast(commandUndead))},
		{"Diabolical", animation, 704723, nil, 707133, 0, undead(Cast(commandUndead))},
		{"Depravity", animation, 638403, nil, 0, 801241, army},
		{"Chomp", animation, 707283, []int{raiseAbomination, 504431}, 0, 707284, []Line{Cast(raiseAbomination)}},
		{"March of the Dead", animation, 707007, nil, 0, 707010, undead(Cast(707007), Cast(lichfrost))},
		{"Bone Construct", animation, 531130, nil, 0, 531132, []Line{Cast(805369), Cast(531130)}},
		{"Mutation", death, 500342, nil, 500342, 0, []Line{Cast(500342), missing(worms)}},
		{"Rotting Flesh", death, 574138, []int{92121}, 573131, 0, undead(Cast(lichfrost))},
		{"Parasite Plague", death, 560730, nil, 0, 561318, undead(Cast(cryptSwarm))},
		{"Death Commander", death, 300235, nil, 301334, 0, []Line{missing(worms), Cast(cryptSwarm)}},
		{"Putricide's Formula", death, 707001, nil, 0, 707002, army},
		{"Wormfood", death, 560800, nil, 0, 500585, []Line{Cast(cryptSwarm)}},
		{"Muck Summoner", death, 806086, nil, 0, 500585, []Line{missing(worms), Cast(cryptSwarm)}},
		{"Unholy Erosion", death, 807700, nil, 0, zombiePlague, []Line{missing(worms), Cast(cryptSwarm)}},
		{"Tundra Warriors", rimeSpec, 92122, nil, 707421, 0, undead(Cast(lichfrost))},
		{"Refreshing Chill", rimeSpec, 300940, nil, 800979, 0, undead(Cast(commandUndead), Cast(lichfrost))},
		{"Ner'zhul's Blessing", rimeSpec, 803797, nil, 807856, 0, undead(Cast(commandUndead))},
		{"Giant Bones", rimeSpec, 805427, nil, 0, 0, []Line{Cast(frenzy)}},
		{"Army of the North", rimeSpec, 561138, nil, 561138, 0, []Line{Cast(561138)}},
		{"Raise: Skeletal Mage", rimeSpec, raiseMage, nil, 0, 805955, []Line{Cast(raiseMage)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			having := fightOne(t, c.spec, with(c.spec, append(c.needs, c.talent)...), c.lines...)
			without := fightOne(t, c.spec, with(c.spec, c.needs...), c.lines...)
			brings := func(b battle) float64 {
				got := 0.0
				if c.own != 0 {
					got += b.uptime[c.own] + b.own.damage[c.own]
				}
				if c.minion != 0 || c.own == 0 {
					got += b.minions.damage[c.minion]
				}
				return got
			}
			if got := brings(having); got <= 0 {
				t.Errorf("it brings nothing")
			}
			if got := brings(without); got > 0 && !always[c.talent] {
				t.Errorf("without it, there's %v of it", got)
			}
		})
	}
}

// The server's measurements of Blood and Ice, Grave Mages, Army of the North, Crypt Keeper and Crypt Explosion.
func TestMeasuredCounts(t *testing.T) {
	// Each Skeletal Warrior has Ice Barrage deal 8% more: 16% for the server's two, and 24% for the three there's Life Force for.
	volleys := []Line{Cast(raiseWarrior), Cast(iceBarrage), Cast(5019)}
	near(t, "Ice Barrage with three warriors",
		fightOne(t, rimeSpec, with(rimeSpec, 561164), volleys...).own.each(barrageHit)/fightOne(t, rimeSpec, with(rimeSpec), volleys...).own.each(barrageHit), 1.24, 0.03)

	// With Grave Mages a Skeletal Mage takes one Life Force of the three, not two.
	mages := []Line{Cast(raiseMage)}
	near(t, "mages with Grave Mages",
		fightOne(t, rimeSpec, with(rimeSpec, raiseMage, 807937), mages...).minions.casts[805955]/fightOne(t, rimeSpec, with(rimeSpec, raiseMage), mages...).minions.casts[805955], 3, 0.05)

	// Army of the North: six giants of 30 sec, which swing every 2 sec.
	near(t, "the giants' swings", fightOne(t, rimeSpec, with(rimeSpec, 561138), Cast(561138)).by["Rotting Frost Giant"].casts[0], 90, 0.1)

	// Crypt Swarm jumps to two more enemies, for 30% less each.
	keeper, plain := fightOn(t, 4, animation, with(animation, 560596), Cast(cryptSwarm)), fightOn(t, 4, animation, with(animation), Cast(cryptSwarm))
	near(t, "enemies a tick strikes", (keeper.own.hits[swarmHit]/keeper.own.casts[cryptSwarm])/(plain.own.hits[swarmHit]/plain.own.casts[cryptSwarm]), 3, 0.03)
	near(t, "what they take", keeper.own.each(swarmHit)/plain.own.each(swarmHit), (1+0.7+0.49)/3, 0.03)

	// A Command puts Crypt Plague on three enemies.
	command := []Line{Cast(805369), Cast(commandUndead)}
	one, four := fightOne(t, death, with(death, 500572), command...), fightOn(t, 4, death, with(death, 500572), command...)
	near(t, "Crypt Explosion's enemies", four.own.hits[plague]/one.own.hits[plague], 3, 0.02)
}

// Expunge: two stacks have the diseases deal 20% more, three with Touch of Death 30%, and Plague of Undeath 10%
// more on top with Expediting Death. It takes the first Commands to put them there.
func TestExpunge(t *testing.T) {
	lines := []Line{missing(undeath), missing(worms), Cast(805369), Cast(commandUndead), Cast(cryptSwarm)}
	sum := func(talents ...int) battle { return brief(t, death, with(death, append(talents, 704713)...), lines...) }
	none, two, three, expedited := sum(), sum(705754), sum(705754, 707113), sum(705754, 300236)
	for _, c := range []struct {
		name          string
		got, from, to float64
	}{
		{"Plague of Undeath", two.own.each(undeath) / none.own.each(undeath), 1.08, 1.21},
		{"Plague of Undeath with Expediting Death", expedited.own.each(undeath) / two.own.each(undeath), 1.04, 1.11},
		{"Flesh to Worms", two.own.each(worms) / none.own.each(worms), 1.08, 1.21},
		{"Flesh to Worms with Touch of Death", three.own.each(worms) / two.own.each(worms), 1.02, 1.09},
	} {
		if c.got < c.from || c.got > c.to {
			t.Errorf("%s deals %.3f times as much, want %.2f to %.2f", c.name, c.got, c.from, c.to)
		}
	}
}

// Mutation has new diseases tick twice as often, and Foul Contagion, which keeps Flesh to Worms up, gives it no tick more.
func TestDiseaseTicks(t *testing.T) {
	ticks := func(take Take, lines ...Line) float64 {
		b := fightOne(t, death, take, lines...)
		return b.own.hits[worms] / b.own.casts[worms]
	}
	plain := ticks(with(death), missing(worms), Cast(cryptSwarm))
	if got := ticks(with(death, 300965), missing(worms), Cast(cryptSwarm)); got > plain*1.05 {
		t.Errorf("with Foul Contagion Flesh to Worms ticks %.1f times a cast, without it %.1f", got, plain)
	}
	mutated := fightOne(t, death, with(death, 500342), Cast(500342), Line{ID: worms, Missing: true, Aura: 500342})
	near(t, "ticks of a mutated Flesh to Worms", mutated.own.hits[worms]/mutated.own.casts[worms], 2*plain, 0.1)
}

// Infest puts the diseases that Virulency refreshed on another enemy.
func TestInfest(t *testing.T) {
	lines := []Line{Cast(803781), Cast(801938), missing(worms), missing(undeath)}
	one, two := fightOne(t, death, with(death, 801938), lines...), fightOn(t, 2, death, with(death, 801938), lines...)
	if two.own.casts[803781] <= 0 || two.own.hits[undeath] < one.own.hits[undeath]*1.2 {
		t.Errorf("Infest cast %.1f times: Plague of Undeath ticks %.1f times on two enemies, %.1f on one", two.own.casts[803781], two.own.hits[undeath], one.own.hits[undeath])
	}
}

// The shares of the minions' damage that talents deal again.
func TestCopies(t *testing.T) {
	ghouls := fightOne(t, animation, with(animation, 638403), Cast(raiseGhoul))
	near(t, "Bone Club's share of the swings' crits", ghouls.minions.casts[801241]/ghouls.minions.crits[0], 0.5, 0.1)
	bite := fightOne(t, animation, with(animation, 707283, raiseAbomination, 504431), Cast(raiseAbomination))
	near(t, "Chomps for the Abomination's crits", bite.minions.casts[707284], bite.minions.crits[0], 0.02)
}

// Cooldowns that end sooner: the Animates' with Commands (Forbidden Technique), and Virulency's with the minions' damage
// (Pandemic). Commands are bound by mana, about one in 8 sec once the first are spent, so a second off the Plaguefather's
// 2 min for each shows only in a longer fight: a third Plaguefather by 235 sec.
func TestCooldownsEndSooner(t *testing.T) {
	for _, c := range []struct {
		name         string
		spec, talent int
		button       int32
		seconds      float64
		lines        []Line
	}{
		{"Forbidden Technique", animation, 561215, 805048, 235, []Line{Cast(805048), Cast(805369), Cast(commandUndead), Cast(cryptSwarm)}},
		{"Pandemic", death, 560798, 801938, 100, []Line{missing(worms), Cast(801938), Cast(raiseWarrior)}},
	} {
		fight := func(take Take) float64 {
			encounter := Enemies(1, proto.MobType_MobTypeUndead)
			encounter.Duration = c.seconds
			return fightIn(t, encounter, c.spec, take, c.lines...).own.casts[c.button]
		}
		if more, without := fight(with(c.spec, c.talent)), fight(with(c.spec)); more <= without {
			t.Errorf("%s: %.2f casts with it, %.2f without", c.name, more, without)
		}
	}
}

// Every Necromancer has 3 Life Force: 2, and one from Scourge Apprentice Training at level 10. Animation's talents that
// come by themselves give it two more, and Master Animator a third. A Gargoyle takes 3, so Death has one at most.
func TestLifeForce(t *testing.T) {
	warriors := func(spec int, take Take) int {
		return fightOne(t, spec, take, Cast(raiseWarrior)).army["Greater Skeletal Warrior"]
	}
	for _, c := range []struct {
		name string
		got  int
		want int
	}{
		{"Death's warriors", warriors(death, None), 3},
		{"Rime's warriors", warriors(rimeSpec, None), 3},
		{"Animation's warriors", warriors(animation, None), 5},
		{"Animation's warriors with Master Animator", warriors(animation, Only(504431)), 6},
		{"Death's Gargoyles", fightOne(t, death, Only(500329), Cast(500329)).army["Gargoyle"], 1},
	} {
		if c.got != c.want {
			t.Errorf("%s: %d, want %d", c.name, c.got, c.want)
		}
	}
	if bile := fightOne(t, death, with(death, 500329), Cast(500329), Cast(805369), Cast(commandUndead)).by["Gargoyle"].damage[707598]; bile <= 0 {
		t.Error("the Gargoyle's bile deals no damage")
	}
}

// The fight starts with the army that the rotation raises, in its order, until the Life Force is full. None of it is
// raised in the fight, and a rotation without a Raise has none.
func TestStandingArmy(t *testing.T) {
	take := with(animation, raiseAbomination, 504431)
	army := func(lines ...Line) (warriors, ghouls, abominations int) {
		b := fightOne(t, animation, take, lines...)
		for _, id := range []int32{raiseWarrior, raiseGhoul, raiseAbomination} {
			if b.own.casts[id] > 0 {
				t.Errorf("%d was cast %.2f times in the fight", id, b.own.casts[id])
			}
		}
		return b.army["Greater Skeletal Warrior"], b.army["Ghoul"], b.army["Abomination"]
	}
	for _, c := range []struct {
		name                           string
		lines                          []Line
		warriors, ghouls, abominations int
	}{
		{"no Raise", []Line{Cast(lichfrost)}, 0, 0, 0},
		{"the Raise last", []Line{Cast(lichfrost), Cast(raiseWarrior)}, 6, 0, 0},
		{"two Raises", []Line{Cast(raiseGhoul), Cast(raiseWarrior)}, 0, 6, 0},
		{"Abominations", []Line{Cast(raiseAbomination), Cast(raiseWarrior)}, 0, 0, 2},
	} {
		if w, g, a := army(c.lines...); w != c.warriors || g != c.ghouls || a != c.abominations {
			t.Errorf("%s: %d warriors, %d Ghouls and %d Abominations, want %d, %d and %d", c.name, w, g, a, c.warriors, c.ghouls, c.abominations)
		}
	}
	// With 5 Life Force, an Abomination leaves room for two warriors.
	b := fightOne(t, animation, with(animation, raiseAbomination), Cast(raiseAbomination), Cast(raiseWarrior))
	if a, w := b.army["Abomination"], b.army["Greater Skeletal Warrior"]; a != 1 || w != 2 {
		t.Errorf("%d Abominations and %d warriors in 5 Life Force, want 1 and 2", a, w)
	}
}

// On Command: Undead, a Skeletal Rogue swings 2 to 5 times, and always 5 below 35% of the enemy's health, which a raid
// boss reaches in the last 35% of the fight.
func TestRogueStrikes(t *testing.T) {
	const raiseRogue = 500969
	b := fightOne(t, death, with(death, raiseRogue), Cast(raiseRogue), Cast(805369), Cast(commandUndead))
	alone := fightOne(t, death, with(death, raiseRogue), Cast(raiseRogue))
	commands := b.own.casts[commandUndead] * float64(b.army["Skeletal Rogue"])
	strikes := (b.by["Skeletal Rogue"].casts[0] - alone.by["Skeletal Rogue"].casts[0]) / commands
	if strikes < 3.5 || strikes > 5 {
		t.Errorf("%.2f swings for each Command, want between 3.5 and 5", strikes)
	}
}

// A Decaying Colossus swings every 3 sec, not 2, since live-2026-12-20, with the attack power of its 3 Life Force, as an
// Abomination's. A minion's weapon damage and AP/14 are both times its attack time, so each of its swings deals half
// as much again as an Abomination's.
func TestColossusSwings(t *testing.T) {
	const raiseColossus = 500989
	giant := func(raise int, name string) tally {
		return brief(t, animation, with(animation, raise, 504431), Cast(int32(raise))).by[name]
	}
	colossus, abomination := giant(raiseColossus, "Decaying Colossus"), giant(raiseAbomination, "Abomination")
	near(t, "the Colossus's swings to the Abomination's", colossus.casts[0]/abomination.casts[0], 2.0/3, 0.05)
	near(t, "a Colossus swing to an Abomination's", colossus.each(0)/abomination.each(0), 1.5, 0.05)
}

// Since live-2026-12-20, Study of Death's second more is for a hit of an Abomination's or a Decaying Colossus' own, not
// for any minion's while one is up. With two Abominations and the Greater Zombies that Unholy Frenzy raises, the
// Frenzies in 900 sec are one, and one for each 180 sec that the hits took off: half a second for 35% of the hits, and
// 1.5 sec for the Abominations'. A little is lost while Unholy Frenzy is ready, so that's the most there are; there are
// more than without the Abominations' second.
func TestStudyOfDeath(t *testing.T) {
	const seconds, cooldown, chance = 900, 180, 0.35
	encounter := Enemies(1, proto.MobType_MobTypeUndead)
	encounter.Duration = seconds
	b := fightIn(t, encounter, animation, with(animation, 704721, raiseAbomination, 504431), Cast(frenzy), Cast(raiseAbomination))
	giants, zombies := b.by["Abomination"].hits[0], b.by["Greater Zombie"].hits[0]
	most := 1 + (seconds+chance*(1.5*giants+0.5*zombies))/cooldown
	least := 1 + (seconds+chance*0.5*(giants+zombies))/cooldown
	if got := b.own.casts[frenzy]; got > most*1.02 || got < least {
		t.Errorf("%.2f Unholy Frenzies, want %.2f to %.2f", got, least, most)
	}
}

// Since live-2026-12-20, Plague Horde rolls once for a minion's cast, however many enemies it hits; swings roll for
// each. A Decaying Colossus' Bone Smash strikes all in front of it, so it spreads Zombie Plague for as many of its
// swings and Bone Smashes against 5 enemies as against one: 10% of them.
func TestPlagueHorde(t *testing.T) {
	const raiseColossus, boneSmash = 500989, 505229
	share := func(enemies int) float64 {
		encounter := Enemies(enemies, proto.MobType_MobTypeUndead)
		encounter.Duration = 300
		c := fightIn(t, encounter, animation, with(animation, 802986, raiseColossus, 504431),
			Cast(raiseColossus), Cast(805369), Cast(commandUndead)).by["Decaying Colossus"]
		if c.casts[boneSmash] < 20 {
			t.Fatalf("%.1f Bone Smashes", c.casts[boneSmash])
		}
		return c.casts[zombiePlague] / (c.hits[0] + c.casts[boneSmash])
	}
	one, five := share(1), share(5)
	near(t, "the plagues for each swing and Bone Smash, against one", one, 0.1, 0.15)
	near(t, "the plagues for each swing and Bone Smash, against five", five, one, 0.1)
}

// Since live-2026-12-20, a minion's Zombie Plague takes the spell power that Scale gives it, a fifth of the
// Necromancer's Intellect and spell power times its weight: 2.15 for a Plaguefather, 0.55 for a Greater Zombie. Before,
// both took the Necromancer's, and dealt as much.
func TestMinionsZombiePlague(t *testing.T) {
	b := brief(t, animation, with(animation, 704721, 805048), Cast(frenzy), Cast(805048))
	plaguefather, zombie := b.by["Plaguefather"].each(zombiePlague), b.by["Greater Zombie"].each(zombiePlague)
	if ratio := plaguefather / zombie; ratio < 1.1 || ratio > 2.15/0.55 {
		t.Errorf("a Plaguefather's Zombie Plague deals %.1f, a Greater Zombie's %.1f", plaguefather, zombie)
	}
}

// Grim Mandate is a buff of 30 min for an ally: it's cast once, in every fight, and the rest of the rotation goes on.
func TestMandateIsCastOnce(t *testing.T) {
	const grimMandate = 572789
	alone := fightOne(t, animation, with(animation), Cast(lichfrost))
	after := fightOne(t, animation, with(animation), Cast(grimMandate), Cast(lichfrost))
	if alone.own.casts[lichfrost] == 0 {
		t.Fatal("no Lichfrost was cast")
	}
	near(t, "Lichfrost with Grim Mandate above it", after.own.casts[lichfrost]/alone.own.casts[lichfrost], 1, 0.05)
}

// Grim Mandate, a buff for an ally the sim's Necromancer doesn't play, costs its 90 mana all the same.
func TestMandateCostsMana(t *testing.T) {
	const grimMandate = 572789
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(Priority(class.Build(t, animation, with(animation)), Cast(grimMandate)), nil, nil, nil),
		Encounter:  Enemies(1, proto.MobType_MobTypeUndead),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	spent := 0.0
	for _, r := range result.RaidMetrics.Parties[0].Players[0].Resources {
		if r.Type == proto.ResourceType_ResourceTypeMana && r.Id.GetSpellId() == grimMandate {
			spent -= r.ActualGain
		}
	}
	if spent != 90 {
		t.Errorf("Grim Mandate, cast once, spent %.4g mana, want 90", spent)
	}
}
