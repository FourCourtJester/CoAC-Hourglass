package pyromancer_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/pyromancer"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	flare      = 502018
	explode    = 570750
	blaze      = 572160
	ignite     = 502029
	lava       = 503237
	neltharion = 572622
	invocation = 802119
	eruption   = 800103
	meteor     = 502056
	maw        = 502112
	firefall   = 572890
	echo       = 567590
	wrath      = 802173
	aspectHit  = 503864
	infernus   = 706874
	scorched   = 680962
	pyroclasm  = 520019
	pyroBurn   = 520826
	firedUp    = 704823
	ember      = 807533
	pillar     = 807410
)

// A hundred Heat is an Ember, and Explode takes one: five Flare Bolts of 20 Heat for each.
func TestHeatMakesEmbers(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(explode), Cast(flare)), 20)
	if per := f.Casts[flare] / f.Casts[explode]; per < 4.9 || per > 6 {
		t.Errorf("an Explode for every %.1f Flare Bolts, want five", per)
	}
	none := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(explode)), 5)
	if none.Casts[explode] != 0 {
		t.Errorf("%.1f Explodes with no Heat", none.Casts[explode])
	}
}

// Lava Shard gives an Ember, and a burn with Infernus.
func TestLavaShard(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(explode), Cast(lava)), 20)
	if !Near(f.Casts[explode], f.Casts[lava], 0.06) || f.Landed(infernus) < 60 {
		t.Errorf("%.1f Explodes for %.1f Lava Shards, with %.0f ticks of Infernus", f.Casts[explode], f.Casts[lava], f.Landed(infernus))
	}
	// It crits at the character's Fire spell crit, as Flare Bolt does (since live-2026-12-20).
	f = Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(explode), Cast(lava), Cast(flare)), 200)
	shard, bolt := f.Crits[lava]/f.Landed(lava), f.Crits[flare]/f.Landed(flare)
	if shard < 0.05 || !Near(shard, bolt, 0.25) {
		t.Errorf("%.3f of Lava Shards crit and %.3f of Flare Bolts", shard, bolt)
	}
}

// Draconic Invocation fills the Embers.
func TestInvocation(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(invocation), Cast(explode)), 5)
	if f.Casts[invocation] != 2 || f.Casts[explode] != 10 {
		t.Errorf("%.1f Explodes from %.1f Invocations, want five each", f.Casts[explode], f.Casts[invocation])
	}
}

// Eruption makes 150 Heat in its 15 sec.
func TestEruption(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(eruption), Cast(explode)), 5)
	// Three Eruptions are 450 Heat.
	if f.Casts[eruption] != 3 || f.Casts[explode] != 4 || f.Uptime[eruption] < 44 || f.Uptime[eruption] > 46 {
		t.Errorf("%.1f Explodes from %.1f Eruptions, up for %.0f s", f.Casts[explode], f.Casts[eruption], f.Uptime[eruption])
	}
}

// Blaze ticks as it's cast and every 3 sec: six times in its 15.
func TestBlazeTicksAtOnce(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(lava), Line{ID: blaze, Missing: true}), 50)
	if ticks := f.Landed(blaze) / (f.Casts[blaze] - f.Misses[blaze]); ticks < 5.5 || ticks > 6.1 {
		t.Errorf("%.2f ticks for each Blaze, want six", ticks)
	}
}

// Meteor, Firefall and Flames of Neltharion strike as many enemies as they say.
func TestAreas(t *testing.T) {
	for _, want := range []struct {
		name   string
		spell  int32
		talent []int
		spec   int
		most   float64
	}{
		{"Meteor", meteor, []int{500135}, pyromancer.SpecDraconic, 8},
		{"Firefall", firefall, []int{801905}, pyromancer.SpecDraconic, 8},
		{"Flames of Neltharion", neltharion, nil, pyromancer.SpecDraconic, 3},
	} {
		f := RunOn(t, Priority(class.Build(t, want.spec, Only(want.talent...)), Cast(want.spell), Cast(invocation)), 5, Enemies(12, proto.MobType_MobTypeHumanoid))
		if got := (f.Landed(want.spell) + f.Misses[want.spell]) / f.Casts[want.spell]; !Near(got, want.most, 0.01) {
			t.Errorf("%s strikes %.1f of twelve, want %.0f", want.name, got, want.most)
		}
	}
}

