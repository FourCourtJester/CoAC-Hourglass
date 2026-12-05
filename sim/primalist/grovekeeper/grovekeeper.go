// Package grovekeeper is the Primalist's Grovekeeper spec (CoAC spec 58): a melee fighter with
// mana and Rage both.
package grovekeeper

import (
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/primalist"
)

func RegisterGrovekeeper() {
	core.RegisterAgentFactory(
		proto.Player_Grovekeeper{},
		proto.Spec_SpecGrovekeeper,
		func(character *core.Character, options *proto.Player) core.Agent {
			return NewGrovekeeper(character, options)
		},
		func(player *proto.Player, spec interface{}) {
			playerSpec, ok := spec.(*proto.Player_Grovekeeper)
			if !ok {
				panic("Invalid spec value for Grovekeeper!")
			}
			player.Spec = playerSpec
		},
	)
}

type Grovekeeper struct {
	*primalist.Primalist
	spells

	Options *proto.Grovekeeper_Options
}

func (g *Grovekeeper) Initialize() {
	g.Primalist.Initialize()
	g.registerSpells()
}

func NewGrovekeeper(character *core.Character, options *proto.Player) *Grovekeeper {
	g := &Grovekeeper{
		Primalist: primalist.NewPrimalist(character, options),
		Options:   options.GetGrovekeeper().GetOptions(),
	}

	// Both resources: mana, then Rage, the bar the spec spends most.
	g.EnableManaBar()
	rbo := core.RageBarOptions{
		StartingRage:   g.Options.GetStartingRage(),
		RageMultiplier: 1,
	}
	if mh := g.GetMHWeapon(); mh != nil {
		rbo.MHSwingSpeed = mh.SwingSpeed
	}
	if oh := g.GetOHWeapon(); oh != nil {
		rbo.OHSwingSpeed = oh.SwingSpeed
	}
	rbo.RageFromDamageDealtMultiplier = g.rageFromDamageDealt()
	g.EnableRageBar(rbo)

	g.EnableAutoAttacks(g, core.AutoAttackOptions{
		MainHand:       g.WeaponFromMainHand(g.DefaultMeleeCritMultiplier()),
		OffHand:        g.WeaponFromOffHand(g.DefaultMeleeCritMultiplier()),
		AutoSwingMelee: true,
	})

	return g
}
