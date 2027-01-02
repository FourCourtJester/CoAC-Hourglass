package witchdoctor_test

import (
	"math"
	"regexp"
	"strconv"
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/witchdoctor"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	hex       = 504608
	wrath     = 572336
	flare     = 501146
	flareHit  = 802704
	puppets   = 501087
	puppetHit = 802745
	juju      = 501181
	pluck     = 706898
	hexfire   = 573026
	threads   = 572837
	burning   = 807480
	bite      = 573055
	voice     = 801716
	voiceHit  = 504452
	mimic     = 707162
	veil      = 802100
	veilHit   = 806473
	clones    = 704497
	cloneHit  = 706553
	spirit    = 561136

	reclaim    = 572383
	arrow      = 570241
	guile      = 705929
	volley     = 504582
	glaive     = 562719
	godslay    = 806616
	eclipse    = 811117
	eclipseHit = 802717
	blast      = 802712
	umbral     = 501134
	umbralUp   = 504588
	sseratus   = 681222
	viperFire  = 712415
	avatar     = 705943
	lesser     = 706544
	frenzied   = 560748
	mass       = 807450
	gift       = 707650
)

// Hex of Malice ticks eight times in 24 sec, and its ticks crit.
func TestHexOfMalice(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, None), Line{ID: hex, Missing: true}), 50)
	if per := f.Landed(hex)/(f.Casts[hex]-f.Misses[hex]) - 1; per < 7.4 || per > 8.1 {
		t.Errorf("%.2f ticks for each, want eight", per)
	}
	if f.Crits[hex] < 2 {
		t.Errorf("%.1f ticks crit", f.Crits[hex])
	}
}

// Shadow Puppets strikes at once and every 0.75 sec for 3 sec, a Spirit with each, and more often with Voodoo Mind.
func TestShadowPuppets(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Only(500015)), Cast(puppets)), 20)
	if per := plain.Casts[puppetHit] / plain.Casts[puppets]; per < 4.8 || per > 5.1 {
		t.Errorf("%.2f puppets for each, want five", per)
	}
	if plain.Uptime[spirit] < 100 {
		t.Errorf("%.0f sec with a Spirit", plain.Uptime[spirit])
	}
	mind := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Only(500015, 504462, 707168)), Cast(puppets)), 20)
	if mind.Casts[puppetHit]/mind.Casts[puppets] <= plain.Casts[puppetHit]/plain.Casts[puppets] {
		t.Errorf("%.2f puppets for each with Voodoo Mind", mind.Casts[puppetHit]/mind.Casts[puppets])
	}
}

// Puppeteer's Threads deal 15% of what their target took, and Hexfire snaps them.
func TestPuppeteersThreads(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, None), Cast(wrath)), 50)
	// PvE Power raises what they deal a second time, as the server does.
	if share := f.Damage[threads] / f.Damage[wrath]; share < 0.13 || share > 0.25 {
		t.Errorf("the threads deal %.3f of the damage, want 15%% and what PvE Power adds", share)
	}
	snapped := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Only(807042, 704511)), Cast(hexfire), Cast(wrath)), 50)
	if snapped.Casts[threads] <= f.Casts[threads] {
		t.Errorf("the threads end %.1f times with Hexfire, and %.1f without", snapped.Casts[threads], f.Casts[threads])
	}
}

// Voodoo Strings plucks three times for a Bad Juju on a target with Threads.
func TestVoodooStrings(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Only(802087, 705910)), Cast(juju), Cast(wrath)), 50)
	if per := f.Casts[pluck] / f.Landed(juju); per < 2.2 || per > 3.01 {
		t.Errorf("%.2f strings for each Bad Juju, want three but for those with no threads yet", per)
	}
}

// Hexfire has the next Malefic Wrath be Hexfire Wrath, with a Serpent Ward.
func TestHexfireWrath(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Only(807042)), Cast(hexfire), Cast(wrath)), 50)
	if !Near(f.Casts[burning], f.Casts[hexfire], 0.1) || f.Casts[bite] < 3*f.Casts[burning] {
		t.Errorf("%.1f Hexfire Wraths and %.1f bites for %.1f Hexfires", f.Casts[burning], f.Casts[bite], f.Casts[hexfire])
	}
}

// Voice of Bwonsamdi blasts for each puppet's blow, and Veil of Darkness ten times.
func TestVoiceAndVeil(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Only(500015, 801716, 802100)), Cast(voice), Cast(veil), Cast(puppets)), 20)
	if f.Casts[voiceHit] < 4*f.Casts[voice] || !Near(f.Casts[veilHit], 10*f.Casts[veil], 0.02) {
		t.Errorf("%.1f blasts for %.1f Voices, and %.1f for %.1f Veils", f.Casts[voiceHit], f.Casts[voice], f.Casts[veilHit], f.Casts[veil])
	}
}

