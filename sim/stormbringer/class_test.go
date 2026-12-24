package stormbringer_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/stormbringer"
)

// The spells a rotation names, at level 60, and what they bring.
const (
	shock, shockTicks, callLightning = 504634, 560336, 501395
	electrocute, conjureStorm        = 501428, 501420
	discharge, bodyOfLightning       = 807259, 500041
	bodyHit, charge                  = 800406, 804826
	ascendance, thunderKing          = 681110, 804591
	ragingStorm, static              = 800014, 803102

	armOfThorim, thorimsPatch, forked = 567520, 570174, 582304
	volt, thunderWave, fluxHit        = 501409, 707220, 705644
	cage, electrocuting               = 560030, 804592
	lordly, chargedConduit            = 801841, 803790

	aeroblast, aeroblastEcho, updraft = 501455, 802750, 570166
	gale, kiss, unshackle             = 570141, 501446, 706625
	skyfall, skyfallHit, windpelt     = 804830, 807133, 806016
	elementalDraft, invigorated       = 802354, 680918
	comforted, hurricanes             = 584235, 570129
)

// pve is the most PvE Power makes of a copy, which it scales once more, as on the server.
const pve = 1.2475

const iterations = 60

// plays has a Stormbringer of the spec with the talents cast the lines.
func plays(t *testing.T, spec int, take classtest.Take, lines ...classtest.Line) classtest.Fight {
	t.Helper()
	return classtest.Run(t, classtest.Priority(class.Build(t, spec, take), lines...), iterations)
}

// per is what each hit of the spell deals.
func per(f classtest.Fight, id int32) float64 { return f.Damage[id] / f.Landed(id) }

// with is a line that waits for so much Static.
func with(id int32, amount int) classtest.Line {
	return classtest.Line{ID: id, Stacked: static, AtLeast: amount}
}

// Shock ticks twice for a tenth of its hit each, and for half as much more with Voltaic Bursts.
func TestShockTicks(t *testing.T) {
	for _, want := range []struct {
		take  classtest.Take
		share float64
	}{{classtest.None, 0.10}, {classtest.Only(705639), 0.15}} {
		f := plays(t, stormbringer.SpecLightning, want.take, classtest.Cast(shock), classtest.Cast(discharge))
		if share := per(f, shockTicks) / per(f, shock); share < want.share*0.98 || share > want.share*pve*1.02 {
			t.Errorf("a tick deals %.3f of the hit, want %.3f and what PvE Power adds", share, want.share)
		}
		if ticks := f.Landed(shockTicks) / f.Landed(shock); !classtest.Near(ticks, 2, 0.02) {
			t.Errorf("%.2f ticks for each hit, want 2", ticks)
		}
	}
}

// Call Lightning waits for the Static that Shocks bring: five Shocks for two.
func TestStaticPaysForCallLightning(t *testing.T) {
	f := plays(t, stormbringer.SpecLightning, classtest.None, classtest.Cast(callLightning), classtest.Cast(shock), classtest.Cast(discharge))
	gained := 20*f.Landed(shock) - 20*f.Casts[discharge]
	if spent := 50 * f.Casts[callLightning]; f.Casts[callLightning] == 0 || spent > gained || spent < gained-100 {
		t.Errorf("%.0f Static spent of %.0f", spent, gained)
	}
}

// Arm of Thorim deals twice as much with Superconductor and a hundred Static.
func TestSuperconductor(t *testing.T) {
	lines := []classtest.Line{with(armOfThorim, 100), classtest.Cast(shock)}
	plain := plays(t, stormbringer.SpecLightning, classtest.Only(801847), lines...)
	more := plays(t, stormbringer.SpecLightning, classtest.Only(801847, 705646), lines...)
	if times := per(more, armOfThorim) / per(plain, armOfThorim); !classtest.Near(times, 2, 0.08) {
		t.Errorf("Superconductor deals %.2f times as much, want 2", times)
	}
}

