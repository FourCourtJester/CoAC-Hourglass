package necromancer

import "github.com/wowsims/wotlk/sim/coac/generic"

// talentCoverages is how Rime plays each talent of its spec tree, by the spell of its first rank,
// and the class-tree talents its own code plays. The class tree's others are the spec map's.
var talentCoverages = map[int]generic.TalentCoverage{
	// The spec's spells.
	801760: generic.Modeled("Ice Barrage's volley, then Frozen on its target for 4 sec."),
	704355: generic.Modeled("Glacial Impact on a Frozen target (or with Permafrost), more by the Frost crit chance."),
	500981: generic.Modeled("Up from the start: more Frost damage and Runic Power every 5 sec."),
	572023: generic.Modeled("Frost damage to a Frozen target may cast Soulfreeze: its ticks and their Runic Power."),
	704681: generic.Modeled("Necromancer spells may grant Permafrost's 2 charges; spells spend them as on a Frozen target."),

	// Changes to them.
	524687: generic.Modeled("From the spell modifiers."),
	560851: generic.Modeled("From the spell modifiers."),
	707006: generic.Modeled("From the spell modifiers: Lichfrost's damage and its energize's Runic Power."),
	560620: generic.Modeled("From the spell modifiers."),
	805424: generic.Modeled("Ice Barrage's shorter channel and cast, from the spell modifiers."),
	560852: generic.Modeled("Glacial Impact crits a Frozen target (the server's class script)."),
	704669: generic.Modeled("More crit damage against a Frozen target (the server's class script)."),
	300958: generic.Modeled("Crit for the caster (the raid's isn't simmed), and Ice Barrage's crit against a Frozen target."),
	301303: generic.Modeled("More crit damage with Frost spells."),
	300240: generic.Modeled("Frost crit chance (the range isn't simmed)."),
	704680: generic.Modeled("Glacial Impact grants Runic Power."),
	707562: generic.Modeled("Frost crits grant Frozen Bodies: Glacial Impact damage per stack, a crit at 10."),
	707588: generic.Modeled("Frost crits refund mana."),
	531135: generic.Modeled("Frost damage raises the target's crit chance taken, in stacks."),
	560848: generic.Modeled("Soulfreeze's ticks raise the target's Frost damage taken from the caster, in stacks."),
	704670: generic.Modeled("More Frost damage and maximum Runic Power."),
	560045: generic.Modeled("Counted by the character sheet."),
	803291: generic.Modeled("Hit chance, counted by the character sheet (the slow isn't simmed)."),
	805429: generic.NotYet("Intellect is counted by the character sheet; minions aren't simmed."),

	// Minions and Command spells: the sim doesn't summon minions yet.
	92122:  generic.NotYet("Buffs Undead minions, which aren't simmed."),
	300940: generic.NotYet("Procs from Command spells, which need minions."),
	504357: generic.NotYet("Raises Refreshing Chill's chance, which needs minions."),
	803797: generic.NotYet("Procs from Command spells, which need minions."),
	805427: generic.NotYet("Summons a Rotting Frost Giant, a minion."),
	500331: generic.NotYet("A minion and its Command."),
	537208: generic.NotYet("Procs from minion crits."),
	561164: generic.NotYet("Scales with Skeletal Warriors and Rogues, which aren't simmed."),
	560012: generic.NotYet("Buffs Undead minions while a Skeletal Mage is up."),
	704676: generic.NotYet("Champion spells' cooldowns during Lich Form."),
	805649: generic.NotYet("Procs from Command spells, which need minions."),
	807937: generic.NotYet("Skeletal Mages' Life Force cost; minions aren't simmed."),
	561138: generic.NotYet("Summons Rotting Frost Giants and grants Runic Power."),
	705745: generic.NotYet("Splash damage to other enemies; the sim fights one target."),

	// No damage.
	801739: generic.NoDamage("An interrupt."),
	801733: generic.NoDamage("Crowd control from Command spells."),
	504489: generic.NoDamage("Crowd control."),

	// Class-tree talents Rime's code plays.
	805369: generic.Modeled("Runic Power, for mana."),
	807796: generic.Modeled("Death's Due's curse and its damage at the end."),
}

// animationCoverages is how Animation plays each talent of its spec tree, by the spell of its
// first rank, and the class-tree talents its own code plays.
var animationCoverages = map[int]generic.TalentCoverage{}
