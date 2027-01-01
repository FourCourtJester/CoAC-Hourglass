package reaper_test

import (
	"math"
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/reaper"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	reap     = 573303
	murder   = 504622
	strike   = 500646
	blade    = 806823
	torment  = 500483
	touch    = 573071
	tap      = 807397
	slam     = 504014
	rend     = 572342
	relic    = 500631
	bolt     = 500627
	souls    = 500363
	infusion = 803031

	doomrend  = 567532
	slaughter = 500434
	crows     = 504537
	time      = 803995
	frenzy    = 530295
	bleed     = 704256
	thresh    = 505170
	shatter   = 505326
	shudder   = 801322
	extinct   = 560414

	chaser  = 573053
	dirge   = 803839
	dirges  = 801311
	ghostly = 803997
	frost   = 804474
	rot     = 804660
	double  = 573030
	endings = 800922
	grave   = 300979

	wake     = 503531
	requiem  = 806844
	scythe   = 500484
	sweep    = 500489
	warden   = 805716
	decimate = 500523
	bolster  = 680337
	splinter = 805720
	bargain  = 572300
)

// Nine Reaps make three Reaped Souls, and those Soul Infusion, which Doomrend takes.
func TestSouls(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(800172)), Cast(doomrend), Cast(reap)), 20)
	if per := f.Landed(reap) / f.Landed(doomrend); per < 9 || per > 10 {
		t.Errorf("%.2f Reaps that land for each Doomrend that does, want nine", per)
	}
	if f.Uptime[infusion] == 0 || f.Uptime[souls] < 100 {
		t.Errorf("%.0f sec of Soul Infusion and %.0f with Reaped Souls", f.Uptime[infusion], f.Uptime[souls])
	}
}

// Runic Power comes from Reap, and Murder takes 30.
func TestRunicPowerPaces(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, None), Cast(murder), Cast(reap)), 20)
	if per := f.Landed(reap) / f.Casts[murder]; per < 2.6 || per > 3.6 {
		t.Errorf("%.2f Reaps for each Murder, want three", per)
	}
}

// Wraithblade gives three Reaped Souls.
func TestWraithblade(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(800172, 805258, 807397)), Cast(tap), Cast(doomrend), Cast(blade)), 20)
	if f.Casts[blade] < 5 || f.Casts[doomrend] < f.Landed(blade)-1 {
		t.Errorf("%.1f Doomrends for %.1f Wraithblades", f.Casts[doomrend], f.Landed(blade))
	}
}

// Slaughter needs a dying enemy, or Extinction, which comes free with it. The dying part of the fight has room for 84 casts
// of 1.25 sec, so any more are Extinction's; and each costs at least 10 Runic Power, about what a Reap gives.
func TestSlaughter(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(500373)), Cast(slaughter), Cast(reap)), 20)
	if dying := 0.35 * 300 / 1.25; f.Casts[slaughter] <= dying || f.Casts[slaughter] > f.Landed(reap) || f.Uptime[extinct] == 0 {
		t.Errorf("%.1f Slaughters and %.1f Reaps that land, with %.0f sec of Extinction", f.Casts[slaughter], f.Landed(reap), f.Uptime[extinct])
	}
}

// Reap turns to Thresh and then to Bloodshatter with Redshade.
func TestRedshade(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(524735)), Cast(reap)), 20)
	if !Near(f.Casts[thresh], f.Casts[reap], 0.03) || !Near(f.Casts[shatter], f.Casts[reap], 0.03) {
		t.Errorf("%.1f Reaps, %.1f Threshes and %.1f Bloodshatters, want as many of each", f.Casts[reap], f.Casts[thresh], f.Casts[shatter])
	}
}

// Shudder Scythe strikes five times on Murder's button, for 40 Runic Power.
func TestShudderScythe(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(805708)), Cast(murder), Cast(reap)), 20)
	if per := f.Casts[shudder] / f.Casts[murder]; per < 4.9 || per > 5.01 {
		t.Errorf("%.2f strikes for each Shudder Scythe, want five", per)
	}
}

