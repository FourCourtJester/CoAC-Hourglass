// Package generic is the sim's player for a CoAC spec it has no class code for (SpecCoacGeneric):
// the character from its Masterwork link, with its gear, stats and talents, and each spell it has
// as a sim spell. That's enough for the site to show the character, its talents and the server's
// default rotation, and to edit rotations for it. It fights as far as the data alone plays: its
// auto attacks, the damage spells it casts with its talents' spell modifiers and costs, and its
// gear's procs and uses. Its other spells do nothing.
package generic

import (
	"fmt"
	"slices"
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
	// The character from the data (Coac) and its spell modifiers.
	coac.Caster

	Gear *coac.SimGear
	// Talent and racial effects the sim doesn't model.
	Unmodeled []coac.SourcedEffect
	// The gear's uses the sim plays, and its spells it doesn't.
	GearUses      []coac.GearUse
	UnmodeledGear []coac.GearSpell
}

// New builds the character, with a mana bar when its class has mana, an energy bar when it uses
// energy or its spec's rotation rules read it, and a Rage bar when it uses Rage. A spec of Strength
// or Agility swings its weapons; a spec at range shoots its ranged weapon.
func New(character *core.Character, player *proto.Player) *Generic {
	c, gear, err := coac.SimCharacter(player)
	if err != nil {
		panic(fmt.Sprintf("coac: %v", err))
	}
	g := &Generic{Character: *character, Gear: gear}
	g.Caster = coac.NewCaster(&g.Character, c)
	c.ApplyBase(&g.Character, gear)
	if c.Class.Base.Mana > 0 {
		g.EnableManaBar()
	}
	if c.Class.Power == coac.PowerEnergy || readsEnergy(c.SpecID) {
		g.EnableEnergyBar(100)
	}
	if c.Class.Power == coac.PowerRage {
		rbo := core.RageBarOptions{RageMultiplier: 1}
		if mh := g.GetMHWeapon(); mh != nil {
			rbo.MHSwingSpeed = mh.SwingSpeed
		}
		if oh := g.GetOHWeapon(); oh != nil {
			rbo.OHSwingSpeed = oh.SwingSpeed
		}
		g.EnableRageBar(rbo)
	}
	// Auto Shot, Shoot, Throw and Wand: the ranged weapon swings on its own, for a spec that
	// fights at range (Auto Shot in its rules, or neither Strength nor Agility).
	_, spells := coac.SimData()
	shoots := g.HasRangedWeapon() && slices.ContainsFunc(c.LearnedSpells(spells), func(id int) bool {
		s := spells.Spell(id)
		return s != nil && s.IsAutoRepeat()
	})
	ranged := rangedSpec(c.SpecID)
	aa := core.AutoAttackOptions{}
	if melee(c) && !ranged {
		aa.MainHand = g.WeaponFromMainHand(g.DefaultMeleeCritMultiplier())
		aa.OffHand = g.WeaponFromOffHand(g.DefaultMeleeCritMultiplier())
		aa.AutoSwingMelee = true
	}
	if shoots && (ranged || !melee(c)) {
		aa.Ranged = g.WeaponFromRanged(g.DefaultMeleeCritMultiplier())
		aa.AutoSwingRanged = true
	}
	if aa.AutoSwingMelee || aa.AutoSwingRanged {
		g.EnableAutoAttacks(g, aa)
	}
	return g
}

// melee says whether the spec fights with its weapons: a spec of Strength or Agility.
func melee(c *coac.Character) bool {
	for _, s := range c.Class.Specs {
		if s.ID == c.SpecID {
			return s.PrimaryStat == "Strength" || s.PrimaryStat == "Agility"
		}
	}
	return false
}

// rangedSpec says whether the spec's rotation rules cast Auto Shot: a spec that fights at range.
func rangedSpec(specID int) bool {
	_, spells := coac.SimData()
	for _, r := range spells.RotationRules(specID) {
		if strings.EqualFold(r.Spell, "Auto Shot") {
			return true
		}
	}
	return false
}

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
	g.ApplyDamageAuras()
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

// registerSpells makes each spell the character can cast a sim spell a rotation can name. A damage
// spell deals its damage (Caster.DamageSpell). Any other has its cast time, global cooldown and
// cooldown from the data; one that puts an aura on the caster puts it up (Caster.SelfAura) and
// isn't cast while it's up, one that ticks on its target gets a dot, so a rotation can wait for it
// to fall off, and none is cast twice at one moment.
func (g *Generic) registerSpells(spells *coac.SpellData) {
	for _, id := range g.Coac.LearnedSpells(spells) {
		data := spells.Spell(id)
		if data == nil || g.GetSpell(core.ActionID{SpellID: int32(id)}) != nil {
			continue
		}
		if Plays(data) {
			g.DamageSpell(g.AbilityOf(data))
			continue
		}
		// A stance, form or buff puts its aura up, and isn't cast again while it's up.
		aura := g.SelfAura(data)
		var lastCast time.Duration = -1
		// The ranged weapon's swings are the auto attacks' (New), not the rotation's.
		autoRepeat := data.IsAutoRepeat()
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
			ExtraCastCondition: func(sim *core.Simulation, _ *core.Unit) bool {
				return !autoRepeat && (aura == nil || !aura.IsActive()) && lastCast != sim.CurrentTime
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				lastCast = sim.CurrentTime
				if aura != nil {
					aura.Activate(sim)
				}
				if spell.HasDots() {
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

// Plays says whether the generic player plays the spell: a damage spell it casts, but for Auto
// Shot, Shoot, Throw and Wand, its auto attacks' (New).
func Plays(data *coac.Spell) bool {
	return !data.IsPassive() && !data.IsAutoRepeat() && coac.IsDamageSpell(data)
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
