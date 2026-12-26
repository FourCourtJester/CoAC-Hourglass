// Package generic is the sim's player for a CoAC spec it has no class code for (SpecCoacGeneric):
// the character from its Masterwork link, with its gear, stats and talents, and each spell it has
// as a sim spell. That's enough for the site to show the character, its talents and the server's
// default rotation, and to edit rotations for it. It fights as far as the data alone plays: its
// auto attacks, the damage spells it casts with its talents' spell modifiers and costs, and its
// gear's procs and uses. Its other spells do nothing.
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
	// The character from the data (Coac) and its spell modifiers.
	coac.Caster

	Gear *coac.SimGear
	// Talent and racial effects the sim doesn't model.
	Unmodeled []coac.SourcedEffect
	// The gear's uses the sim plays, and its spells it doesn't.
	GearUses      []coac.GearUse
	UnmodeledGear []coac.GearSpell
	// The spec's own code, nil for a spec with none (RegisterSpec).
	Spec Spec

	options *proto.CoacGeneric_Options
}

// Spec is a spec's own code on the generic player: the spells, talents and auras the data alone
// doesn't play.
type Spec interface {
	// Initialize registers the spec's spells and auras. It runs before the generic player
	// registers the rest of the character's spells, which skips any spell it has.
	Initialize(g *Generic)
	Reset(sim *core.Simulation)
	// TalentStatus says how the sim plays each talent of the spec's.
	TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string)
}

var specs = map[int]func(g *Generic) Spec{}

// RegisterSpec gives a spec its own code on the generic player.
func RegisterSpec(specID int, build func(g *Generic) Spec) {
	specs[specID] = build
}

// How much Focus and energy come back in a second, before what speeds them
// (LiveClassResourcePolicy::RangerFocusPerSecond and Player::Regenerate in the server's source). Ranger
// is the one class with Focus.
const (
	focusPerSecond  = 12.0
	energyPerSecond = 10.0
)

// A class of Runic Power starts a fight with none and has at most mostRunicPower (Player::InitStatsForLevel). runeTime
// is how long a rune takes to come back, which no class of the server's has.
const (
	mostRunicPower = 100.0
	runeTime       = 10 * time.Second
)

// New builds the character, with a mana bar when its class has mana, an energy bar when it uses
// energy or its spec's rotation rules read it, or Focus, and a Rage or Runic Power bar when it uses
// that. A spec of Strength or Agility swings its weapons; a spec at range shoots its ranged weapon.
func New(character *core.Character, player *proto.Player) *Generic {
	c, gear, err := coac.SimCharacter(player)
	if err != nil {
		panic(fmt.Sprintf("coac: %v", err))
	}
	g := &Generic{Character: *character, Gear: gear}
	coac.AddGearSummons(&g.Character, gear)
	g.options = player.GetCoacGeneric().GetOptions()
	g.Caster = coac.NewCaster(&g.Character, c)
	g.TooltipCoefficients = true
	c.ApplyBase(&g.Character, gear)
	if c.Class.Base.Mana > 0 {
		g.EnableManaBar()
	}
	if c.Class.Power == coac.PowerEnergy || readsEnergy(c.SpecID) {
		g.EnableEnergyBar(100)
	}
	if c.Class.Power == coac.PowerFocus {
		// Focus is energy that comes back at another pace. On the energy bar, a rotation can ask how much
		// there is.
		g.EnableEnergyBar(100)
		g.EnergyTickMultiplier = focusPerSecond / energyPerSecond
	}
	if c.Class.Power == coac.PowerRunic {
		// The class has no runes, only the power.
		g.EnableRunicPowerBar(0, mostRunicPower, runeTime, nil, nil)
	}
	if c.Class.Power == coac.PowerRage {
		_, spells := coac.SimData()
		rbo := core.RageBarOptions{StartingRage: g.StartingRage(), RageMultiplier: 1, MoreRage: c.MoreRage(spells)}
		if mh := g.GetMHWeapon(); mh != nil {
			rbo.MHSwingSpeed = mh.SwingSpeed
		}
		if oh := g.GetOHWeapon(); oh != nil {
			rbo.OHSwingSpeed = oh.SwingSpeed
		}
		g.EnableRageBar(rbo)
	}
	// Auto Shot, Shoot, Throw and Wand: the ranged weapon swings on its own, for a spec that
	// fights at range (Auto Shot in its rules, or neither Strength nor Agility), with a weapon one
	// of them is for. A wand shoots only when the player has it do so.
	_, spells := coac.SimData()
	weapon := coac.WieldedIn(c.Gear).Ranged
	shoots, repeats, wand := false, false, false
	for _, id := range c.LearnedSpells(spells) {
		if s := spells.Spell(id); g.HasRangedWeapon() && s != nil && s.IsRangedSwing() && s.FitsWeapon(weapon) {
			shoots, repeats, wand = true, repeats || s.IsAutoRepeat(), wand || s.IsWand()
		}
	}
	ranged := c.FightsAtRange()
	aa := core.AutoAttackOptions{}
	if melee(c) && !ranged {
		aa.MainHand = g.WeaponFromMainHand(g.DefaultMeleeCritMultiplier())
		aa.OffHand = g.WeaponFromOffHand(g.DefaultMeleeCritMultiplier())
		aa.AutoSwingMelee = true
	}
	if shoots && (ranged || !melee(c)) {
		aa.Ranged = g.WeaponFromRanged(g.DefaultMeleeCritMultiplier())
		aa.AutoSwingRanged, aa.ThrowsByHand, aa.Wand = !wand || g.options.GetUseWand(), !repeats, wand
	}
	if aa.AutoSwingMelee || aa.AutoSwingRanged || aa.Wand {
		g.EnableAutoAttacks(g, aa)
	}
	if build := specs[c.SpecID]; build != nil {
		g.Spec = build(g)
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

// StartingRage is the Rage the player has the fight start with, for a class whose own code makes its Rage bar.
func (g *Generic) StartingRage() float64 { return g.options.GetStartingRage() }

// StartsInStealth says whether the character begins the fight in its class's stealth: as the player set it, or as the class
// does by itself.
func (g *Generic) StartsInStealth(byItself bool) bool {
	if g.options == nil || g.options.StartInStealth == nil {
		return byItself
	}
	return *g.options.StartInStealth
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
	g.Resource = coac.NewResource(&g.Character, g.Coac.Class.ID)
	if g.Spec != nil {
		g.Spec.Initialize(g)
	}
	g.registerSpells(spells)
	g.registerRuleAuras(spells)
}

func (g *Generic) Reset(sim *core.Simulation) {
	if g.Spec != nil {
		g.Spec.Reset(sim)
	}
}

// CoacTalentTrees are the character's trees, with how the spec's code plays each talent; with no
// code, no word on it.
func (g *Generic) CoacTalentTrees() []*proto.CoacTalentTree {
	return g.Coac.TalentTrees(g.talentStatus())
}

func (g *Generic) CoacLoadout() []*proto.CoacLoadoutEntry {
	return g.Coac.Loadout(g.talentStatus(), g.Unmodeled)
}

func (g *Generic) talentStatus() coac.TalentStatus {
	if g.Spec == nil {
		return nil
	}
	return g.Spec.TalentStatus
}

// DefaultRotation is the server's rotation rules for the spec, with the spells the character has.
func (g *Generic) DefaultRotation() *proto.APLRotation {
	_, spells := coac.SimData()
	return coac.RotationUnit{Unit: &g.Unit, Character: g.Coac, Spells: spells}.Rotation(false)
}

// registerSpells makes each spell the character can cast a sim spell a rotation can name. A damage
// spell deals its damage (Caster.DamageSpell). Any other has its cost, cast time, global cooldown
// and cooldown from the data; one that puts an aura on the caster puts it up (Caster.SelfAura) and
// isn't cast while it's up, one that ticks on its target gets a dot, so a rotation can wait for it
// to fall off, a buff for an ally isn't cast again while it lasts, and none is cast twice at one moment.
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
		// A buff for an ally has no aura here, and isn't cast again until it would have run out.
		allyBuff := time.Duration(coac.AllyBuffMs(data)) * time.Millisecond
		var buffedUntil time.Duration
		if allyBuff > 0 {
			g.RegisterResetEffect(func(*core.Simulation) { buffedUntil = -core.NeverExpires })
		}
		// The ranged weapon's swings are the auto attacks' (New), not the rotation's. What does nothing in a
		// fight has no cost or cooldown to hold it back, and would be cast at every moment.
		never := data.IsRangedSwing() || data.IdleInFight()
		config := core.SpellConfig{
			ActionID:    core.ActionID{SpellID: int32(id)},
			SpellSchool: core.SpellSchoolPhysical,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagAPL | core.SpellFlagNoMetrics,
			Cast: core.CastConfig{DefaultCast: core.Cast{
				CastTime: time.Duration(data.CastTimeMs()) * time.Millisecond,
			}, CastSpeed: data.CastSpeed(), Swings: data.Swings()},
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			ExtraCastCondition: g.Resource.Gate(int32(id), func(sim *core.Simulation, _ *core.Unit) bool {
				return !never && (aura == nil || !aura.IsActive()) && lastCast != sim.CurrentTime &&
					(allyBuff == 0 || sim.CurrentTime >= buffedUntil)
			}),
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				lastCast = sim.CurrentTime
				buffedUntil = sim.CurrentTime + allyBuff
				if aura != nil {
					aura.Activate(sim)
				}
				if spell.HasDots() {
					spell.Dot(target).Apply(sim)
				}
			},
		}
		if g.HasManaBar() {
			config.ManaCost = g.AbilityOf(data).Mana()
		}
		if rage := g.AbilityOf(data).Rage(); rage > 0 && g.HasRageBar() {
			config.RageCost = core.RageCostOptions{Cost: rage}
		}
		if energy := g.AbilityOf(data).Energy(); energy > 0 && g.HasEnergyBar() {
			config.EnergyCost = core.EnergyCostOptions{Cost: energy}
		}
		if rp := g.AbilityOf(data).RunicPower(); rp > 0 && g.HasRunicPowerBar() {
			config.RuneCost = core.RuneCostOptions{RunicPowerCost: rp}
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
// Shot, Shoot, Throw and Wand, its auto attacks' (New). Beside its damage it may have a visual
// (168), a change to a custom resource's stacks (175, which the Resource plays) and power for
// the caster (137), which it leaves out.
func Plays(data *coac.Spell) bool {
	return !data.IsPassive() && !data.IsRangedSwing() && coac.IsDamageSpellBeside(data, besideDamage)
}

func besideDamage(sp *coac.Spell, e coac.SpellEffect) bool {
	switch e.Type {
	case coac.EffectAscensionPlaySpellVisualKit, coac.EffectAscensionModifyAuraStacks:
		return true
	case coac.EffectEnergizePct:
		return coac.OnCaster(sp, e.Index)
	}
	return false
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