// Thorim's Gift burns three times for 15% of the hit each.
func TestThorimsGift(t *testing.T) {
	f := plays(t, stormbringer.SpecLightning, classtest.Every, with(armOfThorim, 50), classtest.Cast(shock), classtest.Cast(discharge))
	if share := per(f, thorimsPatch) / per(f, armOfThorim); share < 0.15*0.98 || share > 0.15*pve*1.02 {
		t.Errorf("a tick deals %.3f of the hit, want 0.15 and what PvE Power adds", share)
	}
	if ticks := f.Landed(thorimsPatch) / f.Landed(armOfThorim); !classtest.Near(ticks, 3, 0.05) {
		t.Errorf("%.2f ticks for each hit, want 3", ticks)
	}
}

// Electrocute is only for a target below 35% health, but for Electrocutioner; Never Strikes Twice? has a quarter of them
// strike again.
func TestElectrocute(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(electrocute), classtest.Cast(shock), classtest.Cast(discharge)}
	// Every Lightning has Electrocutioner; a Wind doesn't.
	without := plays(t, stormbringer.SpecWind, classtest.None, lines...)
	if casts := without.Casts[electrocute]; casts < 10 || casts > 19 {
		t.Errorf("%.1f Electrocutes in the 105 sec below 35%%, want up to one every 6 sec", casts)
	}
	once := plays(t, stormbringer.SpecLightning, classtest.None, lines...)
	if once.Casts[electrocute] < without.Casts[electrocute]+5 {
		t.Errorf("%.1f Electrocutes with Electrocutioner, %.1f without", once.Casts[electrocute], without.Casts[electrocute])
	}
	// The second strike counts as a cast of its own.
	twice := plays(t, stormbringer.SpecLightning, classtest.Only(804828), lines...)
	if once.Landed(electrocute) == 0 || twice.Casts[electrocute] < once.Casts[electrocute]*1.1 || twice.Casts[electrocute] > once.Casts[electrocute]*1.4 {
		t.Errorf("%.1f strikes with Never Strikes Twice?, %.1f without", twice.Casts[electrocute], once.Casts[electrocute])
	}
}

// Flux Arc deals 15% of Call Lightning again to the target that Arm of Thorim marks.
func TestFluxArc(t *testing.T) {
	f := plays(t, stormbringer.SpecLightning, classtest.Only(801847, 705643, 801869),
		classtest.Cast(armOfThorim), classtest.Cast(callLightning), classtest.Cast(shock), classtest.Cast(discharge))
	if share := per(f, fluxHit) / per(f, callLightning); share < 0.13 || share > 0.15*pve*1.08 {
		t.Errorf("Flux Arc deals %.3f of Call Lightning, want 0.15 and what PvE Power adds", share)
	}
}

// One Forked Lightning in twenty that lands brings a Thunder Wave.
func TestThunderWave(t *testing.T) {
	f := plays(t, stormbringer.SpecLightning, classtest.Only(801851, 705692), classtest.Cast(forked), classtest.Cast(discharge), classtest.Cast(shock))
	if share := f.Casts[thunderWave] / f.Landed(forked); share < 0.02 || share > 0.08 {
		t.Errorf("%.3f Thunder Waves for each Forked Lightning, want 0.05", share)
	}
}

// Electrical Charge takes twenty seconds to bring ten of Charged Conduit, which keep the Static.
func TestElectricalCharge(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(callLightning), classtest.Cast(shock), classtest.Cast(discharge)}
	f := plays(t, stormbringer.SpecLightning, classtest.Only(704149), lines...)
	if up := f.Uptime[chargedConduit]; !classtest.Near(up, 100, 0.06) {
		t.Errorf("Charged Conduit is up %.0f sec of 300, want a third", up)
	}
	if plain := plays(t, stormbringer.SpecLightning, classtest.None, lines...); f.Casts[callLightning] < plain.Casts[callLightning]*1.5 {
		t.Errorf("%.1f Call Lightnings with Electrical Charge, %.1f without", f.Casts[callLightning], plain.Casts[callLightning])
	}
}

// Lightning Cage has each damaging spell bring 20 more Static, and Storm Ascendance 10.
func TestMoreStatic(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(cage), classtest.Cast(ascendance), classtest.Cast(callLightning), classtest.Cast(shock), classtest.Cast(discharge)}
	plain := plays(t, stormbringer.SpecLightning, classtest.None, lines...)
	for name, talent := range map[string]int{"Lightning Cage": 560030, "Storm Ascendance": 681110} {
		if f := plays(t, stormbringer.SpecLightning, classtest.Only(talent), lines...); f.Casts[callLightning] < plain.Casts[callLightning]+2 {
			t.Errorf("%.1f Call Lightnings with %s, %.1f without", f.Casts[callLightning], name, plain.Casts[callLightning])
		}
	}
}

// Raging Storm ends with the Thunder King that brought it (since live-2026-12-22).
func TestRagingStormEnds(t *testing.T) {
	f := plays(t, stormbringer.SpecLightning, classtest.Every, classtest.Cast(thunderKing), classtest.Cast(callLightning), classtest.Cast(shock), classtest.Cast(discharge))
	if f.Uptime[ragingStorm] <= 0 || f.Uptime[ragingStorm] > f.Uptime[thunderKing] {
		t.Errorf("Raging Storm is up %.0f sec and Thunder King %.0f", f.Uptime[ragingStorm], f.Uptime[thunderKing])
	}
}

// Body of Lightning strikes with every hit and tick of the character's.
func TestBodyOfLightning(t *testing.T) {
	f := plays(t, stormbringer.SpecLightning, classtest.Every, classtest.Cast(charge), classtest.Line{ID: volt, Missing: true}, classtest.Cast(bodyOfLightning), classtest.Cast(shock), classtest.Cast(discharge))
	if f.Casts[bodyHit] < 5*f.Casts[bodyOfLightning] {
		t.Errorf("%.1f hits for %.1f casts", f.Casts[bodyHit], f.Casts[bodyOfLightning])
	}
	double := plays(t, stormbringer.SpecWind, classtest.Only(500041, 705686), classtest.Cast(bodyOfLightning), classtest.Cast(shock), classtest.Cast(discharge))
	single := plays(t, stormbringer.SpecWind, classtest.Only(500041), classtest.Cast(bodyOfLightning), classtest.Cast(shock), classtest.Cast(discharge))
	if times := per(double, bodyHit) / per(single, bodyHit); !classtest.Near(times, 2, 0.1) {
		t.Errorf("Storm Clouds deals %.2f times as much, want 2", times)
	}
}

// Taking a talent that gives damage away loses some. The margin is for the dice of so few fights.
func TestTalentsAddDamage(t *testing.T) {
	rotations := map[int][]classtest.Line{
		stormbringer.SpecLightning: {classtest.Cast(thunderKing), classtest.Cast(ascendance), classtest.Cast(cage), {ID: volt, Missing: true}, with(armOfThorim, 60), with(callLightning, 50), classtest.Cast(electrocute), classtest.Cast(807585), classtest.Cast(shock), classtest.Cast(discharge)},
		stormbringer.SpecWind:      {classtest.Cast(unshackle), classtest.Cast(kiss), classtest.Cast(skyfall), {ID: updraft, Missing: true}, classtest.Cast(aeroblast), classtest.Cast(gale), classtest.Cast(shock), classtest.Cast(discharge)},
	}
	for spec, talents := range map[int][]int{
		stormbringer.SpecLightning: {705646, 570173, 707055, 804278, 705667, 707054, 301298, 300593, 705643, 705645, 704149, 707618, 801869, 300610, 804591, 681110},
		stormbringer.SpecWind:      {705721, 500580, 707548, 705700, 705708, 705662, 300839, 704209, 712431, 300834, 706625, 804830},
	} {
		all := classtest.Run(t, classtest.Priority(class.Build(t, spec, classtest.Every), rotations[spec]...), 60)
		for _, talent := range talents {
			f := classtest.Run(t, classtest.Priority(class.Build(t, spec, classtest.But(talent)), rotations[spec]...), 60)
			if f.DPS >= all.DPS*1.002 {
				t.Errorf("spec %d without %d: %.0f DPS, %.0f with it", spec, talent, f.DPS, all.DPS)
			}
		}
	}
}

// Aeroblast strikes again for 40% of its hit, which PvE Power doesn't scale twice, and brings a charge of Gale with
// Evergale.
func TestAeroblast(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(aeroblast), classtest.Cast(gale), classtest.Cast(shock), classtest.Cast(discharge)}
	f := plays(t, stormbringer.SpecWind, classtest.Only(804036, 705717), lines...)
	if share := per(f, aeroblastEcho) / per(f, aeroblast); !classtest.Near(share, 0.40, 0.05) {
		t.Errorf("the echo deals %.3f of the hit, want 0.40", share)
	}
	if most := 33 + f.Casts[aeroblast]; f.Casts[gale] < 35 || f.Casts[gale] > most+1 {
		t.Errorf("%.1f Gales with %.1f Aeroblasts", f.Casts[gale], f.Casts[aeroblast])
	}
	if plain := plays(t, stormbringer.SpecWind, classtest.Only(804036), lines...); plain.Casts[gale] > 34 {
		t.Errorf("%.1f Gales without Evergale, want a charge every 10 sec", plain.Casts[gale])
	}
}

// Updraft ticks at once and then every 3 sec for 20, and a second one adds nothing while it's there.
func TestUpdraft(t *testing.T) {
	lines := []classtest.Line{{ID: updraft, Missing: true}, classtest.Cast(shock), classtest.Cast(discharge)}
	f := plays(t, stormbringer.SpecWind, classtest.None, lines...)
	if ticks := (f.Landed(updraft) - f.Casts[updraft]) / f.Casts[updraft]; ticks < 5 || ticks > 7 {
		t.Errorf("%.1f ticks for each Updraft, want 7 less those after the fight", ticks)
	}
	often := plays(t, stormbringer.SpecWind, classtest.None, classtest.Cast(updraft), classtest.Cast(shock), classtest.Cast(discharge))
	if often.Damage[updraft] > f.Damage[updraft]*1.25 {
		t.Errorf("Updraft deals %.0f cast over itself, %.0f kept up", often.Damage[updraft], f.Damage[updraft])
	}
}

// The Air Elemental casts Windpelt every 2 sec, none of the character's spell power in it, with a stack of Invigoration
// for each hit.
func TestAirElemental(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(shock), classtest.Cast(discharge)}
	f := plays(t, stormbringer.SpecWind, classtest.None, lines...)
	if casts := f.Casts[windpelt]; !classtest.Near(casts, 150, 0.02) {
		t.Errorf("%.1f Windpelts in 300 sec, want 150", casts)
	}
	if hit := per(f, windpelt); hit < 85 || hit > 86*1.15*pve*1.05 {
		t.Errorf("a Windpelt deals %.0f, want 86 and what Invigoration adds", hit)
	}
	if missed := f.Misses[windpelt] / f.Casts[windpelt]; missed < 0.13 || missed > 0.21 {
		t.Errorf("%.2f of them miss, want 0.17", missed)
	}
	more := plays(t, stormbringer.SpecWind, classtest.Only(712431, 570128, 706628), lines...)
	if per(more, windpelt) < per(f, windpelt)*1.1 {
		t.Errorf("a Windpelt deals %.0f with Invigoration's talents, %.0f without", per(more, windpelt), per(f, windpelt))
	}
	fast := plays(t, stormbringer.SpecWind, classtest.Only(704209), lines...)
	if fast.Casts[windpelt] < f.Casts[windpelt]*1.07 || fast.Uptime[comforted] < 280 {
		t.Errorf("%.1f Windpelts with Comforting Winds, %.1f without", fast.Casts[windpelt], f.Casts[windpelt])
	}
}

