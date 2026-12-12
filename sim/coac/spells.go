package coac

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// SpellSchemaVersion is the version of Masterwork's spells.json this reads (SPELL_SCHEMA_VERSION in
// Masterwork's src/data/spellSchema.ts).
const SpellSchemaVersion = 1

// SpellData is Masterwork's public/data/spells.json: the spells a sim needs, from the client's
// Spell.dbc and the server's spell tables (docs/spell-export.md).
type SpellData struct {
	SchemaVersion int `json:"schemaVersion"`
	// The items.json dataVersion these spells go with.
	DataVersion string            `json:"dataVersion"`
	Spells      map[int]*Spell    `json:"spells"`
	Server      SpellServerTables `json:"server"`
	// SpellAffect.dbc: the spells a modifier with no class mask changes.
	SpellAffects []SpellAffect `json:"spellAffects"`

	affects map[int][]int
	bonus   map[int]*BonusRow
	procs   map[int]*ProcRow
	scripts map[int][]string
	firstOf map[int]int
	custom  map[int]uint32
	chains  map[int][]int
	names   map[string][]int
}

// SpellAffect is a SpellAffect.dbc row: Modifier changes Affected, or, when Affected is negative,
// every rank of the chain starting at -Affected.
type SpellAffect struct {
	Modifier int `json:"modifier"`
	Affected int `json:"affected"`
}

