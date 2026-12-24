package generic_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Ranger's Archery, a spec that shoots, and Guardian's Gladiator, one that doesn't.
const (
	classRanger, specArchery       = 21, 28
	classGuardian, specInspiration = 18, 20

	// Their talents, by ID.
	deftHands, doubleThePace = 34159, 4186 // 5% and 10% melee and ranged haste
	bannerBoy                = 29798       // Melee haste alone, 10% at rank 2

	// Items, and the ranged weapon's place among a character's.
	bow, thrownWeapon = 1414559, 466
	rangedSlot        = 16
)

// bare is a character of the spec with those talents and that ranged weapon (0 for none) only.
func bare(class, spec int, talents map[int32]int32, ranged int32) *proto.Player {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	gear := make([]*proto.CoacItem, rangedSlot+1)
	for i := range gear {
		gear[i] = &proto.CoacItem{}
	}
	gear[rangedSlot].Id = ranged
	return &proto.Player{
		Class: proto.Class_ClassCoac,
		Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
		Coac: &proto.CoacPlayer{ClassId: int32(class), SpecId: int32(spec), RaceId: int32(data.Characters.Races[0].ID),
			Talents: talents, Gear: gear},
	}
}

// inSim is the player's character as a fight starts with it.
func inSim(player *proto.Player) *core.Character {
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	return env.Raid.Parties[0].Players[0].GetCharacter()
}

func same(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// A character that knows Auto Shot shoots a third faster than its weapon says, on the server: a 2.4 sec bow
// every 1.8 sec (AscensionAutoShotHaste.cpp).
func TestKnowingAutoShotSpeedsTheBow(t *testing.T) {
	archer := inSim(bare(classRanger, specArchery, nil, bow)).PseudoStats
	if archer.RangedSpeedMultiplier != 1.33 || archer.MeleeSpeedMultiplier != 1 {
		t.Errorf("a Ranger shoots %.2f and strikes %.2f times as fast, want 1.33 and 1", archer.RangedSpeedMultiplier, archer.MeleeSpeedMultiplier)
	}
	if got := inSim(bare(classGuardian, specInspiration, nil, 0)).PseudoStats.RangedSpeedMultiplier; got != 1 {
		t.Errorf("a Guardian, which doesn't know Auto Shot, has a ranged speed of %.2f, want 1", got)
	}
}

// Haste for melee and ranged attacks speeds both. Haste for melee attacks leaves the bow alone.
func TestHasteForMeleeAndRangedSpeedsTheBow(t *testing.T) {
	archer := inSim(bare(classRanger, specArchery, map[int32]int32{deftHands: 1, doubleThePace: 1}, bow))
	if got := archer.PseudoStats.RangedSpeedMultiplier; !same(got, 1.33*1.05*1.10) {
		t.Errorf("Deft Hands and Double The Pace have the bow shoot %.4f times as fast, want %.4f", got, 1.33*1.05*1.10)
	}
	if got := archer.PseudoStats.MeleeSpeedMultiplier; !same(got, 1.05*1.10) {
		t.Errorf("and the blade strike %.4f times as fast, want %.4f", got, 1.05*1.10)
	}
	bard := inSim(bare(classGuardian, specInspiration, map[int32]int32{bannerBoy: 2}, 0)).PseudoStats
	if !same(bard.MeleeSpeedMultiplier, 1.1) || bard.RangedSpeedMultiplier != 1 {
		t.Errorf("Banner Boy speeds melee attacks by %.2f and ranged ones by %.2f, want 1.10 and 1",
			bard.MeleeSpeedMultiplier, bard.RangedSpeedMultiplier)
	}
}

// Nimble gives 20% of Agility as ranged haste rating, which an archer's shots get.
func TestRangedRatingsReachAnArchersShots(t *testing.T) {
	const nimble = 0.20
	archer := inSim(bare(classRanger, specArchery, nil, bow))
	if got, want := archer.GetStat(stats.MeleeHaste), nimble*archer.GetStat(stats.Agility); want <= 0 || !same(got, want) {
		t.Errorf("%.2f haste rating, want %.2f", got, want)
	}
}

// casts is how often the spell is cast in the spec's default rotation, and how many times its ranged
// weapon swings by itself.
func casts(t *testing.T, player *proto.Player, spells ...int32) (cast, shots float64) {
	t.Helper()
	computed := computeStats(player)
	if computed.ErrorResult != "" {
		t.Fatal(computed.ErrorResult)
	}
	player.Rotation = computed.RaidStats.Parties[0].Players[0].CoacDefaultRotation
	result := runSim(player)
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		n := 0.0
		for _, tg := range a.Targets {
			n += float64(tg.Casts)
		}
		for _, id := range spells {
			if a.Id.GetSpellId() == id {
				cast += n
			}
		}
		if a.Id.GetOtherId() == proto.OtherAction_OtherActionShoot {
			shots += n
		}
	}
	return cast, shots
}

