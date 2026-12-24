package coac

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The gear's summons: a use or a chance on hit that calls guardians to fight for a while (Blight
// Bomber's Plaguehounds). The sim plays the creatures it knows (gearCreatures). They must be added
// as the character is built (AddGearSummons), before the gear's procs and uses are registered, and
// the summon enables them.

// ProcSummon is the kind of a spell that summons the creatures of gearCreatures (ProcKind,
// GearUseKind).
const ProcSummon = "summon"

// gearCreature is a creature a gear spell summons, as the server builds it: a Guardian
// (SummonProperties 61) at its owner's level with the stats Guardian::InitStatsForLevel gives a
// creature with no pet_levelstats (Strength 22, so 2×22 − 20 attack power), its weapon from
// creature_classlevelstats at its template level, and 5% crit. It inherits nothing of its owner's.
type gearCreature struct {
	name              string
	minDmg, maxDmg    float64
	swing             float64
	attackPower, crit float64
}

// gearCreatures are the summoned creatures the sim knows, by creature entry.
var gearCreatures = map[int]gearCreature{
	// Plaguehound (rev_20261128_01_worldforged_item_procs.sql): a level 55–56 warrior, its damage the
	// mean of those levels' damage_base, to 1.5 times that. Its Infected Wound (3427) is left out.
	304252: {name: "Plaguehound", minDmg: 30.978, maxDmg: 46.467, swing: 2, attackPower: 24, crit: 5},
	// Scorching Lodepebble's Fire Elemental (since live-2026-12-22): a level 1 warrior, so it hits for
	// little but its attack power.
	304210: {name: "Fire Elemental", minDmg: 0.1321, maxDmg: 0.19815, swing: 2, attackPower: 24, crit: 5},
}

// summonEffects are the summon spell's creatures and how many of each, when every effect of sp
// summons one the sim knows.
func summonEffects(sp *Spell, level int) (map[int]int, bool) {
	out := map[int]int{}
	for _, e := range sp.Effects() {
		if e.Type != EffectSummon {
			return nil, false
		}
		if _, ok := gearCreatures[e.Misc]; !ok {
			return nil, false
		}
		out[e.Misc] += max(int(sp.ValueAt(e, level)), 1)
	}
	return out, len(out) > 0
}

// GearSummon is a creature a gear spell summons.
type GearSummon struct {
	core.Pet
	// The gear spell that summons it.
	Source string
	Spell  int
}

func (g *GearSummon) GetPet() *core.Pet                        { return &g.Pet }
func (g *GearSummon) Initialize()                              {}
func (g *GearSummon) Reset(_ *core.Simulation)                 {}
func (g *GearSummon) ExecuteCustomRotation(_ *core.Simulation) {}

// AddGearSummons adds the creatures the gear's uses and chances on hit summon, disabled, read from
// the spells SimData holds. Call it as the character is built: pets can't be added later.
func AddGearSummons(character *core.Character, gear *SimGear) {
	_, spells := SimData()
	if gear == nil || spells == nil {
		return
	}
	for _, gs := range gear.Spells {
		if gs.Trigger != ItemSpellOnUse && gs.Trigger != ItemSpellChanceOnHit {
			continue
		}
		sp := spells.Spell(gs.Spell)
		if sp == nil {
			continue
		}
		creatures, ok := summonEffects(sp, int(character.Level))
		if !ok {
			continue
		}
		for entry, n := range creatures {
			c := gearCreatures[entry]
			for i := 0; i < n; i++ {
				character.AddPet(newGearSummon(character, gs, c))
			}
		}
	}
}

func newGearSummon(character *core.Character, gs GearSpell, c gearCreature) *GearSummon {
	g := &GearSummon{Source: gs.Source, Spell: gs.Spell}
	base := stats.Stats{stats.AttackPower: c.attackPower, stats.MeleeCrit: c.crit * core.CritRatingPerCritChance}
	g.Pet = core.NewPet(c.name, character, base, func(stats.Stats) stats.Stats { return stats.Stats{} }, false, true)
	g.EnableAutoAttacks(g, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin: c.minDmg, BaseDamageMax: c.maxDmg,
			SwingSpeed: c.swing, NormalizedSwingSpeed: c.swing,
			AttackPowerPerDPS: core.DefaultAttackPowerPerDPS,
			CritMultiplier:    g.DefaultMeleeCritMultiplier(),
			SpellSchool:       core.SpellSchoolPhysical,
		},
		AutoSwingMelee: true,
	})
	return g
}

// summonAction calls the creatures AddGearSummons added for the gear spell, for the spell's
// duration. The sim has one set per gear spell: one still out stays out. (The Plaguehounds' 15 sec
// are over long before their 45 sec cooldown is.)
func summonAction(character *core.Character, gs GearSpell, sp *Spell) func(*core.Simulation) {
	var summons []*GearSummon
	for _, agent := range character.PetAgents {
		if g, ok := agent.(*GearSummon); ok && g.Source == gs.Source && g.Spell == gs.Spell {
			summons = append(summons, g)
		}
	}
	if len(summons) == 0 {
		return nil
	}
	duration := time.Duration(sp.DurationMs()) * time.Millisecond
	return func(sim *core.Simulation) {
		for _, g := range summons {
			if !g.IsEnabled() {
				g.EnableWithTimeout(sim, g, duration)
			}
		}
	}
}