// Darkrend Scythe bleeds after Crow's Harvest, and Harvest Time brings Blood Frenzy for twice as long with Deathbringer.
func TestBleedAndFrenzy(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(504011, 805205, 803995, 707899, 573040)), Cast(time), Cast(crows), Cast(reap)), 20)
	if f.Damage[bleed] == 0 {
		t.Error("no bleed")
	}
	if per := f.Casts[frenzy] / f.Casts[time]; per < 19.5 || per > 20.1 {
		t.Errorf("%.1f hits of Blood Frenzy, want twenty", per)
	}
}

// Dirge strikes with each hand, and Ghostly Weapon deals a quarter of it again.
func TestDirge(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(801328, 803997)), Cast(ghostly), Cast(dirge)), 20)
	if f.Casts[dirges] != 2*f.Casts[dirge] {
		t.Errorf("%.0f strikes for %.0f Dirges", f.Casts[dirges], f.Casts[dirge])
	}
	if up := 15 * f.Casts[ghostly] / 300; f.Damage[frost] == 0 || f.Damage[frost] > 0.35*up*(f.Damage[dirges]+f.Damage[0]) {
		t.Errorf("Ghostly Weapon deals %.0f of %.0f", f.Damage[frost], f.Damage[dirges]+f.Damage[0])
	}
}

// Deathchaser ticks four times, and leaves Soulrot for each.
func TestDeathchaser(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(801328, 805190, 805196)), Cast(chaser), Cast(dirge)), 20)
	if per := f.Landed(chaser)/(f.Casts[chaser]-f.Misses[chaser]) - 1; per < 3.5 || per > 4.6 {
		t.Errorf("%.2f ticks for each Deathchaser, want four", per)
	}
	if f.Damage[rot] == 0 || f.Casts[rot] > f.Casts[chaser] {
		t.Errorf("%.1f Soulrots for %.1f Deathchasers", f.Casts[rot], f.Casts[chaser])
	}
}

// Wraithblade brings the character's double, and Endbringer the graves of its crits.
func TestDoubleAndGraves(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Every), Cast(tap), Cast(endings), Cast(blade), Cast(dirge)), 10)
	if per := f.Casts[double] / f.Casts[blade]; per < 3.5 || per > 4.6 {
		t.Errorf("%.2f Murders of the double's for each Wraithblade, want four or five", per)
	}
	if f.Damage[grave] == 0 {
		t.Error("no crit in the Gravesite")
	}
}

// Soulslam gives back the Reaped Souls it takes with Soul Piercer, and needs them without.
func TestSoulPiercer(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(801328, 712484)), Cast(slam), Cast(rend), Cast(dirge)), 10)
	if f.Casts[slam] == 0 || f.Casts[rend] == 0 {
		t.Errorf("%.1f Soulslams and %.1f Soulrends", f.Casts[slam], f.Casts[rend])
	}
}

// Reliquary of the Lost has a bolt for each Reaped Soul.
func TestReliquary(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(801328)), Line{ID: relic, Stacked: souls, AtLeast: 3}, Cast(dirge)), 20)
	if per := f.Casts[bolt] / f.Casts[relic]; per < 2.7 || per > 3.01 {
		t.Errorf("%.2f bolts for each Reliquary, want three", per)
	}
}

// Each bolt of Reliquary of the Lost gives 10 Runic Power as it launches (live-2026-12-19.2), so Murder, at 30, comes more
// often than once for every three Reaps.
func TestReliquaryRunicPower(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(801328)), Line{ID: relic, Stacked: souls, AtLeast: 3}, Cast(murder), Cast(reap)), 20)
	if f.Casts[bolt] < 30 || f.Casts[murder]*3 < f.Landed(reap)+f.Casts[bolt]/2 {
		t.Errorf("%.1f Murders for %.1f Reaps and %.1f bolts", f.Casts[murder], f.Landed(reap), f.Casts[bolt])
	}
}

