package witchhunter_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/witchhunter"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	dawn        = 574343
	darkslayer  = 681203
	shadowblast = 680269
	pommel      = 680515
	caltrops    = 503679
	caltrop     = 504447
	trap        = 680238
	trapped     = 681177
	scourge     = 681455
	scourgeHit  = 681457
	regen       = 500094
	mark        = 804068

	witchbane = 574320
	shot      = 704342
	seeking   = 807284
	damnation = 520217
	tormentor = 501349
	frenzy    = 805751
	spin      = 805753
	dash      = 520670
	collect   = 504687
	extra     = 500159

	whistle   = 801343
	unleash   = 807933
	call      = 802273
	leap      = 706332
	quickdraw = 806851
	six       = 807527
	rage      = 567570
	cleave    = 562030
	flock     = 562025
	flockHit  = 520271
	crows     = 500564

	dusk       = 802258
	duskOff    = 803502
	edge       = 802434
	edgeMain   = 803357
	edgeOff    = 803517
	stake      = 681350
	stopped    = 681295
	sin        = 803422
	sinHit     = 802850
	question   = 807262
	torchlight = 503662
	pure       = 681415
	wicked     = 681524
	flourish   = 805365
	wave       = 807762

	noctis    = 680615
	brand     = 680517
	march     = 681217
	marchHit  = 681094
	destroyed = 680532
	vampiric  = 802276
	vampRage  = 686020
	desecrate = 681211
)

// The character has Rage beside its mana: swings give it, and Dawn Blade costs 30.
func TestRage(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecBlackKnight, None), Cast(dawn)), 20)
	if f.Casts[dawn] < 20 || f.Casts[dawn] > 190 {
		t.Errorf("%.1f Dawn Blades on the Rage of swings", f.Casts[dawn])
	}
}

// Shadow Trap ticks four times, and Scourge Trap is for demons and undead alone.
func TestTraps(t *testing.T) {
	build := class.Build(t, witchhunter.SpecInquisition, Only(680238))
	demon := RunOn(t, Priority(build, Cast(trap), Cast(scourge)), 10, Enemies(1, proto.MobType_MobTypeDemon))
	human := RunOn(t, Priority(build, Cast(trap), Cast(scourge)), 10, Enemies(1, proto.MobType_MobTypeHumanoid))
	if per := demon.Landed(trapped) / demon.Casts[trap]; per < 3.2 || per > 4.01 {
		t.Errorf("%.2f ticks for each Shadow Trap, want four but for the last", per)
	}
	if demon.Damage[scourgeHit] == 0 || human.Damage[scourgeHit] != 0 {
		t.Errorf("Scourge Trap deals %.0f to a demon and %.0f to a human", demon.Damage[scourgeHit], human.Damage[scourgeHit])
	}
}

// A Witch Hunter that fights from afar can't put a trap under its target without Trap Launcher.
func TestTrapsFromAfar(t *testing.T) {
	build := class.Build(t, witchhunter.SpecBoltslinger, Only(680238))
	without := Run(t, Priority(build, Cast(scourge), Cast(darkslayer)), 5)
	with := Run(t, Priority(build, Cast(802272), Cast(scourge), Cast(darkslayer)), 5)
	if without.Damage[scourgeHit] != 0 || with.Damage[scourgeHit] == 0 {
		t.Errorf("Scourge Trap deals %.0f without Trap Launcher and %.0f with it", without.Damage[scourgeHit], with.Damage[scourgeHit])
	}
}

// Every caltrop goes off under the target.
func TestCaltrops(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecInquisition, None), Cast(caltrops)), 5)
	if f.Casts[caltrop] != 12*f.Casts[caltrops] {
		t.Errorf("%.0f caltrops for %.0f casts", f.Casts[caltrop], f.Casts[caltrops])
	}
}

// Witchbane is five shots, in two seconds with Rapid and three without.
func TestWitchbane(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(800165)), Cast(regen), Cast(witchbane)), 20)
	if per := plain.Casts[shot] / plain.Casts[witchbane]; per < 4.9 || per > 5.01 {
		t.Errorf("%.2f shots for each Witchbane, want five", per)
	}
}

// Damnation needs a dying target, and deals more for the Rage it takes.
func TestDamnation(t *testing.T) {
	build := class.Build(t, witchhunter.SpecBoltslinger, Only(520062))
	f := Run(t, Priority(build, Cast(regen), Cast(damnation), Cast(darkslayer)), 50)
	if f.Casts[damnation] < 5 || f.Casts[damnation] > 60 {
		t.Errorf("%.1f Damnations in the last 35%% of the fight", f.Casts[damnation])
	}
	if per := f.Damage[damnation] / f.Landed(damnation); per < 900 {
		t.Errorf("a Damnation deals %.0f", per)
	}
}

