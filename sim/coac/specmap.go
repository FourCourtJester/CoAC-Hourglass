package coac

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// The spec map: what each spec needs of the sim, read from the data. Each talent and rotation spell
// is sorted by the work it takes: what the shared engine plays from the data (stats, spell
// modifiers, procs, damage spells), what's only for tanks or healers, and what needs code by hand
// (server scripts, dummy auras, spells the data can't play). The map is the first step of adding a
// spec (docs/adding-a-spec.md): it says how much is left by hand, so specs can be taken in order of
// the work they need.

// TalentKind is the kind of work a talent or spell needs of the sim.
type TalentKind int

const (
	// KindNone is a spell that changes nothing the sim reads (a speed buff, a language).
	KindNone TalentKind = iota
	// KindStats is stats the sheet counts and ApplyEffects plays.
	KindStats
	// KindMods is spell modifiers (ADD_FLAT/PCT_MODIFIER) the data says the spells of.
	KindMods
	// KindProc is a proc whose spell ProcKind plays, as gear's procs are.
	KindProc
	// KindDamage is a damage spell DataDamageSpell plays.
	KindDamage
	// KindDefense is avoidance, damage taken, threat, absorbs and health: only for tanks.
	KindDefense
	// KindHealing is heals and healing done: only for healers.
	KindHealing
	// KindHand needs code by hand: a server script, a dummy aura, a proc or active spell the data
	// can't play.
	KindHand
)

var talentKindNames = [...]string{"none", "stats", "mods", "proc", "damage", "defense", "healing", "hand"}

func (k TalentKind) String() string { return talentKindNames[k] }

// Generic is true for a kind the shared engine plays from the data alone.
func (k TalentKind) Generic() bool {
	return k == KindStats || k == KindMods || k == KindProc || k == KindDamage
}

// Role is a spec's role: inferred from the data, which has none.
type Role string

const (
	RoleDPS    Role = "DPS"
	RoleTank   Role = "Tank"
	RoleHealer Role = "Healer"
)

// TalentNeed is one talent's kind, and why.
type TalentNeed struct {
	Talent *TalentInfo
	Kind   TalentKind
	// Why it's the kind it is: its first effect of that kind, or its script.
	Why string
}

// SpellNeed is one of the spec's rotation spells.
type SpellNeed struct {
	Spell *Spell
	Kind  TalentKind
	Why   string
}

// SpecNeeds is what one spec needs of the sim.
type SpecNeeds struct {
	Class *ClassInfo
	Spec  SpecInfo
	// The server's role for it.
	Role Role
	// The class tree's talents (shared by the class's specs) and the spec's own, with its track's.
	ClassTalents []TalentNeed
	SpecTalents  []TalentNeed
	// The spells the server's rotation rules cast, and the rules no spell of the spec has.
	Rotation   []SpellNeed
	Unresolved int
}

// Count is the number of needs of the kind among talents.
func Count(needs []TalentNeed, k TalentKind) int {
	n := 0
	for _, t := range needs {
		if t.Kind == k {
			n++
		}
	}
	return n
}

// Hand is the work by hand for a spec of its role: its own talents' and rotation spells' that need
// code, and those of the tank or healer kinds when that's its role.
func (s SpecNeeds) Hand(classToo bool) int {
	n := 0
	count := func(k TalentKind) {
		if k == KindHand || k == KindDefense && s.Role == RoleTank || k == KindHealing && s.Role == RoleHealer {
			n++
		}
	}
	for _, t := range s.SpecTalents {
		count(t.Kind)
	}
	if classToo {
		for _, t := range s.ClassTalents {
			count(t.Kind)
		}
	}
	for _, r := range s.Rotation {
		count(r.Kind)
	}
	return n
}

// SpecMap is every spec's needs, DPS first, then by class and spec.
func (d *SpellData) SpecMap(data *Data) []SpecNeeds {
	level := data.Characters.Level
	var out []SpecNeeds
	for i := range data.Characters.Classes {
		cls := &data.Characters.Classes[i]
		for _, spec := range cls.Specs {
			out = append(out, d.specNeeds(cls, spec, level))
		}
	}
	order := map[Role]int{RoleDPS: 0, RoleTank: 1, RoleHealer: 2}
	slices.SortStableFunc(out, func(a, b SpecNeeds) int {
		if c := cmp.Compare(order[a.Role], order[b.Role]); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Class.Name, b.Class.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.Spec.Name, b.Spec.Name)
	})
	return out
}

