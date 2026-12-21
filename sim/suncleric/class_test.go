package suncleric_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/suncleric"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	sunflare     = 502396
	sunRay       = 504764
	horusath     = 572801
	dawn         = 804584
	dawnUp       = 807440
	power        = 500149
	solarFlare   = 807175
	radiance     = 800054
	radianceHit  = 800038
	dawnfall     = 806118
	gavelOfLight = 502476
	gavelOfGrace = 807987
	gavelOfWrath = 802561
	paragon      = 680639

	vowOfDawn    = 803491
	vowOfGrace   = 803719
	vowOfEclipse = 807435
	vowOfLight   = 807547
	vowCopy      = 803490
	vowBounce    = 803493
	vowBurn      = 505340

	dawnsear   = 554406
	rapture    = 807372
	flame      = 560867
	flameHit   = 807058
	concord    = 301266
	sunDown    = 572752
	sunDownHit = 572753
	sunrise    = 500477
	sunset     = 500511
	scorch     = 807059
	purged     = 806025
	twinCopy   = 807078

	execution  = 803913
	executed   = 800691
	executeOff = 802566
	justice    = 572848
	justiced   = 572850
	justiceOff = 572045
	sunslam    = 807973
	sunslamHit = 805639
	champion   = 800612
	champCopy  = 807853
	sunstorm   = 760379
	vowMain    = 506824
	vowOff     = 506823
	chain      = 657125
	repaid     = 680624
	repayment  = 570147

	dawnbreak   = 504580
	eclipse     = 704931
	hammer      = 804751
	hammerHit   = 804752
	justicar    = 806980
	adjudicated = 707774

	absolution = 503505
)

// A hit is worth two Solar Power with Vow of Radiance and one with Vow of Dawn, and twenty are worth a Dawn, whose
// charges are worth none.
func TestSolarPower(t *testing.T) {
	build := class.Build(t, suncleric.SpecPiety, Only(500146))
	f := Run(t, Priority(build, Cast(dawn), Cast(gavelOfWrath), Cast(sunflare)), 20)
	cast := f.Casts[sunflare] + f.Casts[gavelOfWrath]
	// Ten hits are worth a Dawn, and the ten casts after it nothing.
	if f.Casts[dawn] < 2 || f.Casts[dawn] > cast/18 {
		t.Errorf("%.1f Dawns for %.1f casts", f.Casts[dawn], cast)
	}
	slow := Run(t, Priority(build, Line{ID: vowOfDawn, Without: vowOfDawn}, Cast(dawn), Cast(gavelOfWrath), Cast(sunflare)), 20)
	if slow.Casts[dawn] >= f.Casts[dawn] {
		t.Errorf("%.1f Dawns with Vow of Dawn, want fewer than %.1f", slow.Casts[dawn], f.Casts[dawn])
	}
}

// Vow of Radiance deals a quarter of each hit again, and half of those that fulfil it.
func TestVowOfRadiance(t *testing.T) {
	build := class.Build(t, suncleric.SpecPiety, Only(500146))
	plain := Run(t, Priority(build, Cast(sunflare)), 50)
	if !Near(plain.Casts[vowCopy], plain.Landed(sunflare), 0.01) {
		t.Errorf("%.1f copies for %.1f hits", plain.Casts[vowCopy], plain.Landed(sunflare))
	}
	low := plain.Damage[vowCopy] / plain.Damage[sunflare]
	f := Run(t, Priority(build, Cast(dawn), Cast(sunflare)), 50)
	if high := f.Damage[vowCopy] / f.Damage[sunflare]; high < 1.2*low || high > 2*low {
		t.Errorf("the copies deal %.2f of the hits with Dawn, and %.2f without", high, low)
	}
}

