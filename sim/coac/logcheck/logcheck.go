// Package logcheck puts a real fight from a combat log next to the sim: the same character, from its Masterwork link,
// for as long, and by default with the casts that the log has, when it has them. docs/dummy-fight.md says how to use it.
package logcheck

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/combatlog"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Options are what the log doesn't say of the fight.
type Options struct {
	// Link is the character's Masterwork link, from the planner or the in-game addon.
	Link string
	// Level and Armor are the target's: a training dummy's by default (DummyLevel and DummyArmor).
	Level int32
	Armor float64
	// StartingRage is the Rage the fight began with, and Stealth whether it began in the class's stealth: nil
	// for as the class does by itself.
	StartingRage float64
	Stealth      *bool
	// DefaultRotation has the sim play the spec's default rotation, and not the log's casts.
	DefaultRotation bool
	// Iterations is how many fights the sim's numbers are the average of, 500 for 0.
	Iterations int32
}

// The Dynamic Training Dummy's (967254): the server sets it to the player's level, with the base armor of a creature of
// it. 3,750 is a warrior class creature's at level 60. The dummy's class isn't in the server code there is, so the armor
// is the likely value, not a known one.
const (
	DummyLevel = 60
	DummyArmor = 3750
)

// Check is a fight of the log's, and the sim's of the same character.
type Check struct {
	Fight   *combatlog.Fight
	Options Options
	Spec    string
	Result  *proto.RaidSimResult
	// DefaultDPS is the sim's with the spec's default rotation.
	DefaultDPS float64
	// Unplayed are the spells in the log's casts that a rotation can't name, with how often they were cast.
	Unplayed []Unplayed
}

// Unplayed is a spell that the log has the player cast and the replay leaves out.
type Unplayed struct {
	ID    int32
	Name  string
	Times int
}

// Run sims the log's fight.
func Run(fight *combatlog.Fight, opts Options) (*Check, error) {
	if opts.Level == 0 {
		opts.Level = DummyLevel
	}
	if opts.Armor == 0 {
		opts.Armor = DummyArmor
	}
	if opts.Iterations == 0 {
		opts.Iterations = 500
	}
	sim.RegisterAll()
	webdata.Load()

	player, spec, err := character(opts)
	if err != nil {
		return nil, err
	}
	check := &Check{Fight: fight, Options: opts, Spec: spec}
	byDefault, err := simulate(player, fight.Duration(), opts)
	if err != nil {
		return nil, err
	}
	check.Result, check.DefaultDPS = byDefault, byDefault.RaidMetrics.Parties[0].Players[0].Dps.Avg
	if opts.DefaultRotation {
		return check, nil
	}

	castable, err := castables(player)
	if err != nil {
		return nil, err
	}
	var before time.Duration
	player.Rotation, check.Unplayed, before = replay(fight.Casts, castable)
	if len(player.Rotation.PriorityList) == 0 {
		return nil, errors.New("the log has none of the character's spells cast: is the link this character's?")
	}
	check.Result, err = simulate(player, fight.Duration()+before, opts)
	return check, err
}

// simulate has the player fight the target for that long.
func simulate(player *proto.Player, length time.Duration, opts Options) (*proto.RaidSimResult, error) {
	target := core.NewDefaultTarget()
	target = &proto.Target{Level: opts.Level, Stats: slices.Clone(target.Stats), MobType: target.MobType}
	target.Stats[stats.Armor] = opts.Armor
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = length.Seconds()
	encounter.Targets = []*proto.Target{target}

	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: opts.Iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		return nil, errors.New(result.ErrorResult)
	}
	return result, nil
}