// Spell is a Spell.dbc row under the server's SpellEntry names, with its lookup indices resolved.
// What the file leaves out is zero.
type Spell struct {
	ID                            int        `json:"id"`
	Category                      int        `json:"category"`
	Dispel                        int        `json:"dispel"`
	Mechanic                      int        `json:"mechanic"`
	Attributes                    uint32     `json:"attributes"`
	AttributesEx                  uint32     `json:"attributesEx"`
	AttributesEx2                 uint32     `json:"attributesEx2"`
	AttributesEx3                 uint32     `json:"attributesEx3"`
	AttributesEx4                 uint32     `json:"attributesEx4"`
	AttributesEx5                 uint32     `json:"attributesEx5"`
	AttributesEx6                 uint32     `json:"attributesEx6"`
	AttributesEx7                 uint32     `json:"attributesEx7"`
	Stances                       uint32     `json:"stances"`
	StancesNot                    uint32     `json:"stancesNot"`
	Targets                       uint32     `json:"targets"`
	TargetCreatureType            uint32     `json:"targetCreatureType"`
	CasterAuraState               int        `json:"casterAuraState"`
	TargetAuraState               int        `json:"targetAuraState"`
	CasterAuraStateNot            int        `json:"casterAuraStateNot"`
	TargetAuraStateNot            int        `json:"targetAuraStateNot"`
	CasterAuraSpell               int        `json:"casterAuraSpell"`
	TargetAuraSpell               int        `json:"targetAuraSpell"`
	ExcludeCasterAuraSpell        int        `json:"excludeCasterAuraSpell"`
	ExcludeTargetAuraSpell        int        `json:"excludeTargetAuraSpell"`
	CastingTimeIndex              int        `json:"castingTimeIndex"`
	RecoveryTime                  int        `json:"recoveryTime"`         // Cooldown, in ms.
	CategoryRecoveryTime          int        `json:"categoryRecoveryTime"` // Category cooldown, in ms.
	InterruptFlags                uint32     `json:"interruptFlags"`
	AuraInterruptFlags            uint32     `json:"auraInterruptFlags"`
	ChannelInterruptFlags         uint32     `json:"channelInterruptFlags"`
	ProcFlags                     uint32     `json:"procFlags"`
	ProcChance                    int        `json:"procChance"`
	ProcCharges                   int        `json:"procCharges"`
	MaxLevel                      int        `json:"maxLevel"`
	BaseLevel                     int        `json:"baseLevel"`
	SpellLevel                    int        `json:"spellLevel"`
	DurationIndex                 int        `json:"durationIndex"`
	PowerType                     int        `json:"powerType"`
	ManaCost                      int        `json:"manaCost"`
	ManaCostPerlevel              int        `json:"manaCostPerlevel"`
	ManaPerSecond                 int        `json:"manaPerSecond"`
	ManaPerSecondPerLevel         int        `json:"manaPerSecondPerLevel"`
	RangeIndex                    int        `json:"rangeIndex"`
	Speed                         float64    `json:"speed"`
	ModalNextSpell                int        `json:"modalNextSpell"`
	StackAmount                   int        `json:"stackAmount"`
	EquippedItemClass             int        `json:"equippedItemClass"`
	EquippedItemSubClassMask      int        `json:"equippedItemSubClassMask"`
	EquippedItemInventoryTypeMask int        `json:"equippedItemInventoryTypeMask"`
	Effect                        [3]int     `json:"effect"`
	EffectDieSides                [3]int     `json:"effectDieSides"`
	EffectRealPointsPerLevel      [3]float64 `json:"effectRealPointsPerLevel"`
	EffectBasePoints              [3]int     `json:"effectBasePoints"`
	EffectMechanic                [3]int     `json:"effectMechanic"`
	EffectImplicitTargetA         [3]int     `json:"effectImplicitTargetA"`
	EffectImplicitTargetB         [3]int     `json:"effectImplicitTargetB"`
	EffectRadiusIndex             [3]int     `json:"effectRadiusIndex"`
	EffectApplyAuraName           [3]int     `json:"effectApplyAuraName"`
	EffectAmplitude               [3]int     `json:"effectAmplitude"`
	EffectValueMultiplier         [3]float64 `json:"effectValueMultiplier"`
	EffectChainTarget             [3]int     `json:"effectChainTarget"`
	EffectItemType                [3]int     `json:"effectItemType"`
	EffectMiscValue               [3]int     `json:"effectMiscValue"`
	EffectMiscValueB              [3]int     `json:"effectMiscValueB"`
	EffectTriggerSpell            [3]int     `json:"effectTriggerSpell"`
	EffectPointsPerComboPoint     [3]float64 `json:"effectPointsPerComboPoint"`
	// Each effect's 96-bit spell class mask: the spells of its family it affects.
	EffectSpellClassMask       [3][3]uint32 `json:"effectSpellClassMask"`
	SpellIconID                int          `json:"spellIconID"`
	SpellName                  string       `json:"spellName"`
	Rank                       string       `json:"rank"`
	Description                string       `json:"description"`
	ToolTip                    string       `json:"toolTip"`
	ManaCostPercentage         int          `json:"manaCostPercentage"` // Of base mana.
	StartRecoveryCategory      int          `json:"startRecoveryCategory"`
	StartRecoveryTime          int          `json:"startRecoveryTime"` // Global cooldown, in ms.
	MaxTargetLevel             int          `json:"maxTargetLevel"`
	SpellFamilyName            int          `json:"spellFamilyName"`
	SpellFamilyFlags           [3]uint32    `json:"spellFamilyFlags"`
	MaxAffectedTargets         int          `json:"maxAffectedTargets"`
	DmgClass                   int          `json:"dmgClass"`
	PreventionType             int          `json:"preventionType"`
	EffectDamageMultiplier     [3]float64   `json:"effectDamageMultiplier"`
	SchoolMask                 int          `json:"schoolMask"`
	EffectBonusMultiplier      [3]float64   `json:"effectBonusMultiplier"`
	SpellDescriptionVariableID int          `json:"spellDescriptionVariableID"`

	// From castingTimeIndex, in ms.
	CastTime *struct {
		Base     int `json:"base"`
		PerLevel int `json:"perLevel"`
		Min      int `json:"min"`
	} `json:"castTime"`
	// From durationIndex, in ms; -1 is permanent.
	Duration *struct {
		Base     int `json:"base"`
		PerLevel int `json:"perLevel"`
		Max      int `json:"max"`
	} `json:"duration"`
	// From rangeIndex, in yards.
	Range *struct {
		MinHostile float64 `json:"minHostile"`
		MaxHostile float64 `json:"maxHostile"`
		MinFriend  float64 `json:"minFriend"`
		MaxFriend  float64 `json:"maxFriend"`
	} `json:"range"`
	// From effectRadiusIndex, per effect, in yards.
	Radius [3]float64 `json:"radius"`
	// The tooltip as Masterwork renders it, $-variables filled in.
	Text string `json:"text"`
}

// SpellEffect is one of a spell's three effects.
type SpellEffect struct {
	Index    int // 0 to 2.
	Type     int // Effect*.
	Aura     int // Aura*, for an aura effect.
	Base     int // EffectBasePoints: the value is Base+1 to Base+DieSides.
	DieSides int
	Misc     int
	MiscB    int
	Trigger  int // The spell it triggers.
	// Period of a periodic aura, in ms.
	Amplitude  int
	ClassMask  [3]uint32
	Multiplier float64 // EffectDamageMultiplier, for chained targets.
	Radius     float64
}