// Spectral Scythe conjures one for each Reaped Soul, which swings every two seconds and sweeps besides.
func TestSpectralScythe(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Only(500484)), Line{ID: scythe, Stacked: souls, AtLeast: 3}, Cast(reap)), 20)
	// The spell and the swings share an ID: the spell's own cast comes on top of the thirty swings.
	if f.Casts[scythe] == 0 || f.Casts[sweep] < 1.2*f.Casts[scythe] || f.Casts[sweep] > 1.7*f.Casts[scythe] {
		t.Errorf("%.0f swings and %.0f sweeps", f.Casts[scythe], f.Casts[sweep])
	}
}

// Requiem takes Soul Infusion, Dreadwake gives a Reaped Soul, and Soul Splinters come with each.
func TestWavesOfSouls(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Only(803992, 805717, 805719)), Cast(requiem), Cast(wake), Cast(reap)), 20)
	if f.Casts[requiem] < 8 || f.Casts[wake] == 0 || f.Damage[splinter] == 0 {
		t.Errorf("%.1f Requiems, %.1f Dreadwakes and %.0f damage of Soul Splinters", f.Casts[requiem], f.Casts[wake], f.Damage[splinter])
	}
}

// Six Soul Strikes bring Decimate, which gives Runic Power for each enemy and has what Soul Strike deals, as Shadow.
func TestDecimate(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, reaper.SpecDomination, None), Cast(strike), Cast(reap)), 100, Enemies(2, proto.MobType_MobTypeHumanoid))
	if per := f.Casts[strike] / f.Casts[decimate]; per < 5.9 || per > 7 {
		t.Errorf("%.2f Soul Strikes for each Decimate, want six", per)
	}
	if per := f.Damage[decimate] / f.Landed(decimate) / (f.Damage[strike] / f.Landed(strike)); per < 0.93 || per > 1.07 {
		t.Errorf("Decimate deals %.2f times what Soul Strike does", per)
	}
}

// Decimate gives a Reaped Soul, which brings Soul Infusion sooner.
func TestDecimateReapedSoul(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Only(805717)), Cast(requiem), Cast(strike), Cast(reap)), 100)
	if per := f.Landed(requiem) / f.Landed(strike); per < 0.88 {
		t.Errorf("%.2f Requiems for each Soul Strike, want 0.90: 0.86 without Decimate's Reaped Souls", per)
	}
}

// Jailer's Will adds four tenths of the Strength to Soul Strike and to Decimate alike.
func TestJailersWill(t *testing.T) {
	strikes := func(talents ...int) (float64, float64) {
		f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Only(talents...)), Cast(strike), Cast(reap)), 400)
		return f.Damage[strike] / f.Landed(strike), f.Damage[decimate] / f.Landed(decimate)
	}
	plain, plainly := strikes()
	willed, willedly := strikes(524939)
	// A hit has 157 and 85% of the weapon besides, about 550 with the test character's 176 Strength.
	for name, more := range map[string]float64{"Soul Strike": willed / plain, "Decimate": willedly / plainly} {
		if more < 1.10 || more > 1.16 {
			t.Errorf("Jailer's Will has %s deal %.3f times as much, want about 1.13", name, more)
		}
	}
}

// Bolstered Form is ready every 90 seconds, not the data's 60.
func TestBolsteredForm(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Every), Cast(bolster), Cast(reap)), 5)
	if f.Casts[bolster] != 4 {
		t.Errorf("%.1f Bolstered Forms in five minutes, want four", f.Casts[bolster])
	}
}

// Backswing has each auto attack give 3 Runic Power with a two-hander and 1 with a one-hander, and a Reap below 25 deal
// a fifth more.
func TestBackswing(t *testing.T) {
	for spec, each := range map[int]float64{reaper.SpecHarvest: 3, reaper.SpecSoul: 1} {
		f := Run(t, Priority(class.Build(t, spec, Only(706790)), Cast(murder)), 50)
		if got := f.Casts[murder] * 30 / f.Landed(0); got < 0.9*each || got > 1.01*each {
			t.Errorf("spec %d has %.2f Runic Power for each auto attack, want %.0f", spec, got, each)
		}
	}
	f := func(talents ...int) float64 {
		got := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(talents...)), Cast(murder), Cast(reap)), 200)
		return got.Damage[reap] / got.Landed(reap)
	}
	if more := f(706790) / f(); more < 1.12 || more > 1.21 {
		t.Errorf("Backswing has a Reap deal %.3f times as much, want up to 1.2 times", more)
	}
}

