package runemaster_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/runemaster"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	blade    = 573447
	blast    = 502827
	burst    = 502834
	zenith   = 712325
	phaseOut = 500671

	engraveFire  = 653022
	engraveEarth = 653218
	engraveAir   = 653222
	brands       = 653210
	ices         = 653217
	airs         = 653226
	quakes       = 653272

	ruin       = 572120
	thaum      = 520074
	overload   = 520099
	frostGlyph = 520096
	flameGlyph = 520097
	arcGlyph   = 520098
	burned     = 520107
	frigid     = 502858
	fusion     = 572338
	obliterate = 805794
	missile    = 807014

	brand     = 712307
	brandHit  = 712322
	explosion = 712324
	offHand   = 712298
	fist      = 712334
	leyPower  = 801096
	leyHit    = 803282

	smolder    = 502628
	windHit    = 706457
	slash      = 803736
	hurricane  = 645435
	strike     = 645437
	fracture   = 803018
	fireSigil  = 534807
	sigilHit   = 807012
	genesis    = 500501
	genesisHit = 500502
	turbulence = 705575
	spiral     = 707153
	hoarfrost  = 572737
)

// per is what a hit of the spell deals.
func per(f Fight, id int32) float64 { return f.Damage[id] / f.Landed(id) }

// pve is the most PvE Power makes of a copy, which it scales once more, as on the server.
const pve = 1.2475

// Runeblade has three charges, one back every five seconds.
func TestRunebladeCharges(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecEngravement, None), Cast(blade)), 5)
	if f.Casts[blade] < 62 || f.Casts[blade] > 64 {
		t.Errorf("%.1f Runeblades in five minutes, want 3 and one every 5 sec", f.Casts[blade])
	}
	if share := per(f, offHand) / per(f, blade); share < 0.45 || share > 0.5*pve+0.01 {
		t.Errorf("the off hand deals %.2f of Runeblade's hit, want half and what PvE Power adds", share)
	}
}

// Ice and Air are on Engravement's weapons until its rotation engraves others: the main hand's first, then the off
// hand's.
func TestEngravings(t *testing.T) {
	build := class.Build(t, runemaster.SpecEngravement, None)
	f := Run(t, Priority(build, Cast(blade)), 20)
	if f.Casts[ices] == 0 || f.Casts[airs] == 0 || f.Casts[brands] != 0 {
		t.Errorf("%.1f of Ice, %.1f of Air and %.1f of Fire before any other engraving", f.Casts[ices], f.Casts[airs], f.Casts[brands])
	}
	f = Run(t, Priority(build, Cast(engraveFire), Cast(engraveEarth), Cast(blade)), 20)
	if f.Casts[engraveFire] != 1 || f.Casts[engraveEarth] != 1 {
		t.Errorf("engraved Fire %.1f times and Earth %.1f, want once each", f.Casts[engraveFire], f.Casts[engraveEarth])
	}
	if f.Casts[brands] == 0 || f.Casts[quakes] == 0 || f.Casts[airs] > 2 || f.Casts[ices] > 2 {
		t.Errorf("%.1f of Fire, %.1f of Earth, %.1f of Air and %.1f of Ice after it", f.Casts[brands], f.Casts[quakes], f.Casts[airs], f.Casts[ices])
	}
}

// A staff takes only one engraving.
func TestOneWeaponHasOneEngraving(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecGlyphic, None), Cast(engraveFire), Cast(blade)), 10)
	if f.Casts[brands] == 0 || f.Casts[ices] > 1 || f.Casts[airs] != 0 {
		t.Errorf("%.1f of Fire, %.1f of Ice and %.1f of Air with a staff, want only Fire", f.Casts[brands], f.Casts[ices], f.Casts[airs])
	}
}

// Each engraving rolls only for its own weapon: the main hand's swings roll Ice and the off hand's Air, and Runeblade, a
// spell of no hand, draws one of them. Ice comes from half the Runeblades it does with one weapon, not from more hits.
func TestEngravingsRollOnTheirOwnWeapon(t *testing.T) {
	one := Run(t, Priority(class.Wearing(t, runemaster.SpecEngravement, None, Leather+"100980.0.0"), Cast(blade)), 20)
	two := Run(t, Priority(class.Build(t, runemaster.SpecEngravement, None), Cast(blade)), 20)
	if share := two.Casts[ices] / one.Casts[ices]; share < 0.65 || share > 0.85 {
		t.Errorf("%.1f of Ice with an engraved off hand and %.1f without, want about three quarters", two.Casts[ices], one.Casts[ices])
	}
	if one.Casts[airs] != 0 || two.Casts[airs] == 0 {
		t.Errorf("%.1f of Air with one weapon and %.1f with two, want only the off hand's", one.Casts[airs], two.Casts[airs])
	}
}