// Value is the effect's value before levels, combo points and modifiers
// (SpellEffectInfo::CalcValue): exact when it rolls no dice (DieSides 0 or 1), else its lowest roll
// (see Range).
func (e SpellEffect) Value() int {
	if e.DieSides <= 1 {
		return e.Base + e.DieSides
	}
	return e.Base + 1
}

// ValueAt is the effect's Value with the caster's level counted (SpellEffectInfo::CalcValue): the
// level, kept between the spell's base and max levels, less its spell level or its base level if that's
// higher, times the effect's real points per level, cut to a whole number. Crusader's Holy Strength is 40 Strength at its
// spell level, 30, and 100 at 60. The server's base scaling then applies (see BaseScale).
func (s *Spell) ValueAt(e SpellEffect, level int) float64 {
	return s.RollAt(e, level, float64(e.Value()))
}

// RollAt is the effect's value at the caster's level for a roll of the dice, roll being between
// the bounds Range gives: the level's points, the roll, and the server's base scaling.
func (s *Spell) RollAt(e SpellEffect, level int, roll float64) float64 {
	v := roll
	if per := s.EffectRealPointsPerLevel[e.Index]; per != 0 {
		l := level
		if s.MaxLevel > 0 && l > s.MaxLevel {
			l = s.MaxLevel
		} else if l < s.BaseLevel {
			l = s.BaseLevel
		}
		v += float64(int(float64(l-max(s.BaseLevel, s.SpellLevel)) * per))
	}
	return v * s.BaseScale(e.Index, level)
}

// BaseScale is what the server multiplies effect i's value by for a player of the level: 1 but
// for the spells in scalingBaseSpells (AscensionScalingBase.cpp).
func (s *Spell) BaseScale(i, level int) float64 {
	if scalingBaseSpells[s.ID]&(1<<i) == 0 {
		return 1
	}
	l := float64(level)
	return 0.0267291844060354 + 0.0048541098014737*l + 0.0001859597762293*l*l
}

// Range is the lowest and highest value the effect rolls.
func (e SpellEffect) Range() (int, int) {
	if e.DieSides <= 1 {
		return e.Value(), e.Value()
	}
	return e.Base + 1, e.Base + e.DieSides
}

// Effects are the spell's effects that do something.
func (s *Spell) Effects() []SpellEffect {
	var out []SpellEffect
	for i := 0; i < 3; i++ {
		if s.Effect[i] == 0 {
			continue
		}
		out = append(out, SpellEffect{
			Index: i, Type: s.Effect[i], Aura: s.EffectApplyAuraName[i],
			Base: s.EffectBasePoints[i], DieSides: s.EffectDieSides[i],
			Misc: s.EffectMiscValue[i], MiscB: s.EffectMiscValueB[i], Trigger: s.EffectTriggerSpell[i],
			Amplitude: s.EffectAmplitude[i], ClassMask: s.EffectSpellClassMask[i],
			Multiplier: s.EffectDamageMultiplier[i], Radius: s.Radius[i],
		})
	}
	return out
}

// Affects says whether a spell modifier's class mask covers the spell: the same family, and a bit
// of the mask in the spell's family flags (SpellInfo::IsAffected).
func (s *Spell) Affects(family int, mask [3]uint32) bool {
	if s.SpellFamilyName != family {
		return false
	}
	for i := range mask {
		if mask[i]&s.SpellFamilyFlags[i] != 0 {
			return true
		}
	}
	return false
}

// CastTimeMs is the base cast time, in ms.
func (s *Spell) CastTimeMs() int {
	if s.CastTime == nil {
		return 0
	}
	return s.CastTime.Base
}

// DurationMs is the base duration, in ms: -1 for permanent, 0 for none.
func (s *Spell) DurationMs() int {
	if s.Duration == nil {
		return 0
	}
	return s.Duration.Base
}