// Tormented Souls gives Hard Bargain for as long as it lasts, and Spirit Army three wardens.
func TestBargainAndWardens(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Every), Line{ID: torment, Without: bargain}, Cast(warden), Cast(reap)), 10)
	if f.Uptime[bargain] < 150 || f.Casts[warden] == 0 {
		t.Errorf("%.0f sec of Hard Bargain and %.0f swings of the wardens", f.Uptime[bargain], f.Casts[warden])
	}
}

// Withering Touch needs Soul Infusion.
func TestWitheringTouch(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Only(573071)), Line{ID: touch, Unmarked: touch}, Cast(reap)), 10)
	if f.Casts[touch] < 4 || f.Casts[touch] > 6.1 {
		t.Errorf("%.1f Withering Touches, want one a minute", f.Casts[touch])
	}
	if f.Damage[strike] != 0 {
		t.Error("a spell that isn't in the rotation was cast")
	}
}

// Crimson Wraith raises the bonus of every crit by a tenth for each of its ranks, and Spectre Strength gives armor
// penetration.
func TestHarvestPassives(t *testing.T) {
	f := func(talents ...int) Fight {
		return Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(talents...)), Cast(reap)), 300)
	}
	plain, wraith := f(), f(504560)
	if more := wraith.DPS / plain.DPS; more < 1.01 || more > 1.08 {
		t.Errorf("Crimson Wraith deals %.3f times as much, want a few percent more", more)
	}
	arp := func(talents ...int) float64 {
		return Stat(t, class.Build(t, reaper.SpecHarvest, Only(talents...)), proto.Stat_StatArmorPenetration)
	}
	if got := arp(804671) / arp(); got < 1.09 || got > 1.11 {
		t.Errorf("Spectre Strength has %.3f times the armor penetration rating, want 1.10 times", got)
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// Withering Touch and Soulrend take a fifth of the target's armor each, which has the swings deal more.
func TestArmor(t *testing.T) {
	build := class.Build(t, reaper.SpecHarvest, Only(573071, 573316))
	swing := func(lines ...Line) float64 {
		f := Run(t, Priority(build, append(lines, Cast(reap))...), 100)
		return f.Damage[0] / f.Landed(0)
	}
	plain := swing()
	for name, line := range map[string]Line{"Withering Touch": {ID: touch, Unmarked: touch}, "Soulrend": {ID: rend, Unmarked: 573320}} {
		if more := swing(line) / plain; more < 1.03 || more > 1.15 {
			t.Errorf("%s has a swing deal %.3f times as much", name, more)
		}
	}
}

// Withering Touch also has the target take 10% more Magic damage, as the server's runs measured: Soul Strike's Shadow damage,
// which armor doesn't cut.
func TestWitheringTouchMagic(t *testing.T) {
	hit := func(lines ...Line) float64 {
		f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(573071)), append(lines, Cast(strike), Cast(reap))...), 200)
		return f.Damage[strike] / f.Landed(strike)
	}
	if more := hit(Line{ID: touch, Unmarked: touch}) / hit(); more < 1.07 || more > 1.12 {
		t.Errorf("a Soul Strike deals %.3f times as much with Withering Touch kept up, want up to 1.10", more)
	}
}

// Sepulchral Renewal has Soulslam ready once more.
func TestSepulchralRenewal(t *testing.T) {
	slams := func(more ...Line) float64 {
		return Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(801328, 712484)), append(more, Cast(slam), Cast(dirge))...), 10).Casts[slam]
	}
	if with, without := slams(Cast(561102)), slams(); with <= without {
		t.Errorf("%.1f Soulslams with Sepulchral Renewal, %.1f without", with, without)
	}
}

// The spells the server's live-2026-12-20 fixes bring in.
const (
	rotted  = 807085
	spirits = 500486
	dirged  = 573029
)

