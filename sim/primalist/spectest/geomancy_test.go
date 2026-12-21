package spectest

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/primalist"
)

// The spells a Geomancer's rotation names, at level 60, and what they bring.
const (
	geodeBarrage, geodeStone, stoneshard = 502776, 803138, 681536
	seismicCrash, seismicSpike, tremor   = 503264, 582532, 681114
	terrasurge, lithicLance              = 574162, 681251
	eruption, magmaGeode, magmaFissure   = 802335, 803140, 803829
	golemForm, earthquake                = 805335, 520745
	earthshaping, heavyEarth, heavyHit   = 680441, 560142, 561198
	volcanicBlast, crag, geode           = 681353, 302590, 804002
	therazanesRage                       = 503736
)

const iterations = 60

// plays has a character of the spec with the talents cast the lines.
func plays(t *testing.T, spec int, take classtest.Take, lines ...classtest.Line) classtest.Fight {
	t.Helper()
	return classtest.Run(t, classtest.Priority(build(t, spec, take), lines...), iterations)
}

// per is what each hit of the spell deals.
func per(f classtest.Fight, id int32) float64 { return f.Damage[id] / f.Landed(id) }

// kit is the spells of a character of the spec with only these talents.
func kit(spec int, talents ...int) *classkit.Kit {
	webdata.Load()
	return classkit.Bare(primalist.ClassID, spec, familyPrimalist, talents...)
}

const familyPrimalist = 37

// The server's runs measured what 20,000 spell power adds to these. Its tuning of the class takes 15% off each, and the
// test dummy's armor another 8.8% off the Physical ones.
func TestGeomancysShares(t *testing.T) {
	const tuning, armor, power = 0.85, 0.912, 20000.0
	k := kit(primalist.GeomancySpecID)
	for _, want := range []struct {
		name     string
		spell, i int
		periodic bool
		times    float64
		added    float64
	}{
		{"Stoneshard", stoneshard, 0, false, armor, 16418 - 907},
		{"Seismic Tremor", tremor, 0, false, armor, 9744 - 463},
		{"Lithic Lance", lithicLance, 0, false, armor, 28757 - 837},
		{"Geode Barrage's three stones", geodeStone, 0, false, 3 * armor, 17430 - 678},
		{"a Crag", crag, 0, false, armor, 15830 - 365},
		{"a Magma Geode", magmaGeode, 0, false, 1, (10788 - 588) / 3},
		{"Magma Fissure", magmaFissure, 0, false, 1, 18930 - 1930},
		// live-2026-12-20 (c4ea300fe) set Earthquake's row back to 30% of spell power a tick.
		{"Earthquake's four ticks", earthquake, 0, true, 4, 4 * 0.3 * power * tuning},
	} {
		share, _ := k.Ability(want.spell).Coefficients(want.i, want.periodic)
		if got := share * power * tuning * want.times; math.Abs(got-want.added) > want.added*0.02 {
			t.Errorf("20,000 spell power adds %.0f to %s, want %.0f", got, want.name, want.added)
		}
	}
}

// What talents change about the spells.
func TestGeomancysTalentsValues(t *testing.T) {
	share := func(talent, spell int) float64 {
		sp, _ := kit(primalist.GeomancySpecID, talent).Ability(spell).Coefficients(0, false)
		return sp
	}
	mods := func(talent, spell, op int, of float64) float64 {
		return kit(primalist.GeomancySpecID, talent).Ability(spell).Mods.Apply(op, of)
	}
	for _, want := range []struct {
		name      string
		got, want float64
	}{
		{"Stoneshard with Stone Tosser", share(680862, stoneshard), 1.25},
		{"Lithic Lance with Stone Tosser", share(680862, lithicLance), 2.25},
		{"Lithic Lance with One With The Earth", kit(primalist.GeomancySpecID, 704402).Ability(lithicLance).DamageMultiplier(false), 1.25},
		{"Stoneshard's cast with Whispers of the Earth", mods(681494, stoneshard, coac.SpellModCastingTime, 2000), 1700},
		{"Seismic Tremor's time with Everlasting Rage", mods(561190, tremor, coac.SpellModDuration, 24000), 30000},
		{"the time between its ticks", mods(561190, tremor, coac.SpellModActivationTime, 3000), 2700},
		{"its Rage with Trembling Rage, in tenths", kit(primalist.GeomancySpecID, 560135).Value(681280, 0), 30},
		{"Earthquake's time with Tectonic Power", mods(707810, earthquake, coac.SpellModDuration, 9000), 12000},
		{"Earthquake's ticks with Tectonic Power", kit(primalist.GeomancySpecID, 707810).Ability(earthquake).DamageMultiplier(true), 1.25},
		{"Eruption's cooldown with Magmatism", mods(706174, eruption, coac.SpellModCooldown, 30000), 15000},
	} {
		if math.Abs(want.got-want.want) > 1e-6 {
			t.Errorf("%s: %g, want %g", want.name, want.got, want.want)
		}
	}
}

