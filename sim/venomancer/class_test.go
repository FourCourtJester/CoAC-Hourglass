package venomancer_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/venomancer"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	bolt     = 573334
	fang     = 552783
	wilt     = 620072
	spore    = 572869
	mycosis  = 572156
	decay    = 800910
	fungus   = 504344
	strike   = 503929
	cloud    = 652702
	ring     = 503923
	sepsis   = 504867
	burst    = 504869
	mushroom = 504543
	circle   = 681056
	mold     = 706456
	blight   = 805896
	adrenal  = 805894
	weaken   = 706000

	bite      = 502903
	kiss      = 504705
	kissHaste = 804118
	withering = 707090
	sting     = 502911
	widow     = 573342
	rotfang   = 807605
	melt      = 572901
	marks     = 804972
	noxious   = 804964
	toxin     = 807342
	trap      = 803525
	spiders   = 807702
	miasma    = 570208

	hivebreak = 572038
	crash     = 573063
	rush      = 803644
	claw      = 503172
	tip       = 503160
	expulsion = 807598
	stinger   = 803196
	rip       = 803208
	locust    = 560247
	locusts   = 704271
	molt      = 805102
	wicked    = 705985
	catalyst  = 800895
)

// Blight Venom comes from three casts in ten, and Adrenal Venom's haste from a quarter.
func TestVenoms(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecRot, None), Cast(bolt)), 50)
	if f.Damage[blight] == 0 || f.Uptime[adrenal] != 0 {
		t.Errorf("Blight Venom deals %.0f, with %.0f sec of Adrenal Venom for a character without it", f.Damage[blight], f.Uptime[adrenal])
	}
	fast := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(805775)), Cast(bolt)), 50)
	if fast.Uptime[adrenal] < 60 {
		t.Errorf("%.0f sec of Adrenal Venom", fast.Uptime[adrenal])
	}
	weak := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(805778)), Cast(bolt)), 50)
	if share := weak.Casts[weaken] / weak.Casts[bolt]; share < 0.25 || share > 0.45 {
		t.Errorf("Weakening Venom comes from %.2f of the casts, want 0.35", share)
	}
}

// Wilt ticks six times and Spore seven, each without haste, and Spore grows a Mushroom every ten seconds, two in its
// twenty-one.
func TestDamageOverTime(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(804982, 804983)), Line{ID: wilt, Missing: true}, Line{ID: spore, Missing: true}), 50)
	if per := f.Landed(wilt)/(f.Casts[wilt]-f.Misses[wilt]) - 1; per < 5.5 || per > 8 {
		t.Errorf("%.2f ticks for each Wilt", per)
	}
	if per := f.Casts[mushroom] / (f.Casts[spore] - f.Misses[spore]); per < 1.7 || per > 2.05 {
		t.Errorf("%.2f Mushrooms for each Spore, want two", per)
	}
}

// Fungal Assailant hits once, and its Fungarian swings every two seconds for twenty, with a Cloud of Rot ticking on
// five enemies every two seconds; three Fungarians with Fungal Allies.
func TestFungalAssailant(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(504344)), Cast(fungus)), 5)
	casts := plain.Casts[strike]
	if swings := (plain.Casts[fungus] - casts) / casts; swings < 9.5 || swings > 10.5 {
		t.Errorf("%.1f swings for each Fungarian, want ten", swings)
	}
	if ticks := plain.Casts[cloud] / casts; ticks < 8.5 || ticks > 9.5 {
		t.Errorf("%.1f ticks of Cloud of Rot for each Fungarian, want nine", ticks)
	}
	more := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(504344, 681054, 804989)), Cast(fungus)), 5)
	if swings := (more.Casts[fungus] - more.Casts[strike]) / more.Casts[strike]; swings < 28.5 || swings > 31.5 {
		t.Errorf("%.1f swings with Fungal Allies, want thirty", swings)
	}
	if per := more.Casts[mushroom] / more.Casts[strike]; per < 2.9 || per > 3.1 {
		t.Errorf("%.1f Mushrooms with Sporelord, want three", per)
	}
	wide := RunOn(t, Priority(class.Build(t, venomancer.SpecRot, Only(504344)), Cast(fungus)), 5, Enemies(7, proto.MobType_MobTypeUndead))
	if ticks := wide.Casts[cloud] / wide.Casts[strike]; ticks < 5*8.5 || ticks > 5*9.5 {
		t.Errorf("%.1f ticks of Cloud of Rot on seven enemies, want five times nine", ticks)
	}
}

