package primalist

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The default rotation is the server's rotation rules for the character's spec (CoARotationData.h,
// read from Masterwork's server.rotationRules), which its `.rotation` command (CoARotationAssist.cpp)
// and its bots use. It tries the rules in order and casts the first spell that's ready and whose
// condition holds; when none does, it casts the highest level damage spell that's ready, with a
// cooldown of 15 sec or less and no area. coac.RotationUnit builds it from the data alone, for any
// spec: a spec's own code only has to register its spells.
//
// The server's rules have no items. DefaultRotation starts with Autocast Other Cooldowns, so the
// gear's uses go first, when they're ready, as a player would press them. It keeps the spells the
// `.rotation` command can't cast (no damage, a place on the ground, a charge), as a player pressing
// their own buttons would. AssistRotation is what the command itself casts.

// RotationUnit is the character as coac.RotationUnit reads it.
func (p *Primalist) RotationUnit() coac.RotationUnit {
	_, spells := coac.SimData()
	return coac.RotationUnit{Unit: &p.Unit, Character: p.Coac, Spells: spells}
}

// DefaultRotation is the server's rules for the spec in order, with the fallback: the sim uses it
// when the player gives no rotation.
func (p *Primalist) DefaultRotation() *proto.APLRotation {
	return p.RotationUnit().Rotation(false)
}

// AssistRotation is what the server's `.rotation` command casts: DefaultRotation without the spells
// the command can't cast.
func (p *Primalist) AssistRotation() *proto.APLRotation {
	return p.RotationUnit().Rotation(true)
}
