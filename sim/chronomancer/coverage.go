package chronomancer

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank. A build's Talents tab shows these.

// classTreeCoverage is the class tree's, which every Chronomancer spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	574309: generic.Modeled("Unmake's cast time, and the mana of every instant spell."),
	560949: generic.Modeled("Unmake, Timerend, Melt Reality, Decomposition and Arc Collision can crit."),
	706777: generic.Modeled("Decomposition lasts longer. The healing isn't measured."),
	706055: generic.Modeled("Time Out! gives its mana faster."),
	706107: generic.Modeled("During Hasten, a direct hit can strike again for 30%."),
	560948: generic.Modeled("Every tenth instance of damage, at most two a second, gives spell power."),
	801281: generic.Modeled("The explosion, on every enemy near the target."),
	706063: generic.Modeled("From the spell modifiers."),
	706100: generic.Modeled("From the spell modifiers."),
	706085: generic.Modeled("Counted by the character sheet."),
	520164: generic.Modeled("The haste, counted by the character sheet."),
	806300: generic.Modeled("Counted by the character sheet."),
	520923: generic.Modeled("Counted with a Wisdom switched on in the planner."),

	805847: generic.NoDamage("Raid bosses can't be rooted."),
	801277: generic.NoDamage("Knocks enemies back."),
	572527: generic.NoDamage("Waves of Time deals no damage."),
	520173: generic.NoDamage("Backtrack deals no damage."),
	520922: generic.NoDamage("A slow."),
	561310: generic.NoDamage("Disarms."),
	680808: generic.NoDamage("Crowd control."),
	520855: generic.NoDamage("Crowd control."),
	802790: generic.NoDamage("Swaps places with a player."),
	706099: generic.NoDamage("None of its cooldowns deals damage."),
	500115: generic.NoDamage("Infinite Clone deals no damage."),
	800857: generic.NoDamage("Healing."),
	706053: generic.NoDamage("Healing."),
	804491: generic.NoDamage("Healing."),
	555729: generic.NoDamage("Healing and threat."),
	707656: generic.NoDamage("Healing spells' cast time."),
	520457: generic.NoDamage("Healing."),
	706128: generic.NoDamage("Healing."),
	804441: generic.NoDamage("Keeps an ally alive."),
	520854: generic.NoDamage("Keeps an ally alive."),
	680845: generic.NoDamage("Keeps an ally alive."),
	806315: generic.NoDamage("Keeps the character alive."),
	806165: generic.NoDamage("Keeps the character casting."),
	706084: generic.NoDamage("Slows on the character."),
	520780: generic.NoDamage("Diseases on the character."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecInfinite:  infiniteCoverage,
	SpecArtificer: artificerCoverage,
	SpecTime:      timeCoverage,
}

// withClassTree is the spec's table with the class tree's.
func withClassTree(own map[int]generic.TalentCoverage) map[int]generic.TalentCoverage {
	out := map[int]generic.TalentCoverage{}
	for id, cov := range classTreeCoverage {
		out[id] = cov
	}
	for id, cov := range own {
		out[id] = cov
	}
	return out
}