// Reaper Passive gives 15% more chance to hit with magic: Murder all but never misses a raid boss (live-2026-12-20).
func TestReaperPassive(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, None), Cast(murder), Cast(reap)), 20)
	if missed := f.Misses[murder] / f.Casts[murder]; f.Casts[murder] < 20 || missed > 0.05 {
		t.Errorf("%.3f of %.0f Murders miss", missed, f.Casts[murder])
	}
}

// Deathchaser's ticks crit, and Ghostly Weapon deals a quarter of each again (live-2026-12-20).
func TestDeathchaserCritsAndGhostly(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(805190, 803997)), Cast(ghostly), Cast(chaser), Cast(reap)), 20)
	if f.Crits[chaser] == 0 {
		t.Error("no Deathchaser crits")
	}
	// Without the ticks, Ghostly Weapon could have no more than one for each melee hit while it's up.
	melee := (f.Landed(0) + f.Landed(reap) + f.Casts[chaser]) * f.Uptime[ghostly] / 300
	if f.Casts[frost] <= 1.05*melee {
		t.Errorf("%.0f of Ghostly Weapon for %.0f melee hits besides Deathchaser's ticks", f.Casts[frost], melee)
	}
}

// Weakened Souls deals 30% of Murder again, once for each cast, against an enemy with the character's Soulrot, and
// Soulrot ends with a fifth of attack power more for each stack (live-2026-12-20).
func TestWeakenedSoulsAndSoulrot(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(805190, 805196, 92146)), Cast(chaser), Cast(murder), Cast(reap)), 20)
	if f.Casts[rotted] == 0 || f.Casts[rotted] > f.Casts[murder] || f.Damage[rotted] > 0.31*f.Damage[murder] {
		t.Errorf("%.1f of Weakened Souls' Soulrot dealing %.0f, for %.1f Murders dealing %.0f", f.Casts[rotted], f.Damage[rotted], f.Casts[murder], f.Damage[murder])
	}
	if each := f.Each(rot); each < 1500 {
		t.Errorf("Soulrot ends with %.0f", each)
	}
}

// The scythes' sweeps never crit, and each scythe has a Spectral Sweep at what Soul Strike hits (live-2026-12-20).
func TestSpectralSweep(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecDomination, Only(500484)), Line{ID: scythe, Stacked: souls, AtLeast: 3}, Cast(strike), Cast(reap)), 20)
	if f.Crits[sweep] > 0 || f.Crits[spirits] > 0 {
		t.Errorf("%.1f Scythe Sweeps and %.1f Spectral Sweeps crit", f.Crits[sweep], f.Crits[spirits])
	}
	if f.Casts[spirits] == 0 {
		t.Error("no Spectral Sweep")
	}
}

// The character's double strikes with both its weapons in Dirge, as hard as with a share of the character's own
// (live-2026-12-20).
func TestDoubleWeapons(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Every), Cast(tap), Cast(endings), Cast(blade), Cast(dirge)), 10)
	if per := f.Casts[dirged] / f.Casts[double]; per < 1.8 || per > 2.6 {
		t.Errorf("%.2f of the double's Dirge strikes for each of its Murders, want two", per)
	}
	if own, its := f.Damage[dirges]/f.Landed(dirges), f.Damage[dirged]/f.Landed(dirged); its < 0.3*own {
		t.Errorf("the double's Dirge strikes deal %.0f, the character's %.0f", its, own)
	}
}

// Every Reaper has Spirit Render's 40 spell penetration, once (live-2026-12-31).
func TestSpiritRender(t *testing.T) {
	for _, spec := range []int{reaper.SpecHarvest, reaper.SpecSoul, reaper.SpecDomination} {
		build := class.Build(t, spec, None)
		want := 40 + 0.20*Stat(t, build, proto.Stat_StatArmorPenetration)
		if got := Stat(t, build, proto.Stat_StatSpellPenetration); math.Abs(got-want) > 0.5 {
			t.Errorf("spec %d has %.1f spell penetration, want %.1f", spec, got, want)
		}
	}
}