// Throw and Shoot are the ranged weapon's own attack, not a spell to fill a rotation with, and only a
// weapon one of them is for attacks by itself.
func TestTheRangedWeaponSwingsByItself(t *testing.T) {
	const throw, shoot = 2764, 3018
	data, _ := coac.SimData()
	for _, cls := range data.Characters.Classes {
		for _, spec := range cls.Specs {
			if n, _ := casts(t, bare(cls.ID, spec.ID, nil, 0), throw, shoot); n != 0 {
				t.Errorf("%s %s, with no ranged weapon, threw or shot %.0f times", spec.Name, cls.Name, n)
			}
		}
	}
	for _, w := range []struct {
		name   string
		id     int32
		swings bool
	}{{"a bow", bow, true}, {"nothing", 0, false}} {
		if n, shots := casts(t, bare(classRanger, specArchery, nil, w.id), throw, shoot); n != 0 || (shots > 0) != w.swings {
			t.Errorf("with %s, an archer cast %.0f throws or shots and shot %.0f times by itself", w.name, n, shots)
		}
	}
}

// Each ranged attack fits its own weapons: Auto Shot and Shoot a bow, Throw a thrown weapon.
func TestRangedSwingsFitTheirWeapons(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	for _, c := range []struct {
		name  string
		spell int
		item  int
		fits  bool
	}{
		{"Auto Shot with a bow", 75, bow, true}, {"Shoot with a bow", 3018, bow, true}, {"Throw with a bow", 2764, bow, false},
		{"Auto Shot with a thrown weapon", 75, thrownWeapon, false}, {"Throw with a thrown weapon", 2764, thrownWeapon, true},
		{"Wand with a bow", 5019, bow, false},
	} {
		s := spells.Spell(c.spell)
		if !s.IsRangedSwing() {
			t.Errorf("%s isn't the ranged weapon's own attack", s.SpellName)
		}
		if got := s.FitsWeapon(data.Item(c.item)); got != c.fits {
			t.Errorf("%s: %v, want %v", c.name, got, c.fits)
		}
	}
}

// What does nothing in a fight has no cost, cooldown or global cooldown to hold it back: a rotation that
// names it doesn't cast it at every moment, or at all.
func TestIdleSpellsAreNeverCast(t *testing.T) {
	const autoAttack, stickyFingers = 6603, 804669
	player := bare(classRanger, specArchery, nil, bow)
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	character := env.Raid.Parties[0].Players[0].GetCharacter()
	rotation := &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	for _, id := range []int32{autoAttack, stickyFingers} {
		if character.GetSpell(core.ActionID{SpellID: id}) == nil {
			t.Fatalf("no sim spell %d for a rotation to name", id)
		}
		rotation.PriorityList = append(rotation.PriorityList, &proto.APLListItem{Action: &proto.APLAction{
			Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{
				SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}}}}})
	}
	player.Rotation = rotation
	// The metrics leave these casts out; the log has them.
	r := core.RunRaidSim(&proto.RaidSimRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, Debug: true, DebugFirstIteration: true}})
	if r.ErrorResult != "" {
		t.Fatal(r.ErrorResult)
	}
	if !strings.Contains(r.Logs, "Hit for") {
		t.Error("the log has no hits: the character didn't fight")
	}
	for _, id := range []int32{autoAttack, stickyFingers} {
		if n := strings.Count(r.Logs, fmt.Sprintf("Casting {SpellID: %d}", id)); n != 0 {
			t.Errorf("spell %d was cast %d times, want 0", id, n)
		}
	}
}