// Earthshaping comes from the Seismic spells, and lasts 20 sec however much more of it comes: 4 sec more for each with
// Nature's Will.
func TestEarthshaping(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(seismicSpike)}
	f := plays(t, primalist.GeomancySpecID, classtest.None, lines...)
	// A Spike every 8 sec: the stacks go every 20 sec, and the next Spike brings them back 4 sec later.
	if up := f.Uptime[earthshaping]; up < 220 || up > 280 {
		t.Errorf("Earthshaping is up %.0f sec of 300, want it to lapse now and again", up)
	}
	if longer := plays(t, primalist.GeomancySpecID, classtest.Only(560140), lines...); longer.Uptime[earthshaping] < f.Uptime[earthshaping]+10 {
		t.Errorf("Earthshaping is up %.0f sec with Nature's Will, %.0f without", longer.Uptime[earthshaping], f.Uptime[earthshaping])
	}
}

// A fifth of what generates Earthshaping turns the next Geode Barrage into a Lithic Lance.
func TestLithicLance(t *testing.T) {
	f := plays(t, primalist.GeomancySpecID, classtest.None, classtest.Cast(geodeBarrage), classtest.Cast(therazanesRage))
	if f.Casts[lithicLance] < 2 {
		t.Fatalf("%.1f Lithic Lances", f.Casts[lithicLance])
	}
	stones := f.Landed(geodeStone)
	if share := f.Casts[lithicLance] / (stones + f.Casts[lithicLance]); share < 0.08 || share > 0.21 {
		t.Errorf("%.2f Lithic Lances for each gain of Earthshaping, want a little under 0.20", share)
	}
	if per(f, lithicLance) < 3*per(f, geodeStone) {
		t.Errorf("a Lithic Lance deals %.0f and a stone %.0f", per(f, lithicLance), per(f, geodeStone))
	}
}

// Terrasurge always crits a target with Seismic Tremor with Therazane's Might, takes all the Earthshaping with Heavy Earth,
// and refreshes Golem Form.
func TestTerrasurge(t *testing.T) {
	lines := []classtest.Line{
		classtest.Cast(therazanesRage), classtest.Cast(golemForm), {ID: tremor, Missing: true}, classtest.Cast(terrasurge),
		classtest.Cast(seismicCrash), classtest.Cast(stoneshard), classtest.Cast(geodeBarrage),
	}
	might := plays(t, primalist.GeomancySpecID, classtest.Only(680442, 681119, 805336, 805335), lines...)
	if might.Casts[terrasurge] < 5 || might.Hits[terrasurge] > 0.3*might.Crits[terrasurge] {
		t.Errorf("%.1f hits and %.1f crits of Terrasurge with Therazane's Might", might.Hits[terrasurge], might.Crits[terrasurge])
	}
	heavy := plays(t, primalist.GeomancySpecID, classtest.Only(680442, 681119, 805336, 805335, 706160), lines...)
	if heavy.Uptime[heavyEarth] < 40 || heavy.Damage[heavyHit] == 0 {
		t.Errorf("Heavy Earth is up %.0f sec and deals %.0f", heavy.Uptime[heavyEarth], heavy.Damage[heavyHit])
	}
	if heavy.Uptime[golemForm] < might.Uptime[golemForm]+5 {
		t.Errorf("Golem Form is up %.0f sec with Heavy Earth, %.0f without", heavy.Uptime[golemForm], might.Uptime[golemForm])
	}
	if heavy.Uptime[earthshaping] > might.Uptime[earthshaping]-20 {
		t.Errorf("Earthshaping is up %.0f sec with Heavy Earth, %.0f without", heavy.Uptime[earthshaping], might.Uptime[earthshaping])
	}
}

