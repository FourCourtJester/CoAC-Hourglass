// Package primalist is CoAC's Primalist (class 31), built from Masterwork's data (sim/coac).
package primalist

import (
	"fmt"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// ClassID is the Primalist's CoAC class ID.
const ClassID = 31

type Primalist struct {
	core.Character

	// The character worked out from the data (Coac: gear, talents, racials and character sheet),
	// and its spell modifiers (Mods).
	coac.Caster
	Gear *coac.SimGear
	// Talent and racial effects the sim doesn't model yet.
	Unmodeled []coac.SourcedEffect
	// Gear spells the sim doesn't play yet.
	UnmodeledGear []coac.GearSpell

	// The gear's uses the sim plays, read from the data.
	GearUses []coac.GearUse

	// The spec's settings.
	options specOptions

	// beast is the Spirit Beast, nil without one.
	beast *beast

	spells
}

// NewPrimalist builds the player's CoAC character (player.Coac, or the Masterwork link in it)
// against the data coac.UseData set: gear, base stats and stat conversions. The spec adds the
// resource bars and attacks.
func NewPrimalist(character *core.Character, player *proto.Player) *Primalist {
	c, gear, err := coac.SimCharacter(player)
	if err != nil {
		panic(fmt.Sprintf("primalist: %v", err))
	}
	if c.Class.ID != ClassID {
		panic(fmt.Sprintf("primalist: the character is a %s (class %d)", c.Class.Name, c.Class.ID))
	}
	p := &Primalist{Character: *character, Gear: gear}
	coac.AddGearSummons(&p.Character, gear)
	p.Caster = coac.NewCaster(&p.Character, c)
	c.ApplyBase(&p.Character, gear)
	return p
}

func (p *Primalist) GetCharacter() *core.Character {
	return &p.Character
}

func (p *Primalist) AddRaidBuffs(_ *proto.RaidBuffs) {}

// The racials, Heroic Presence among them, come from the data and count for the Primalist alone.
func (p *Primalist) AddPartyBuffs(_ *proto.PartyBuffs) {}

func (p *Primalist) ApplyTalents() {
	p.Unmodeled = p.Coac.ApplyEffects(&p.Character, p.Gear)
	p.ApplyDamageAuras()
}

func (p *Primalist) Initialize() {
	_, spells := coac.SimData()
	p.GearUses, p.UnmodeledGear = coac.ApplyGearUses(&p.Character, coac.ApplyGearProcs(&p.Character, p.Gear, spells), spells)
	p.registerSpells()
}

func (p *Primalist) Reset(_ *core.Simulation) {
	if p.stoneSkin != nil {
		p.stoneSkin()
	}
}