// Lethargy raises Cloud of Rot by 5% while it's on the target.
func TestCloudOfRot(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(504344)), Cast(fungus)), 5)
	weak := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(504344, 804982, 573307)), Line{ID: wilt, Unmarked: 804979}, Cast(fungus)), 5)
	// Lethargy isn't on the target for every tick.
	if got := weak.Each(cloud) / plain.Each(cloud); !(got > 1.02 && got < 1.0505) {
		t.Errorf("Lethargy raises Cloud of Rot by %.3f, want up to 1.05", got)
	}
}

// Serpent Lord's Ring leaves Mycosis without a cooldown.
func TestSerpentLordsRing(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(503923, 804986)), Cast(ring), Cast(mycosis)), 10)
	if f.Casts[mycosis] < 5*f.Casts[ring] {
		t.Errorf("%.1f Mycoses with %.1f Rings", f.Casts[mycosis], f.Casts[ring])
	}
}

// Sepsis Bloom deals what the poisons it takes off had left.
func TestSepsisBloom(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(804982, 804983, 504867)), Line{ID: wilt, Missing: true}, Line{ID: spore, Missing: true}, Cast(sepsis)), 10)
	if f.Damage[burst] == 0 || f.Casts[burst] > f.Casts[sepsis] {
		t.Errorf("%.0f damage for %.1f Sepsis Blooms", f.Damage[burst], f.Casts[sepsis])
	}
}

// Fungic deals a fifth of the bolts on a target with Lethargy.
func TestFungic(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(804982, 573307, 706455)), Line{ID: wilt, Missing: true}, Cast(bolt)), 50)
	if share := f.Damage[mold] / f.Damage[bolt]; share < 0.08 || share > 0.27 {
		t.Errorf("%.2f of Venom Bolt's damage, want at most a fifth and what PvE Power adds", share)
	}
}

// Mycelial Ring grows twelve Mushrooms, and Decay one.
func TestMushrooms(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(805238)), Cast(circle)), 5)
	if per := f.Casts[mushroom] / f.Casts[circle]; per < 11.9 || per > 12.1 {
		t.Errorf("%.1f Mushrooms for each Mycelial Ring, want twelve", per)
	}
	// Decay grows one under each of the five enemies it strikes.
	d := RunOn(t, Priority(class.Build(t, venomancer.SpecRot, Only(800910)), Cast(decay)), 5, Enemies(7, proto.MobType_MobTypeUndead))
	if per := d.Casts[mushroom] / d.Casts[decay]; per < 4.9 || per > 5.1 {
		t.Errorf("%.1f Mushrooms for each Decay on seven enemies, want five", per)
	}
}

// Nature Against Nature raises Widow's Kiss by its share for each Nerubian Sting on the target.
func TestNatureAgainstNature(t *testing.T) {
	// It is the other one of its choice than Every takes.
	with := class.Others(t, venomancer.SpecStalking)
	without := func(ti *coac.TalentInfo) bool {
		for _, rank := range ti.Ranks {
			if rank.Spell == 680871 {
				return false
			}
		}
		return with(ti)
	}
	rotation := func(take Take) Fight {
		return Run(t, Priority(class.Build(t, venomancer.SpecStalking, take), Line{ID: sting, Missing: true}, Cast(bite)), 20)
	}
	if got := rotation(with).Each(kiss) / rotation(without).Each(kiss); got < 1.03 {
		t.Errorf("Nature Against Nature raises Widow's Kiss by %.3f", got)
	}
}

