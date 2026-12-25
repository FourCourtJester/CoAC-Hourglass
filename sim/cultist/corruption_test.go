package cultist_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/cultist"
)

// The server's rotation plays with no talents, with one of each choice, and with every talent, and
// more talents deal more damage. Throw, which the data reads as a free half second cast, isn't cast.
func TestCorruptionDefaultRotation(t *testing.T) {
	bare := run(t, build(t, cultist.SpecCorruption, none), 20)
	first := run(t, build(t, cultist.SpecCorruption, every), 20)
	second := run(t, build(t, cultist.SpecCorruption, others(t, cultist.SpecCorruption)), 20)
	t.Logf("%.1f DPS with no talents, %.1f and %.1f with each side of the choices", bare.dps, first.dps, second.dps)
	if first.dps <= bare.dps || second.dps <= bare.dps {
		t.Error("talents didn't raise the damage")
	}
	for _, id := range []int32{502220, 806897, 502141, 502182, 803398} {
		if first.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	if first.casts[2764] != 0 {
		t.Errorf("Throw cast %.1f times", first.casts[2764])
	}
}

// Corruption's spells the default rotation seldom reaches deal damage when they come first.
func TestCorruptionSpells(t *testing.T) {
	player := priority(build(t, cultist.SpecCorruption, every), []int32{803339, 801153},
		500712, 255275, 800432, 520388, 801153, 806897, 502141, 504904, 808038, 502182, 802575)
	f := run(t, player, 20)
	t.Logf("%.1f DPS", f.dps)
	for _, id := range []int32{
		500712, 354191, // Ancient Curse and its second hit
		800432, // Psychic Suppression
		520450, // Vision of Doom
		804999, // Tentacle of C'Thun
		573311, // Eldritch Command
		301988, // the void portals
		806039, // Black Prayer
		504904, // Wrath of the Black Empire
	} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	for _, id := range []int32{803340, 706725, 300605, 301067} {
		if f.uptime[id] <= 0 {
			t.Errorf("aura %d never came up", id)
		}
	}
}

// The Insanity spells wait for their Insanity and spend it. Godblade has no other source than Blade of
// the Empire's 20 and the 10 a critical Hammer of Twilight gives back.
func TestInsanityGates(t *testing.T) {
	player := build(t, cultist.SpecGodblade, none)
	if f := run(t, priority(player, nil, 504904, 806830, 572846, 808038, 802575), 5); f.casts[504904]+f.casts[806830]+f.casts[572846]+f.casts[808038]+f.casts[802575] != 0 {
		t.Error("an Insanity spell was cast with no Insanity")
	}
	f := run(t, priority(player, nil, 806830, 502122), 20)
	most := (20*f.casts[502122] + 10*f.crits[806830]) / 40
	if f.casts[806830] <= 0 || f.casts[806830] > most {
		t.Errorf("%.1f Hammers of Twilight, want up to %.1f for the Insanity", f.casts[806830], most)
	}
}

// At 100 Insanity, Total Madness keeps the Insanity for 10 sec and then takes all of it. Restore
// Sanity can only be cast then.
func TestTotalMadness(t *testing.T) {
	player := build(t, cultist.SpecGodblade, none)
	f := run(t, priority(player, nil, 502122), 5)
	if f.uptime[803061] <= 0 || f.uptime[803060] <= 0 {
		t.Fatal("no Total Madness at 100 Insanity")
	}
	restored := run(t, priority(player, nil, 801157, 502122), 5)
	if restored.casts[801157] <= 0 {
		t.Error("Restore Sanity never cast")
	}
	if restored.uptime[803061] >= f.uptime[803061] {
		t.Error("Restore Sanity didn't end Total Madness")
	}
}

// Twilight Horror takes Eldritch Shock's 8 sec cooldown off. Whether that deals more is the rotation's to
// say: the Insanity it takes is Sanity Tap's mana too.
func TestTwilightHorror(t *testing.T) {
	shocks := func(player *proto.Player) float64 {
		return run(t, priority(player, nil, 802575, 808038, 806897, 502141, 502182), 20).casts[808038]
	}
	with, without := shocks(build(t, cultist.SpecCorruption, every)), shocks(build(t, cultist.SpecCorruption, but(560977)))
	if most := 300.0/8 + 1; without > most || with <= without {
		t.Errorf("%.1f Eldritch Shocks with Twilight Horror, %.1f without, want more and at most %.0f", with, without, most)
	}
}

// A talent the sim plays raises the damage of a rotation that uses it. Each is compared with the
// same build without it, its choice's other side left out of both.
func TestCorruptionTalentsRaiseDamage(t *testing.T) {
	const darkwither, sanityTap = 502220, 802575
	for name, id := range map[string]int{
		"Abyssal Destruction": 300308, "Call of C'Thun": 301317, "Call of N'Zoth": 300306, "Corruptor's Gaze": 802048,
		"Dread": 301315, "Glimpse of Madness": 500719, "Unrelenting Void": 704527,
		"Worrysome Idol": 706917,
	} {
		gain := talentGain(t, cultist.SpecCorruption, id, []int32{803339, 801153},
			sanityTap, darkwither, 801153, 806897, 502141, 808038, 502182)
		t.Logf("%s: %+.1f%%", name, gain*100)
		if gain <= 0 {
			t.Errorf("%s made the damage %.1f%% lower", name, -gain*100)
		}
		// The tentacles' 20%, not the Cultist's.
		if id == 802048 && gain > 0.06 {
			t.Errorf("Corruptor's Gaze raised all the damage by %.1f%%, not the tentacles'", gain*100)
		}
	}
}

// others is every talent of the spec but the first of each choice.
func others(t *testing.T, spec int) func(*coac.TalentInfo) bool {
	first := map[int]bool{}
	for _, pair := range choices(t, spec) {
		first[pair[0].ID] = true
	}
	return func(tl *coac.TalentInfo) bool { return !first[tl.ID] }
}

// talentGain is how much more damage the rotation deals with the talent than without it, as a share.
func talentGain(t *testing.T, spec, talent int, before []int32, ids ...int32) float64 {
	t.Helper()
	return talentGainOver(t, 100, spec, talent, before, ids...)
}

func talentGainOver(t *testing.T, fights int32, spec, talent int, before []int32, ids ...int32) float64 {
	t.Helper()
	other := 0
	for _, pair := range choices(t, spec) {
		for i, tl := range pair {
			if tl.Ranks[0].Spell == talent {
				other = pair[1-i].Ranks[0].Spell
			}
		}
	}
	dps := func(player *proto.Player) float64 { return run(t, priority(player, before, ids...), fights).dps }
	return dps(build(t, spec, but(other)))/dps(build(t, spec, but(talent, other))) - 1
}

// Eldritch Screams has Corrupt Mind put Mind Rot on its target, for 3% more spell hit.
func TestEldritchScreams(t *testing.T) {
	missed := func(casts float64, talents ...int) float64 {
		only := func(talent *coac.TalentInfo) bool {
			for _, id := range talents {
				if talent.Ranks[0].Spell == id {
					return true
				}
			}
			return false
		}
		f := run(t, priority(build(t, cultist.SpecCorruption, only), nil, 560109, 804275, 502141), 100)
		if f.casts[560109] < casts {
			t.Fatalf("%.1f Corrupt Minds", f.casts[560109])
		}
		return f.misses[502141] / f.casts[502141]
	}
	if with, without := missed(3.9, 560109, 525049), missed(0, 560109); with >= without {
		t.Errorf("%.3f of the Gazes miss with Eldritch Screams, %.3f without", with, without)
	}
}

// TestTentacleAuraInRotation has the rotation read the Tentacle of C'Thun's aura by its spell, as
// the site's editor names it: Darkwither only while the tentacle has more than 42 sec of its 45 left.
func TestTentacleAuraInRotation(t *testing.T) {
	const tentacle, darkwither = 801153, 502220
	player := priority(build(t, cultist.SpecCorruption, every), nil, tentacle, darkwither)
	left := &proto.APLValue{Value: &proto.APLValue_AuraRemainingTime{AuraRemainingTime: &proto.APLValueAuraRemainingTime{
		AuraId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: tentacle}}}}}
	player.Rotation.PriorityList[1].Action.Condition = &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op: proto.APLValueCompare_OpGt, Lhs: left, Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "42s"}}}}}}
	gated := run(t, player, 5)
	player.Rotation.PriorityList[1].Action.Condition = nil
	free := run(t, player, 5)
	t.Logf("Darkwither is cast %.1f times while the tentacle has over 42 sec left, %.1f times with no condition", gated.casts[darkwither], free.casts[darkwither])
	if gated.casts[tentacle] == 0 || gated.casts[darkwither] == 0 || gated.casts[darkwither] > free.casts[darkwither]/2 {
		t.Error("the rotation didn't read the tentacle's aura")
	}
}

