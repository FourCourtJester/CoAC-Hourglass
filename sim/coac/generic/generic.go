// Package generic is the sim's player for a CoAC spec it has no class code for (SpecCoacGeneric):
// the character from its Masterwork link, with its gear, stats and talents, and each spell it has
// as a sim spell that does nothing. That's enough for the site to show the character, its talents
// and the server's default rotation, and to edit rotations for it. It doesn't fight: a run deals
// only what its gear's procs and uses do.
package generic

import (
	"fmt"
	"strings"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

func RegisterGeneric() {
	core.RegisterAgentFactory(
		proto.Player_CoacGeneric{},
		proto.Spec_SpecCoacGeneric,
		func(character *core.Character, options *proto.Player) core.Agent {
			return New(character, options)
		},
		func(player *proto.Player, spec interface{}) {
			playerSpec, ok := spec.(*proto.Player_CoacGeneric)
			if !ok {
				panic("Invalid spec value for a CoAC spec!")
			}
			player.Spec = playerSpec
		},
	)
}

// Generic is a CoAC character of any class.
type Generic struct {
	core.Character

	Coac *coac.Character
	Gear *coac.SimGear
	// Talent and racial effects the sim doesn't model.
	Unmodeled []coac.SourcedEffect
	// The gear's uses the sim plays, and its spells it doesn't.
	GearUses      []coac.GearUse
	UnmodeledGear []coac.GearSpell
}

// New builds the character, with a mana bar when its class has mana and an energy bar when it
// uses energy or its spec's rotation rules read it.
func New(character *core.Character, player *proto.Player) *Generic {
	c, gear, err := coac.SimCharacter(player)
	if err != nil {
		panic(fmt.Sprintf("coac: %v", err))
	}
	g := &Generic{Character: *character, Coac: c, Gear: gear}
	c.ApplyBase(&g.Character, gear)
	if c.Class.Base.Mana > 0 {
		g.EnableManaBar()
	}
	if c.Class.Power == powerEnergy || readsEnergy(c.SpecID) {
		g.EnableEnergyBar(100)
	}
	return g
}

// The class data's power type for energy.
const powerEnergy = 3

// readsEnergy says whether the spec's rotation rules read energy.
func readsEnergy(specID int) bool {
	_, spells := coac.SimData()
	for _, r := range spells.RotationRules(specID) {
		if r.When == coac.RuleResource && strings.EqualFold(r.Argument, "energy") {
			return true
		}
	}
	return false
}

func (g *Generic) GetCharacter() *core.Character { return &g.Character }

func (g *Generic) AddRaidBuffs(_ *proto.RaidBuffs) {}

func (g *Generic) AddPartyBuffs(_ *proto.PartyBuffs) {}

func (g *Generic) ApplyTalents() {
	g.Unmodeled = g.Coac.ApplyEffects(&g.Character, g.Gear)
}

func (g *Generic) Initialize() {
	_, spells := coac.SimData()
	g.GearUses, g.UnmodeledGear = coac.ApplyGearUses(&g.Character, coac.ApplyGearProcs(&g.Character, g.Gear, spells), spells)
	g.registerSpells(spells)
	g.registerRuleAuras(spells)
}

func (g *Generic) Reset(_ *core.Simulation) {}

// CoacTalentTrees are the character's trees, with no word on how the sim plays them: it plays none.
func (g *Generic) CoacTalentTrees() []*proto.CoacTalentTree { return g.Coac.TalentTrees(nil) }

func (g *Generic) CoacLoadout() []*proto.CoacLoadoutEntry { return g.Coac.Loadout(nil, g.Unmodeled) }

// DefaultRotation is the server's rotation rules for the spec, with the spells the character has.
func (g *Generic) DefaultRotation() *proto.APLRotation {
	_, spells := coac.SimData()
	return coac.RotationUnit{Unit: &g.Unit, Character: g.Coac, Spells: spells}.Rotation(false)
}

// registerSpells makes each spell the character can cast a sim spell a rotation can name, with its
// cast time, global cooldown and cooldown from the data, that does nothing. A spell that ticks on
// its target gets a dot, so a rotation can wait for it to fall off.
func (g *Generic) registerSpells(spells *coac.SpellData) {
	for _, id := range g.Coac.LearnedSpells(spells) {
		data := spells.Spell(id)
		if data == nil || g.GetSpell(core.ActionID{SpellID: int32(id)}) != nil {
			continue
		}
		config := core.SpellConfig{
			ActionID:    core.ActionID{SpellID: int32(id)},
			SpellSchool: core.SpellSchoolPhysical,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagAPL | core.SpellFlagNoMetrics,
			Cast: core.CastConfig{DefaultCast: core.Cast{
				CastTime: time.Duration(data.CastTimeMs()) * time.Millisecond,
			}},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				if spell.Dot(target) != nil {
					spell.Dot(target).Apply(sim)
				}
			},
		}
		if gcd := data.StartRecoveryTime; gcd > 0 {
			config.Cast.DefaultCast.GCD = min(max(time.Duration(gcd)*time.Millisecond, core.GCDMin), core.GCDDefault)
		}
		if cd := max(data.RecoveryTime, data.CategoryRecoveryTime); cd > 0 {
			config.Cast.CD = core.Cooldown{Timer: g.NewTimer(), Duration: time.Duration(cd) * time.Millisecond}
		}
		if data.IsPeriodic() {
			if ticks, every := periodic(data); ticks > 0 {
				config.Dot = core.DotConfig{
					Aura:          core.Aura{Label: fmt.Sprintf("%s (%d)", data.SpellName, id)},
					NumberOfTicks: ticks,
					TickLength:    every,
					OnTick:        func(*core.Simulation, *core.Unit, *core.Dot) {},
				}
			}
		}
		g.RegisterSpell(config)
	}
}

