package cultist

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank. A build's Talents tab shows these.

// classTreeCoverage is the class tree's, which every Cultist spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	301181: generic.Modeled("5% haste while over 60 Insanity."),
	302015: generic.Modeled("Gaze of C'Thun can have the tentacle that's out blast its target."),
	520388: generic.Modeled("A direct hit lands again 3 sec later, up to 5 times, and can't crit."),
	805110: generic.Modeled("Direct damage can put Black Prayer's damage over time on the enemies."),
	803283: generic.Modeled("The Presences proc more often and cost less."),
	704878: generic.Modeled("Tentacle of C'Thun stays longer."),
	704887: generic.Modeled("Counted by the character sheet."),
	706189: generic.Modeled("The Shadow damage. The healing isn't measured."),
	706190: generic.Modeled("The mana, counted by the character sheet."),
	560109: generic.Modeled("Its cast, and the Insanity it generates. Raid bosses can't be feared."),
	525049: generic.Modeled("Corrupt Mind also puts Mind Rot on the enemies: 3% more spell hit."),
	525019: generic.Modeled("From the spell modifiers."),
	500715: generic.Modeled("Its cast only: nothing hits the character."),
	704895: generic.Modeled("From the spell modifiers."),
	524879: generic.Modeled("Satiate gives more mana. The damage taken isn't measured."),

	804670: generic.NoDamage("Damage taken."),
	706928: generic.NoDamage("The Whispers are counted from the buffs switched on in the planner."),
	805114: generic.NoDamage("Crowd control."),
	573028: generic.NoDamage("A slow."),
	805126: generic.NoDamage("Damage taken."),
	300270: generic.NoDamage("Damage taken."),
	560301: generic.NoDamage("Threat."),
	707429: generic.NoDamage("Crowd control."),
	707747: generic.NoDamage("A slow."),
	704885: generic.NoDamage("A slow."),
	582591: generic.NoDamage("Keeps the character alive."),
	800430: generic.NoDamage("A slow."),
	560715: generic.NoDamage("Needs the character to be hurt."),
	582589: generic.NoDamage("Threat."),
	300265: generic.NoDamage("Dispels."),
	301010: generic.NoDamage("Dispels."),
	706177: generic.NoDamage("The enemies' attack power."),
	500721: generic.NoDamage("Healing."),
	704880: generic.NoDamage("Needs Eldritch Shock's healing between its hits."),
	706188: generic.NoDamage("Stealth detection."),
	301241: generic.NoDamage("Curses on the character."),
	804633: generic.NoDamage("Dispel resistance."),
	525060: generic.NoDamage("Needs the shielded ally to be hit."),
	704881: generic.NoDamage("Keeps the character alive."),
	572064: generic.NoDamage("Shields another ally."),
	525065: generic.NoDamage("Deflects attacks."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecCorruption:  corruptionCoverage,
	SpecGodblade:    godbladeCoverage,
	SpecDreadnought: dreadnoughtCoverage,
	SpecHeretic:     hereticCoverage,
}

