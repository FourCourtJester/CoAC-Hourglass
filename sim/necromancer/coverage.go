package necromancer

import "github.com/wowsims/wotlk/sim/coac/generic"

// talentCoverages is how Rime plays each talent of its spec tree, by the spell of its first rank,
// and the class-tree talents its own code plays. The class tree's others are the spec map's.
var talentCoverages = withClass(map[int]generic.TalentCoverage{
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
	805429: generic.Modeled("Intellect is counted by the character sheet, and the minions' Frost damage is raised."),

	// Minions and Command spells.
	92122:  generic.Modeled("Any spell may give the minions crit, in stacks."),
	300940: generic.Modeled("Commands may reset Ice Barrage and make the next one instant."),
	504357: generic.Modeled("Refreshing Chill comes more often."),
	803797: generic.Modeled("Every third Command, the next Lichfrost crits."),
	805427: generic.Modeled("Unholy Frenzy raises a Rotting Frost Giant for as long as it lasts."),
	500331: generic.Modeled("A Skeletal Mage: its Frostbolts and its Command."),
	537208: generic.Modeled("The minions' crits have Unholy Frenzy ready sooner, once a second."),
	561164: generic.Modeled("Ice Barrage deals more for each Skeletal Warrior and Skeletal Rogue up."),
	560012: generic.Modeled("Crit for the minions while a Skeletal Mage is up."),
	704676: generic.Modeled("The Champions are ready twice as fast in Lich Form."),
	805649: generic.Modeled("Commands may give Runic Power."),
	807937: generic.Modeled("A Skeletal Mage takes one Life Force."),
	561138: generic.Modeled("For 15 sec, a Rotting Frost Giant and Runic Power every 3 sec, and the minions' hits crit."),
	705745: generic.Modeled("Glacial Impact splashes to the enemies near its target, which may bring Soulfreeze."),

	// No damage.
	801739: generic.NoDamage("An interrupt."),
	801733: generic.NoDamage("Crowd control from Command spells."),
	504489: generic.NoDamage("Crowd control."),

	// Class-tree talents Rime's code plays.
	805369: generic.Modeled("Runic Power, for mana."),
	807796: generic.Modeled("Death's Due's curse and its damage at the end."),
})

// animationCoverages is how Animation plays each talent of its spec tree, by the spell of its
// first rank, and the class-tree talents its own code plays.
var animationCoverages = withClass(map[int]generic.TalentCoverage{
	// The spec's summons.
	805040: generic.Modeled("Skeletal Archers and their Skeletal Arrows. Command: Undead sends them in, and they cast nothing for it."),
	500971: generic.Modeled("Ghouls, up to the Life Force they fit: their swings and Command (the healing isn't simmed)."),
	805032: generic.Modeled("A Bone Wraith and its Bonestorm, on up to 5 enemies, split among them."),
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

	// Answers to Commands, casts and damage.
	638403: generic.Modeled("Minion haste, and Bone Club: their crits may deal part of the damage again."),
	707175: generic.Modeled("Commands may make the next Lichfrost or Blight free and instant."),
	706472: generic.Modeled("Spell power from the Raised minions' Stamina, worked out twice a second."),
	561215: generic.Modeled("Commands have the Animates ready sooner."),
	704724: generic.Modeled("Commands may make the next one free."),
	531126: generic.Modeled("Spell haste for each Skeletal Archer up."),
	706953: generic.NoDamage("Sacrifice Undead heals and kills a minion; it isn't cast."),
	503740: generic.Modeled("Ghouls' damage may turn them into Frenzied Ghouls, which attack faster."),
	302923: generic.NoDamage("It changes Ghoulify and Mass Grave, which need corpses of other enemies."),
	705747: generic.Modeled("Harvest Plague's ticks may raise zombies."),
	707007: generic.Modeled("March of the Dead: six corpses that explode once they reach the enemy, about 10 sec later. The explosions can't crit."),
	805674: generic.Modeled("Animates and Commands give the Necromancer haste, in stacks: 1% to attacks and 10% to casts, as the server's data has it."),
	560596: generic.Modeled("Crypt Swarm hits two more enemies, for less each."),
	704718: generic.Modeled("From the spell modifiers: Crypt Swarm's faster channel."),
	704723: generic.Modeled("Spells give stacks; Crypt Swarm deals more for each, and uses them up."),
	525600: generic.Modeled("Crit and haste for the Ghouls while just one Abomination is up."),
	707283: generic.Modeled("Abominations' and Decaying Colossi's crits bite for Physical damage."),
	706948: generic.Modeled("Shadow damage has the enemy take more from Skeletal Warriors, in stacks."),
	802986: generic.Modeled("Minions' damage may give them crit and have them spread Zombie Plague: once for a cast, however many it hits."),
	704717: generic.Modeled("From the spell modifiers: March of the Dead."),
	704701: generic.Modeled("The tenth Command raises a Greater Zombie and has a great Animate ready sooner."),
	531130: generic.Modeled("A Bone Construct: its swings and its first blow."),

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
})