// Every third Venom Fang is Widow's Kiss, which hastens the character.
func TestWidowsKiss(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecStalking, Every), Cast(bite)), 20)
	if !Near(f.Casts[kiss], f.Casts[bite]/2, 0.08) || f.Uptime[kissHaste] == 0 {
		t.Errorf("%.1f Widow's Kisses and %.1f Venom Fangs, want one for two", f.Casts[kiss], f.Casts[bite])
	}
}

// A spell takes Brood Marks, and needs some.
func TestWidowmaker(t *testing.T) {
	build := class.Build(t, venomancer.SpecStalking, Only(804961))
	f := Run(t, Priority(build, Line{ID: widow, Stacked: marks, AtLeast: 5}, Cast(bite)), 20)
	if per := f.Landed(bite) / f.Casts[widow]; per < 4.9 || per > 6 {
		t.Errorf("%.2f Venom Fangs for each Widowmaker, want five", per)
	}
	if none := Run(t, Priority(build, Cast(widow)), 5); none.Casts[widow] != 0 {
		t.Errorf("%.1f Widowmakers with no Brood Mark", none.Casts[widow])
	}
}

// Withering Venom's seven ticks deal one, two, three and more times the first, and end with Corrosive Toxin.
func TestWitheringVenom(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecStalking, Only(706962, 807243)), Line{ID: withering, Missing: true}), 20)
	if per := f.Landed(withering) / f.Casts[withering]; per < 6.5 || per > 8 {
		t.Errorf("%.2f ticks for each Withering Venom, want seven", per)
	}
	if f.Casts[toxin] < f.Casts[withering]-f.Misses[withering]-1.5 {
		t.Errorf("%.1f Corrosive Toxins for %.1f Withering Venoms", f.Casts[toxin], f.Casts[withering])
	}
	if per := f.Damage[withering] / f.Casts[withering]; per < 10000 {
		t.Errorf("%.0f damage for each, want 28 times the first tick", per)
	}
}

// A spider's spells need the spider.
func TestForms(t *testing.T) {
	if f := Run(t, Priority(class.Build(t, venomancer.SpecVizier, Every), Cast(trap), Cast(bite), Cast(hivebreak), Cast(bolt)), 5); f.Casts[trap]+f.Casts[bite]+f.Casts[hivebreak] != 0 {
		t.Error("a healer bites")
	}
}

// A Venomancer fights in the Spider or Beetle Form switched on in the planner, else in its spec's; a travel form
// changes nothing.
func TestFightsInTheLinksForm(t *testing.T) {
	in := func(spec int, buff string) Fight {
		c := class
		c.Buffs += buff
		return Run(t, Priority(c.Build(t, spec, Every), Cast(bite), Cast(hivebreak), Cast(bolt)), 3)
	}
	if f := in(venomancer.SpecRot, "_800841s-1"); f.Casts[bite] == 0 || f.Casts[hivebreak] != 0 {
		t.Errorf("Rot in Spider Form bites %.1f times and breaks %.1f", f.Casts[bite], f.Casts[hivebreak])
	}
	if f := in(venomancer.SpecStalking, "_803183s-1"); f.Casts[bite] != 0 || f.Casts[hivebreak] == 0 {
		t.Errorf("Stalking in Beetle Form bites %.1f times and breaks %.1f", f.Casts[bite], f.Casts[hivebreak])
	}
	if f := in(venomancer.SpecStalking, "_520307s-1"); f.Casts[bite] == 0 {
		t.Error("Stalking in Venomwing Form doesn't bite")
	}
}

// Brood Trap hatches two Spiderlings, whose bites bring the Venoms.
func TestBroodTrap(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecStalking, None), Cast(trap)), 5)
	if per := f.Casts[spiders] / f.Casts[trap]; per < 12 || per > 14.1 {
		t.Errorf("%.1f bites for each Brood Trap, want fourteen", per)
	}
}