// Firebrands stack and explode together, three seconds after the first one.
func TestFirebrand(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecEngravement, None), Cast(engraveFire), Cast(blade)), 20)
	if f.Casts[brands] > 101 {
		t.Errorf("%.1f explosions in five minutes, want no more than one every three seconds", f.Casts[brands])
	}
	if f.Crits[brands] != 0 {
		t.Errorf("%.1f of them crit, want none", f.Crits[brands])
	}
}

// Zenith has every engraving go off.
func TestZenith(t *testing.T) {
	build := class.Build(t, runemaster.SpecEngravement, None)
	with, without := Run(t, Priority(build, Cast(zenith), Cast(blade)), 50), Run(t, Priority(build, Cast(blade)), 50)
	if more := with.Casts[ices] / without.Casts[ices]; more < 1.1 || more > 1.4 {
		t.Errorf("%.2f times as many of Ice with six seconds in 45, want about 1.2", more)
	}
}

// Runic Brand strikes with each weapon, and its mark has one Runeblade explode, or three with Leyborn.
func TestBrand(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecEngravement, Only(712299)), Cast(brand), Cast(blade)), 50)
	if n := f.Casts[brandHit] / f.Casts[brand]; n != 2 {
		t.Errorf("%.2f hits for each brand, want two", n)
	}
	once := f.Casts[explosion] / f.Casts[brand]
	if once < 0.85 || once > 1.01 {
		t.Errorf("%.2f explosions for each brand, want one", once)
	}
	f = Run(t, Priority(class.Build(t, runemaster.SpecEngravement, Only(712299, 705609)), Cast(brand), Cast(blade)), 50)
	// Runeblade's charges hold it back.
	if n := f.Casts[explosion] / f.Casts[brand]; n < once*1.15 || n > 3.01 {
		t.Errorf("%.2f explosions for each brand with Leyborn and %.2f without, want up to three", n, once)
	}
}

// Ley Power deals a tenth of the damage again for each enemy, which PvE Power doesn't scale twice.
func TestLeyPower(t *testing.T) {
	build := Priority(class.Build(t, runemaster.SpecEngravement, Only(801096)), Cast(leyPower), Cast(blade))
	for _, enemies := range []int{1, 3} {
		f := RunOn(t, build, 50, Enemies(enemies, proto.MobType_MobTypeDemon))
		hits := f.Damage[leyHit] / f.Casts[leyPower]
		counted := (f.Damage[blade] + f.Damage[0]) / 300 * 15
		if share := hits / counted; share < 0.07*float64(enemies) || share > 0.2*float64(enemies) {
			t.Errorf("%d enemies: %.2f of the damage again, want a tenth for each", enemies, share)
		}
	}
}

// Elemental Burst and Primordial Blast grant Frost, Flame and Arcane Glyph in turn, and Glyphic Ruin unleashes them all.
func TestGlyphs(t *testing.T) {
	only := Run(t, Priority(class.Build(t, runemaster.SpecGlyphic, None), Line{ID: ruin, Aura: 520090}, Cast(burst)), 20)
	if n := only.Casts[frostGlyph] / only.Casts[ruin]; n < 0.75 || n > 1 || only.Casts[flameGlyph] != 0 {
		t.Errorf("%.2f of Frost and %.1f of Flame for each Ruin without Flame Glyph, want one and none", n, only.Casts[flameGlyph])
	}
	build := class.Build(t, runemaster.SpecGlyphic, Only(705625, 705564, 805727))
	all := Run(t, Priority(build, Line{ID: ruin, Aura: 520092}, Cast(burst)), 20)
	for _, id := range []int32{frostGlyph, flameGlyph, arcGlyph} {
		// A Ruin that misses unleashes nothing.
		if n := all.Casts[id] / all.Casts[ruin]; n < 0.75 || n > 1 {
			t.Errorf("%.2f of %d for each Ruin with all three Glyphs, want one", n, id)
		}
	}
}