var corruptionCoverage = map[int]generic.TalentCoverage{
	// The spec's spells.
	800446: generic.Modeled("Darkwither's ticks. The healing it takes away isn't measured."),
	802727: generic.Modeled("Eldritch Devastation's channel, chaining to 5 enemies."),
	805572: generic.Modeled("Obliteration Beam, 20% stronger over 60 Insanity."),
	800432: generic.Modeled("Psychic Suppression's channel, and the 15% more damage its target takes."),
	500712: generic.Modeled("Ancient Curse's hit, and the bigger one after 5 sec."),
	255275: generic.Modeled("Hour of Twilight's void portals, one at once and one every 1.5 sec."),

	// Procs and passives.
	92130:  generic.Modeled("Damage can put up Corrupting Whispers, and Eldritch Devastation can crit."),
	300296: generic.Modeled("Gaze of C'Thun brings Presence of C'Thun's haste while that's your Presence."),
	563123: generic.Modeled("Critical damage, and spell power from Intellect."),
	300300: generic.Modeled("Periodic damage can put up Mind Rot: 3% more spell hit on its target."),
	704527: generic.Modeled("Periodic damage raises the damage the target takes from you and your summons' spells."),
	706245: generic.Modeled("Horrorbolt and Wrath of the Black Empire can reset Gaze of C'Thun."),
	807512: generic.Modeled("Gaze of C'Thun generates Insanity."),
	802048: generic.Modeled("Tentacles deal more. Only the tentacles, though the planner's data says all damage."),
	706917: generic.Modeled("The haste, and the missing mana every 10 sec."),
	707753: generic.Modeled("Both Dark Revelations proc more often over 40 Insanity."),
	500719: generic.Modeled("Obliteration Beam stacks Madness on its targets, for it and Gaze of C'Thun."),
	300313: generic.Modeled("Any damage can reset Gaze of C'Thun and generate Insanity."),
	706909: generic.Modeled("Every 3rd Horrorbolt deals half its damage again over 3 sec."),
	300307: generic.Modeled("10% magic damage for 10 sec on reaching 60 Insanity."),
	300298: generic.Modeled("Gaze of C'Thun shortens Psychic Suppression's cooldown."),
	706911: generic.Modeled("Gaze of C'Thun's damage can open a void portal."),
	300308: generic.Modeled("Periodic damage generates Insanity, readies Obliteration Beam and makes the next stronger."),
	301200: generic.Modeled("Wrath of the Black Empire opens a void portal."),
	301255: generic.Modeled("Darkwither can crit, and spell hit rating from Intellect."),
	560977: generic.Modeled("Eldritch Shock has no cooldown and always crits at 60 Insanity. It isn't cast during a channel."),
	301068: generic.Modeled("Each Wrath of the Black Empire in a row deals more and opens a void portal."),

	// Changes to the spells, read from the data.
	300309: generic.Modeled("From the spell modifiers."),
	300302: generic.Modeled("The crit chance, from the spell modifiers."),
	706179: generic.Modeled("Sanity Tap's mana, from the spell modifiers."),
	301317: generic.Modeled("Darkwither ticks faster."),
	300306: generic.Modeled("Darkwither lasts longer."),
	706915: generic.Modeled("The hit chance, counted by the character sheet."),
	301315: generic.Modeled("From the spell modifiers."),
	560526: generic.Modeled("The haste, counted by the character sheet, and the Shadow damage."),
	706921: generic.Modeled("From the spell modifiers."),
	300304: generic.Modeled("From the spell modifiers."),
	706722: generic.Modeled("From the spell modifiers."),
	301008: generic.Modeled("From the spell modifiers."),
	300305: generic.Modeled("From the spell modifiers."),
}

var godbladeCoverage = map[int]generic.TalentCoverage{
	// The spec's spells.
	806250: generic.Modeled("The next Hammer of Twilight that deals damage deals 80% of it again to up to 9 enemies. The healing it takes away isn't measured."),
	806222: generic.Modeled("Netherstrike, below 35% health or with Voidseeker."),
	572103: generic.Modeled("Thoughtseize's ticks."),
	805115: generic.Modeled("The mana costs. The range isn't needed."),
	560321: generic.Modeled("Tentacles deal twice the damage, staying beside it."),
	681104: generic.Modeled("Damage, crit chance and Insanity while it's up."),

	// Procs and passives.
	704869: generic.Modeled("Hammer of Twilight, Entropic Slam and Gaze of C'Thun give back a charge of Blade of the Empire."),
	704871: generic.Modeled("Auto attacks deal a share of their damage again."),
	574318: generic.Modeled("Melee hits over 40 Insanity: mana and Shadow damage."),
	707640: generic.Modeled("Blade of the Empire can swing the weapon again at once."),
	300275: generic.Modeled("Blade of the Empire stacks melee haste."),
	560320: generic.Modeled("Melee hits can ready Netherstrike at any health."),
	680508: generic.Modeled("Magic damage, and the damage Hammer of Twilight's target takes."),
	300280: generic.Modeled("Melee crits shorten Rift's and Gaze of C'Thun's cooldowns."),
	301180: generic.Modeled("Hammer of Twilight's crits give back Insanity."),
	680377: generic.Modeled("Hammer of Twilight always crits under Rift."),
	805121: generic.Modeled("Spell power and spell hit rating from Strength."),
	802728: generic.Modeled("The tentacles' crits, and only theirs: the planner counts the crit chance as yours."),
	681106: generic.Modeled("Netherstrike's crits deal more for each point of Insanity."),
	527268: generic.Modeled("Crit chance for Netherstrike, Gaze of C'Thun and Eldritch Shock over 60 Insanity."),
	805117: generic.Modeled("Critical damage with Shadow of the Void."),
	681107: generic.Modeled("Counted by the character sheet."),
	520405: generic.Modeled("The tentacles' hits shorten Eldritch Obelisk's cooldown, and it raises their damage more."),

	// Changes to the spells, read from the data.
	92129:  generic.Modeled("From the spell modifiers."),
	582836: generic.Modeled("From the spell modifiers."),
	802047: generic.Modeled("From the spell modifiers."),
	681389: generic.Modeled("From the spell modifiers."),
	561035: generic.Modeled("Presence of Y'Shaarj's ground lasts longer. Presence of N'Zoth isn't played."),
	707604: generic.Modeled("Gaze of C'Thun hits 2 more enemies."),
	680500: generic.Modeled("From the spell modifiers."),
	801539: generic.Modeled("From the spell modifiers."),
	681102: generic.Modeled("From the spell modifiers."),
	806768: generic.Modeled("Shadow of the Void stacks twice."),
	680487: generic.Modeled("From the spell modifiers."),

	// Nothing the sim measures.
	500704: generic.NoDamage("Pulls an enemy."),
	524804: generic.NoDamage("Empire's Grasp's cooldown."),
	681326: generic.NoDamage("Damage taken."),
}