// deathCoverages is how Death plays each talent of its spec tree, by the spell of its first rank,
// and the class-tree talents its own code plays.
var deathCoverages = withClass(map[int]generic.TalentCoverage{
	// The spec's spells.
	500338: generic.Modeled("Flesh to Worms: its ticks crit, and give Runic Power."),
	801945: generic.Modeled("Plague of Undeath, its ticks hasted (being dispelled isn't simmed)."),
	802132: generic.Modeled("Lichplague, more for each disease on the target."),
	801938: generic.Modeled("Virulency refreshes the diseases on the target, keeping their damage, then Infest puts them on another."),

	// Crypt Plague and the diseases.
	92121:  generic.Modeled("Crypt Swarm's hits apply a stack of Crypt Plague, Lichfrost's two."),
	806321: generic.Modeled("Crits apply a stack of Crypt Plague."),
	806328: generic.Modeled("Command: Undead applies a stack of Crypt Plague."),
	301250: generic.Modeled("More stacks of Crypt Plague."),
	300965: generic.Modeled("Crypt Plague keeps Flesh to Worms on the enemy longer, but the server gives it no more ticks."),
	301304: generic.Modeled("Flesh to Worms deals more, its ticks hasted."),
	802990: generic.Modeled("From the spell modifiers: longer diseases."),
	704163: generic.Modeled("Diseases and Crypt Swarm deal more below 20% health."),
	570136: generic.Modeled("Crypt Plague deals more, and Crypt Swarm more for each disease on the target."),
	805675: generic.Modeled("Virulency's buff: a fifth of the periodic damage again, as Shadow."),

	// Crypt Swarm and Lichfrost.
	704528: generic.Modeled("More Runic Power from Crypt Swarm."),
	561353: generic.Modeled("Crypt Swarm and Blight deal more (Corpse Explosion isn't cast)."),
	707627: generic.Modeled("Lichfrost deals more to a diseased target, and its crits more still."),

	// The Necromancer.
	806149: generic.Modeled("More Shadow damage, doubled below 35% health."),
	560727: generic.Modeled("Spell haste."),
	807960: generic.Modeled("Crit and hit."),
	560537: generic.Modeled("Spell haste and Magic damage."),
	806324: generic.Modeled("Cheaper Command spells; Command: Undead raises the target's spell damage taken."),

	// Answers to Commands and damage.
	500342: generic.Modeled("For 15 sec, new diseases tick twice as fast, for as long as they last."),
	300960: generic.Modeled("Flesh to Worms crits more below 35% health."),
	705754: generic.Modeled("Commands have the enemy take more from the diseases, in stacks."),
	707113: generic.Modeled("One more stack of Expunge."),
	300236: generic.Modeled("Expunge also raises Plague of Undeath's damage, by 5% a stack."),
	574138: generic.Modeled("Each Crypt Plague raises the minions' damage, in stacks."),
	560798: generic.Modeled("The minions' damage has Virulency ready sooner."),
	560730: generic.Modeled("Damage may put Parasites on the enemy: the minions deal part of their damage again."),
	300941: generic.Modeled("A longer Unholy Frenzy, which Commands have ready sooner."),
	300235: generic.Modeled("Periodic damage may give spell haste."),
	707001: generic.Modeled("The minions' damage may blast up to three enemies."),
	560800: generic.Modeled("A full Crypt Swarm raises a Rotling."),
	806086: generic.Modeled("Periodic damage may raise two Rotlings."),
	807700: generic.Modeled("Periodic damage may raise Lesser Zombies; its spell penetration is counted by the character sheet."),
	500329: generic.Modeled("A Gargoyle, for all three of Death's Life Force: its claws and its bile, more for each disease on the target."),
	500572: generic.Modeled("Commands put Crypt Plague on up to three enemies, the target among them."),
	572130: generic.Modeled("Infest has one more charge: the diseases go on another enemy."),

	// Class-tree talents Death's code plays.
	805428: generic.Modeled("A Frost Wyrm."),
	805369: generic.Modeled("Runic Power, for mana."),
	807796: generic.Modeled("Death's Due's curse and its damage at the end."),
	500335: generic.Modeled("An Abomination, when there's Life Force for one: its swings and Command's Zombie Plague."),
	504316: generic.NoDamage("Command: Hook pulls minions; it isn't cast."),
	500933: generic.NoDamage("Phylactery keeps the Necromancer alive; it isn't cast."),
})