// SpellServerTables are the server's rows for the spells in the file. Spell IDs that are negative
// in a table stand for every rank of the spell's chain.
type SpellServerTables struct {
	Bonus     []BonusRow       `json:"bonus"`
	Proc      []ProcRow        `json:"proc"`
	ProcEvent []map[string]any `json:"procEvent"`
	Scripts   []ScriptRow      `json:"scripts"`
	Linked    []LinkedRow      `json:"linked"`
	Groups    struct {
		Members []map[string]any `json:"members"`
		Rules   []map[string]any `json:"rules"`
	} `json:"groups"`
	Overrides []map[string]any `json:"overrides"`
	Ranks     []RankRow        `json:"ranks"`

	// CoAC's own class tables (classspells.go): the abilities a class learns by level, their
	// ranks, and the custom resources.
	ClassSpells []ClassSpellRow  `json:"classSpells"`
	Progression []ProgressionRow `json:"progression"`
	Resources   ResourceTables   `json:"resources"`
	// The server's rotation rules, every spec's (CoARotationData.h; rotation.go).
	RotationRules []RotationRule `json:"rotationRules"`
	// The talents that put their own spells in place of class spells
	// (AscensionTalentReplacementData.h; rotation.go).
	TalentReplacements []TalentReplacement `json:"talentReplacements"`
	// The spells a spec learns while it knows another (AscensionTaughtAbilityData.h; rotation.go).
	TaughtAbilities []TaughtAbility `json:"taughtAbilities"`
	// The database's extra spell attributes (spell_custom_attr; assist.go).
	CustomAttributes []CustomAttributeRow `json:"customAttributes"`
}

// CustomAttributeRow is a spell_custom_attr row: SPELL_ATTR0_CU_* bits (SpellInfo.h) the server ORs
// into the spell's own at load.
type CustomAttributeRow struct {
	SpellID    int    `json:"spell_id"`
	Attributes uint32 `json:"attributes"`
}

// BonusRow is a spell_bonus_data row: spell power and attack power coefficients.
type BonusRow struct {
	Entry       int     `json:"entry"`
	DirectBonus float64 `json:"direct_bonus"`
	DotBonus    float64 `json:"dot_bonus"`
	APBonus     float64 `json:"ap_bonus"`
	APDotBonus  float64 `json:"ap_dot_bonus"`
}

// ProcRow is a spell_proc row: when an aura procs.
type ProcRow struct {
	SpellID            int     `json:"SpellId"`
	SchoolMask         int     `json:"SchoolMask"`
	SpellFamilyName    int     `json:"SpellFamilyName"`
	SpellFamilyMask0   uint32  `json:"SpellFamilyMask0"`
	SpellFamilyMask1   uint32  `json:"SpellFamilyMask1"`
	SpellFamilyMask2   uint32  `json:"SpellFamilyMask2"`
	ProcFlags          uint32  `json:"ProcFlags"`
	SpellTypeMask      uint32  `json:"SpellTypeMask"`
	SpellPhaseMask     uint32  `json:"SpellPhaseMask"`
	HitMask            uint32  `json:"HitMask"`
	AttributesMask     uint32  `json:"AttributesMask"`
	DisableEffectsMask uint32  `json:"DisableEffectsMask"`
	ProcsPerMinute     float64 `json:"ProcsPerMinute"`
	Chance             float64 `json:"Chance"`
	Cooldown           int     `json:"Cooldown"` // In ms.
	Charges            int     `json:"Charges"`
}

// FamilyMask is the spells of SpellFamilyName the proc is limited to; all zero for any.
func (p *ProcRow) FamilyMask() [3]uint32 {
	return [3]uint32{p.SpellFamilyMask0, p.SpellFamilyMask1, p.SpellFamilyMask2}
}

type ScriptRow struct {
	SpellID    int    `json:"spell_id"`
	ScriptName string `json:"ScriptName"`
}

type LinkedRow struct {
	Trigger int `json:"spell_trigger"`
	Effect  int `json:"spell_effect"`
	Type    int `json:"type"`
}

type RankRow struct {
	FirstSpellID int `json:"first_spell_id"`
	SpellID      int `json:"spell_id"`
	Rank         int `json:"rank"`
}

// LoadSpells reads Masterwork's spells.json.
func LoadSpells(r io.Reader) (*SpellData, error) {
	var data SpellData
	if err := json.NewDecoder(r).Decode(&data); err != nil {
		return nil, fmt.Errorf("reading Masterwork spells: %w", err)
	}
	if data.SchemaVersion != SpellSchemaVersion {
		return nil, fmt.Errorf("spells.json schema %d, Hourglass reads %d", data.SchemaVersion, SpellSchemaVersion)
	}
	data.index()
	return &data, nil
}