// Soul Marionette's five clones explode after 8 sec.
func TestSoulMarionette(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Only(704497)), Cast(clones), Cast(wrath)), 20)
	if !Near(f.Casts[cloneHit], 5*f.Casts[clones], 0.02) || f.Crits[wrath] < 5 {
		t.Errorf("%.1f explosions for %.1f Soul Marionettes, and %.1f Malefic Wraths crit", f.Casts[cloneHit], f.Casts[clones], f.Crits[wrath])
	}
}

// Dark Loa's Incantation curses three enemies that Shadowflare strikes, and not two.
func TestDarkLoasIncantation(t *testing.T) {
	build := class.Build(t, witchdoctor.SpecShadowhunting, Only(525377))
	three := RunOn(t, Priority(build, Cast(flare)), 10, Enemies(3, proto.MobType_MobTypeHumanoid))
	two := RunOn(t, Priority(build, Cast(flare)), 10, Enemies(2, proto.MobType_MobTypeHumanoid))
	if three.Damage[hex] == 0 || two.Damage[hex] != 0 {
		t.Errorf("Hex of Malice deals %.0f on three enemies and %.0f on two", three.Damage[hex], two.Damage[hex])
	}
	if two.Casts[flareHit] != 0 && two.Landed(flare)+two.Misses[flare] < 1.9*two.Casts[flare] {
		t.Errorf("Shadowflare strikes %.1f enemies of two", (two.Landed(flare)+two.Misses[flare])/two.Casts[flare])
	}
}

// Malefic Arrow has Malefic Wrath's button, an 8 sec cooldown, and Serpent's Guile after it. The character shoots.
func TestMaleficArrow(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(705928)), Cast(wrath)), 50)
	if f.Casts[wrath] < 34 || f.Casts[wrath] > 38.1 {
		t.Errorf("%.1f Malefic Arrows in five minutes, want one every 8 sec", f.Casts[wrath])
	}
	if per := f.Casts[guile] / f.Landed(wrath); per < 3.8 || per > 4.01 {
		t.Errorf("%.2f wounds for each arrow, want four", per)
	}
	if f.Casts[0] < 60 {
		t.Errorf("%.0f shots", f.Casts[0])
	}
}

// Reclamation collects Spirits, for Spirit Eclipse to strike with each, and turns to Spirit Volley at times.
func TestSpiritsOfTheHunter(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(806288, 801607)), Line{ID: eclipse, Stacked: spirit, AtLeast: 3}, Cast(reclaim)), 50)
	if per := f.Casts[eclipseHit] / f.Casts[eclipse]; per < 2.9 || per > 5 {
		t.Errorf("%.2f blows for each Spirit Eclipse, want one a Spirit", per)
	}
	if share := f.Casts[volley] / (f.Casts[volley] + f.Casts[reclaim]); share < 0.15 || share > 0.35 {
		t.Errorf("%.2f of the shots are Spirit Volleys, want 30%% of those after a Reclamation", share)
	}
	// Each blow's blast strikes the target too, so one enemy takes it.
	if per := f.Casts[blast] / f.Casts[eclipseHit]; per < 0.99 || per > 1.01 {
		t.Errorf("%.2f blasts for each blow on one enemy, want one", per)
	}
}

// Spirit Volley strikes its target and three others, and Spirit Eclipse's blast the target and four others.
func TestVolleyAndBlastTargets(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(806288, 801607)), Line{ID: eclipse, Stacked: spirit, AtLeast: 3}, Cast(reclaim)), 20, Enemies(7, proto.MobType_MobTypeUndead))
	if per := (f.Landed(volley) + f.Misses[volley]) / f.Casts[volley]; per < 3.99 || per > 4.01 {
		t.Errorf("%.2f enemies for each Spirit Volley, want four", per)
	}
	if per := f.Casts[blast] / f.Casts[eclipseHit]; per < 4.99 || per > 5.01 {
		t.Errorf("%.2f blasts for each blow, want five", per)
	}
}