func (d *SpellData) specNeeds(cls *ClassInfo, spec SpecInfo, level int) SpecNeeds {
	out := SpecNeeds{Class: cls, Spec: spec}
	for _, t := range cls.Talents {
		if len(t.Ranks) == 0 {
			continue
		}
		switch t.Spec {
		case 0:
			out.ClassTalents = append(out.ClassTalents, d.talentNeed(t, level))
		case spec.ID:
			out.SpecTalents = append(out.SpecTalents, d.talentNeed(t, level))
		}
	}
	seen := map[int]bool{}
	for _, rc := range d.specCoverage(cls, spec, level).Rules {
		switch {
		case rc.Spell == nil:
			out.Unresolved++
		case !seen[rc.Spell.ID]:
			seen[rc.Spell.ID] = true
			kind, why := d.spellKind(rc.Spell, level, 0)
			out.Rotation = append(out.Rotation, SpellNeed{rc.Spell, kind, why})
		}
	}
	out.Role = SpecRole(spec.ID)
	return out
}

// The server's tank and healer specs (AscensionBossControlRolesPolicy.h); the rest are DPS. The
// export has no roles of its own.
var (
	tankSpecs   = []int{9, 17, 21, 22, 48, 52, 57, 60, 96, 97, 99, 100}
	healerSpecs = []int{6, 25, 31, 37, 40, 43, 51, 58, 98, 101}
)

// SpecRole is the spec's role, as the server lists it.
func SpecRole(specID int) Role {
	switch {
	case slices.Contains(tankSpecs, specID):
		return RoleTank
	case slices.Contains(healerSpecs, specID):
		return RoleHealer
	}
	return RoleDPS
}

// talentNeed is the kind of a talent's top rank.
func (d *SpellData) talentNeed(t *TalentInfo, level int) TalentNeed {
	rank := t.Ranks[len(t.Ranks)-1]
	sp := d.Spell(rank.Spell)
	if sp == nil {
		return TalentNeed{t, KindHand, "not in the data"}
	}
	kind, why := d.spellKind(sp, level, 0)
	// The sheet counts a stat talent whose aura the engine doesn't read by aura type.
	if kind == KindNone && len(rank.Effects) > 0 {
		kind, why = KindStats, "counted by the sheet"
	}
	return TalentNeed{t, kind, why}
}

// spellKind is the kind of work a spell needs: the hardest of its effects', where a tank's or a
// healer's kind counts only when it's all the spell does.
func (d *SpellData) spellKind(sp *Spell, level, depth int) (TalentKind, string) {
	if scripts := d.Scripts(sp.ID); len(scripts) > 0 {
		return KindHand, "script " + strings.Join(scripts, ", ")
	}
	if !sp.IsPassive() {
		return d.activeKind(sp, level, depth)
	}
	kind, why := KindNone, ""
	role, roleWhy := KindNone, ""
	for _, e := range sp.Effects() {
		k, w := d.effectKind(sp, e, level, depth)
		switch {
		case k == KindDefense || k == KindHealing:
			if role == KindNone || w == "taunt" {
				role, roleWhy = k, w
			}
		case k > kind || k == kind && why == "":
			kind, why = k, w
		}
	}
	if kind == KindNone {
		return role, roleWhy
	}
	return kind, why
}

// activeKind is the kind of a spell the character casts.
func (d *SpellData) activeKind(sp *Spell, level, depth int) (TalentKind, string) {
	switch {
	case IsDamageSpell(sp):
		return KindDamage, "damage spell"
	case sp.HasEffect(EffectAttackMe) || sp.HasAura(AuraModTaunt):
		return KindDefense, "taunt"
	case sp.HasEffect(EffectHeal) || sp.HasAura(AuraPeriodicHeal):
		return KindHealing, "heal"
	}
	if kind := GearUseKind(sp, d, level); kind != "" {
		return KindProc, "buff (" + kind + ")"
	}
	if PlaysSelfAura(sp, level) {
		return KindStats, "self buff"
	}
	// A spell that only casts another.
	effects := sp.Effects()
	if depth < 2 && len(effects) == 1 && effects[0].Type == EffectTriggerSpell {
		if t := d.Spell(effects[0].Trigger); t != nil {
			return d.spellKind(t, level, depth+1)
		}
	}
	return KindHand, "active spell the data can't play"
}