// classCoverages is how every spec plays the class tree's talents that the class's code plays, by the spell of their first
// rank.
var classCoverages = map[int]generic.TalentCoverage{
	500335: generic.Modeled("An Abomination, when there's Life Force for one: its swings and Command's Zombie Plague."),
	500989: generic.Modeled("A Decaying Colossus, when there's Life Force for one: its swings, every 3 sec, with the attack power of its 3 Life Force, and Bone Smash, split among the enemies it hits."),
	805428: generic.Modeled("A Frost Wyrm."),
	504861: generic.Modeled("A Banshee deals its damage by the mana it drains, and a raid boss has none; its swings are simmed."),
	531128: generic.Modeled("The minions' damage may give Runic Power and mana."),
	705752: generic.Modeled("Crits give mana, and direct ones Runic Power."),
	804371: generic.Modeled("For 20 sec, the Necromancer and each minion damage the enemies every 2 sec, and the minions deal more (the Stamina isn't simmed)."),
	705750: generic.Modeled("Magic damage may give haste."),
	704721: generic.Modeled("Unholy Frenzy raises Greater Zombies, and each Physical or Frost hit of the minions has a 35% chance to have it ready sooner, an Abomination's or a Colossus' a second more."),

	680388: generic.NoDamage("Healing from damage."),
	300241: generic.NoDamage("Healing from damage."),
	705746: generic.NoDamage("A shield from healing taken."),
	802121: generic.NoDamage("A shield, for the minions' health; it isn't cast."),
	803741: generic.NoDamage("It needs corpses of other enemies."),
	560595: generic.Modeled("Crit against Humanoids, in Undead: Assault (the planner's command, or none); the other stances' boons are for threat and being hit."),
	803772: generic.Modeled("One Frozen Reliquary, made before the fight: put Frozen Reliquary in the rotation for 30% of the missing mana, once."),
	504050: generic.NoDamage("Less healing for the enemies; it isn't cast."),
	504316: generic.NoDamage("Command: Hook pulls minions; it isn't cast."),
	500933: generic.NoDamage("Phylactery keeps the Necromancer alive; it isn't cast."),
}

// withClass is a spec's statuses with the class tree's. Its own go first.
func withClass(spec map[int]generic.TalentCoverage) map[int]generic.TalentCoverage {
	for id, coverage := range classCoverages {
		if _, ok := spec[id]; !ok {
			spec[id] = coverage
		}
	}
	return spec
}