// Fired Up! has Explode come at once, and its Ember back 40% of the time.
func TestFiredUp(t *testing.T) {
	build := class.Build(t, pyromancer.SpecIncineration, Only(704823))
	with := Run(t, Priority(build, Cast(invocation), Line{ID: firedUp, Stacked: ember, AtLeast: 1}, Line{ID: explode, Aura: firedUp}), 200)
	// Ten Embers, each spent giving two thirds of one back in the end.
	if got := with.Casts[explode]; got < 14 || got > 18 {
		t.Errorf("%.1f Explodes from ten Embers, want 16 or so", got)
	}
}

// Scorched deals 30% of an Explode's crits again, and PvE Power's share of that.
func TestScorched(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, None), Cast(explode), Cast(flare)), 400)
	crits := f.Damage[explode] * 1.5 * f.Crits[explode] / (1.5*f.Crits[explode] + f.Hits[explode])
	if got := f.Damage[scorched] / crits; got < 0.27 || got > 0.40 {
		t.Errorf("Scorched deals %.0f%% of the crits, want 30%% and PvE Power's", 100*got)
	}
}

// Pyroclasm takes the burns off its target and deals more than they would have.
func TestPyroclasm(t *testing.T) {
	const talent = 520019
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, Only(talent, 800791)), Cast(lava), Line{ID: pyroclasm, Debuff: ignite}, Line{ID: ignite, Missing: true}), 50)
	if f.Casts[pyroclasm] < 4 || !Near(f.Landed(pyroBurn), 5*f.Casts[pyroclasm], 0.08) {
		t.Errorf("%.1f ticks for %.1f Pyroclasms, want five each", f.Landed(pyroBurn), f.Casts[pyroclasm])
	}
	if each := f.Damage[pyroBurn] / f.Casts[pyroclasm]; each < 2100 {
		t.Errorf("each deals %.0f, want its own 2,100 at least", each)
	}
}

// With Lighting the Fuse, Pyroclasm's ticks crit as the character's spells do (since live-2026-12-20).
func TestPyroclasmCrits(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, Only(520019, 800791, 807509)), Cast(lava), Line{ID: pyroclasm, Debuff: ignite}, Line{ID: ignite, Missing: true}), 100)
	if got := f.Crits[pyroBurn] / f.Landed(pyroBurn); got < 0.06 {
		t.Errorf("%.3f of Pyroclasm's ticks crit with Lighting the Fuse", got)
	}
}

// Pyromaniac's crit reaches every spender and what it brings, Blaze among them (since live-2026-12-20).
func TestPyromaniac(t *testing.T) {
	blazing := func(take ...int) float64 {
		f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, Only(take...)), Cast(lava), Line{ID: blaze, Missing: true}, Cast(flare)), 200)
		return f.Crits[blaze] / f.Landed(blaze)
	}
	if without, with := blazing(807509), blazing(807509, 500166); with-without < 0.03 {
		t.Errorf("%.3f of Blaze's ticks crit with Pyromaniac and %.3f without", with, without)
	}
}

// Pillar of Flame deals both its effects to its target, and the second to those near (since live-2026-12-20).
func TestPillarOfFlame(t *testing.T) {
	build := func() *proto.Player {
		return Priority(class.Build(t, pyromancer.SpecIncineration, Only(805496)), Cast(pillar), Cast(flare))
	}
	alone := Run(t, build(), 100).Each(pillar)
	near := RunOn(t, build(), 100, Enemies(2, proto.MobType_MobTypeHumanoid)).Each(pillar) - alone
	if alone < near*1.1 {
		t.Errorf("Pillar deals %.0f to its target and %.0f to one near", alone, near)
	}
}