// Hivebreak brings the Venoms, and Claw Strike the Rage for it.
func TestHivebreak(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecFortitude, None), Cast(hivebreak), Cast(claw)), 20)
	if f.Casts[hivebreak] < 40 || f.Damage[blight] == 0 {
		t.Errorf("%.1f Hivebreaks, with %.0f damage of Blight Venom", f.Casts[hivebreak], f.Damage[blight])
	}
}

// Expulsion ticks five times, and twenty after Molt.
func TestExpulsion(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, venomancer.SpecFortitude, Only(805094)), Line{ID: expulsion, Missing: true}, Cast(claw)), 20)
	molted := Run(t, Priority(class.Build(t, venomancer.SpecFortitude, Only(805094, 805102)), Cast(molt), Line{ID: expulsion, Missing: true}, Cast(claw)), 20)
	if per := plain.Landed(expulsion) / plain.Casts[expulsion]; per < 4.5 || per > 6.2 {
		t.Errorf("%.2f ticks for each Expulsion, want five", per)
	}
	if molted.Landed(expulsion)/molted.Casts[expulsion] <= plain.Landed(expulsion)/plain.Casts[expulsion] {
		t.Error("Molt doesn't have Expulsion last longer")
	}
}

// Barbed Stinger is thrown, and ripped out once it's worth the most.
func TestBarbedStinger(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecFortitude, Only(803196)), Cast(stinger)), 10)
	if f.Casts[rip] == 0 || f.Casts[rip] > f.Casts[stinger]/2+0.6 {
		t.Errorf("%.1f ripped out of %.1f casts, want half", f.Casts[rip], f.Casts[stinger])
	}
}

// Locust Swarm leeches five times, and Chitin Rush leaves Wicked Poison with Wicked Barbs.
func TestLocustsAndBarbs(t *testing.T) {
	f := Run(t, Priority(class.Build(t, venomancer.SpecFortitude, Only(560247, 504402)), Cast(locust), Cast(rush), Cast(claw)), 10)
	if per := f.Casts[locusts] / f.Casts[locust]; per < 4.5 || per > 5.01 {
		t.Errorf("%.2f waves for each Locust Swarm, want five", per)
	}
	if f.Damage[wicked] == 0 {
		t.Error("no Wicked Poison from Chitin Rush")
	}
}

// Rotpriest doubles the bonus of a spell's crits.
func TestRotpriest(t *testing.T) {
	f := func(talents ...int) Fight {
		return Run(t, Priority(class.Build(t, venomancer.SpecRot, Only(talents...)), Cast(bolt)), 300)
	}
	plain, priest := f(), f(706209)
	crits := plain.Crits[bolt] / plain.Landed(bolt)
	want := (1 + crits) / (1 + crits/2)
	if got := priest.Damage[bolt] / priest.Landed(bolt) / (plain.Damage[bolt] / plain.Landed(bolt)); !Near(got, want, 0.02) {
		t.Errorf("Venom Bolt deals %.3f times as much, want %.3f with %.2f of them crits", got, want, crits)
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// Serpent Lord's Amulet lasts 15 sec: a fifth of spell haste, and half the mana costs.
func TestSerpentLordsAmulet(t *testing.T) {
	lines := []Line{Cast(800914), Cast(bolt)}
	with := Run(t, Priority(class.Build(t, venomancer.SpecVizier, Only(800914)), lines...), 20)
	without := Run(t, Priority(class.Build(t, venomancer.SpecVizier, None), lines...), 20)
	if !Near(with.Uptime[800914], 15*with.Casts[800914], 0.02) || with.Casts[bolt] <= without.Casts[bolt] {
		t.Errorf("the Amulet is up %.0f sec for %.1f casts, with %.1f Venom Bolts and %.1f without", with.Uptime[800914], with.Casts[800914], with.Casts[bolt], without.Casts[bolt])
	}
}