// Vow of Dawn bounces to two others, and Vow of the Eclipse burns the target on.
func TestOtherVows(t *testing.T) {
	build := class.Build(t, suncleric.SpecPiety, Only(500146))
	f := RunOn(t, Priority(build, Line{ID: vowOfDawn, Without: vowOfDawn}, Cast(sunflare)), 20, Enemies(6, proto.MobType_MobTypeHumanoid))
	if !Near(f.Casts[vowBounce], 2*f.Landed(sunflare), 0.01) {
		t.Errorf("%.1f bounces for %.1f hits, want two each", f.Casts[vowBounce], f.Landed(sunflare))
	}
	burn := Run(t, Priority(build, Line{ID: vowOfEclipse, Without: vowOfEclipse}, Cast(sunflare)), 20)
	if burn.Casts[vowBurn] < 60 || burn.Casts[vowBurn] > 101 {
		t.Errorf("Vow of the Eclipse burns %.1f times, want every 3 sec", burn.Casts[vowBurn])
	}
	if light := Run(t, Priority(build, Line{ID: vowOfLight, Without: vowOfLight}, Cast(sunflare)), 5); light.Casts[vowCopy] > 1 {
		t.Errorf("Vow of Light deals damage %.1f times", light.Casts[vowCopy])
	}
}

// Radiance bursts five times, and Dawnfall has fifteen Solar Flares, which bring no Vow.
func TestRadianceAndDawnfall(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecPiety, Only(800054)), Cast(radiance), Cast(dawnfall)), 10)
	if !Near(f.Casts[radianceHit], 5*f.Casts[radiance], 0.01) {
		t.Errorf("%.1f bursts for %.1f Radiances, want five each", f.Casts[radianceHit], f.Casts[radiance])
	}
	if !Near(f.Casts[solarFlare], 15*f.Casts[dawnfall], 0.01) {
		t.Errorf("%.1f Solar Flares for %.1f Dawnfalls, want fifteen each", f.Casts[solarFlare], f.Casts[dawnfall])
	}
	if !Near(f.Casts[vowCopy], f.Landed(radianceHit), 0.01) {
		t.Errorf("%.1f copies for %.1f bursts and %.1f Solar Flares", f.Casts[vowCopy], f.Landed(radianceHit), f.Landed(solarFlare))
	}
}

// The first spell after Dawn brings Sunrise if it's Holy, and Sunset if it's Fire.
func TestSunriseAndSunset(t *testing.T) {
	build := class.Build(t, suncleric.SpecPiety, Only(500146))
	holy := Run(t, Priority(build, Cast(dawn), Cast(sunflare)), 10)
	if holy.Uptime[sunrise] < 100 || holy.Uptime[sunset] > 0 {
		t.Errorf("%.0f sec of Sunrise and %.0f of Sunset with Sunflare", holy.Uptime[sunrise], holy.Uptime[sunset])
	}
	fire := Run(t, Priority(build, Cast(dawn), Cast(dawnsear)), 10)
	if fire.Uptime[sunset] < 100 || fire.Uptime[sunrise] > 0 {
		t.Errorf("%.0f sec of Sunset and %.0f of Sunrise with Dawnsear", fire.Uptime[sunset], fire.Uptime[sunrise])
	}
}

// Radiant Flame hits five times, and stacks Purgation.
func TestRadiantFlame(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecPiety, Only(806060, 806024)), Cast(flame)), 20)
	if !Near(f.Casts[flameHit], 5*f.Casts[flame], 0.02) {
		t.Errorf("%.1f hits for %.1f casts, want five each", f.Casts[flameHit], f.Casts[flame])
	}
	// Scorch Marks has it hit as often in half the time.
	quick := Run(t, Priority(class.Build(t, suncleric.SpecPiety, Only(806060, 704908)), Line{ID: flame, Aura: scorch}, Cast(horusath), Cast(sunflare)), 20)
	if !Near(quick.Casts[flameHit], 5*quick.Casts[flame], 0.05) || quick.Casts[flame] < 5 {
		t.Errorf("%.1f hits for %.1f casts with Scorch Marks, want five each", quick.Casts[flameHit], quick.Casts[flame])
	}
	if quick.Casts[sunRay] < quick.Casts[horusath] {
		t.Errorf("%.1f Sun Rays for %.1f Horusath Blasts, want one each at least", quick.Casts[sunRay], quick.Casts[horusath])
	}
}