// Godslayer bursts for each Spirit Glaive that lands, and Residual Energy follows Shadow Avatar.
func TestGlaiveAndAvatar(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(806289, 802714, 705943, 706543)), Cast(avatar), Cast(glaive)), 50)
	if !Near(f.Casts[godslay], f.Landed(glaive), 0.06) {
		t.Errorf("%.1f bursts for %.1f Spirit Glaives that land", f.Casts[godslay], f.Landed(glaive))
	}
	if !Near(f.Uptime[lesser], 8*f.Casts[avatar], 0.1) || !Near(f.Uptime[avatar], 15*f.Casts[avatar], 0.1) {
		t.Errorf("%.0f sec of Shadow Avatar and %.0f after it for %.1f casts", f.Uptime[avatar], f.Uptime[lesser], f.Casts[avatar])
	}
}

// Call of Sseratus brings five wards, which attack as they come, every 2 sec for 15 sec. Viper Ward brings one that
// attacks twice as fast with Hexfire Blasts.
func TestWards(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(681222)), Cast(sseratus)), 20)
	if per := f.Casts[bite] / f.Casts[sseratus]; per < 39 || per > 40.1 {
		t.Errorf("%.1f bites for each Call of Sseratus, want 40", per)
	}
	viper := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(681222, 707329)), Cast(sseratus)), 20)
	if per := viper.Casts[bite] / viper.Casts[sseratus]; per < 18 || per > 20.1 || viper.Casts[viperFire] < 0.45*viper.Casts[bite] {
		t.Errorf("%.1f bites for each Viper Ward, want 20, with %.1f blasts", per, viper.Casts[viperFire])
	}
}

// Umbral Glaive comes from ranged attacks, and strikes six times.
func TestUmbralGlaive(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(806288)), Line{ID: hex, Aura: umbralUp}, Cast(reclaim)), 50)
	if f.Casts[umbral] == 0 || f.Damage[umbral] == 0 {
		t.Errorf("%.1f Umbral Glaives for %.0f damage", f.Casts[umbral], f.Damage[umbral])
	}
}

// The editor obtains selectable auras and damage-over-time spells from the sim's metadata.
func TestUmbralGlaiveMetadata(t *testing.T) {
	player := class.Build(t, witchdoctor.SpecShadowhunting, Only(806288))
	result := core.ComputeStats(&proto.ComputeStatsRequest{
		Raid: core.SinglePlayerRaidProto(player, nil, nil, nil), Encounter: core.MakeSingleTargetEncounter(0),
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	meta := result.RaidStats.Parties[0].Players[0].Metadata
	foundDot, foundProc, foundDebuff := false, false, false
	for _, s := range meta.Spells {
		if s.Id.GetSpellId() == umbral {
			foundDot = foundDot || s.HasDot
			if s.IsCastable {
				t.Error("Umbral is a replacement of Hex, not a standalone cast action")
			}
		}
	}
	for _, a := range meta.Auras {
		foundProc = foundProc || a.Id.GetSpellId() == umbralUp
	}
	for _, a := range result.EncounterStats.Targets[0].Metadata.Auras {
		foundDebuff = foundDebuff || a.Id.GetSpellId() == umbral
	}
	if !foundDot || !foundProc || !foundDebuff {
		t.Errorf("editor metadata: Umbral DoT=%v, ready aura=%v, target debuff=%v", foundDot, foundProc, foundDebuff)
	}
}

// A fixed-seed fight drives Umbral through the actual Hex replacement, including recasts
// while the previous leech is active. Each successful application starts a fresh one-second
// timer; no damage from the previous application may arrive afterwards.
func TestUmbralGlaiveRefreshAndAPL(t *testing.T) {
	for _, guarded := range []bool{false, true} {
		name := "as soon as ready"
		if guarded {
			name = "hold for less than two seconds left"
		}
		t.Run(name, func(t *testing.T) {
			player := Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(806288)), Line{ID: hex, Aura: umbralUp}, Cast(reclaim))
			player.BonusStats = &proto.UnitStats{Stats: make([]float64, stats.Len)}
			player.BonusStats.Stats[stats.MeleeHit] = 10000
			player.BonusStats.Stats[stats.SpellHit] = 10000
			player.BonusStats.Stats[stats.MeleeCrit] = 10000
			player.BonusStats.Stats[stats.SpellCrit] = 10000
			if guarded {
				action := player.Rotation.PriorityList[0].Action
				remaining := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
					Op:  proto.APLValueCompare_OpLt,
					Lhs: &proto.APLValue{Value: &proto.APLValue_DotRemainingTime{DotRemainingTime: &proto.APLValueDotRemainingTime{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: umbral}}}}},
					Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "2s"}}},
				}}}
				action.Condition = &proto.APLValue{Value: &proto.APLValue_And{And: &proto.APLValueAnd{Vals: []*proto.APLValue{action.Condition, remaining}}}}
			}
			encounter := core.MakeSingleTargetEncounter(0)
			encounter.Duration = 90
			encounter.DurationVariation = 0
			result := core.RunRaidSim(&proto.RaidSimRequest{
				Raid: core.SinglePlayerRaidProto(player, nil, nil, nil), Encounter: encounter,
				SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 17, IsTest: true, Debug: true},
			})
			if result.ErrorResult != "" {
				t.Fatal(result.ErrorResult)
			}
			// Zero-damage hit = application; positive hit = leech tick. The clock in logs is rounded to .01s.
			events := regexp.MustCompile(`(?m)^\[([0-9.]+)\].*\{SpellID: 501134\} (?:tick )?(Hit|Crit) for ([0-9.]+) damage\.`).FindAllStringSubmatch(result.Logs, -1)
			lastApply, lastTick := -100.0, -100.0
			casts, ticks, early := 0, 0, 0
			for _, e := range events {
				at, _ := strconv.ParseFloat(e[1], 64)
				damage, _ := strconv.ParseFloat(e[3], 64)
				if damage == 0 {
					if at-lastApply < 5.98 {
						early++
					}
					if guarded && at-lastApply < 3.98 {
						t.Errorf("remaining-time condition allowed reapply at %.2fs, only %.2fs after prior apply", at, at-lastApply)
					}
					lastApply = at
					casts++
					continue
				}
				ticks++
				if e[2] == "Crit" {
					t.Error("Umbral leech unexpectedly crit without a periodic-crit aura")
				}
				if elapsed := at - lastApply; elapsed < .98 || elapsed > 6.02 || math.Abs(elapsed-math.Round(elapsed)) > .021 || at-lastTick < .98 {
					t.Errorf("leech tick %.2fs; latest application %.2fs, previous tick %.2fs (one tick per second of current aura)", at, lastApply, lastTick)
				}
				lastTick = at
			}
			if casts < 3 || ticks < 5 || (!guarded && early == 0) {
				t.Errorf("fixture must exercise recasts and damage: %d casts, %d ticks, %d early recasts", casts, ticks, early)
			}
		})
	}
}