var infiniteCoverage = map[int]generic.TalentCoverage{
	707430: generic.Modeled("Haste gives it more ticks in the same 6 sec."),
	92118:  generic.Modeled("Each cast takes a tenth off what's left of three cooldowns, its own included."),
	806335: generic.Modeled("Haste gives it more ticks in the same 36 sec. The enemies near its target take a share of every tick on it."),
	503825: generic.Modeled("Periodic damage can launch one."),
	572771: generic.Modeled("Its stacks, for End of Time."),
	706114: generic.Modeled("Counted by the character sheet."),
	801292: generic.Modeled("Anomaly Spikes shorten its cast, and it spends them."),
	805851: generic.Modeled("From the spell modifiers."),
	707556: generic.Modeled("The mana. Nothing dispels the character."),
	592008: generic.Modeled("The next Discordance is instant, every 20 sec."),
	503831: generic.Modeled("Each stack of Chromatic Shard gives it damage and crit chance."),
	572357: generic.Modeled("The character's damage, and the spell damage the target takes."),
	806337: generic.Modeled("Periodic damage can give the haste."),
	582356: generic.Modeled("A Discordance made instant by Chronological always crits."),
	807754: generic.Modeled("Discordance hits more enemies."),
	570067: generic.Modeled("The damage, and Chromatic Shard ready now and after the next."),
	706040: generic.Modeled("From the spell modifiers."),
	807578: generic.Modeled("Melt Reality has no cooldown during Incarnation of Chaos."),
	807569: generic.Modeled("Damage during Incarnation of Chaos can start a Time Loop, which throws four shards and stops every other cast. Not during one, nor within 3 sec of the last."),
	680946: generic.Modeled("Melt Reality makes the next Unmake instant and free."),
	704487: generic.Modeled("Melt Reality has haste shorten Unmake for 10 sec. Timerend has it anyway."),
	707553: generic.Modeled("From the spell modifiers."),
	706059: generic.Modeled("Chromatic Shard and Anomaly Spike deal a fifth of their damage again to the enemies around, their target too, once a second."),
	805854: generic.Modeled("From the spell modifiers."),
	560528: generic.Modeled("The character's own 3% damage, and its spells' spell power."),
	706046: generic.Modeled("Decomposition's damage, and the target is easier to hit."),
	704489: generic.Modeled("From the spell modifiers."),
	583248: generic.Modeled("A Chromatic Shard that lands can strike again and be ready at once."),
	704490: generic.Modeled("Each stack of Mind Melt raises the periodic damage the target takes."),
	572722: generic.Modeled("A crit deals as much more as the spell's crit chance, at most twice."),
	583245: generic.Modeled("Melt Reality deals more during Incarnation of Chaos, which periodic damage brings back sooner."),
	806312: generic.Modeled("Unmake on a target with Timerend opens a vortex. An enemy takes the ticks of one at a time."),

	707557: generic.NoDamage("Raid bosses can't be slowed."),
	807690: generic.NoDamage("Raid bosses can't be rooted, so Clasp of Infinity never takes hold."),
	805844: generic.NoDamage("Raid bosses can't be rooted, so Clasp of Infinity never takes hold."),
	504602: generic.NoDamage("Casting on the move."),
	680971: generic.NoDamage("The enemy's cast time."),
	707555: generic.NoDamage("Crowd control."),
	574312: generic.NoDamage("Counted with a Temporal buff switched on in the planner."),
}

var artificerCoverage = map[int]generic.TalentCoverage{
	804503: generic.Modeled("The fragments it consumes raise its damage."),
	804478: generic.Modeled("Two wand attacks, as it's cast and a hasted second later."),
	92120:  generic.Modeled("Wand of Time and Artificer's Wand give a fragment. Decomposition spends them all."),
	520166: generic.Modeled("Discordance is instant and gives a fragment."),
	806167: generic.Modeled("Counted by the character sheet."),
	707551: generic.Modeled("From the spell modifiers."),
	574308: generic.Modeled("Counted by the character sheet."),
	500116: generic.Modeled("At three stacks a wand cast strikes again with the main hand weapon."),
	706122: generic.Modeled("From the spell modifiers."),
	520800: generic.Modeled("From the spell modifiers."),
	804438: generic.Modeled("Every wand attack strikes again, longer for each fragment. Crystal Cannon's don't."),
	560130: generic.Modeled("The mana. The health isn't measured."),
	706071: generic.Modeled("From the spell modifiers."),
	560129: generic.Modeled("Wand attacks can raise Artificer's Wand's damage on the target."),
	807588: generic.Modeled("Wand of Time can be ready again as it hits."),
	804452: generic.Modeled("Shatter Echo deals more while a Continuum spell is up."),
	806204: generic.Modeled("Discordance launches two more wand attacks at each enemy it hits."),
	706076: generic.Modeled("Discordance makes the next Artificer's Wand instant, with a fragment more."),
	804435: generic.Modeled("Wand attacks strike two more enemies, each for less."),
	806203: generic.Modeled("A fragment every 2.5 sec, longer for each one spent."),
	570061: generic.Modeled("From the spell modifiers."),
	706077: generic.Modeled("From the spell modifiers."),
	520875: generic.Modeled("Periodic damage can give the haste, and the character its Replenishment."),
	806206: generic.Modeled("Wand of Time extends the Continuum spell that's up, to its full length at most."),
	520171: generic.Modeled("Shatter Echo's crits raise the damage the target takes from the character."),
	300873: generic.Modeled("Counted by the character sheet."),
	706130: generic.Modeled("Crystal Cannon strikes two more enemies, and a third of Artificer's Wand's hits set off a burst of the main hand weapon."),
	706079: generic.Modeled("Artificer's Wand and Crystal Cannon can bring Hasten back sooner."),
	804436: generic.Modeled("A Continuum spell for Conduction Burst. The sim's character doesn't move."),
	524853: generic.Modeled("Longer for each fragment it consumes."),
	706121: generic.Modeled("Shatter Echo deals more under Singularity Core, and sets it off."),
	807589: generic.Modeled("The critical damage of every spell."),
	524945: generic.Modeled("Shatter Echo extends Flux Emitter, to its full length at most."),
	806209: generic.Modeled("Discordance marks its enemies, and Wand of Time consumes the mark by the Continuum spell that's up."),
	806216: generic.Modeled("Wand of Time and Shatter Echo can unleash Crystal Cannon."),

	503836: generic.NoDamage("Takes the enemies' spells."),
	706133: generic.NoDamage("Takes the enemies' spells."),
	524856: generic.NoDamage("What allies take from spells."),
	680373: generic.NoDamage("Healing."),
	520386: generic.NoDamage("The enemies' attack power."),
	806753: generic.NoDamage("Magic on the character."),
}