// Glyphic Overload has Arcane Glyph deal twice as much, and Flame Glyph burn two more enemies.
func TestOverload(t *testing.T) {
	build := class.Build(t, runemaster.SpecGlyphic, Only(705625, 705564, 805727, 520099))
	lines := []Line{Line{ID: ruin, Aura: 520092}, Cast(burst)}
	plain := Run(t, Priority(build, lines...), 100)
	over := Run(t, Priority(build, Line{ID: ruin, Aura: overload}, Cast(overload), Cast(burst)), 100)
	if more := per(over, arcGlyph) / per(plain, arcGlyph); more < 1.9 || more > 2.1 {
		t.Errorf("Arcane Glyph deals %.2f times as much overloaded, want twice", more)
	}
	four := RunOn(t, Priority(build, Line{ID: ruin, Aura: overload}, Cast(overload)), 20, Enemies(4, proto.MobType_MobTypeDemon))
	// Both the Ruin and the Glyph can miss.
	if n := four.Landed(burned) / four.Casts[ruin]; n < 14 || n > 24 {
		t.Errorf("%.1f ticks of Overloaded Flame Glyph for each Ruin, want eight on each of three enemies", n)
	}
}

// Frigid Fusion deals a fifth of what the character deals to its target in six seconds.
func TestFrigidFusion(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecGlyphic, Only(500118)), Cast(frigid), Cast(burst)), 50)
	stored := (f.DPS*300 - f.Damage[fusion]) / 300 * 6 * 0.20
	if share := per(f, fusion) / stored; share < 0.7 || share > 1.5*pve {
		t.Errorf("it releases %.2f of a fifth of six seconds' damage", share)
	}
}

// Runic Obliteration takes Primordial Blast's place, even on its cooldown, for three missiles.
func TestObliteration(t *testing.T) {
	// Runic Obliteration is every Glyphic Runemaster's.
	f := Run(t, Priority(class.Build(t, runemaster.SpecGlyphic, Only(705564)), Cast(blast), Cast(burst)), 50)
	if f.Casts[obliterate] < 3 {
		t.Fatalf("%.1f Runic Obliterations", f.Casts[obliterate])
	}
	if n := f.Casts[missile] / f.Casts[obliterate]; n < 2.9 || n > 3 {
		t.Errorf("%.2f missiles for each, want three", n)
	}
	// The blast itself still comes back every eight seconds.
	if f.Casts[blast] > 38.5 {
		t.Errorf("%.1f Primordial Blasts besides, want no more than one every eight seconds", f.Casts[blast])
	}
}

// Every Smolder has the next three Runeblades strike again, and after three Runeblades comes a Surging Slash.
func TestRunebladeCounts(t *testing.T) {
	// Windsage and Surging Slash are every Riftblade's.
	f := Run(t, Priority(class.Build(t, runemaster.SpecRiftblade, Only(801087)), Cast(smolder), Cast(blade)), 50)
	if share := per(f, windHit) / per(f, blade); share < 0.70 || share > 0.75*pve+0.02 {
		t.Errorf("Windsage deals %.2f of a Runeblade, want three quarters and what PvE Power adds", share)
	}
	if n := f.Casts[blade] / f.Casts[slash]; n < 2.95 || n > 3.2 {
		t.Errorf("a Surging Slash for every %.2f Runeblades, want three", n)
	}
}

// Hurricane strikes five times in two seconds in which nothing else is cast, seven with Wind Runes.
func TestHurricane(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecRiftblade, Only(645435)), Cast(hurricane), Cast(burst)), 10)
	if n := f.Casts[strike] / f.Casts[hurricane]; n != 5 {
		t.Errorf("%.2f strikes, want five", n)
	}
	wind := class.Picking(runemaster.SpecRiftblade, 706672)
	f = Run(t, Priority(wind.Build(t, runemaster.SpecRiftblade, Only(645435, 706672)), Cast(hurricane), Cast(burst)), 10)
	if n := f.Casts[strike] / f.Casts[hurricane]; n != 7 {
		t.Errorf("%.2f strikes with Wind Runes, want seven", n)
	}
}