// serverClassMasks are class masks the server rewrites as it loads a spell (OnLoadSpellCustomAttr),
// so the client data's mask is not what plays: on the spell's effect at Index, From becomes To.
var serverClassMasks = []struct {
	SpellID, Index int
	From, To       [3]uint32
}{
	// Hand of a God's Rage cut covers Hand of the Earthmother only, not Seismic Wave (0x100), since
	// live-2026-12-08 (AscensionPrimalistGrove.cpp).
	{561208, 0, [3]uint32{0, 0x108, 0}, [3]uint32{0, 0x8, 0}},
	// Grove Tender's cooldown cut covers Seismic Crash (0x40) too (AscensionPrimalistGroveTender.cpp).
	{706148, 0, [3]uint32{0x10, 0x400100, 0x40400}, [3]uint32{0x50, 0x400100, 0x40400}},
	// Tremors' free cast covers Seismic Tremor (0x40) too (AscensionPrimalistTremors.cpp).
	{562312, 0, [3]uint32{0x10, 0x400000, 0x40000}, [3]uint32{0x50, 0x400000, 0x40000}},
	// Spiked Weapons' crit damage covers Brutal Swing (0x2) and Decapitate (0x800) besides Crush, and Trip
	// to the Alehouse's damage Keg Smash's Frost hit (word 0's 0x2000000), as their texts say
	// (AscensionBarbarianCompletion.cpp).
	{705186, 0, [3]uint32{0, 0x40, 0}, [3]uint32{0, 0x842, 0}},
	{705152, 0, [3]uint32{0, 0x1, 0}, [3]uint32{0x2000000, 0x1, 0}},
	{707766, 0, [3]uint32{0, 0x1, 0}, [3]uint32{0x2000000, 0x1, 0}},
	// Earthshaker's periodic crit and its damage and periodic damage cover Seismic Crash (0x40),
	// and the damage ones Seismic Wave (word 1's 0x100), Seismic Smash and Seismic Grasp (word
	// 2's 0x400 and 0x40000) too (AscensionPrimalistEarthshaker.cpp).
	{300698, 0, [3]uint32{0, 0x400000, 0x10000000}, [3]uint32{0x40, 0x400000, 0x10000000}},
	{300698, 1, [3]uint32{0x10, 0x400000, 0x10000000}, [3]uint32{0x50, 0x400100, 0x10040400}},
	{300698, 2, [3]uint32{0x10, 0x400000, 0x10000000}, [3]uint32{0x50, 0x400100, 0x10040400}},
	// One-Punch Man covers Righteous Tempest's hits (0x2) as an Oath Breaker's (AscensionTemplarContracts.cpp).
	{705284, 0, [3]uint32{0x10, 0x40, 0x80}, [3]uint32{0x12, 0x40, 0x80}},
	// Legacy of the Silver Hand's crit damage is Scourgebane's, not Argent Blade's (AscensionTemplarContracts.cpp).
	{806522, 1, [3]uint32{0, 0, 0x20}, [3]uint32{0, 0x800000, 0}},
	// Invoking Storms covers Arm of Thorim (word 1's 0x2) too, as its text says (AscensionStormbringerTalents.cpp).
	{705667, 0, [3]uint32{0x800, 0x10, 0}, [3]uint32{0x800, 0x12, 0}},
	{707793, 0, [3]uint32{0x800, 0x10, 0}, [3]uint32{0x800, 0x12, 0}},
}

// serverBasePoints are effect base points the server rewrites as it loads a spell
// (OnLoadSpellCustomAttr): on the spell's effect at Index, From becomes To.
var serverBasePoints = []struct {
	SpellID, Index int
	From, To       int
}{
	// Wild Carnage's buff adds 4 targets to Wildclaw, not 5 (AscensionPrimalistWildCarnage.cpp).
	{800041, 0, 4, 3},
	// Ancestral Combat's strike is a whole main hand attack, not 83% of one (AscensionBarbarianCompletion.cpp).
	{801783, 0, 82, 99},
	// Eldritch Strength doubles the threat of Hammer of Twilight and Entropic Slam
	// (AscensionCultistContracts.cpp).
	{680600, 1, 14, 99},
	// Scourge-Defense Training's crit chance is 50%, as its text says, not 20% (AscensionTemplarContracts.cpp).
	{520608, 1, 19, 49},
	// Libram of Consecration strikes 4 enemies near its target, as its text says, not 5 (AscensionTemplarContracts.cpp).
	{803893, 1, 4, 3},
}