// periodic is the spell's ticks and the time between them, from its first periodic effect.
func periodic(data *coac.Spell) (int32, time.Duration) {
	for _, e := range data.Effects() {
		if e.Amplitude > 0 && data.DurationMs() > 0 {
			return int32(max(data.DurationMs()/e.Amplitude, 1)), time.Duration(e.Amplitude) * time.Millisecond
		}
	}
	return 0, 0
}

// registerRuleAuras gives the character and its targets an aura for each one the spec's rules read
// that the sim has none of, so the rules' conditions keep them. Nothing puts them up.
func (g *Generic) registerRuleAuras(spells *coac.SpellData) {
	seen := map[string]bool{}
	aura := func(unit *core.Unit, name string) {
		key := fmt.Sprintf("%d/%s", unit.UnitIndex, strings.ToLower(name))
		if name == "" || seen[key] || unit.GetAura(name) != nil {
			return
		}
		seen[key] = true
		config := core.Aura{Label: name, Duration: core.NeverExpires}
		if ids := spells.Named(name); len(ids) > 0 {
			config.ActionID = core.ActionID{SpellID: int32(ids[0])}
			if s := spells.Spell(ids[0]); s != nil && s.StackAmount > 1 {
				config.MaxStacks = int32(s.StackAmount)
			}
		}
		if unit.GetAuraByID(config.ActionID) != nil && !config.ActionID.IsEmptyAction() {
			return
		}
		unit.RegisterAura(config)
	}
	for _, r := range spells.RotationRules(g.Coac.SpecID) {
		switch r.When {
		case coac.RuleHasAura, coac.RuleMissingAura, coac.RuleAuraStacks:
			aura(&g.Unit, r.Argument)
		case coac.RuleTargetAura, coac.RuleMissingDebuff:
			if !g.hasDotNamed(spells, r.Argument) {
				for _, t := range g.Env.Encounter.TargetUnits {
					aura(t, r.Argument)
				}
			}
		}
	}
}

// hasDotNamed says whether one of the character's spells of that name has a dot.
func (g *Generic) hasDotNamed(spells *coac.SpellData, name string) bool {
	for _, s := range g.Spellbook {
		if d := spells.Spell(int(s.ActionID.SpellID)); d != nil && strings.EqualFold(d.SpellName, name) && s.HasDots() {
			return true
		}
	}
	return false
}