// Eruption throws two Magma Geodes and one more for each Earthshaping, and needs some.
func TestEruption(t *testing.T) {
	alone := plays(t, primalist.GeomancySpecID, classtest.Only(802335), classtest.Cast(eruption))
	if alone.Casts[eruption] > 0 {
		t.Errorf("%.1f Eruptions with no Earthshaping", alone.Casts[eruption])
	}
	f := plays(t, primalist.GeomancySpecID, classtest.Only(802335), classtest.Line{ID: eruption, Stacked: earthshaping, AtLeast: 10},
		classtest.Cast(therazanesRage), classtest.Cast(seismicCrash), classtest.Cast(geodeBarrage))
	if geodes := f.Casts[magmaGeode] / f.Casts[eruption]; geodes < 8 || geodes > 17 {
		t.Errorf("%.1f Magma Geodes for each Eruption with 10 Earthshaping or more, want 12 to 17 less its misses", geodes)
	}
}

// A copy of two fifths of each Physical or Nature crit, which nothing raises but PvE Power.
func TestVolcanicBlast(t *testing.T) {
	f := plays(t, primalist.GeomancySpecID, classtest.Only(680451), classtest.Cast(therazanesRage), classtest.Cast(geodeBarrage))
	crits := f.Crits[geodeStone] + f.Crits[lithicLance]
	if f.Casts[volcanicBlast] < 5 || math.Abs(f.Casts[volcanicBlast]-crits) > 0.05*crits+0.5 {
		t.Errorf("%.1f blasts for %.1f crits", f.Casts[volcanicBlast], crits)
	}
}

// Taking a talent away that gives damage loses some. The margin is for the dice of so few fights.
func TestGeomancysTalentsAddDamage(t *testing.T) {
	lines := []classtest.Line{
		classtest.Cast(golemForm), classtest.Cast(therazanesRage), {ID: tremor, Missing: true},
		{ID: geodeBarrage, Aura: 807048}, {ID: eruption, Stacked: earthshaping, AtLeast: 12}, {ID: terrasurge, Stacked: earthshaping, AtLeast: 12},
		classtest.Cast(seismicCrash), classtest.Cast(stoneshard), classtest.Cast(geodeBarrage), {ID: earthquake, Missing: true},
	}
	run := func(take classtest.Take) float64 {
		return classtest.Run(t, classtest.Priority(build(t, primalist.GeomancySpecID, take), lines...), 100).DPS
	}
	all := run(classtest.Every)
	for _, talent := range []int{681119, 800185, 560154, 704402, 680451, 805335, 560140, 805336, 680862, 680476, 300697, 680439, 802335, 560156, 706208} {
		if without := run(classtest.But(talent)); without >= all*1.002 {
			t.Errorf("without %d: %.0f DPS, %.0f with it", talent, without, all)
		}
	}
}

// Seismic Tremor's ticks count 55% of Nature spell power, which the sim has as spell power (live-2026-12-20).
func TestTremorTicksCountSpellPower(t *testing.T) {
	const more = 1000.0
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(build(t, primalist.GeomancySpecID, classtest.Only(680442)), nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	sim.Reset()
	p := sim.Raid.Parties[0].Players[0].(*primalist.Primalist)
	if p.SeismicTremor == nil {
		t.Fatal("no Seismic Tremor")
	}
	target := sim.Encounter.TargetUnits[0]
	dot := p.SeismicTremor.Dot(target)
	dot.Apply(sim)
	before := dot.SnapshotBaseDamage
	p.AddStatDynamic(sim, stats.SpellPower, more)
	dot.Apply(sim)
	if got := (dot.SnapshotBaseDamage - before) / more; math.Abs(got-0.55) > 0.01 {
		t.Errorf("a tick holds %.3f of spell power, want 0.55", got)
	}
}