// effectKind is the kind of one effect of a passive spell.
func (d *SpellData) effectKind(sp *Spell, e SpellEffect, level, depth int) (TalentKind, string) {
	switch e.Type {
	case EffectApplyAura, EffectApplyAreaAuraParty, EffectApplyAreaAuraRaid:
	case EffectLearnSpell:
		if t := d.Spell(e.Trigger); t != nil && depth < 2 {
			return d.spellKind(t, level, depth+1)
		}
		return KindNone, ""
	case EffectDummy, EffectScriptEffect:
		return KindHand, "dummy effect"
	default:
		return KindNone, ""
	}
	switch e.Aura {
	case AuraAddFlatModifier, AuraAddPctModifier:
		if e.ClassMask == [3]uint32{} && d.affectedBy(sp.ID) == nil {
			return KindHand, "modifier with no spells named"
		}
		return KindMods, "modifier: " + SpellModNames[e.Misc]
	case AuraProcTriggerSpell, AuraProcTriggerDamage, AuraPeriodicTriggerSpell:
		trigger := d.Spell(e.Trigger)
		if e.Aura == AuraProcTriggerDamage || trigger != nil && ProcKind(trigger, d, level) != "" {
			return KindProc, "proc"
		}
		if trigger != nil && (trigger.HasEffect(EffectHeal) || trigger.HasAura(AuraPeriodicHeal) || trigger.HasAura(AuraSchoolAbsorb)) {
			return KindHealing, "heal proc"
		}
		return KindHand, "proc the data can't play"
	case AuraDummy, AuraOverrideClassScripts:
		return KindHand, "dummy aura"
	case AuraModParryPercent, AuraModDodgePercent, AuraModBlockPercent, AuraModDamagePercentTaken,
		AuraModDamageTaken, AuraSchoolAbsorb, AuraModIncreaseHealth, AuraModIncreaseHealthPercent,
		AuraModThreat, AuraModAttackerMeleeHitChance, AuraModAttackerRangedHitChance,
		AuraModAttackerSpellHitChance, AuraModAttackerMeleeCritChance, AuraModShieldBlockvaluePct,
		AuraModResistance, AuraModBaseResistance, AuraModResistancePct, AuraModBaseResistancePct,
		AuraSplitDamagePct, AuraModCriticalThreat, AuraModBlockCritChance, AuraDamageShield,
		AuraModRegen:
		return KindDefense, "defensive aura"
	case AuraModTaunt:
		return KindDefense, "taunt"
	case AuraPeriodicHeal, AuraModHealingPct, AuraModHealingDone, AuraModHealingDonePercent,
		AuraModSpellHealingOfStatPercent, AuraModCriticalHealingAmount, AuraSchoolHealAbsorb,
		AuraAscensionModHealingReceivedPct:
		return KindHealing, "healing aura"
	case AuraModStat, AuraModTotalStatPercentage, AuraModDamageDone, AuraModDamagePercentDone,
		AuraModAttackPower, AuraModRangedAttackPower, AuraModAttackPowerPct, AuraModRangedAttackPowerPct,
		AuraModRating, AuraModWeaponCritPercent, AuraModSpellCritChance, AuraModSpellCritChanceSchool,
		AuraModHitChance, AuraModSpellHitChance, AuraModMeleeRangedHaste, AuraModCastingSpeedNotStack,
		AuraModAttackspeed, AuraModExpertise, AuraModSpellDamageOfStatPercent,
		AuraModAttackPowerOfStatPercent, AuraModRangedAttackPowerOfStatPercent, AuraModPowerRegen,
		AuraModCritDamageBonus, AuraModIncreaseEnergy, AuraModTargetResistance,
		AuraAscensionModHitChanceAllPct:
		return KindStats, "stat aura"
	}
	return KindNone, ""
}

// HasEffect reports whether one of the spell's effects is of type t (Effect*).
func (s *Spell) HasEffect(t int) bool {
	for _, e := range s.Effects() {
		if e.Type == t {
			return true
		}
	}
	return false
}