// serverMiscValues are effect misc values the server rewrites as it loads a spell
// (OnLoadSpellCustomAttr): on the spell's effect at Index, From becomes To.
var serverMiscValues = []struct {
	SpellID, Index int
	From, To       int
}{
	// Earthmother's Precision's debuff covers every school, Physical included, not only the
	// magic ones (AscensionPrimalistPrecision.cpp).
	{555724, 0, 126, 127},
	// Upheave! raises the damage of Righteous Upheaval's crits, not their chance, and Duty Calls every school's
	// damage, Physical included (AscensionTemplarContracts.cpp).
	{520442, 0, SpellModCriticalChance, SpellModCritDamageBonus},
	{560834, 0, 126, 127},
}

// serverPeriodicDamage are spells whose first effect the server makes periodic damage on the
// enemy target as it loads them (OnLoadSpellCustomAttr): Harvest Plague's ranks, whose data's
// aura is a leech (AscensionNecromancerContracts.cpp). The server heals the caster for a share
// of each tick beside it, which the sim leaves out.
var serverPeriodicDamage = []int{500968, 501890, 501891, 501892, 583255, 583256}

// serverAuras are effect auras the server rewrites as it loads a spell (OnLoadSpellCustomAttr): on
// the spell's effect at Index, From becomes To.
var serverAuras = []struct {
	SpellID, Index int
	From, To       int
}{
	// Corruptor's Gaze is a marker its script reads for the tentacles' damage, not more damage done
	// by the Cultist (AscensionCultistContracts.cpp).
	{802048, 0, AuraModDamagePercentDone, AuraDummy},
	// Trip to the Alehouse raises Keg Smash by a percent, not by points (AscensionBarbarianCompletion.cpp).
	{705152, 0, AuraAddFlatModifier, AuraAddPctModifier},
	{707766, 0, AuraAddFlatModifier, AuraAddPctModifier},
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func (d *SpellData) index() {
	d.names = map[string][]int{}
	for id, s := range d.Spells {
		if s.SpellName != "" {
			key := strings.ToLower(s.SpellName)
			d.names[key] = append(d.names[key], id)
		}
	}
	for _, ids := range d.names {
		slices.Sort(ids)
	}
	d.firstOf = map[int]int{}
	d.affects = map[int][]int{}
	for _, r := range d.SpellAffects {
		d.affects[r.Modifier] = append(d.affects[r.Modifier], r.Affected)
	}
	for _, m := range serverClassMasks {
		if s := d.Spells[m.SpellID]; s != nil && s.EffectSpellClassMask[m.Index] == m.From {
			s.EffectSpellClassMask[m.Index] = m.To
		}
	}
	for _, m := range serverBasePoints {
		if s := d.Spells[m.SpellID]; s != nil && s.EffectBasePoints[m.Index] == m.From {
			s.EffectBasePoints[m.Index] = m.To
		}
	}
	for _, m := range serverMiscValues {
		if s := d.Spells[m.SpellID]; s != nil && s.EffectMiscValue[m.Index] == m.From {
			s.EffectMiscValue[m.Index] = m.To
		}
	}
	for _, id := range serverPeriodicDamage {
		if s := d.Spells[id]; s != nil {
			s.EffectApplyAuraName[0] = AuraPeriodicDamage
			if s.EffectImplicitTargetA[0] == 0 {
				s.EffectImplicitTargetA[0] = TargetUnitTargetEnemy
			}
		}
	}
	for _, m := range serverAuras {
		if s := d.Spells[m.SpellID]; s != nil && s.EffectApplyAuraName[m.Index] == m.From {
			s.EffectApplyAuraName[m.Index] = m.To
		}
	}
	d.custom = map[int]uint32{}
	for _, r := range d.Server.CustomAttributes {
		d.custom[r.SpellID] |= r.Attributes
	}
	d.chains = map[int][]int{}
	for _, r := range d.Server.Ranks {
		d.firstOf[r.SpellID] = r.FirstSpellID
		chain := d.chains[r.FirstSpellID]
		for len(chain) < r.Rank {
			chain = append(chain, 0)
		}
		chain[r.Rank-1] = r.SpellID
		d.chains[r.FirstSpellID] = chain
	}
	d.bonus = map[int]*BonusRow{}
	for i := range d.Server.Bonus {
		d.bonus[d.Server.Bonus[i].Entry] = &d.Server.Bonus[i]
	}
	d.procs = map[int]*ProcRow{}
	for i := range d.Server.Proc {
		d.procs[d.Server.Proc[i].SpellID] = &d.Server.Proc[i]
	}
	d.scripts = map[int][]string{}
	for _, r := range d.Server.Scripts {
		names := d.scripts[r.SpellID]
		found := false
		for _, n := range names {
			found = found || n == r.ScriptName
		}
		if !found {
			d.scripts[r.SpellID] = append(names, r.ScriptName)
		}
	}
}

// Merge adds other's spells and server rows to d's (a spell in both keeps d's), as one file.
func (d *SpellData) Merge(other *SpellData) {
	if d.Spells == nil {
		d.Spells = map[int]*Spell{}
	}
	for id, s := range other.Spells {
		if _, ok := d.Spells[id]; !ok {
			d.Spells[id] = s
		}
	}
	d.SpellAffects = append(d.SpellAffects, other.SpellAffects...)
	a, b := &d.Server, &other.Server
	a.Bonus = append(a.Bonus, b.Bonus...)
	a.Proc = append(a.Proc, b.Proc...)
	a.ProcEvent = append(a.ProcEvent, b.ProcEvent...)
	a.Scripts = append(a.Scripts, b.Scripts...)
	a.Linked = append(a.Linked, b.Linked...)
	a.Groups.Members = append(a.Groups.Members, b.Groups.Members...)
	a.Groups.Rules = append(a.Groups.Rules, b.Groups.Rules...)
	a.Overrides = append(a.Overrides, b.Overrides...)
	a.Ranks = append(a.Ranks, b.Ranks...)
	a.ClassSpells = append(a.ClassSpells, b.ClassSpells...)
	a.Progression = append(a.Progression, b.Progression...)
	a.RotationRules = append(a.RotationRules, b.RotationRules...)
	a.TalentReplacements = append(a.TalentReplacements, b.TalentReplacements...)
	a.TaughtAbilities = append(a.TaughtAbilities, b.TaughtAbilities...)
	a.CustomAttributes = append(a.CustomAttributes, b.CustomAttributes...)
	r, o := &a.Resources, &b.Resources
	r.Displays = append(r.Displays, o.Displays...)
	r.Thresholds = append(r.Thresholds, o.Thresholds...)
	r.Gains = append(r.Gains, o.Gains...)
	r.NativePowerGains = append(r.NativePowerGains, o.NativePowerGains...)
	r.Costs = append(r.Costs, o.Costs...)
	d.index()
}

// Named are the IDs of the spells with this name, any case, in order.
func (d *SpellData) Named(name string) []int { return d.names[strings.ToLower(name)] }

// Spell is the spell with this ID; nil when the file hasn't it.
func (d *SpellData) Spell(id int) *Spell {
	if d == nil {
		return nil
	}
	return d.Spells[id]
}

// FirstRank is the first spell of the spell's rank chain, or the spell itself.
func (d *SpellData) FirstRank(id int) int {
	if first, ok := d.firstOf[id]; ok {
		return first
	}
	return id
}

// Chain is the spell's rank chain, first rank first; just the spell when it has none.
func (d *SpellData) Chain(id int) []int {
	if chain, ok := d.chains[d.FirstRank(id)]; ok {
		return chain
	}
	return []int{id}
}

// Bonus is the spell's spell_bonus_data row, else its first rank's (SpellMgr::GetSpellBonusData);
// nil when neither has one.
func (d *SpellData) Bonus(id int) *BonusRow {
	if row, ok := d.bonus[id]; ok {
		return row
	}
	return d.bonus[d.FirstRank(id)]
}

// Proc is the spell's spell_proc row, else its chain's (a negative first rank, which the server
// gives to every rank); nil when it has none.
func (d *SpellData) Proc(id int) *ProcRow {
	if row, ok := d.procs[id]; ok {
		return row
	}
	return d.procs[-d.FirstRank(id)]
}

// Scripts are the names of the C++ scripts the server runs for the spell (spell_script_names).
func (d *SpellData) Scripts(id int) []string {
	own := d.scripts[id]
	chain := d.scripts[-d.FirstRank(id)]
	return append(append([]string(nil), own...), chain...)
}