// withClassTree is a spec's table with the class tree's.
func withClassTree(spec map[int]generic.TalentCoverage) map[int]generic.TalentCoverage {
	out := map[int]generic.TalentCoverage{}
	for _, table := range []map[int]generic.TalentCoverage{classTreeCoverage, spec} {
		for id, coverage := range table {
			out[id] = coverage
		}
	}
	return out
}

// needsTheBoss is the note of a talent that waits for the sim's boss to hit the character.
const needsTheBoss = " The boss doesn't hit you in the sim."

var dreadnoughtCoverage = map[int]generic.TalentCoverage{
	// The spec's spells.
	524876: generic.Modeled("Twilight Shieldtoss, more for each point of Insanity. It needs a shield."),
	680750: generic.Modeled("Teaches Dreadnought, and 100 Insanity brings no Total Madness. The absorb isn't measured."),
	802044: generic.Modeled("Tentacle of Y'shaarj's slams, when it comes and with each Gaze of C'Thun."),
	806175: generic.Modeled("Dreadfall hits the target once. The sim doesn't need the distance it has to start from."),

	// Procs and passives.
	804286: generic.Modeled("Counted by the character sheet."),
	560080: generic.Modeled("The mana, counted by the character sheet."),
	680607: generic.Modeled("Twilight Shieldtoss hits another enemy for each 20 Insanity."),
	803236: generic.Modeled("From the spell modifiers."),
	680569: generic.Modeled("Attack power from armor."),
	582307: generic.Modeled("Instant spells cost less for each point of Insanity."),
	681087: generic.Modeled("Twilight Shieldtoss's hits generate Insanity."),
	300272: generic.Modeled("The Presences proc more often."),
	680600: generic.Modeled("The damage, and the threat."),
	560502: generic.Modeled("Twilight Shieldtoss and Gaze of C'Thun are ready sooner over 60 Insanity."),
	560091: generic.Modeled("Shadow damage can ready Twilight Shieldtoss. The armor is counted by the character sheet."),
	680557: generic.Modeled("Blessing of Y'Shaarj's damage during Dreadnought. The damage taken isn't measured."),
	681425: generic.Modeled("Ability crits summon a Manifestation of Y'shaarj, which swings 5 times. Its healing isn't measured."),
	680609: generic.Modeled("The gear's defense rating, added to Blade of the Empire and Entropic Slam."),
	680579: generic.Modeled("Crit rating from the gear's dodge and parry rating, and crits ready Dreadfall and Dreadnought sooner."),
	680575: generic.Modeled("Twilight Shieldtoss is ready sooner during Dreadnought, and Eldritch Shock hits 2 more enemies."),
	801968: generic.Modeled("20% more damage during Dreadnought, and the health."),
	681474: generic.Modeled("Every fifth ability crit turns the next Gaze of C'Thun into Eldritch Force."),

	// What avoiding or absorbing an attack brings.
	300278: generic.NoDamage("A charge of Blade of the Empire for avoiding an attack." + needsTheBoss),
	802043: generic.NoDamage("Crit chance for avoiding an attack." + needsTheBoss),
	706182: generic.NoDamage("Insanity for avoiding an attack." + needsTheBoss),
	800463: generic.NoDamage("A stronger Blade of the Empire for avoiding or absorbing an attack." + needsTheBoss),
	681088: generic.NoDamage("Attack power for absorbing damage." + needsTheBoss),

	300268: generic.NoDamage("Parry and dodge."),
	680558: generic.NoDamage("Block chance."),
	804056: generic.NoDamage("An interrupt."),
	680555: generic.NoDamage("Block value."),
	560002: generic.NoDamage("Damage taken."),
	582308: generic.NoDamage("Absorbs."),
	301182: generic.NoDamage("Void Shield's absorb."),
	680581: generic.NoDamage("Healing."),
	680574: generic.NoDamage("Critical blocks."),
	704889: generic.NoDamage("An absorb."),
	680570: generic.NoDamage("Block chance and critical blocks."),
}

