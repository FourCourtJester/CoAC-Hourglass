package grovekeeper

import (
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The server's rotation for Grovekeeper is spec 58's rules in CoARotationData.h, which its
// `.rotation` command (CoARotationAssist.cpp) and its bots use. It tries the rules in order and casts
// the first spell that's ready and whose condition holds:
//
//	Therazane's Rage
//	Grove Guardian
//	Neptulon's Wrath
//	Geode Barrage            with Aftershock up
//	Seismic Wave
//	Seismic Crash            with no Seismic Crash on the target
//	Hand of the Earthmother  below 65% health   (a heal: not modeled)
//	Wildclaw
//	Earthquake               with no Earthquake on the target
//	Ancient of War
//	Sacred Grove ... Primal Instinct            (not modeled)
//	Seismic Spike
//	Geode Barrage
//	Primal Rush
//	Protective Roar
//	... Wand                                    (not modeled)
//
// The server's rules have no items. DefaultRotation starts with Autocast Other Cooldowns, so the
// gear's uses (any item's, read from its data; Ekawa's is Shadowhide Claw's) go first, when they're
// ready, as a player would press them.
//
// If no rule gives a spell, it casts the highest level damage spell that's ready, with a cooldown of
// 15 sec or less and no area: Stoneshard, for a level 60 Grovekeeper.
//
// The `.rotation` command only casts spells that damage, aren't positive and take an enemy as their
// target, and none that charge or need a place on the ground. That leaves out Therazane's Rage (no
// damage), Seismic Wave and Earthquake (cast at a location) and Primal Rush (a charge).
// DefaultRotation keeps them, as a player pressing their own buttons would: it is the rules in order.
// AssistRotation is what the command itself casts.

// DefaultRotation is the server's rules for spec 58 in order, with Stoneshard as the fallback: the
// sim uses it when the player gives no rotation.
func (g *Grovekeeper) DefaultRotation() *proto.APLRotation {
	return g.rotation(false)
}

// AssistRotation is what the server's `.rotation` command casts: DefaultRotation without the spells
// the command can't cast.
func (g *Grovekeeper) AssistRotation() *proto.APLRotation {
	return g.rotation(true)
}

func (g *Grovekeeper) rotation(assist bool) *proto.APLRotation {
	type rule struct {
		spell    *core.Spell
		when     *proto.APLValue
		manual   bool // A spell the `.rotation` command doesn't cast.
		required bool // A condition needing something the character may not have.
	}
	var aftershock *proto.APLValue
	if g.Aftershock != nil {
		aftershock = auraActive(g.Aftershock)
	}
	rules := []rule{
		{spell: g.TherazanesRage, manual: true},
		{spell: g.GroveGuardian, manual: true},
		{spell: g.NeptulonsWrath, manual: true},
		{spell: g.GeodeBarrage, when: aftershock, required: true},
		{spell: g.SeismicWave, manual: true},
		{spell: g.SeismicCrash, when: dotMissing(g.SeismicCrash)},
		{spell: g.Wildclaw},
		{spell: g.Earthquake, when: dotMissing(g.Earthquake), manual: true},
		{spell: g.AncientOfWar, manual: true},
		{spell: g.SeismicSpike},
		{spell: g.GeodeBarrage},
		{spell: g.PrimalRush, manual: true},
		{spell: g.ProtectiveRoar, manual: true},
		{spell: g.Stoneshard},
	}

	out := &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	if !assist {
		out.PriorityList = append(out.PriorityList, &proto.APLListItem{Action: &proto.APLAction{
			Action: &proto.APLAction_AutocastOtherCooldowns{
				AutocastOtherCooldowns: &proto.APLActionAutocastOtherCooldowns{},
			},
		}})
	}
	for _, r := range rules {
		if r.spell == nil || (r.required && r.when == nil) || (assist && r.manual) {
			continue
		}
		out.PriorityList = append(out.PriorityList, &proto.APLListItem{Action: &proto.APLAction{
			Condition: r.when,
			Action: &proto.APLAction_CastSpell{
				CastSpell: &proto.APLActionCastSpell{SpellId: r.spell.ActionID.ToProto()},
			},
		}})
	}
	return out
}

func auraActive(a *core.Aura) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_AuraIsActive{
		AuraIsActive: &proto.APLValueAuraIsActive{AuraId: a.ActionID.ToProto()},
	}}
}

// dotMissing is true when the spell's damage isn't ticking on the target, nil for no spell.
func dotMissing(s *core.Spell) *proto.APLValue {
	if s == nil {
		return nil
	}
	return &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{
		Val: &proto.APLValue{Value: &proto.APLValue_DotIsActive{
			DotIsActive: &proto.APLValueDotIsActive{SpellId: s.ActionID.ToProto()},
		}},
	}}}
}