// Auto Shot's damage gives Rage, about four for a shot of 250, so Damnation has Rage to take with nothing else.
func TestAutoShotRage(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(520062)), Cast(damnation)), 50)
	if f.Casts[damnation] < 10 {
		t.Errorf("%.1f Damnations on Auto Shot's Rage", f.Casts[damnation])
	}
	if per := f.Damage[damnation] / f.Landed(damnation); per < 1300 {
		t.Errorf("a Damnation deals %.0f on Auto Shot's Rage", per)
	}
}

// Bounty Hunter has Heartseeking Bolt collect once for what Darkslayer left.
func TestBountyHunter(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(805754, 805773)), Cast(seeking), Cast(darkslayer)), 50)
	if f.Casts[collect] == 0 || f.Casts[collect] > f.Casts[seeking] {
		t.Errorf("%.1f bounties for %.1f Heartseeking Bolts", f.Casts[collect], f.Casts[seeking])
	}
}

// Bolt and Dash has a 45 sec cooldown, whatever Dead and Gone says, and leaves Heartseeking Bolt ready.
func TestBoltAndDash(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Every), Cast(dash), Cast(seeking)), 10)
	if f.Casts[dash] > 7.1 || f.Casts[seeking] < 35 {
		t.Errorf("%.1f Bolt and Dashes and %.1f Heartseeking Bolts", f.Casts[dash], f.Casts[seeking])
	}
}

// Twilight Frenzy is ten shots, and twenty with Everything You Have.
func TestTwilightFrenzy(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(805751)), Cast(regen), Cast(frenzy)), 10)
	more := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(805751, 503680)), Cast(regen), Cast(frenzy)), 10)
	if per := plain.Casts[spin] / plain.Casts[frenzy]; per < 9 || per > 10.01 {
		t.Errorf("%.1f shots for each Twilight Frenzy, want ten", per)
	}
	if per := more.Casts[spin] / more.Casts[frenzy]; per < 19 || per > 25 {
		t.Errorf("%.1f shots with Everything You Have, want twenty and 15%% of them again", per)
	}
}

// Each shot of Twilight Frenzy is for twelve enemies, as the server's pulse is outside a battleground.
func TestTwilightFrenzyEnemies(t *testing.T) {
	build := class.Build(t, witchhunter.SpecBoltslinger, Only(805751))
	f := RunOn(t, Priority(build, Cast(regen), Cast(frenzy)), 5, Enemies(14, proto.MobType_MobTypeBeast))
	if per := (f.Landed(spin) + f.Misses[spin]) / f.Casts[spin]; per < 11.5 || per > 12.01 {
		t.Errorf("each shot of Twilight Frenzy is for %.1f of 14 enemies, want twelve", per)
	}
}

// Boltslinger shoots again a quarter of the time.
func TestBoltslinger(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, None), Cast(darkslayer)), 50)
	if share := f.Casts[extra] / (f.Landed(0) + f.Landed(darkslayer)); share < 0.20 || share > 0.30 {
		t.Errorf("%.2f more shots for each, want 0.25", share)
	}
}

// The Shadowhound bites and leaps by itself, and the hounds called leap with two strikes each.
func TestHounds(t *testing.T) {
	alone := Run(t, Priority(class.Build(t, witchhunter.SpecHoundmaster, None), Cast(darkslayer)), 20)
	if alone.Casts[whistle] < 140 || alone.Casts[whistle] > 151 || alone.Casts[leap] < 26 || alone.Casts[leap] > 30 {
		t.Errorf("%.1f bites and %.1f strikes, want 150 and 28", alone.Casts[whistle], alone.Casts[leap])
	}
	called := Run(t, Priority(class.Build(t, witchhunter.SpecHoundmaster, Only(802273)), Cast(call), Cast(darkslayer)), 20)
	if called.Casts[leap] < 2*called.Casts[call]-2 {
		t.Errorf("%.1f strikes for %.1f calls", called.Casts[leap], called.Casts[call])
	}
	more := Run(t, Priority(class.Build(t, witchhunter.SpecHoundmaster, Only(807918)), Cast(regen), Cast(unleash)), 20)
	if more.Casts[whistle] < alone.Casts[whistle]+15*more.Casts[unleash] {
		t.Errorf("%.1f bites with %.1f Unleash the Hounds", more.Casts[whistle], more.Casts[unleash])
	}
}

// Quickdraw needs a crit, and Sixfold Shot comes in its place after five bolts.
func TestQuickdraw(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecHoundmaster, Every), Cast(regen), Cast(quickdraw), Cast(darkslayer)), 50)
	if f.Landed(quickdraw)+f.Misses[quickdraw] < 5 {
		t.Errorf("%.1f Quickdraws", f.Landed(quickdraw))
	}
	if loads := f.Casts[darkslayer] / 5; f.Casts[six] < 5.2*loads || f.Casts[six] > 6.1*loads {
		t.Errorf("%.1f shots of Sixfold Shot for %.1f Darkslayers, want six for five", f.Casts[six], f.Casts[darkslayer])
	}
}

// Shadow Rage comes with half the bites of the hounds that Shadowblast enraged.
func TestShadowRage(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecHoundmaster, Only(705455)), Cast(regen), Line{ID: shadowblast}, Cast(darkslayer)), 50)
	if share := f.Casts[rage] / f.Landed(whistle); share < 0.3 || share > 0.55 {
		t.Errorf("%.2f of the bites come with Shadow Rage, want half of those it lasts for", share)
	}
}

// Rampaging Hounds' blow strikes one more enemy with each bite that lands, and neither it nor Shadow Rage misses.
func TestRampagingHounds(t *testing.T) {
	build := class.Build(t, witchhunter.SpecHoundmaster, Only(705455, 570726))
	f := RunOn(t, Priority(build, Cast(regen), Line{ID: shadowblast}, Cast(darkslayer)), 50, Enemies(2, proto.MobType_MobTypeBeast))
	if f.Casts[cleave] != f.Landed(whistle) {
		t.Errorf("%.1f blows for %.1f bites that landed", f.Casts[cleave], f.Landed(whistle))
	}
	if f.Casts[rage] == 0 || f.Misses[cleave]+f.Misses[rage] != 0 {
		t.Errorf("%.1f Shadow Rages; %.1f blows and %.1f Shadow Rages missed", f.Casts[rage], f.Misses[cleave], f.Misses[rage])
	}
}

// Darkflock strikes four times, and Feast of Talons comes from five enemies.
func TestDarkflock(t *testing.T) {
	build := class.Build(t, witchhunter.SpecHoundmaster, Only(520270, 500056))
	one := Run(t, Priority(build, Cast(flock)), 20)
	if per := one.Casts[flockHit] / one.Casts[flock]; per < 3.7 || per > 4.01 || one.Damage[crows] != 0 {
		t.Errorf("%.2f blows for each Darkflock, and %.0f damage of crows on one enemy", per, one.Damage[crows])
	}
	if five := RunOn(t, Priority(build, Cast(flock)), 5, Enemies(5, proto.MobType_MobTypeBeast)); five.Damage[crows] == 0 {
		t.Error("no crows on five enemies")
	}
}

// Flames of Sin deals two fifths of each swing again while it's up, and each Dawn Blade has it last 3 sec longer.
func TestFlamesOfSin(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecInquisition, None), Cast(dawn)), 50)
	if !Near(f.Uptime[sin], 3*f.Casts[dawn], 0.1) {
		t.Errorf("%.0f sec of Flames of Sin for %.1f Dawn Blades", f.Uptime[sin], f.Casts[dawn])
	}
	if share := f.Damage[sinHit] / f.Damage[0] * 300 / f.Uptime[sin]; share < 0.35 || share > 0.60 {
		t.Errorf("%.2f of the swings' damage, want 0.40 and what PvE Power adds", share)
	}
}

// Interrogator deals Dawn Blade's damage again.
func TestInterrogator(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecInquisition, None), Cast(dawn)), 50)
	if share := f.Damage[question] / f.Damage[dawn]; share < 0.85 || share > 1.25 {
		t.Errorf("%.2f of Dawn Blade's damage, want all of it and what PvE Power adds", share)
	}
}

// Dusk Blade and Purifier's Edge strike with each hand, and Purifier's Edge leaves Stake usable.
func TestBothHands(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecInquisition, Only(802020, 802019, 680537)), Cast(stake), Cast(edge), Cast(dusk)), 20)
	if !Near(f.Casts[duskOff], f.Casts[dusk], 0.01) || f.Casts[edgeMain] != f.Casts[edge] || f.Casts[edgeOff] != f.Casts[edge] {
		t.Errorf("%.0f and %.0f for Dusk Blade, %.0f and %.0f for %.0f Purifier's Edges", f.Casts[dusk], f.Casts[duskOff], f.Casts[edgeMain], f.Casts[edgeOff], f.Casts[edge])
	}
	if f.Uptime[stopped] == 0 || f.Casts[stake] < 8 {
		t.Errorf("%.0f Stakes with %.0f sec of Heartstopper", f.Casts[stake], f.Uptime[stopped])
	}
}

// Torchlight deals what's left of Purity & Wickedness once.
func TestPurityAndWickedness(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecInquisition, Only(503662, 680544)), Cast(torchlight)), 50)
	if both := f.Casts[pure] + f.Casts[wicked]; both == 0 || both > f.Casts[torchlight] {
		t.Errorf("%.1f flames for %.1f Torchlights", both, f.Casts[torchlight])
	}
}

// Flourish has six waves.
func TestFlourish(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecInquisition, Only(805365)), Cast(flourish)), 5)
	if per := f.Casts[wave] / f.Casts[flourish]; per < 5.9 || per > 6.01 {
		t.Errorf("%.2f waves for each Flourish, want six", per)
	}
}

// Shadow Brand comes from spells and not from swings, and Night King uses it up.
func TestShadowBrand(t *testing.T) {
	swings := Run(t, Priority(class.Build(t, witchhunter.SpecBlackKnight, Only(680516)), Cast(regen)), 5)
	spells := Run(t, Priority(class.Build(t, witchhunter.SpecBlackKnight, Only(680516)), Cast(pommel)), 5)
	if swings.Damage[brand] != 0 || spells.Damage[brand] == 0 {
		t.Errorf("Shadow Brand deals %.0f for swings and %.0f for Pommel Smashes", swings.Damage[brand], spells.Damage[brand])
	}
}

// March of the Black King has six waves.
func TestMarch(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecBlackKnight, Only(681095)), Cast(march)), 5)
	if per := f.Casts[marchHit] / f.Casts[march]; per < 5.8 || per > 6.01 {
		t.Errorf("%.2f waves for each March, want six", per)
	}
}

// Secret of Raven Hill has Dawn Blade be Vampiric Rage after Vampiric Tonic, and no one avoids an attack for Desecrate.
func TestRavenHill(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecBlackKnight, Every), Cast(desecrate), Cast(vampiric), Cast(dawn)), 20)
	if f.Casts[vampRage] == 0 || f.Damage[destroyed] == 0 || f.Casts[desecrate] != 0 {
		t.Errorf("%.1f Vampiric Rages, %.0f of Destroyer of Evil and %.0f Desecrates", f.Casts[vampRage], f.Damage[destroyed], f.Casts[desecrate])
	}
	if f.Damage[noctis] != 0 {
		t.Error("a spell that isn't in the rotation was cast")
	}
}

// Slayer's Mark lasts 8 sec.
func TestSlayersMark(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchhunter.SpecInquisition, Only(804068)), Cast(mark)), 5)
	if !Near(f.Uptime[mark], 8*f.Casts[mark], 0.05) {
		t.Errorf("%.0f sec of Slayer's Mark for %.0f casts", f.Uptime[mark], f.Casts[mark])
	}
}

// Heartless raises the bonus of Physical ranged crits by half, Auto Shot's too, and Enchanted Bolts gives armor
// penetration.
func TestBoltslingerPassives(t *testing.T) {
	f := func(talents ...int) Fight {
		return Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(talents...)), Cast(darkslayer)), 300)
	}
	plain, heartless := f(), f(680326)
	crits := plain.Crits[0] / plain.Landed(0)
	want := (1 + 1.5*crits) / (1 + crits)
	if got := heartless.Damage[0] / heartless.Landed(0) / (plain.Damage[0] / plain.Landed(0)); !Near(got, want, 0.02) {
		t.Errorf("Auto Shot deals %.3f times as much, want %.3f with %.2f of them crits", got, want, crits)
	}
	arp := func(talents ...int) float64 {
		return Stat(t, class.Build(t, witchhunter.SpecBoltslinger, Only(talents...)), proto.Stat_StatArmorPenetration)
	}
	if got := arp(520548) - arp(); got < 35 || got > 42 {
		t.Errorf("Enchanted Bolts gives %.0f armor penetration rating, want 10%%'s, 38", got)
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }
