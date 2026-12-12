package coac

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleproto "google.golang.org/protobuf/proto"
)

// The server's rotation for a spec is its rules in CoARotationData.h, which the `.rotation` command
// (CoARotationAssist.cpp) and the server's bots use. Masterwork exports them for every spec
// (server.rotationRules). On each press the command takes the spec's rules in order and casts the
// first rule's spell that's learned, whose condition holds, that it casts at all (AssistCasts), and
// that's ready; a spell that ticks on the target waits until the player's own one is gone. When no
// rule gives a spell it falls back to the learned spells by level, highest first: the first it casts
// that has a cooldown of 15 sec or less, hits no area, and is ready.
//
// Rotation turns that into an APL for any spec, from the character's learned spells and the sim
// spells its class registered. A rule whose spell the sim doesn't have is left out, so a class's
// default rotation grows as its spells are modeled.

// RotationRule is one of the server's rotation rules: cast Spell (by name) for Specialization when
// the condition When holds of Argument and Threshold.
type RotationRule struct {
	Specialization int     `json:"specialization"`
	Spell          string  `json:"spell"`
	When           string  `json:"when"`
	Argument       string  `json:"argument"`
	Threshold      float64 `json:"threshold"`
	// The rule is for a heal on the player alone.
	SelfOnly bool `json:"selfOnly"`
}

// The rules' conditions (CoARotationAssist.h's RuleCondition).
const (
	RuleReady         = "Ready"
	RuleMissingDebuff = "MissingDebuff" // No aura of that name on the target, from anyone.
	RuleTargetAura    = "TargetAura"    // An aura of that name on the target, from anyone.
	RuleHasAura       = "HasAura"       // An aura of that name on the player.
	RuleMissingAura   = "MissingAura"   // No aura of that name on the player.
	RuleAuraStacks    = "AuraStacks"    // At least Threshold stacks of it on the player.
	RuleTargetHealth  = "TargetHealth"  // The target (an ally for a heal) below Threshold % health.
	RuleSelfHealth    = "SelfHealth"    // The player below Threshold % health.
	RuleMana          = "Mana"          // The player below Threshold % mana.
	RuleResource      = "Resource"      // At least Threshold % energy ("energy") or runic power.
)

// RotationRules are the spec's rules, in the server's order.
func (d *SpellData) RotationRules(specID int) []RotationRule {
	var out []RotationRule
	for _, r := range d.Server.RotationRules {
		if r.Specialization == specID {
			out = append(out, r)
		}
	}
	return out
}

// LearnedSpells are the spells the character can cast: the class's spells learned by its level and
// its talents' spells, each at the highest rank it has (RankAt), and the spells its talents put in
// their place (CastReplacements), passives left out.
func (c *Character) LearnedSpells(d *SpellData) []int {
	return c.learnedSpells(d, c.CastReplacements(d, false))
}

func (c *Character) learnedSpells(d *SpellData, replaced map[int]int) []int {
	ids := c.knownSpells(d)
	var extra []int
	for _, id := range replaced {
		extra = append(extra, id)
	}
	slices.Sort(extra)
	ids = append(ids, extra...)
	var out []int
	for _, id := range ids {
		if s := d.Spell(id); s != nil && !s.IsPassive() && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// knownSpells are the class's spells learned by the character's level, its talents' spells at their
// ranks, and the spells those teach it (TaughtAbilities), passives included.
func (c *Character) knownSpells(d *SpellData) []int {
	ids := d.ClassSpellsAt(c.Class.ID, c.Level)
	for _, id := range c.TalentSpells() {
		ids = append(ids, d.RankAt(c.Class.ID, id, c.Level))
	}
	return append(ids, c.taughtSpells(d, ids)...)
}

// TaughtAbility is a row of the server's AscensionTaughtAbilityData.h: the player learns Spell while
// of Spec, at RequiredLevel or above, knowing Parent.
type TaughtAbility struct {
	ClassID       int `json:"classId"`
	SpecID        int `json:"specId"`
	RequiredLevel int `json:"requiredLevel"`
	Parent        int `json:"parentSpellId"`
	Spell         int `json:"spellId"`
}

// taughtSpells are the spells the character learns from TaughtAbilities, knowing known, as the
// server's SynchronizeTaughtAbilities: in the table's order, so a spell taught by an earlier row
// counts as known for a later one.
func (c *Character) taughtSpells(d *SpellData, known []int) []int {
	owned := map[int]bool{}
	for _, id := range known {
		owned[id], owned[d.FirstRank(id)] = true, true
	}
	var out []int
	for _, r := range d.Server.TaughtAbilities {
		if r.ClassID == c.Class.ID && r.SpecID == c.SpecID && c.Level >= r.RequiredLevel && owned[r.Parent] &&
			d.Spell(r.Spell) != nil && !owned[r.Spell] {
			out = append(out, r.Spell)
			owned[r.Spell] = true
		}
	}
	return out
}

// TalentReplacement is a row of the server's AscensionTalentReplacementData.h: while the player has
// Parent, and is of Spec (0 for any of the class's), casts of Original's ranks become the
// replacement's ranks, each learned at its level.
type TalentReplacement struct {
	ClassID  int `json:"classId"`
	SpecID   int `json:"specId"`
	Parent   int `json:"parentSpellId"`
	Original int `json:"originalSpellId"` // The first rank of the spell replaced.
	Ranks    []struct {
		Spell         int `json:"spellId"`
		RequiredLevel int `json:"requiredLevel"`
	} `json:"ranks"`
	// Parent is an aura on the player, from the player, with at least MinAuraStacks, rather than a
	// spell the player knows.
	RequiresAura  bool `json:"requiresAura"`
	MinAuraStacks int  `json:"minAuraStacks"`
}

// CastReplacements are the server's talent replacements for the character, as its
// SynchronizeTalentReplacements: for each rank of an original spell it knows, the spell its casts
// become. Its highest rank takes the highest rank of the replacement reached by the character's
// level, the next takes the next, and so on; when two rows replace one spell, the later one wins.
// A row whose parent is an aura (RequiresAura) holds only while the aura is up, so it's taken only
// with auras; the rotation leaves it out.
func (c *Character) CastReplacements(d *SpellData, auras bool) map[int]int {
	known := c.knownSpells(d)
	owned := map[int]bool{}
	for _, id := range known {
		owned[d.FirstRank(id)] = true
	}
	out := map[int]int{}
	for _, r := range d.Server.TalentReplacements {
		if r.ClassID != c.Class.ID || (r.SpecID != 0 && r.SpecID != c.SpecID) {
			continue
		}
		if r.RequiresAura && !auras || !r.RequiresAura && !owned[d.FirstRank(r.Parent)] {
			continue
		}
		var reached []int
		for _, rank := range r.Ranks {
			if rank.Spell != 0 && rank.RequiredLevel <= c.Level && d.Spell(rank.Spell) != nil {
				reached = append(reached, rank.Spell)
			}
		}
		if len(reached) == 0 {
			continue
		}
		var originals []int
		for _, id := range known {
			if d.FirstRank(id) == r.Original && !slices.Contains(originals, id) {
				originals = append(originals, id)
			}
		}
		slices.SortFunc(originals, func(a, b int) int { return d.spellRank(b) - d.spellRank(a) })
		for i, id := range originals {
			out[id] = reached[len(reached)-1-min(i, len(reached)-1)]
		}
	}
	return out
}

// spellRank is the spell's rank in its chain, 0 for none, as the server's GetSpellRank.
func (d *SpellData) spellRank(id int) int {
	chain := d.chains[d.FirstRank(id)]
	if i := slices.Index(chain, id); i >= 0 {
		return i + 1
	}
	return 0
}

// learnedByName is ChooseSpell's map: for each name, the learned spell of the highest rank, level and
// ID, or the spell a talent casts in its place (replaced, from CastReplacements).
func (d *SpellData) learnedByName(learned []int, replaced map[int]int) map[string]*Spell {
	out := map[string]*Spell{}
	key := func(s *Spell) []int { return []int{d.spellRank(s.ID), s.SpellLevel, s.ID} }
	for _, id := range learned {
		s := d.Spell(id)
		name := strings.ToLower(s.SpellName)
		if best := out[name]; best == nil || slices.Compare(key(s), key(best)) > 0 {
			out[name] = s
		}
	}
	for name, s := range out {
		if id, ok := replaced[s.ID]; ok {
			out[name] = d.Spell(id)
		}
	}
	return out
}

// RotationUnit is what Rotation reads of the sim's character: its spells and auras, and its target's.
type RotationUnit struct {
	Unit *core.Unit
	// The character worked out from the data, and the spells' data.
	Character *Character
	Spells    *SpellData
}

// RotationReport says what became of each rule: the APL Rotation built, and the rules it left out.
type RotationReport struct {
	Rotation *proto.APLRotation
	// The rules left out, each with why.
	Skipped []SkippedRule
	// The fallback spells, highest level first.
	Fallback []int
}

// SkippedRule is a rule Rotation left out, and why.
type SkippedRule struct {
	Rule   RotationRule
	Reason string
}

// Rotation is the spec's rotation from the server's rules: with assist, what the `.rotation`
// command casts; without, every rule's spell the player has, in the rules' order, as a player
// pressing their own buttons would, with the gear's uses first (Autocast Other Cooldowns).
func (r RotationUnit) Rotation(assist bool) *proto.APLRotation {
	return r.Build(assist).Rotation
}

// Build is Rotation, with what it left out.
func (r RotationUnit) Build(assist bool) *RotationReport {
	d, unit := r.Spells, r.Unit
	report := &RotationReport{Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL}}
	out := report.Rotation
	if !assist {
		out.PriorityList = append(out.PriorityList, &proto.APLListItem{Action: &proto.APLAction{
			Action: &proto.APLAction_AutocastOtherCooldowns{AutocastOtherCooldowns: &proto.APLActionAutocastOtherCooldowns{}},
		}})
	}

	replaced := r.Character.CastReplacements(d, false)
	learned := r.Character.learnedSpells(d, replaced)
	byName := d.learnedByName(learned, replaced)
	sims := map[int]*core.Spell{}
	for _, s := range unit.Spellbook {
		if id := int(s.ActionID.SpellID); id != 0 && (sims[id] == nil || s.ActionID.Tag == 0) {
			sims[id] = s
		}
	}

	add := func(spell *core.Spell, when *proto.APLValue) {
		out.PriorityList = append(out.PriorityList, &proto.APLListItem{Action: &proto.APLAction{
			Condition: when,
			Action:    &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: spell.ActionID.ToProto()}},
		}})
	}
	// Each rule's spell and condition. A fallback cast no looser than a rule's adds nothing: the
	// server's fallback skips a spell a rule tried, and a spell the rule passed over for its own ticks.
	tried := map[int][]*proto.APLValue{}
	skip := func(rule RotationRule, format string, args ...any) {
		report.Skipped = append(report.Skipped, SkippedRule{Rule: rule, Reason: fmt.Sprintf(format, args...)})
	}

	for _, rule := range d.RotationRules(r.Character.SpecID) {
		data := byName[strings.ToLower(rule.Spell)]
		if data == nil {
			skip(rule, "not learned")
			continue
		}
		if assist && !d.AssistCasts(data) {
			skip(rule, "the `.rotation` command doesn't cast it")
			continue
		}
		if data.OutOfFight() {
			skip(rule, "it does nothing in a fight")
			continue
		}
		spell := sims[data.ID]
		if spell == nil {
			skip(rule, "no sim spell %d", data.ID)
			continue
		}
		when, ok := r.condition(rule, spell)
		if !ok {
			skip(rule, "%s %s never holds in the sim", rule.When, rule.Argument)
			continue
		}
		when = and(when, r.notTicking(data, spell))
		tried[data.ID] = append(tried[data.ID], when)
		add(spell, when)
	}

	// The fallback: the learned spells by level, highest first.
	var fallback []*Spell
	for _, s := range byName {
		fallback = append(fallback, s)
	}
	slices.SortFunc(fallback, func(a, b *Spell) int {
		return slices.Compare([]int{b.SpellLevel, b.ID}, []int{a.SpellLevel, a.ID})
	})
	for _, data := range fallback {
		spell := sims[data.ID]
		if spell == nil || !d.AssistFallback(data) {
			continue
		}
		when := r.notTicking(data, spell)
		if slices.ContainsFunc(tried[data.ID], func(v *proto.APLValue) bool { return googleproto.Equal(v, when) }) {
			continue
		}
		report.Fallback = append(report.Fallback, data.ID)
		add(spell, when)
	}
	return report
}

// target is the character's target when the rotation is built.
func (r RotationUnit) target() *core.Unit {
	if t := r.Unit.CurrentTarget; t != nil {
		return t
	}
	if env := r.Unit.Env; env != nil && len(env.Encounter.TargetUnits) > 0 {
		return env.Encounter.TargetUnits[0]
	}
	return nil
}

// notTicking is the rule every spell gets that ticks on its target: the player's own one is gone.
func (r RotationUnit) notTicking(data *Spell, spell *core.Spell) *proto.APLValue {
	if !data.IsPeriodic() {
		return nil
	}
	if v := r.targetAura(data.SpellName, spell); v != nil {
		return not(v)
	}
	return nil
}

// condition is the rule's condition as an APL value: nil for always, and false when it never holds
// in the sim (an aura the character has no way to get).
func (r RotationUnit) condition(rule RotationRule, spell *core.Spell) (*proto.APLValue, bool) {
	unit := r.Unit
	percent := func(v float64) *proto.APLValue { return constant(fmt.Sprintf("%g%%", v)) }
	switch rule.When {
	case RuleReady, "":
		return nil, true
	case RuleMissingDebuff:
		if v := r.targetAura(rule.Argument, spell); v != nil {
			return not(v), true
		}
		return nil, true
	case RuleTargetAura:
		v := r.targetAura(rule.Argument, spell)
		return v, v != nil
	case RuleHasAura:
		if a := r.playerAura(rule.Argument); a != nil {
			return auraValue(a, nil), true
		}
		return nil, false
	case RuleMissingAura:
		if a := r.playerAura(rule.Argument); a != nil {
			return not(auraValue(a, nil)), true
		}
		return nil, true
	case RuleAuraStacks:
		if a := r.playerAura(rule.Argument); a != nil {
			return compare(proto.APLValueCompare_OpGe, &proto.APLValue{Value: &proto.APLValue_AuraNumStacks{
				AuraNumStacks: &proto.APLValueAuraNumStacks{AuraId: a.ActionID.ToProto()},
			}}, constant(fmt.Sprintf("%g", rule.Threshold))), true
		}
		return nil, rule.Threshold <= 0
	case RuleTargetHealth:
		if data := r.Spells.Spell(int(spell.ActionID.SpellID)); data != nil && r.Spells.IsPositive(data) {
			// The target of a heal is an ally, and nobody in the sim is hurt.
			return nil, false
		}
		return compare(proto.APLValueCompare_OpLt, &proto.APLValue{Value: &proto.APLValue_CurrentHealthPercent{
			CurrentHealthPercent: &proto.APLValueCurrentHealthPercent{SourceUnit: currentTarget()},
		}}, percent(rule.Threshold)), true
	case RuleSelfHealth:
		// The sim's player takes no damage: never below full health.
		return nil, false
	case RuleMana:
		if !unit.HasManaBar() {
			return nil, rule.Threshold > 100
		}
		return compare(proto.APLValueCompare_OpLt, &proto.APLValue{Value: &proto.APLValue_CurrentManaPercent{
			CurrentManaPercent: &proto.APLValueCurrentManaPercent{},
		}}, percent(rule.Threshold)), true
	case RuleResource:
		if strings.EqualFold(rule.Argument, "energy") {
			if !unit.HasEnergyBar() {
				return nil, rule.Threshold <= 0
			}
			return compare(proto.APLValueCompare_OpGe, &proto.APLValue{Value: &proto.APLValue_CurrentEnergy{
				CurrentEnergy: &proto.APLValueCurrentEnergy{},
			}}, constant(fmt.Sprintf("%g", rule.Threshold/100*unit.MaxEnergy()))), true
		}
		if !unit.HasRunicPowerBar() {
			return nil, rule.Threshold <= 0
		}
		return compare(proto.APLValueCompare_OpGe, &proto.APLValue{Value: &proto.APLValue_CurrentRunicPower{
			CurrentRunicPower: &proto.APLValueCurrentRunicPower{},
		}}, constant(fmt.Sprintf("%g", rule.Threshold/100*unit.MaxRunicPower()))), true
	}
	return nil, false
}

// playerAura is the character's aura of that name, by its label or its spells' IDs; nil for none.
func (r RotationUnit) playerAura(name string) *core.Aura {
	return r.auraNamed(r.Unit, name)
}

func (r RotationUnit) auraNamed(unit *core.Unit, name string) *core.Aura {
	if unit == nil {
		return nil
	}
	if a := unit.GetAura(name); a != nil {
		return a
	}
	for _, id := range r.Spells.Named(name) {
		if a := unit.GetAuraByID(core.ActionID{SpellID: int32(id)}); a != nil {
			return a
		}
	}
	return nil
}

// targetAura is "an aura of that name is on the target": the dot of a spell of that name (the
// rule's own first), or an aura of the target's by that name; nil when the sim has none.
func (r RotationUnit) targetAura(name string, spell *core.Spell) *proto.APLValue {
	target := r.target()
	if target == nil {
		return nil
	}
	var candidates []*core.Spell
	if spell != nil {
		candidates = append(candidates, spell)
	}
	for _, id := range r.Spells.Named(name) {
		for _, s := range r.Unit.Spellbook {
			if int(s.ActionID.SpellID) == id && s != spell {
				candidates = append(candidates, s)
			}
		}
	}
	for _, s := range candidates {
		data := r.Spells.Spell(int(s.ActionID.SpellID))
		if data == nil || !strings.EqualFold(data.SpellName, name) {
			continue
		}
		if (s.HasDots() && s.Dot(target) != nil) || s.AOEDot() != nil {
			return &proto.APLValue{Value: &proto.APLValue_DotIsActive{
				DotIsActive: &proto.APLValueDotIsActive{SpellId: s.ActionID.ToProto()},
			}}
		}
	}
	if a := r.auraNamed(target, name); a != nil {
		return auraValue(a, currentTarget())
	}
	return nil
}