// healsOnly is the note of a talent that only heals, or changes a heal.
const healsOnly = "Healing, which the sim doesn't report."

var hereticCoverage = map[int]generic.TalentCoverage{
	// The spec's spells.
	500714: generic.Modeled("Malevolence's hit. Black Blood's healing isn't reported."),
	92131:  generic.Modeled("Teaches Herald of the Depths: 15% more damage, after which the Insanity goes. 100 Insanity brings no Total Madness."),
	802049: generic.Modeled("Eldritch Eye makes Malevolence instant and critical."),
	704476: generic.Modeled("Hand of Yogg-Saron's cast, and Horrific Revelations' Insanity. Your ally's damage isn't in the sim."),

	// Procs and passives.
	805607: generic.Modeled("Hit chance and expertise, counted by the character sheet."),
	806266: generic.Modeled("From the spell modifiers."),
	504642: generic.Modeled("Melee crits give a charge of Blade of the Empire, and mana."),
	301984: generic.Modeled("Counted by the character sheet."),
	301258: generic.Modeled("Blade of the Empire's crit chance during Herald of the Depths."),
	301262: generic.Modeled("Melee crits bring 10 faster auto attacks. Their healing isn't reported."),
	806264: generic.Modeled("Attack power from the gear's spell crit rating."),
	807128: generic.Modeled("Crit chance during Herald of the Depths, which is shorter."),
	524877: generic.Modeled("Insanity each second of Hand of Yogg-Saron. The healing isn't reported."),

	524887: generic.NoDamage(healsOnly),
	706926: generic.NoDamage(healsOnly),
	301183: generic.NoDamage("Eldritch Mending's cast time and cost."),
	500751: generic.NoDamage(healsOnly),
	706187: generic.NoDamage(healsOnly),
	704897: generic.NoDamage(healsOnly),
	704884: generic.NoDamage(healsOnly),
	800105: generic.NoDamage("An absorb."),
	300264: generic.NoDamage(healsOnly),
	300286: generic.NoDamage(healsOnly),
	300290: generic.NoDamage("Movement speed."),
	704434: generic.NoDamage("Damage taken."),
	806382: generic.NoDamage(healsOnly),
	302072: generic.NoDamage("Absorbs."),
	300287: generic.NoDamage("Damage taken."),
	300753: generic.NoDamage("Forbidden Ritual's cooldown."),
	706181: generic.NoDamage("Absorbs."),
	520345: generic.NoDamage("An absorb."),
	800402: generic.NoDamage("Dispels."),
	807307: generic.NoDamage("How soon Void Shield can go on an ally again."),
	574147: generic.NoDamage("Healing power."),
	807877: generic.NoDamage(healsOnly),
	300284: generic.NoDamage(healsOnly),
	520810: generic.NoDamage("Dark Veil's cooldown."),
	520682: generic.NoDamage("Dark Veil's speed."),
	806384: generic.NoDamage(healsOnly),
	712471: generic.NoDamage(healsOnly),
	300291: generic.NoDamage("Void Shield's absorb."),
	301209: generic.NoDamage(healsOnly),
}