// SpecMapReport is the spec map as Markdown: a table of every spec, then each spec's talents that
// need code by hand.
func SpecMapReport(specs []SpecNeeds, status map[int]string, dataVersion string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Spec map\n\nGenerated from Masterwork's data (%s) by `TestSpecMap`; don't edit it by hand. "+
		"Regenerate it with `go test ./coac/webdata -run TestSpecMap -update`.\n\n", dataVersion)
	b.WriteString("What each spec needs of the sim, read from the data. Each talent is sorted by its top rank's " +
		"spell, and each rotation spell by the spell:\n\n" +
		"- **Generic**: the shared engine plays it from the data: stats the sheet counts, spell modifiers, " +
		"procs of the kinds gear's procs are, and damage spells.\n" +
		"- **Hand**: it needs code: a server script, a dummy aura, or a proc or active spell the data can't play.\n" +
		"- **Def** and **Heal**: avoidance, damage taken, threat and taunts; heals and healing done. They count " +
		"as hand work only for a tank or a healer.\n\n" +
		"The roles are the server's (AscensionBossControlRolesPolicy.h). **Work** is the spec's own hand " +
		"work: its spec talents and rotation spells that need code. The class tree's is listed once per class, as " +
		"its specs share it.\n\n")

	b.WriteString("| Role | Class | Spec | Primary | Sim | Spec talents (generic/hand/def/heal) | Rotation (generic/hand) | Unresolved rules | Work |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
	for _, s := range specs {
		rotGeneric, rotHand := 0, 0
		for _, r := range s.Rotation {
			if r.Kind.Generic() {
				rotGeneric++
			} else {
				rotHand++
			}
		}
		st := status[s.Spec.ID]
		if st == "" {
			st = "generic"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %d/%d/%d/%d | %d/%d | %d | %d |\n",
			s.Role, s.Class.Name, s.Spec.Name, s.Spec.PrimaryStat, st,
			genericCount(s.SpecTalents), Count(s.SpecTalents, KindHand), Count(s.SpecTalents, KindDefense),
			Count(s.SpecTalents, KindHealing), rotGeneric, rotHand, s.Unresolved, s.Hand(false))
	}

	b.WriteString("\n## Class trees\n\nShared by each class's specs.\n\n")
	b.WriteString("| Class | Talents | Generic | Hand | Def | Heal |\n|---|---|---|---|---|---|\n")
	classes := map[int]SpecNeeds{}
	var classOrder []SpecNeeds
	for _, s := range specs {
		if _, ok := classes[s.Class.ID]; !ok {
			classes[s.Class.ID] = s
			classOrder = append(classOrder, s)
		}
	}
	slices.SortFunc(classOrder, func(a, b SpecNeeds) int { return cmp.Compare(a.Class.Name, b.Class.Name) })
	for _, s := range classOrder {
		t := s.ClassTalents
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d |\n", s.Class.Name, len(t), genericCount(t),
			Count(t, KindHand), Count(t, KindDefense), Count(t, KindHealing))
	}

	b.WriteString("\n## Each spec\n\nThe talents and rotation spells that need code, with why.\n")
	for _, s := range specs {
		fmt.Fprintf(&b, "\n### %s %s (%s)\n\n", s.Spec.Name, s.Class.Name, s.Role)
		var lines []string
		for _, t := range s.SpecTalents {
			if handFor(t.Kind, s.Role) {
				lines = append(lines, fmt.Sprintf("- %s (%d): %s, %s", cell(t.Talent.Name), t.Talent.Ranks[len(t.Talent.Ranks)-1].Spell, t.Kind, t.Why))
			}
		}
		for _, r := range s.Rotation {
			if handFor(r.Kind, s.Role) {
				lines = append(lines, fmt.Sprintf("- Rotation: %s (%d): %s, %s", cell(r.Spell.SpellName), r.Spell.ID, r.Kind, r.Why))
			}
		}
		if len(lines) == 0 {
			b.WriteString("Nothing by hand.\n")
			continue
		}
		b.WriteString(strings.Join(lines, "\n") + "\n")
	}
	return b.String()
}

func genericCount(needs []TalentNeed) int {
	n := 0
	for _, t := range needs {
		if t.Kind.Generic() {
			n++
		}
	}
	return n
}

func handFor(k TalentKind, role Role) bool {
	return k == KindHand || k == KindDefense && role == RoleTank || k == KindHealing && role == RoleHealer
}