// Hexfire Mass brings a ward for 10 sec from 30% of Hex of Malice's hits and ticks, and the ward attacks five times.
func TestHexfireMass(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(mass)), Line{ID: hex, Missing: true}), 50)
	if per := f.Casts[bite] / f.Landed(hex); per < 1.4 || per > 1.6 {
		t.Errorf("%.2f bites for each of Hex of Malice's hits and ticks, want 1.5", per)
	}
}

// Bwonsamdi's Gift raises the Mimic Wards' Spirit Volleys as it does the character's.
func TestGiftOnMimicVolleys(t *testing.T) {
	ratio := func(take Take) float64 {
		own, copied := byCaster(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, take), Cast(mimic), Cast(reclaim)), volley)
		return copied / own
	}
	if with, without := ratio(Every), ratio(But(gift)); !Near(with, without, 0.02) {
		t.Errorf("the wards' Spirit Volleys deal %.3f of the character's with Bwonsamdi's Gift, and %.3f without", with, without)
	}
}

// byCaster is what each of the spell's hits deals on average, the character's and the Mimic Wards'.
func byCaster(t *testing.T, player *proto.Player, id int32) (own, copied float64) {
	t.Helper()
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:      core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter: core.MakeSingleTargetEncounter(0),
		// Average enough mirrored critical strikes to make the ratio check stable.
		SimOptions: &proto.SimOptions{Iterations: 800, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	var dealt, landed [3]float64
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		if a.Id.GetSpellId() != id || a.Id.Tag > 2 {
			continue
		}
		for _, tg := range a.Targets {
			dealt[a.Id.Tag] += tg.Damage
			landed[a.Id.Tag] += float64(tg.Hits + tg.Crits)
		}
	}
	if landed[0] == 0 || landed[2] == 0 {
		t.Fatalf("%.0f of the character's hits and %.0f of the wards'", landed[0], landed[2])
	}
	return dealt[0] / landed[0], dealt[2] / landed[2]
}

// Mimic Ward supplies its owner as the original caster. Its mirrors therefore use
// the owner's hit/crit rolls, not a creature's fixed miss/dodge/crit chances.
func TestMimicWardUsesOwnerCombatTable(t *testing.T) {
	for _, tc := range []struct {
		name     string
		spec     int
		spells   []int
		button   int32
		mirrored int32
	}{
		{"ranged", witchdoctor.SpecShadowhunting, []int{mimic, gift, 806288}, reclaim, volley},
		{"magic", witchdoctor.SpecVoodoo, []int{mimic}, wrath, wrath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			player := Priority(class.Build(t, tc.spec, Only(tc.spells...)), Cast(mimic), Cast(tc.button))
			player.BonusStats = &proto.UnitStats{Stats: make([]float64, stats.Len)}
			for _, stat := range []stats.Stat{stats.MeleeHit, stats.SpellHit, stats.MeleeCrit, stats.SpellCrit} {
				player.BonusStats.Stats[stat] = 10000
			}
			result := core.RunRaidSim(&proto.RaidSimRequest{
				Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
				Encounter:  core.MakeSingleTargetEncounter(0),
				SimOptions: &proto.SimOptions{Iterations: 100, RandomSeed: 17, IsTest: true},
			})
			if result.ErrorResult != "" {
				t.Fatal(result.ErrorResult)
			}
			type counts struct {
				casts, crits, hits, misses, dodges, parries float64
				damage                                      float64
			}
			var own, copy counts
			for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
				if action.Id.GetSpellId() != tc.mirrored {
					continue
				}
				var totals *counts
				switch action.Id.Tag {
				case 0:
					totals = &own
				case 2:
					totals = &copy
				default:
					continue
				}
				for _, target := range action.Targets {
					totals.casts += float64(target.Casts)
					totals.crits += float64(target.Crits)
					totals.hits += float64(target.Hits)
					totals.misses += float64(target.Misses)
					totals.dodges += float64(target.Dodges)
					totals.parries += float64(target.Parries)
					totals.damage += target.Damage
				}
			}
			if own.casts == 0 || copy.casts == 0 {
				t.Fatalf("expected both owner and mirrored casts, got %+v / %+v", own, copy)
			}
			if copy.casts > own.casts {
				t.Errorf("one Mimic Ward copied %.0f casts from %.0f owner casts (recursive copy?)", copy.casts, own.casts)
			}
			if own.hits+own.misses+own.dodges+own.parries != 0 {
				t.Fatalf("owner's capped hit/crit fixture is not deterministic: %+v", own)
			}
			if copy.hits+copy.misses+copy.dodges+copy.parries != 0 || copy.crits != copy.casts {
				t.Errorf("capped owner's mirror must always hit and crit: %+v", copy)
			}
			if !Near(copy.damage/(copy.hits+copy.crits), own.damage/(own.hits+own.crits), 0.05) {
				t.Errorf("mirrored damage per landed hit %.2f, owner %.2f", copy.damage/(copy.hits+copy.crits), own.damage/(own.hits+own.crits))
			}
		})
	}
}

// Mimic Wards cast Malefic Wrath after the character.
func TestMimicWard(t *testing.T) {
	build := class.Build(t, witchdoctor.SpecVoodoo, Every)
	f := Run(t, Priority(build, Cast(mimic), Cast(wrath)), 50)
	plain := Run(t, Priority(build, Cast(wrath)), 50)
	if f.Casts[wrath] < 1.1*plain.Casts[wrath] || f.Casts[wrath] > 2*plain.Casts[wrath] {
		t.Errorf("%.1f Malefic Wraths with Mimic Wards, and %.1f without", f.Casts[wrath], plain.Casts[wrath])
	}
}

// Frenzied Spirits lasts 4 sec for each Spirit it takes.
func TestFrenziedSpirits(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecShadowhunting, Only(806288, 560748)), Line{ID: frenzied, Stacked: spirit, AtLeast: 3}, Cast(reclaim)), 50)
	if per := f.Uptime[frenzied] / f.Casts[frenzied]; per < 11 || per > 20.1 {
		t.Errorf("%.1f sec for each Frenzied Spirits, want 12 to 20", per)
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// A Serpent Ward has an aura while it stands, so a rotation can put down the next as it goes.
func TestSerpentWardStands(t *testing.T) {
	const ward = 500960
	build := class.Build(t, witchdoctor.SpecShadowhunting, None)
	f := Run(t, Priority(build, Line{ID: ward, Without: ward}, Cast(reclaim)), 20)
	want := f.Uptime[ward] / 60
	if f.Casts[ward] < want || f.Casts[ward] > want+1 {
		t.Errorf("%.1f Serpent Wards in %.0f sec with one there, want one a minute", f.Casts[ward], f.Uptime[ward])
	}
	spammed := Run(t, Priority(build, Cast(ward)), 20)
	if spammed.Casts[ward] < 10*f.Casts[ward] {
		t.Errorf("%.1f Serpent Wards without the condition, and %.1f with it", spammed.Casts[ward], f.Casts[ward])
	}
}