var timeCoverage = map[int]generic.TalentCoverage{
	806296: generic.Modeled("The channel, for Eternity Warper. The healing isn't measured."),
	806293: generic.Modeled("Epoch deals what it heals for to an enemy."),
	806301: generic.Modeled("Ripple pulses on the enemies with Aeon of Oblivion up. The other Aeons' effects aren't damage."),
	560383: generic.Modeled("Epoch's healing, for Aeon of Oblivion."),
	706779: generic.Modeled("Epoch's crits, for Aeon of Oblivion."),
	706102: generic.Modeled("Epoch's healing, for Aeon of Oblivion."),
	806338: generic.Modeled("The stacks, for Timeless. Reverse Wound is healing."),
	706131: generic.Modeled("The mana."),
	706096: generic.Modeled("A crit of something the character casts brings Ripple back sooner."),
	807036: generic.Modeled("Every 30 sec everything crits until a cast has. Damage over time put up meanwhile always does."),
	806302: generic.Modeled("Each Aeon activated gives damage and healing."),
	560310: generic.Modeled("An Aeon activated doubles the mana from Spirit for 8 sec."),
	807691: generic.Modeled("Time Out! gives more mana at once and less over its time."),
	560541: generic.Modeled("The character's own haste, and Endless Sands from Epoch."),

	706098: generic.NoDamage("Its Epochs on two allies with Accelerated Recovery, which strike with Aeon of Oblivion too. The sim has no allies to heal."),

	92119:  generic.NoDamage("Healing. It can be cast, for Shimmering Shard and Through The Aeons."),
	806290: generic.NoDamage("Healing. It can be cast, for Shimmering Shard and Through The Aeons."),
	806292: generic.NoDamage("Shields. It can be cast, for Shimmering Shard and Through The Aeons."),
	572352: generic.NoDamage("Healing."),
	520042: generic.NoDamage("Healing."),
	574310: generic.NoDamage("Healing."),
	560397: generic.NoDamage("Healing."),
	806299: generic.NoDamage("Healing."),
	806162: generic.NoDamage("Healing."),
	704488: generic.NoDamage("Healing."),
	804505: generic.NoDamage("Healing."),
	807309: generic.NoDamage("Healing."),
	707657: generic.NoDamage("Healing."),
	706134: generic.NoDamage("Healing."),
	570149: generic.NoDamage("Healing."),
	520045: generic.NoDamage("Healing."),
	555737: generic.NoDamage("Healing."),
	706083: generic.NoDamage("Keeps allies alive."),
	801271: generic.NoDamage("Dispels."),
	804451: generic.NoDamage("Dispels."),
	806727: generic.NoDamage("Moves an ally."),
	804462: generic.NoDamage("Nothing hits the character in Time Out!."),
	804444: generic.NoDamage("Needs the character to be hit."),
	520188: generic.NoDamage("Crowd control."),
}