// Skyfall strikes once with the Air Elemental's next hit, for much more than Windpelt.
func TestSkyfall(t *testing.T) {
	f := plays(t, stormbringer.SpecWind, classtest.Only(804830), classtest.Cast(skyfall), classtest.Cast(shock), classtest.Cast(discharge))
	if f.Casts[skyfall] < 2 || !classtest.Near(f.Casts[skyfallHit], f.Casts[skyfall], 0.15) {
		t.Errorf("%.1f strikes for %.1f casts", f.Casts[skyfallHit], f.Casts[skyfall])
	}
	if per(f, skyfallHit) < 2683 {
		t.Errorf("Skyfall deals %.0f, want more than 2,683", per(f, skyfallHit))
	}
}

// Unshackle lasts 15 sec, and 3 more for each spell that uses Static up with Wrath of Al'Akir.
func TestWrathOfAlAkir(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(unshackle), classtest.Cast(aeroblast), classtest.Cast(gale), classtest.Cast(shock), classtest.Cast(discharge)}
	plain := plays(t, stormbringer.SpecWind, classtest.Only(706625, 300839), lines...)
	if each := plain.Uptime[unshackle] / plain.Casts[unshackle]; !classtest.Near(each, 15, 0.05) || !classtest.Near(plain.Uptime[hurricanes], plain.Uptime[unshackle], 0.05) {
		t.Errorf("Unshackle lasts %.1f sec and Hurricanes %.0f in all", each, plain.Uptime[hurricanes])
	}
	if long := plays(t, stormbringer.SpecWind, classtest.Only(706625, 300834), lines...); long.Uptime[unshackle] < plain.Uptime[unshackle]*1.3 {
		t.Errorf("Unshackle is up %.0f sec with Wrath of Al'Akir, %.0f without", long.Uptime[unshackle], plain.Uptime[unshackle])
	}
}

// Discharge needs 20 Static and spends it by its own effect, which counts it as a spender for Wrath of
// Al'Akir (live-2026-12-19.2).
func TestDischargeLengthensUnshackle(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(unshackle), {ID: discharge, Aura: unshackle, Stacked: static, AtLeast: 20}, classtest.Cast(shock)}
	plain := plays(t, stormbringer.SpecWind, classtest.Only(706625, 300839), lines...)
	long := plays(t, stormbringer.SpecWind, classtest.Only(706625, 300834), lines...)
	if long.Casts[discharge] == 0 || long.Uptime[unshackle] < plain.Uptime[unshackle]*2 {
		t.Errorf("Unshackle is up %.0f sec with Wrath of Al'Akir and %.1f Discharges, %.0f without", long.Uptime[unshackle], long.Casts[discharge], plain.Uptime[unshackle])
	}
}

// Aeromancy has the Air Elemental cast an Updraft of its own.
func TestAeromancy(t *testing.T) {
	f := plays(t, stormbringer.SpecWind, classtest.Only(705708), classtest.Line{ID: updraft, Missing: true}, classtest.Cast(shock), classtest.Cast(discharge))
	if f.Landed(elementalDraft) < 8*f.Casts[updraft] {
		t.Errorf("%.1f ticks for %.1f Updrafts, want 11 each", f.Landed(elementalDraft), f.Casts[updraft])
	}
	if hit := per(f, elementalDraft); hit < 26*1.25 || hit > 26*1.25*1.3*pve {
		t.Errorf("a tick deals %.1f, want 32.5 and what Invigoration adds", hit)
	}
}