// Flames of the Firelord's short Eruption doesn't cut a longer one short (since live-2026-12-20).
func TestFirelord(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, Only(538441)), Cast(eruption), Line{ID: blaze, Missing: true}, Cast(lava), Cast(flare)), 1000)
	// 64.4% when it did.
	if f.Uptime[eruption] < 65.2 {
		t.Errorf("Eruption up %.1f%% with Flames of the Firelord, want 66", f.Uptime[eruption])
	}
}

// A Draconic's Explode is Echo of Nozdormu, which strikes again a third of the time and inflicts Dragon's Wrath.
func TestEchoOfNozdormu(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecDraconic, None), Cast(explode), Cast(flare)), 300)
	if f.Casts[explode] != 0 || f.Casts[echo] < 10 {
		t.Errorf("%.1f Explodes and %.1f Echoes", f.Casts[explode], f.Casts[echo])
	}
	landed := f.Landed(echo)
	// A third of them bring a strike, and each strike that lands has a 33% chance for each of the three left in its
	// pool, until the pool is spent or none is on its way (since live-2026-12-20).
	if got := f.Casts[aspectHit] / landed; got < 0.70 || got > 0.92 {
		t.Errorf("Aspect of Time strikes %.2f times an Echo, want 0.81", got)
	}
	if direct := landed + f.Landed(flare); !Near(f.Casts[wrath], direct, 0.02) {
		t.Errorf("%.0f Dragon's Wraths for %.0f hits", f.Casts[wrath], direct)
	}
}

// Echo of Nozdormu takes 5% off every cooldown, so Destroyer's Maw comes more often the more there are.
func TestEchoCutsCooldowns(t *testing.T) {
	const talent = 802107
	with := Run(t, Priority(class.Build(t, pyromancer.SpecDraconic, Only(talent)), Cast(maw), Cast(explode), Cast(flare)), 20)
	without := Run(t, Priority(class.Build(t, pyromancer.SpecDraconic, Only(talent)), Cast(maw), Cast(flare)), 20)
	if with.Casts[maw] <= without.Casts[maw] {
		t.Errorf("%.1f Maws with Echoes and %.1f without", with.Casts[maw], without.Casts[maw])
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// Incinerator gives 45 spell penetration at level 60, as the server's runs measured, whatever the data counts of it, and the
// debuffs of Melting Point and Draconic Tempest take nothing from the character's own stats. Melting Point's own 3% crit
// stays.
func TestPyromancersSheet(t *testing.T) {
	// Every Incineration Pyromancer has Incinerator, and the gear has no spell penetration.
	if got := Stat(t, class.Build(t, pyromancer.SpecIncineration, None), proto.Stat_StatSpellPenetration); got != 45 {
		t.Errorf("%g spell penetration with Incinerator, want 45", got)
	}
	for _, want := range []struct {
		name   string
		spec   int
		talent int
		stat   proto.Stat
		gives  float64
	}{
		{"Melting Point", pyromancer.SpecIncineration, 300757, proto.Stat_StatSpellCrit, 3 * core.CritRatingPerCritChance},
		{"Draconic Tempest", pyromancer.SpecDraconic, 802170, proto.Stat_StatSpellHit, 0},
	} {
		with := Stat(t, class.Build(t, want.spec, Only(want.talent)), want.stat)
		if got := with - Stat(t, class.Build(t, want.spec, None), want.stat); got < want.gives-0.01 || got > want.gives+0.01 {
			t.Errorf("%s adds %g to %v, want %g", want.name, got, want.stat, want.gives)
		}
	}
}

// Volcanic Shell is cast for its Heat, every two minutes.
func TestVolcanicShell(t *testing.T) {
	f := Run(t, Priority(class.Build(t, pyromancer.SpecIncineration, Only(805477)), Cast(807622), Cast(flare)), 5)
	if f.Casts[807622] < 2.5 || f.Casts[807622] > 3 {
		t.Errorf("%.1f Volcanic Shells in five minutes, want 3", f.Casts[807622])
	}
}
