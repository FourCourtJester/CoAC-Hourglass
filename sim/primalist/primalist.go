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

	// The character worked out from the data: gear, talents, racials and character sheet.
	Coac *coac.Character
	Gear *coac.SimGear
	// Talent and racial effects the sim doesn't model yet.
	Unmodeled []coac.SourcedEffect
	// Gear spells the sim doesn't play yet.
	UnmodeledGear []coac.GearSpell

	// Shadowhide Claw's use, nil without the Claw.
	ShadowhideInfusion     *core.Spell
	ShadowhideInfusionAura *core.Aura
	ShadowhideStrike       *core.Spell

	// The talents' spell modifiers.
	Mods coac.SpellMods
	// The cooldown timers of the spell categories (Cast).
	categoryTimers map[int]*core.Timer
}

// NewPrimalist builds the player's CoAC character (player.Coac, or the Masterwork link in it)
// against the data coac.UseData set: gear, base stats and stat conversions. The spec adds the
// resource bars and attacks.
func NewPrimalist(character *core.Character, player *proto.Player) *Primalist {
	data, spells := coac.SimData()
	if data == nil {
		panic("primalist: no CoAC data loaded (coac.UseData)")
	}
	coacPlayer := player.Coac
	if link := coacPlayer.GetLink(); link != "" {
		imported, err := coac.ParseLink(link).Player(data)
		if err != nil {
			panic(fmt.Sprintf("primalist: the Masterwork link: %v", err))
		}
		coacPlayer = imported.Player
	}
	c, err := data.PlayerCharacter(coacPlayer, spells)
	if err != nil {
		panic(fmt.Sprintf("primalist: %v", err))
	}
	if c.Class.ID != ClassID {
		panic(fmt.Sprintf("primalist: the character is a %s (class %d)", c.Class.Name, c.Class.ID))
	}
	gear, err := data.SimGear(c.Gear, spells)
	if err != nil {
		panic(fmt.Sprintf("primalist: %v", err))
	}

	p := &Primalist{Character: *character, Coac: c, Gear: gear}
	c.ApplyBase(&p.Character, gear)
	mods, _ := spells.SpellMods(c.TalentSpells(), c.Level)
	p.Mods = mods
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
	p.UnmodeledGear = p.applyGearUses(coac.ApplyGearProcs(&p.Character, p.Gear, spells))
}

func (p *Primalist) Reset(_ *core.Simulation) {}