// Fracture and the Palm Sigils need Runeshroud, or the four seconds after Hurricane with Waveforged.
func TestWaveforged(t *testing.T) {
	build := class.Build(t, runemaster.SpecRiftblade, Only(645435, 803018))
	if f := Run(t, Priority(build, Cast(hurricane), Cast(fracture), Cast(fireSigil), Cast(burst)), 10); f.Casts[fracture] != 0 || f.Casts[fireSigil] != 0 {
		t.Errorf("%.1f Fractures and %.1f sigils without Waveforged", f.Casts[fracture], f.Casts[fireSigil])
	}
	build = class.Build(t, runemaster.SpecRiftblade, Only(645435, 803018, 705565))
	f := Run(t, Priority(build, Cast(hurricane), Cast(fracture)), 10)
	if n := f.Casts[fracture] / f.Casts[hurricane]; n < 3.5 || n > 4.1 {
		t.Errorf("%.2f Fractures after each Hurricane, want four", n)
	}
	f = Run(t, Priority(build, Cast(hurricane), Line{ID: fireSigil, Without: fireSigil}, Cast(fracture)), 20)
	if share := per(f, sigilHit) / per(f, fracture); share < 0.8 || share > 1.2*pve+0.1 {
		t.Errorf("Palm Sigil: Fire deals %.2f of a Fracture, want 1.2 and what PvE Power adds", share)
	}
}

// Phase Out gives Runeshroud, which the next hit ends.
func TestPhaseOut(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecRiftblade, Only(803018, phaseOut)), Cast(phaseOut), Cast(fracture)), 20)
	if f.Uptime[phaseOut] > 30 || f.Casts[fracture] < 2 {
		t.Errorf("%.0f sec of it and %.1f Fractures, want one for each at most", f.Uptime[phaseOut], f.Casts[fracture])
	}
}

// Genesis releases half of what the character deals to its target in eight seconds.
func TestGenesis(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecRiftblade, Only(500501)), Cast(genesis), Cast(blade), Cast(burst)), 50)
	stored := (f.DPS*300 - f.Damage[genesisHit]) / 300 * 8 * 0.5
	if share := per(f, genesisHit) / stored; share < 0.8 || share > 2.2*pve {
		t.Errorf("it releases %.2f of half of eight seconds' damage", share)
	}
}

// Turbulence gusts six times, and each gust leaves a spiral for six seconds.
func TestTurbulence(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecRiftblade, Only(705575)), Cast(turbulence), Cast(burst)), 10)
	if n := f.Casts[spiral] / f.Casts[turbulence]; n < 33 || n > 36 {
		t.Errorf("%.1f hits of spirals for each, want 36", n)
	}
}

// Hoarfrost ticks as it's cast and every three seconds for 21.
func TestHoarfrost(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecRiftblade, Only(801104)), Line{ID: hoarfrost, Missing: true}, Cast(burst)), 10)
	if n := f.Landed(hoarfrost) / f.Casts[hoarfrost]; n < 7.5 || n > 9.1 {
		t.Errorf("%.2f ticks for each, want eight", n)
	}
}

// Every spec fights with every talent it can have, and with none.
func TestEverySpecFights(t *testing.T) { class.EverySpecFights(t) }

// Every talent says how it's played.
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// A fight that begins in Runeshroud opens with a Fracture, which ends it.
func TestRuneshroudOpener(t *testing.T) {
	opener := func(starts bool) Fight {
		return Run(t, Stealthed(Priority(class.Build(t, runemaster.SpecRiftblade, Only(803018)), Cast(fracture)), starts), 20)
	}
	if on, off := opener(true), opener(false); on.Casts[fracture] != 1 || off.Casts[fracture] != 0 {
		t.Errorf("%.1f Fractures from Runeshroud and %.1f without, want one and none", on.Casts[fracture], off.Casts[fracture])
	}
}

// Wind Walker shortens the Runes' cooldowns by 5% of what's left every five seconds, while Runic Tattoos: Air are on.
func TestWindWalker(t *testing.T) {
	const windWalker, glacialRune = 807376, 807842
	runes := func(buffs string, talents ...int) float64 {
		c := class
		c.Buffs = buffs
		return Run(t, Priority(c.Build(t, runemaster.SpecRiftblade, Only(append(talents, glacialRune)...)), Cast(glacialRune)), 20).Casts[glacialRune]
	}
	const air, water = "_802630s-1", "_801107s-1"
	with, without, other := runes(air, windWalker), runes(air), runes(water, windWalker)
	if with <= without*1.05 || with > without*1.25 {
		t.Errorf("%.1f Glacial Runes, and %.1f without Wind Walker, want about a tenth more", with, without)
	}
	if other > without*1.02 {
		t.Errorf("%.1f Glacial Runes with Runic Tattoos: Water, want none of it", other)
	}
}