// With Yawning Decay, every third Horrorbolt deals half its damage again over 3 sec, and counts as
// the first of the next three: about a sixth of the Horrorbolts' damage. Counted as the fourth, the
// decay would deal about an eighth. PvE Power doesn't scale the copy again.
func TestYawningDecayEveryThirdHorrorbolt(t *testing.T) {
	f := run(t, priority(build(t, cultist.SpecCorruption, every), nil, 502182), 20)
	if share := f.damage[706910] / f.damage[502182]; share < 0.15 || share > 0.18 {
		t.Errorf("Yawning Decay dealt %.3f of the Horrorbolts' damage, want about 0.167", share)
	}
}

// Gaze of C'Thun's and Obliteration Beam's hits proc what a cast's would: the 3 pieces of the Dreadmist
// Raiment fire Mythical Volley, once in 15 sec at most.
func TestGazeAndBeamProcItems(t *testing.T) {
	player := build(t, cultist.SpecCorruption, every)
	player.Coac.Link = dreadmist(player.Coac.Link)
	f := run(t, priority(player, nil, 806897, 502141), 20)
	if volleys := f.casts[823697]; volleys <= 0 || volleys > 300.0/15+1 {
		t.Errorf("Mythical Volley cast %.1f times in 300 sec, want some and at most one in 15 sec", volleys)
	}
}

// dreadmist is the link with three pieces of the Dreadmist Raiment on: head, shoulders and chest.
func dreadmist(link string) string {
	gear := regexp.MustCompile(`([?&]g=)([^&]*)`)
	slots := strings.Split(gear.FindStringSubmatch(link)[2], ".")
	slots[0], slots[2], slots[4] = "16698", "16701", "16700"
	return gear.ReplaceAllString(link, "${1}"+strings.Join(slots, "."))
}

// Vision of Doom can't crit (ADR 0039).
func TestVisionOfDoomNeverCrits(t *testing.T) {
	f := run(t, priority(build(t, cultist.SpecCorruption, every), []int32{803339, 801153}, 520388, 801153, 502182), 20)
	if f.hits[520450] <= 0 || f.crits[520450] != 0 {
		t.Errorf("Vision of Doom hit %.1f times and crit %.1f", f.hits[520450], f.crits[520450])
	}
}

// The server doubles the Tentacle of C'Thun's hits (ADR 0039): each hits about as hard as an Eldritch
// Command, which isn't doubled. Undoubled, it would hit for about half.
func TestTentacleOfCthunDoubled(t *testing.T) {
	f := run(t, priority(build(t, cultist.SpecCorruption, every), []int32{803339, 801153}, 801153, 806897, 502141, 502182), 20)
	share := (f.damage[804999] / f.hits[804999]) / (f.damage[573311] / f.hits[573311])
	if share < 0.85 || share > 1.3 {
		t.Errorf("a tentacle hit is %.2f of an Eldritch Command, want about 1", share)
	}
}

// Unrelenting Void raises the spells of the Cultist's summons as it does the Cultist's (ADR 0039).
func TestUnrelentingVoidRaisesTheTentacle(t *testing.T) {
	const mindRot, unrelenting = 300300, 704527
	perHit := func(take func(*coac.TalentInfo) bool) float64 {
		f := run(t, priority(build(t, cultist.SpecCorruption, take), []int32{803339, 801153},
			802575, 502220, 801153, 806897, 502141, 808038, 502182), 20)
		return f.damage[804999] / f.hits[804999]
	}
	if gain := perHit(but(mindRot))/perHit(but(mindRot, unrelenting)) - 1; gain < 0.1 {
		t.Errorf("Unrelenting Void raised a tentacle hit by %.1f%%", gain*100)
	}
}
