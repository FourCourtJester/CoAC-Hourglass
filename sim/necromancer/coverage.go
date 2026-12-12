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
var animationCoverages = map[int]generic.TalentCoverage{
	// The spec's summons.
	805040: generic.Modeled("Skeletal Archers: their Skeletal Arrows, and one more on Command: Undead."),
	500971: generic.Modeled("Ghouls, up to the Life Force they fit: their swings and Command (the healing isn't simmed)."),
	805032: generic.Modeled("A Bone Wraith and its Bonestorm."),
	805044: generic.Modeled("A Tomb King; Putrid Claws adds Plague damage to every minion's hits while it's up."),
	805048: generic.Modeled("A Plaguefather and the Zombie Plague its damage emits."),

	// Changes to them.
	92123:  generic.Modeled("One more Life Force: more minions up at once."),
	807494: generic.Modeled("One more Life Force (minion Stamina isn't simmed)."),
	504431: generic.Modeled("One more Life Force."),
	503757: generic.Modeled("From the spell modifiers: cheaper, faster Raise and Animate spells."),
	704682: generic.Modeled("From the spell modifiers: longer-lived Skeletal Archers."),
	707445: generic.Modeled("From the spell modifiers: Skeletal Archers' cooldown (Command: Hook isn't cast)."),
	302518: generic.Modeled("More Skeletal Archers, from the spell modifiers."),
	573426: generic.Modeled("From the spell modifiers: Unholy Frenzy's cooldown."),
	504439: generic.Modeled("Cheaper Animate, Raise and Command spells, and minion attack and cast speed."),
	302519: generic.Modeled("From the spell modifiers: Glacial Tap's Runic Power and cost."),
	503738: generic.Modeled("The Necromancer's 3% damage (the minions' share isn't simmed); Corpse Explosion isn't cast."),

	// Not simmed yet.
	638403: generic.NotYet("Minion melee haste is simmed; Bone Club isn't yet."),
	707175: generic.NotYet("Free, instant Lichfrost or Blight from Command spells."),
	706472: generic.NotYet("Spell power from Raised minions' Stamina."),
	561215: generic.NotYet("Command spells shorten the Animates' cooldowns."),
	704724: generic.NotYet("Free Command spells."),
	531126: generic.NotYet("Haste for each Skeletal Archer up."),
	706953: generic.NotYet("Sacrifice Undead isn't cast."),
	503740: generic.NotYet("Frenzied Ghouls."),
	302923: generic.NotYet("Ghoulify and Mass Grave aren't cast."),
	705747: generic.NotYet("Lesser Zombies from Harvest Plague."),
	707007: generic.NotYet("March of the Dead's marching dead."),
	805674: generic.NotYet("Haste from casting Animate and Command spells."),
	560596: generic.NotYet("Crypt Swarm isn't simmed."),
	704718: generic.NotYet("Crypt Swarm isn't simmed."),
	704723: generic.NotYet("Diabolical's stacks are spent by Crypt Swarm, which isn't simmed."),
	525600: generic.NotYet("Abominations aren't simmed."),
	707283: generic.NotYet("Abominations and Decaying Colossi aren't simmed."),
	706948: generic.NotYet("Shadow damage raises Skeletal Warriors' damage taken."),
	802986: generic.NotYet("Minion damage may cast Plague Horde."),
	704717: generic.NotYet("March of the Dead isn't simmed."),
	704701: generic.NotYet("Underking's stacks from Command spells."),
	531130: generic.NotYet("A Bone Construct."),

	// No damage.
	504866: generic.NoDamage("A shield on Raised minions."),
	805038: generic.NoDamage("A ritual circle to return to."),
	570046: generic.NoDamage("Wards."),
	301207: generic.NoDamage("Armor, resistance and healing."),

	// Class-tree talents Animation's code plays.
	805428: generic.Modeled("A Frost Wyrm."),
	805369: generic.Modeled("Runic Power, for mana."),
	807796: generic.Modeled("Death's Due's curse and its damage at the end."),
	504316: generic.NoDamage("Command: Hook pulls minions; it isn't cast."),
	500933: generic.NoDamage("Phylactery keeps the Necromancer alive; it isn't cast."),
}