func currentTarget() *proto.UnitReference {
	return &proto.UnitReference{Type: proto.UnitReference_CurrentTarget}
}

func auraValue(a *core.Aura, source *proto.UnitReference) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_AuraIsActive{
		AuraIsActive: &proto.APLValueAuraIsActive{AuraId: a.ActionID.ToProto(), SourceUnit: source},
	}}
}

func constant(v string) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: v}}}
}

func compare(op proto.APLValueCompare_ComparisonOperator, lhs, rhs *proto.APLValue) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{Op: op, Lhs: lhs, Rhs: rhs}}}
}

func not(v *proto.APLValue) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{Val: v}}}
}

// and is both conditions, either nil for always; the same one twice is once.
func and(a, b *proto.APLValue) *proto.APLValue {
	switch {
	case a == nil:
		return b
	case b == nil || googleproto.Equal(a, b):
		return a
	}
	return &proto.APLValue{Value: &proto.APLValue_And{And: &proto.APLValueAnd{Vals: []*proto.APLValue{a, b}}}}
}

// FightsAtRange says whether the character's spec stands back and shoots: one whose rules cast Auto
// Shot.
func (c *Character) FightsAtRange() bool {
	_, spells := SimData()
	return slices.ContainsFunc(spells.RotationRules(c.SpecID), func(r RotationRule) bool {
		return strings.EqualFold(r.Spell, "Auto Shot")
	})
}