// Herald of Dawn has the Dawnsear after Rapture strike twice, and launch a Solar Flare.
func TestHeraldOfDawn(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecPiety, Only(806477, 804630)), Cast(rapture), Cast(dawnsear)), 50)
	if f.Casts[solarFlare] < 0.6*f.Casts[rapture] || f.Casts[solarFlare] > f.Casts[rapture] {
		t.Errorf("%.1f Solar Flares for %.1f Raptures, want one for each Dawnsear after one that lands", f.Casts[solarFlare], f.Casts[rapture])
	}
}

// Sun Down strikes two seconds after it's cast, and leaves three Solar Flares.
func TestSunDown(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecPiety, Only(572752)), Cast(sunDown)), 20)
	if !Near(f.Casts[sunDownHit], f.Casts[sunDown], 0.15) || !Near(f.Casts[solarFlare], 3*f.Casts[sunDown], 0.15) {
		t.Errorf("%.1f blasts and %.1f Solar Flares for %.1f Sun Downs", f.Casts[sunDownHit], f.Casts[solarFlare], f.Casts[sunDown])
	}
}

// Glorious Execution and Justice strike with each hand, Justice on five enemies.
func TestBothHands(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, suncleric.SpecValkyrie, Only(520359)), Cast(execution), Cast(justice)), 20, Enemies(7, proto.MobType_MobTypeHumanoid))
	if f.Casts[executed] != f.Casts[execution] || f.Casts[executeOff] != f.Casts[execution] {
		t.Errorf("%.1f and %.1f strikes for %.1f Glorious Executions", f.Casts[executed], f.Casts[executeOff], f.Casts[execution])
	}
	for _, hand := range []int32{justiced, justiceOff} {
		if struck := (f.Landed(hand) + f.Misses[hand]) / f.Casts[hand]; f.Casts[hand] != f.Casts[justice] || struck < 4 || struck > 5 {
			t.Errorf("%.1f strikes on %.1f enemies for %.1f Justices", f.Casts[hand], struck, f.Casts[justice])
		}
	}
}

// Vow of the Valkyr gives Solar Power for auto attacks, and an attack with each hand for a melee ability that fulfils
// it, which brings Solar Empowerment too.
func TestVowOfTheValkyr(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecValkyrie, Only(520359, 707081)), Cast(dawn), Cast(execution), Cast(justice)), 50)
	if f.Casts[vowMain] == 0 || f.Casts[vowMain] != f.Casts[vowOff] || f.Casts[vowMain] != f.Casts[chain] {
		t.Errorf("%.1f and %.1f attacks with %.1f Solar Empowerments", f.Casts[vowMain], f.Casts[vowOff], f.Casts[chain])
	}
	if f.Casts[vowMain] > 10*f.Casts[dawn] {
		t.Errorf("%.1f attacks for %.1f Dawns, want ten each at most", f.Casts[vowMain], f.Casts[dawn])
	}
	if never := Run(t, Priority(class.Build(t, suncleric.SpecValkyrie, Only(520359)), Cast(execution), Cast(justice)), 10); never.Casts[vowMain] != 0 {
		t.Errorf("%.1f attacks with no Dawn", never.Casts[vowMain])
	}
}

// Sunslam strikes four times with Dawn, and the character doesn't swing as it does. The cast and each wave of blows
// fulfil the Vow, so Vow of the Valkyr attacks five times for it, and Vow of Dawn chains each blow on instead of
// bouncing it.
func TestSunslam(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecValkyrie, Only(805629)), Cast(dawn), Cast(sunslam)), 20)
	if f.Casts[sunslam] < 1 || f.Casts[sunslam] > f.Casts[dawn]*2 || !Near(f.Casts[sunslamHit], 4*f.Casts[sunslam], 0.05) {
		t.Errorf("%.1f strikes for %.1f Sunslams and %.1f Dawns", f.Casts[sunslamHit], f.Casts[sunslam], f.Casts[dawn])
	}
	if f.Casts[vowMain] < 4.4*f.Casts[sunslam] || f.Casts[vowMain] > 5*f.Casts[sunslam] {
		t.Errorf("%.1f attacks for %.1f Sunslams, want five each", f.Casts[vowMain], f.Casts[sunslam])
	}
	build := class.Build(t, suncleric.SpecValkyrie, Only(805629, 520359))
	d := RunOn(t, Priority(build, Line{ID: vowOfDawn, Without: vowOfDawn}, Cast(dawn), Cast(sunslam), Cast(justice)), 20, Enemies(5, proto.MobType_MobTypeHumanoid))
	if d.Casts[sunslam] < 1 || d.Landed(sunslamHit) < 40*d.Casts[sunslam] {
		t.Errorf("%.1f blows land for %.1f Sunslams on five enemies, want more than forty each", d.Landed(sunslamHit), d.Casts[sunslam])
	}
}