// character is the link's character as the sim's player, and its spec's name.
func character(opts Options) (*proto.Player, string, error) {
	player := &proto.Player{
		Name:     "Player",
		Class:    proto.Class_ClassCoac,
		Coac:     &proto.CoacPlayer{Link: strings.TrimSpace(opts.Link)},
		Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAuto},
	}
	c, _, err := coac.SimCharacter(player)
	if err != nil {
		return nil, "", fmt.Errorf("the link can't be read: %w", err)
	}
	spec := ""
	for _, s := range c.Class.Specs {
		if s.ID == c.SpecID {
			spec = s.Name + " " + c.Class.Name
		}
	}
	// The Primalist's specs are the sim's own class.
	switch c.SpecID {
	case 58:
		player.Spec = &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{StartingRage: opts.StartingRage}}}
	case 59:
		player.Spec = &proto.Player_Wildwalker{Wildwalker: &proto.Wildwalker{Options: &proto.Wildwalker_Options{StartingRage: opts.StartingRage}}}
	case 60:
		player.Spec = &proto.Player_MountainKing{MountainKing: &proto.MountainKing{Options: &proto.MountainKing_Options{StartingRage: opts.StartingRage}}}
	case 95:
		player.Spec = &proto.Player_Geomancy{Geomancy: &proto.Geomancy{Options: &proto.Geomancy_Options{StartingRage: opts.StartingRage}}}
	default:
		player.Spec = &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{
			StartingRage: opts.StartingRage, StartInStealth: opts.Stealth,
		}}}
		return player, spec, nil
	}
	player.Class = proto.Class_ClassPrimalist
	return player, spec, nil
}

// castables are the spells that a rotation of the character's can name.
func castables(player *proto.Player) (map[int32]bool, error) {
	result := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
	if result.ErrorResult != "" {
		return nil, errors.New(result.ErrorResult)
	}
	out := map[int32]bool{}
	for _, s := range result.RaidStats.Parties[0].Players[0].Metadata.Spells {
		if id := s.Id.GetSpellId(); id != 0 && s.IsCastable {
			out[id] = true
		}
	}
	return out, nil
}

// late is how long after its time a cast of the log's can still go off in the replay. Procs and resources fall otherwise in
// every fight, so some of them can't be cast when the player did.
const late = 3 * time.Second

// replay is a rotation that casts what the log has, the earliest first, each at its time or soon after it. before is how
// long the first cast comes ahead of the first damage, which the sim's fight has on top.
func replay(casts []combatlog.Cast, castable map[int32]bool) (rotation *proto.APLRotation, unplayed []Unplayed, before time.Duration) {
	if len(casts) > 0 {
		before = max(0, -casts[0].At)
	}
	rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	missing := map[int32]*Unplayed{}
	for _, cast := range casts {
		if !castable[cast.SpellID] {
			if missing[cast.SpellID] == nil {
				missing[cast.SpellID] = &Unplayed{ID: cast.SpellID, Name: cast.Name}
			}
			missing[cast.SpellID].Times++
			continue
		}
		rotation.PriorityList = append(rotation.PriorityList, scheduled(cast.SpellID, max(0, cast.At+before).Round(time.Millisecond)))
	}
	for _, u := range missing {
		unplayed = append(unplayed, *u)
	}
	slices.SortFunc(unplayed, func(a, b Unplayed) int {
		if a.Times != b.Times {
			return b.Times - a.Times
		}
		return int(a.ID - b.ID)
	})
	return rotation, unplayed, before
}

// scheduled is one cast of the spell at that time, or not long after.
func scheduled(id int32, at time.Duration) *proto.APLListItem {
	cast := &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{
		SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}},
	}}}
	inTime := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op:  proto.APLValueCompare_OpLe,
		Lhs: &proto.APLValue{Value: &proto.APLValue_CurrentTime{CurrentTime: &proto.APLValueCurrentTime{}}},
		Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: (at + late).String()}}},
	}}}
	return &proto.APLListItem{Action: &proto.APLAction{
		Condition: inTime,
		Action:    &proto.APLAction_Schedule{Schedule: &proto.APLActionSchedule{Schedule: at.String(), InnerAction: cast}},
	}}
}
