package primalist

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The Primalist's specs, by their CoAC IDs. One Primalist plays them all: the class's spells and
// talents, and the talents of the spec's own tree, each played when the character has it.
const (
	GrovekeeperSpecID  = 58
	WildwalkerSpecID   = 59
	MountainKingSpecID = 60
	GeomancySpecID     = 95
)

// specOptions are the settings of the spec's page.
type specOptions struct {
	startingRage     float64
	effectiveHealing float64
}

// register registers a spec's agent: its Player message (proto.Player_X{}), how to read its
// settings from the player, and how to set it on one.
func register(spec proto.Spec, message any, options func(*proto.Player) specOptions, set func(*proto.Player, any) bool) {
	core.RegisterAgentFactory(
		message,
		spec,
		func(character *core.Character, player *proto.Player) core.Agent {
			return newSpec(character, player, options(player))
		},
		func(player *proto.Player, s interface{}) {
			if !set(player, s) {
				panic("Invalid spec value for " + spec.String() + "!")
			}
		},
	)
}

// RegisterGrovekeeper registers Grovekeeper (spec 58): a melee fighter and healer.
func RegisterGrovekeeper() {
	register(proto.Spec_SpecGrovekeeper, proto.Player_Grovekeeper{}, func(player *proto.Player) specOptions {
		o := player.GetGrovekeeper().GetOptions()
		return specOptions{startingRage: o.GetStartingRage(), effectiveHealing: o.GetEffectiveHealing()}
	}, func(player *proto.Player, s any) bool {
		ps, ok := s.(*proto.Player_Grovekeeper)
		if ok {
			player.Spec = ps
		}
		return ok
	})
}

// RegisterWildwalker registers Wildwalker (spec 59): a melee fighter with a spirit beast.
func RegisterWildwalker() {
	register(proto.Spec_SpecWildwalker, proto.Player_Wildwalker{}, func(player *proto.Player) specOptions {
		return specOptions{startingRage: player.GetWildwalker().GetOptions().GetStartingRage()}
	}, func(player *proto.Player, s any) bool {
		ps, ok := s.(*proto.Player_Wildwalker)
		if ok {
			player.Spec = ps
		}
		return ok
	})
}

// RegisterMountainKing registers Mountain King (spec 60): a two-weapon tank.
func RegisterMountainKing() {
	register(proto.Spec_SpecMountainKing, proto.Player_MountainKing{}, func(player *proto.Player) specOptions {
		return specOptions{startingRage: player.GetMountainKing().GetOptions().GetStartingRage()}
	}, func(player *proto.Player, s any) bool {
		ps, ok := s.(*proto.Player_MountainKing)
		if ok {
			player.Spec = ps
		}
		return ok
	})
}

// RegisterGeomancy registers Geomancy (spec 95): a caster of earth magic.
func RegisterGeomancy() {
	register(proto.Spec_SpecGeomancy, proto.Player_Geomancy{}, func(player *proto.Player) specOptions {
		return specOptions{startingRage: player.GetGeomancy().GetOptions().GetStartingRage()}
	}, func(player *proto.Player, s any) bool {
		ps, ok := s.(*proto.Player_Geomancy)
		if ok {
			player.Spec = ps
		}
		return ok
	})
}

// RegisterAll registers every Primalist spec.
func RegisterAll() {
	RegisterGrovekeeper()
	RegisterWildwalker()
	RegisterMountainKing()
	RegisterGeomancy()
}

// newSpec is the Primalist of the player's spec, with both her resources and her auto attacks.
func newSpec(character *core.Character, player *proto.Player, opts specOptions) *Primalist {
	p := NewPrimalist(character, player)
	p.options = opts

	// Both resources: mana, then Rage, the bar every spec spends.
	p.EnableManaBar()
	rbo := core.RageBarOptions{
		StartingRage:   opts.startingRage,
		RageMultiplier: 1,
	}
	if mh := p.GetMHWeapon(); mh != nil {
		rbo.MHSwingSpeed = mh.SwingSpeed
	}
	if oh := p.GetOHWeapon(); oh != nil {
		rbo.OHSwingSpeed = oh.SwingSpeed
	}
	rbo.RageFromDamageDealtMultiplier = p.rageFromDamageDealt()
	rbo.MoreRage = p.moreRage()
	p.EnableRageBar(rbo)

	p.enableAttacks()
	p.newBeast()
	return p
}

// enableAttacks has the character swing its weapons, or, as Geomancy, shoot its wand: that spec fights at range.
func (p *Primalist) enableAttacks() {
	crit := p.DefaultMeleeCritMultiplier()
	if p.Coac.SpecID != GeomancySpecID {
		p.EnableAutoAttacks(p, core.AutoAttackOptions{
			MainHand:       p.WeaponFromMainHand(crit),
			OffHand:        p.WeaponFromOffHand(crit),
			AutoSwingMelee: true,
		})
		return
	}
	if !p.HasRangedWeapon() {
		return
	}
	wand := p.WeaponFromRanged(crit)
	if item := coac.WieldedIn(p.Coac.Gear).Ranged; item != nil && len(item.Damage) > 0 {
		// A wand deals damage of a school of its own.
		wand.SpellSchool = coac.SimSchool(1 << item.Damage[0].School)
	}
	p.EnableAutoAttacks(p, core.AutoAttackOptions{Ranged: wand, AutoSwingRanged: true})
}

// CaveDwellerRageID is Cave Dweller's first rank, the one of Rage.
const CaveDwellerRageID = 574314

// moreRage is what Cave Dweller adds to the most Rage she can have: the spell counts it in tenths.
func (p *Primalist) moreRage() float64 {
	if rank := p.learnedRank(CaveDwellerRageID); rank != 0 {
		return p.Ability(rank).Value(0) / 10
	}
	return 0
}