// Champion of the Sun deals what auto attacks do again, Sunstorm is seven Justices, and Divine Retribution gives a
// quarter of the damage back.
func TestValkyriesCooldowns(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecValkyrie, Only(800612)), Cast(champion)), 20)
	if f.Uptime[champion] < 70 || f.Casts[champCopy] < 30 {
		t.Errorf("%.0f sec of Champion of the Sun with %.1f copies", f.Uptime[champion], f.Casts[champCopy])
	}
	storm := Run(t, Priority(class.Build(t, suncleric.SpecValkyrie, Only(760379)), Cast(sunstorm)), 20)
	if !Near(storm.Casts[justiced], 7*storm.Casts[sunstorm], 0.01) {
		t.Errorf("%.1f strikes for %.1f Sunstorms, want seven each", storm.Casts[justiced], storm.Casts[sunstorm])
	}
	paid := Run(t, Priority(class.Build(t, suncleric.SpecValkyrie, Only(680624)), Cast(repaid)), 50)
	if share := paid.Damage[repayment] / (paid.DPS * 300); share < 0.02 || share > 0.06 {
		t.Errorf("Divine Retribution is %.3f of the damage", share)
	}
}

// Dawnbreak unleashes Solar Eclipse, the Hammer of Kings strikes four times, and Adjudicator deals Justicar's Wrath
// again.
func TestSeraphim(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecSeraphim, Only(704929, 804751, 806980, 704903)), Cast(hammer), Cast(justicar), Cast(dawnbreak)), 20)
	if !Near(f.Casts[eclipse], f.Casts[dawnbreak], 0.05) || !Near(f.Casts[hammerHit], 4*f.Casts[hammer], 0.05) {
		t.Errorf("%.1f Solar Eclipses for %.1f Dawnbreaks, %.1f strikes for %.1f Hammers", f.Casts[eclipse], f.Casts[dawnbreak], f.Casts[hammerHit], f.Casts[hammer])
	}
	// The copy has PvE Power raise it again, as the server does.
	if share := f.Damage[adjudicated] / f.Damage[justicar]; !Near(f.Casts[adjudicated], f.Landed(justicar), 0.001) || share < 0.75 || share > 1 {
		t.Errorf("Adjudicator deals %.2f of Justicar's Wrath again", share)
	}
}

// The Gavels share a cooldown, which Battle Cleric's Paragon does away with.
func TestGavels(t *testing.T) {
	f := Run(t, Priority(class.Build(t, suncleric.SpecBlessings, None), Cast(gavelOfLight), Cast(gavelOfGrace)), 20)
	if all := f.Casts[gavelOfLight] + f.Casts[gavelOfGrace]; all < 40 || all > 61 {
		t.Errorf("%.1f Gavels in five minutes, want one every 5 sec", all)
	}
	build := class.Build(t, suncleric.SpecBlessings, Only(300347))
	calm := Run(t, Priority(build, Cast(dawn), Cast(gavelOfGrace)), 20)
	fierce := Run(t, Priority(build, Cast(dawn), Line{ID: paragon, Aura: dawnUp}, Cast(gavelOfGrace)), 20)
	if fierce.Casts[paragon] < 1 || fierce.Casts[gavelOfGrace] < calm.Casts[gavelOfGrace]+5 {
		t.Errorf("%.1f Gavels with %.1f Paragons, want more than %.1f", fierce.Casts[gavelOfGrace], fierce.Casts[paragon], calm.Casts[gavelOfGrace])
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }
