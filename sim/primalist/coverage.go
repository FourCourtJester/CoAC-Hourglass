package primalist

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Every Primalist talent a Grovekeeper can take, by the spell of its rank, and what the sim does
// with it. TestEveryTalentHasAStatus fails for a talent in a test character's link that isn't
// here, so a talent can't be left out without anyone noticing.

type talentStatus int

const (
	// The sim plays it.
	talentModeled talentStatus = iota
	// It changes nothing the sim measures: healing, defense, movement, crowd control.
	talentNoDamage
	// It changes damage, Rage or mana, and the sim doesn't play it yet.
	talentNotYet
	// The sim plays it, but only when one of the spec's settings turns it on.
	talentSetting
)

type talentCoverage struct {
	status talentStatus
	note   string
}

var talentCoverages = map[int]talentCoverage{
	// Played as abilities, procs or always-on effects.
	300729: {talentModeled, "Environmentalist: 5% off every cost (MOD_POWER_COST_SCHOOL_PCT)"},
	802494: {talentModeled, "Tectonic Flow: Primal Rush's cooldown (spell modifier)"},
	806533: {talentModeled, "Keen Senses: crit and haste (Masterwork's effects)"},
	681477: {talentModeled, "Focus: Strength, Intellect and Stamina (Masterwork's effects)"},
	706165: {talentModeled, "Fury of the Elements: Primal Rush's Rage (spell modifier)"},
	706171: {talentModeled, "Primal Strikes: Rage on Physical crits (proc)"},
	560159: {talentModeled, "Stone Cold: max health (Masterwork's effects)"},
	555723: {talentModeled, "Earthmother's Precision: spell hit debuff from Seismic Crash (proc)"},
	706201: {talentModeled, "Stonefaced: Earth's Rage stacks from Seismic casts (proc)"},
	504219: {talentModeled, "Therazane's Gift: Therazane's Rage's Rage and mana (spell modifier)"},
	803973: {talentModeled, "Hammer of Life: 30% of a melee hit again to nearby enemies, 100 ms apart (proc)"},
	92150:  {talentModeled, "Grove Training: Aftershock (proc)"},
	805462: {talentModeled, "Seismic Wave (ability)"},
	504882: {talentModeled, "Tranquil Mind: damage done (MOD_DAMAGE_PERCENT_DONE)"},
	300742: {talentModeled, "Nature's Fury: weapon damage and mana (proc)"},
	561208: {talentModeled, "Hand of a God: Seismic Wave's cost (spell modifier)"},
	303014: {talentModeled, "Power Hammer: Rage from damage (proc)"},
	301354: {talentModeled, "Ancient Power: Strength and hit (Masterwork's effects)"},
	706138: {talentModeled, "Earth's Guidance: Seismic cooldowns (proc)"},
	574313: {talentModeled, "Crashing Out: Seismic Crash's damage (spell modifier)"},
	573132: {talentModeled, "Verdant Warrior: Wildclaw's damage (spell modifier)"},
	707514: {talentModeled, "Earthmother's Warden: Seismic cooldowns (spell modifier)"},
	805445: {talentModeled, "Shaman Training: Bioerosion's armor debuff from Wildclaw (proc)"},
	805443: {talentModeled, "Grovekeeper's Presence: 1% hit (Masterwork's effects)"},
	806536: {talentModeled, "Primordial Earth: Lesser Spirit Charge and the Spirit's own swing on melee crits, 250 ms apart (proc; its heal isn't played)"},
	800144: {talentModeled, "Spirit Charge: Nature damage to up to 5 enemies near the ally (ability; the ally is taken to be in melee, its heal counts as a heal for the Effective healing setting)"},
	504220: {talentModeled, "Spiritual Warrior: 25% crit on Spirit Charge; Lesser Spirit Charge can't crit (spell modifier)"},
	802888: {talentModeled, "Eternally Chosen: 2 Lesser Spirit Charges and the Spirits' own swings from each Spirit Charge or Primal Rush, once per 1.5 sec (proc; their heals aren't played)"},
	560305: {talentModeled, "Verdant Chase: every 2.5 sec, 5% of what's left of Spirit Charge's and Primal Rush's cooldowns (periodic)"},
	574326: {talentModeled, "Tears of the Earthmother: Seismic Spike jumps to 4 more targets (spell modifier)"},
	807558: {talentModeled, "Douse: Frost damage and Doused from Seismic hits (proc)"},
	807467: {talentModeled, "Neptulon's Wrath: Froststorm damage on direct hits for 15 sec, not Wildclaw's off hand or Boulder Dash (ability; the raid's buff isn't played)"},
	300744: {talentModeled, "Running on Instinct: 5% Wildclaw and Seismic damage for 20 sec from each Primal Rush (one stack, as the 12/5 log; its heal isn't played)"},
	503721: {talentModeled, "Grove Guardian: one Nature tick as the grove ends, as the 12/5 log (ability; its heal and root aren't played)"},
	504222: {talentModeled, "Ancient of War: 20% crit for 20 sec (ability; its larger Hammer of Life heal isn't played)"},
	802782: {talentModeled, "Protective Roar: 20 Rage (ability; the party's health isn't played)"},

	500696: {talentModeled, "Primal Rush: Nature damage to up to 5 enemies, and Rage for each one it lands on (ability; the rush itself isn't played)"},
	706204: {talentModeled, "Bountiful Boons: 10% or 20% more from each Boon and Instinct she has on (Masterwork's buff boosts)"},
	800181: {talentModeled, "Primal Convergence: the Boons she has up count twice for 30 sec (ability)"},
	504198: {talentModeled, "Protector of the Grove: direct hits cut Boulder Dash's, Primal Convergence's and Bearskin's cooldowns (proc)"},
	500692: {talentModeled, "Boulder Dash: 21 Physical pulses over 10 sec at 30% of attack power, shared past 6 enemies, no casts or swings meanwhile (ability; its movement isn't played)"},
	800180: {talentModeled, "Sacred Grove: 3% of her missing mana and Rage every 2 sec (ability; its heal isn't played)"},
	800145: {talentModeled, "Stone Grip: cost and GCD only (ability; crowd control)"},
	800094: {talentModeled, "Bearskin: cost and GCD only (ability; damage taken and crowd control)"},
	805107: {talentModeled, "Earthmother's Binding: cost and GCD only (ability; a heal and damage redirect)"},

	// Lower ranks: the same effects as the top rank, at their own values.
	706203: {talentModeled, "Bountiful Boons rank 1: 10% more from each Boon and Instinct she has on (Masterwork's buff boosts)"},
	680936: {talentModeled, "Focus rank 1: Strength, Intellect and Stamina (Masterwork's effects)"},
	560158: {talentModeled, "Stone Cold rank 1: max health (Masterwork's effects)"},
	300740: {talentModeled, "Ancient Power rank 1: Strength and hit (Masterwork's effects)"},
	504223: {talentModeled, "Tranquil Mind rank 1: damage done (MOD_DAMAGE_PERCENT_DONE)"},
	301299: {talentModeled, "Verdant Warrior rank 1: Wildclaw's damage (spell modifier)"},

	// Talents Ekawa doesn't take (untaken.go).
	504193: {talentModeled, "Primal Fury: 4 Rage every 5 sec (periodic)"},
	561191: {talentModeled, "Rage Rolling: 50 Rage from each Boulder Dash (proc)"},
	503630: {talentModeled, "Rock Barrier: armor from base and Stamina, 2 charges; each hit she takes fires a Geode at the attacker, for damage and Rage (ability; it needs enemies that attack her)"},
	806415: {talentModeled, "Bramblepatch: 12 sec patch (ability; she's taken to stay in it, and its crowd control isn't played)"},
	706137: {talentModeled, "Keeper of the Grove: Bramblepatch's cooldown (spell modifier)"},
	706148: {talentModeled, "Grove Tender: 80% shorter Seismic cooldowns while in Bramblepatch, and twice its duration (aura)"},
	504229: {talentModeled, "Primal Totem: 20% primary stats for 15 sec (ability; she's taken to stay in range, and the raid's isn't played)"},
	805105: {talentModeled, "Ancient of Lore: 20% stats and 30% lower costs for 20 sec (ability; the party's isn't played)"},
	803980: {talentModeled, "Wildheart: 5% off non-damaging cooldowns every 1.5 sec, and 5% of missing mana and Rage every 3 sec, for 15 sec (ability; its heal isn't played)"},
	504732: {talentModeled, "Thorns: a 10% chance from Physical damage dealt or taken to put a Nature bleed on the enemy (proc; its root isn't played, as on a boss)"},
	805442: {talentModeled, "Flourishing Growth: attack and spell power for 20 sec (ability; the raid's isn't played)"},
	807560: {talentModeled, "Primal Awakening: 30% haste for 20 sec (ability; the raid's isn't played)"},
	805867: {talentModeled, "Dreamslip: cost and GCD only (ability; it can't target her)"},

	// Nothing the sim measures.
	706344: {talentNoDamage, "Heavy Handed: armor from Hand of the Earthmother"},
	680446: {talentNoDamage, "Rolling Momentum: Boulder Dash's speed"},
	707807: {talentNoDamage, "Nature's Call: healing done and taken"},
	524971: {talentNoDamage, "Mending Touch: Soothing Touch's dispel"},
	804705: {talentNoDamage, "Ring of Life: healing taken, magic damage taken"},
	300867: {talentNoDamage, "Ride the Wave: allies' speed"},
	300738: {talentNoDamage, "Earthmother's Empowerment: the target's dodge from Hand of the Earthmother"},
	681478: {talentNoDamage, "Untamed: Primal Rush's and Boulder Dash's range"},
	504196: {talentNoDamage, "Elemental Cascade: a heal on Wildclaw crits"},
	706150: {talentNoDamage, "Nature's Call rank 1: healing done and taken"},
	681281: {talentNoDamage, "Fae Presence: Fae Dust's reagent and stealth detection"},
	500302: {talentNoDamage, "Emerald Will: a heal from Soothing Touch's dispels"},
	520464: {talentNoDamage, "Mineralization: healing taken at low health"},
	706167: {talentNoDamage, "Natural Efficiency: a heal when she's rooted, stunned or incapacitated"},
	504446: {talentNoDamage, "Earthmother's Pendant: a heal from damage dealt"},
	560157: {talentNoDamage, "Earthmother's Blessing: cheats death"},
	560055: {talentNoDamage, "Blessing of Neptulon: Hand of the Earthmother bounces (the sim doesn't cast it)"},
	706216: {talentNoDamage, "Primal Power: Hand of the Earthmother's cost after Seismic Wave (the sim doesn't cast it)"},
	807466: {talentNoDamage, "Nature's Blessing: a heal over time from Seismic Wave's heals"},
	301306: {talentNoDamage, "Earthmother's Roar: a heal from Protective Roar"},
	707560: {talentNoDamage, "Druid Training: a heal from Geode Barrage's damage"},
	300730: {talentNoDamage, "Protector's Hand: armor aura"},

	// Wildwalker's tree (specabilities.go, spectalents.go).
	706342: {talentModeled, "Rylak's Bite: main hand normalized weapon damage × 120% and a bonus, 2 charges that come back every 10 sec (ability)"},
	800178: {talentModeled, "Totemic Smash: a main hand strike, and its area part on up to 4 more enemies (ability)"},
	800133: {talentModeled, "Frenzied Roar: 20% melee haste for 15 sec and 20 Rage (ability)"},
	806549: {talentModeled, "Savage Frenzy: 30% damage and attack speed for the owner (807286), 20% damage and 30% attack speed for the beast, for 18 sec (ability; the movement speed isn't played)"},
	706338: {talentModeled, "Elemental Berserker: 30% more Totemic Smash area and Pulverize damage (spell modifier; the server's script puts it on the Smash's area part)"},
	537218: {talentModeled, "Primal Weapons: with a two-hander, Primal Might (10% attack power, 3 Rage every 5 sec, 25% more Wildclaw); with a one-hander, Bestial Might (Talonfury, 10% melee haste for 8 sec or 2 auto attacks, from Physical crits). Bestial Might's 5% is a dummy effect the server doesn't apply (proc)"},
	301087: {talentModeled, "Pulverize: Totemic Smash crits on the primary target cast the area part again on up to 5 enemies (proc)"},
	706153: {talentModeled, "Pulverize: Totemic Smash's crit (spell modifier)"},
	707811: {talentModeled, "Pulverize rank 2: Totemic Smash's crit (spell modifier)"},
	500294: {talentModeled, "Torn to Shreds: a bleed of up to 2 stacks from Rylak's Bite and Totemic Smash hits (proc)"},
	560286: {talentModeled, "Lacerations: 30% more bleed damage taken for 15 sec from melee crits (proc)"},
	574323: {talentModeled, "Tremors: periodic damage can reset the Seismic cooldowns and make the next Seismic spell free (proc)"},
	800141: {talentModeled, "Rips and Tears: 2 Rage from each tick of periodic damage (proc; the pet's part isn't played)"},
	300690: {talentModeled, "Primal Rage: Totemic Smash gives back a charge of Rylak's Bite (proc)"},
	301280: {talentModeled, "Wild Rage: Rylak's Bite's cost (spell modifier)"},
	300688: {talentModeled, "Primal Resurgence: Seismic Crash's and Seismic Spike's Rage (spell modifier)"},
	524677: {talentModeled, "Wild At Heart: Wildclaw's global cooldown (spell modifier)"},
	504226: {talentModeled, "Sharpened Claws: 5% armor penetration a stack, up to 3, for 10 sec from crits (proc; the pet's part isn't played)"},
	500937: {talentModeled, "Totemic Echoes: Totemic Smash is cast again at its primary target 2 sec after it hits (proc)"},
	503717: {talentModeled, "Wild Carnage: Wildclaw's main hand strike jumps to 4 more enemies for 6 sec after a Seismic Spike, 15% less a jump (proc)"},
	300691: {talentModeled, "Rush of the Hunt: 15% more Wildclaw main hand and Rylak's Bite damage to a target Torn to Shreds bleeds"},
	300698: {talentModeled, "Earthshaker: Seismic Crash's ticks crit, at spell crit (spell modifiers)"},
	706176: {talentModeled, "Son of Ursoc: 50% more from both halves of Savage Frenzy and 60 sec off its cooldown (spell modifiers; the shapeshift isn't played)"},
	704096: {talentModeled, "Raptor Talons: Strength and expertise (Masterwork's effects)"},
	707812: {talentModeled, "Raptor Talons rank 2: Strength and expertise (Masterwork's effects)"},
	504197: {talentModeled, "Wild Rampage: attack power and hit (Masterwork's effects)"},
	504881: {talentModeled, "Wild Rampage rank 2: attack power and hit (Masterwork's effects)"},
	706633: {talentModeled, "Killer's Path: attack power and crit (Masterwork's effects; the party's isn't played)"},
	// The Spirit Beast and the Boons (beasttalents.go).
	92148:  {talentModeled, "Spirit Beast Master: the Spirit Beast, with its swings and Claw (passive; Seismic Spike's cast time and the health are played too)"},
	801234: {talentModeled, "Fury of the Wild: half of Boon of the Bear's attack power and haste on the beast"},
	500940: {talentModeled, "Primal Shred: the beast has up to 5 enemies bleed (ability)"},
	806552: {talentModeled, "Bring Me Their Bones: five of the beast's ability hits bring a strike that ignores armor (ability)"},
	707367: {talentModeled, "Spiritual Frenzy: after Primal Shred, each of the beast's swings strikes its enemy and up to 2 more for its damage before armor (proc)"},
	803347: {talentModeled, "Bestial Wrath: her crits give the beast Focus, and its crits give her mana and raise Physical damage taken (proc)"},
	802595: {talentModeled, "Rylak's Blessing: the beast's damage and crit after Rylak's Bite (proc)"},
	806559: {talentModeled, "Rexxar's Might: 4% crit, and her Physical crits have the beast's next hit leave a bleed (proc)"},
	800184: {talentModeled, "Legacy of Rexxar: Misha's Rage and Leokk's Fury for both (proc; Huffer's Speed is movement)"},
	704099: {talentModeled, "Totem Warrior: Wildclaw strikes again for 40% while Boon of the Bear is up (proc)"},
	706340: {talentModeled, "Empowered Boons: Totemic Smash empowers the Bear's, Hawk's or Lion's Boon (proc; the others do no damage)"},
	// Geomancy's tree (earthshaping.go, geomancy.go, geotalents.go).
	680442: {talentModeled, "Seismic Tremor: the hit, and ticks with 55% of spell power that step from 55% to 145% every 2 ticks, for Rage (ability)"},
	92149:  {talentModeled, "Earthshaping: spell haste, and more from Terrasurge, Stoneshard, Earthquake and Eruption, a stack; more stacks don't refresh it"},
	681494: {talentModeled, "Whispers of the Earth: Geode Barrage's and Stoneshard's cast time (spell modifier)"},
	681119: {talentModeled, "Terrasurge: Physical damage, 10% more for each Earthshaping, and half the target's armor for 10 sec (ability)"},
	680444: {talentModeled, "Cataclysm: the Seismic cooldowns reset, from Earthshaping generated below its most and from Stoneshard (proc)"},
	706159: {talentModeled, "Lithic Lance: in Geode Barrage's place for a cast, from Earthshaping generated below its most (proc)"},
	800185: {talentModeled, "Primal Shaman's Mask: a Geode from 10% of the direct damage she deals herself (proc)"},
	560154: {talentModeled, "Rockslide: Stoneshard again for nothing, half a second later, the second one too (proc)"},
	704402: {talentModeled, "One With The Earth: Stoneshard's and Geode Barrage's damage, and mana from each Stoneshard, Rockslide's too"},
	680451: {talentModeled, "Volcanic Blast rank 1: 20% of Physical and Nature crits again as Fire damage, ticks too (proc)"},
	681480: {talentModeled, "Volcanic Blast: 40% of Physical and Nature crits again as Fire damage, ticks too, to the target and those near (proc)"},
	680452: {talentModeled, "Dream: 10% more crit chance for the Seismic spells and Lithic Lance, from Earthshaping generated at 10 stacks or more (proc)"},
	805335: {talentModeled, "Golem Form: 20% haste for 20 sec (ability; its armor isn't played)"},
	560140: {talentModeled, "Nature's Will: 4 sec more Earthshaping from each Seismic spell (proc)"},
	805336: {talentModeled, "Therazane's Might: Terrasurge always crits a target with Seismic Tremor"},
	560167: {talentModeled, "Cave Dweller: armor penetration from Intellect (Masterwork's effects)"},
	560145: {talentModeled, "Cracking the Earth: one more enemy for Seismic Spike, from a Volcanic Blast on at least 5 (proc)"},
	680862: {talentModeled, "Stone Tosser: the spell power in Geode Barrage, Stoneshard and Seismic Crash (spell modifier)"},
	560182: {talentModeled, "Earth Pummeling: 3% crit, and 3% more on targets struck by the stones of Geode Barrage, Lithic Lance and Geodes"},
	561190: {talentModeled, "Everlasting Rage: Seismic Tremor's duration and tick rate (spell modifiers)"},
	560135: {talentModeled, "Trembling Rage: Seismic Tremor's Rage (spell modifier)"},
	680476: {talentModeled, "Molten Fervor: spell haste (Masterwork's effects)"},
	802793: {talentModeled, "Magma Fissure: Fire damage, and the next Geode Barrage, Terrasurge, Stoneshard or Earthquake instant (ability)"},
	300697: {talentModeled, "Crushing the Earth: spell power from half of the armor penetration rating, worked out every 2 sec"},
	707810: {talentModeled, "Tectonic Power: Earthquake's duration and damage (spell modifiers)"},
	574314: {talentModeled, "Cave Dweller rank 1: 15 more maximum Rage"},
	574361: {talentModeled, "Cave Dweller: 30 more maximum Rage"},
	680439: {talentModeled, "Blessing of Therazane: 5% more crit damage for each Earthshaping"},
	802335: {talentModeled, "Eruption: a Magma Geode every 0.2 sec, one more for each Earthshaping (ability; she casts on meanwhile)"},
	560510: {talentModeled, "Journey To The Core: a crag from Seismic Tremor's damage, ticks too, and more Earthquake damage on those it hits (proc)"},
	560169: {talentModeled, "Geomolding: a stronger and dearer Terrasurge, from Seismic Tremor's ticks (proc)"},
	560156: {talentModeled, "Therazane's Blessing: the ticks of Seismic Tremor, Seismic Crash and Earthquake crit, at spell crit"},
	706174: {talentModeled, "Magmatism: Eruption's cooldown, and Magma Geodes' damage above 75% health"},
	706160: {talentModeled, "Heavy Earth: Terrasurge takes the Earthshaping for 8 sec of more damage from Stoneshard and Geode Barrage, and refreshes Golem Form"},
	706208: {talentModeled, "Rupturer: Geomolding and Earthshaping from Seismic Spike and Seismic Crash, and Terrasurge's cooldown from Lithic Lance (proc)"},
	680453: {talentNoDamage, "Gaze of Therazane rank 1: range"},
	680458: {talentNoDamage, "Gaze of Therazane: range"},
	706162: {talentNoDamage, "Stoneskin rank 1: armor and damage taken"},
	707809: {talentNoDamage, "Stoneskin: armor and damage taken"},
	806143: {talentNoDamage, "Earth's Embrace: she can't act in it"},
	707173: {talentNoDamage, "Tectonic Resonance: Earthquake's slow"},
	560481: {talentNoDamage, "Cragforming: Earth's Embrace's duration"},
	561037: {talentNoDamage, "Embraced By Earth!: Earth's Embrace's disorient"},
	500615: {talentNoDamage, "Cave In: an interrupt, which gives its Earthshaping only if it stops a cast"},
	// Mountain King's tree (mountain.go, mountaintalents.go).
	803974: {talentModeled, "Quake: normalized main hand weapon damage and Nature damage to the enemies near, 2 charges that come back every 8 sec (ability; their slower swings aren't played)"},
	680395: {talentModeled, "Mountain Giant: Aftershock from 20% of auto attacks (proc)"},
	706161: {talentModeled, "Unyielding Form rank 1: parry, dodge and armor (Masterwork's effects; none does damage, as Stone Skin counts parry rating, not chance)"},
	707808: {talentModeled, "Unyielding Form: parry, dodge and armor (Masterwork's effects; none does damage, as Stone Skin counts parry rating, not chance)"},
	680413: {talentModeled, "Seismically Efficient: Seismic Crash's and Seismic Spike's Rage (spell modifiers)"},
	570157: {talentModeled, "Stone Soldier rank 1: the off hand's damage, and hit (Masterwork's effects)"},
	570225: {talentModeled, "Stone Soldier: the off hand's damage, and hit (Masterwork's effects)"},
	570183: {talentModeled, "King of the Mountain: haste and parry rating from Strength, and 30% of Stamina as attack power (Masterwork's effects)"},
	681130: {talentModeled, "Mountain Hammer: Physical damage (ability; its stun isn't played)"},
	300695: {talentModeled, "Blessed by the Earth: Earth's Rage from each enemy Primal Rush or Quake damages (proc)"},
	680964: {talentModeled, "Bash: main hand weapon damage from 30% of auto attacks (proc; its stun isn't played)"},
	680405: {talentModeled, "Everythings A Nail: Mountain Hammer's damage, and the Three Hammers' (spell modifier)"},
	681435: {talentModeled, "Hammer Time!: Mountain Hammer strikes up to 5 enemies (spell modifier)"},
	680410: {talentModeled, "Thane's Guidance: a second off Mountain Hammer and Primal Rush from each auto attack (proc)"},
	680415: {talentModeled, "Stonebound: 4% haste for each Earth's Rage and not 3% (spell modifier; Boon of the Turtle's isn't played)"},
	806583: {talentModeled, "Stone Skin: 0.65% more damage from Geode Barrage, Geode and the Seismic spells a point of parry rating (the rating as the fight starts; flat parry chance doesn't count)"},
	680409: {talentModeled, "Tilling the Earth rank 1: Bash's chance (spell modifier), and expertise (Masterwork's effects)"},
	681375: {talentModeled, "Tilling the Earth: Bash's chance (spell modifier), and expertise (Masterwork's effects)"},
	706622: {talentModeled, "Raging Earth: Nature damage every 2 sec for 6 from each Quake (proc)"},
	680421: {talentModeled, "Earthen Avatar: 15% damage and 20% melee haste for 20 sec (ability; the damage it takes off isn't played)"},
	706220: {talentModeled, "Terrasmash: a Geode from 60% of the off hand's damage (proc)"},
	680404: {talentModeled, "Mountain Thane rank 1: Stamina (Masterwork's effects), and one more Earth's Rage"},
	681479: {talentModeled, "Mountain Thane: Stamina (Masterwork's effects), and two more Earth's Rage"},
	560147: {talentModeled, "Earthbreaker: 10% melee haste (Masterwork's effects)"},
	300728: {talentModeled, "Primal Guardian: 10% melee haste for 15 sec after Earthen Avatar or Rock Barrier (proc; Bearskin's isn't played)"},
	680408: {talentModeled, "Earthenforged Barrier: 25% lower costs while Rock Barrier is up"},
	680406: {talentModeled, "Call of the Mountain: 5% more damage at 5 Earth's Rage (the parry does no damage)"},
	680419: {talentModeled, "Quakeformer: a charge of Quake from 25% of Wildclaws and Seismic casts (proc)"},
	560548: {talentModeled, "Resources of the Earth: 4% crit (Masterwork's effects), and Replenishment from crits (proc; the raid's isn't played)"},
	680412: {talentModeled, "Fury of the Earthmother: a charge and a second more of Rock Barrier from Geode Barrage and Geodes (proc)"},
	520466: {talentModeled, "Judgement of The Three Hammers: three hammers from 20% of direct damage for 15 sec (ability)"},
	680424: {talentModeled, "Legacy of the Bronzebeards: Earthen Avatar's damage and haste doubled (spell modifier)"},
	806185: {talentModeled, "Mountain Fury: Physical damage with Stamina in it to up to 12 enemies every 2 sec (ability; she fights on meanwhile)"},
	707616: {talentModeled, "Mountain Avatar: 5 sec of Earthen Avatar from 5% of Geode Barrage's and Geodes' damage (proc)"},
	520469: {talentModeled, "Shattering: 1% crit and 1% damage from each of the Three Hammers, ten times (proc)"},
	561193: {talentModeled, "Quaking Thane: Thane's Rage from Mountain Hammer, and from Quake on 5 enemies (proc)"},
	300693: {talentModeled, "Seismic Smash: Physical damage with attack power and Stamina in it, Thane's Rage and Aftershock (ability)"},
	560150: {talentModeled, "Earthmaker: the Seismic cooldowns (spell modifier), and Earthen Avatar's from Seismic and Quake damage (proc)"},
	560508: {talentModeled, "Earth Destroyer: Mountain Fury's cooldown and duration (spell modifiers)"},
	681363: {talentNoDamage, "Rock Solid: Rock Barrier's charges, which only hits taken use"},
	560505: {talentNoDamage, "Improved Ursoc's Bellow: attackers' damage"},
	560298: {talentNoDamage, "Earthmother's Protection: Hand of the Earthmother's cost (the sim doesn't cast it)"},
	681364: {talentNoDamage, "Spiritbound: Rage and sooner Seismic spells from avoided attacks; nothing attacks her in the sim"},
	805643: {talentNoDamage, "Mountain Mover: Wildclaw's damage and cost from avoided attacks; nothing attacks her in the sim"},
	500764: {talentNoDamage, "Throat Clamp: the pet's interrupt"},
	504874: {talentNoDamage, "Bloody Claws: the pet's healing debuff"},
	537212: {talentNoDamage, "Spinebreaker: Seismic Grasp's root"},
	573365: {talentNoDamage, "Spirit Beast Communion: pet utility"},

	// Played when a setting turns them on: Effective healing, 0% by default (healing.go).
	300733: {talentSetting, "Battleweaver: 2% melee haste and damage a stack, up to 3, from effective healing (Effective healing setting)"},
	300731: {talentSetting, "Infusion of Neptulon: 15% attack power a stack, up to 3, for 3 melee hits, from Seismic Wave's critical heals (Effective healing setting)"},
	504214: {talentSetting, "Vitality Surge: 5% haste for 20 sec, a 25% chance from effective healing (Effective healing setting; the party's isn't played)"},
	503718: {talentSetting, "Infused With Power: 5% crit for 10 sec, a 20% chance from Hammer of Life's effective healing (Effective healing setting; the party's isn't played)"},
}

// talentStatusOf is how the sim plays a talent the character has, for the site's Talents tab:
// talentCoverages's entry for the spell of its rank, or for any of its ranks.
func talentStatusOf(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	cov, ok := talentCoverages[spell]
	for _, r := range t.Ranks {
		if ok {
			break
		}
		cov, ok = talentCoverages[r.Spell]
	}
	if !ok {
		return proto.CoacTalentStatus_CoacTalentUnknown, ""
	}
	switch cov.status {
	case talentModeled:
		return proto.CoacTalentStatus_CoacTalentModeled, cov.note
	case talentNoDamage:
		return proto.CoacTalentStatus_CoacTalentNoDamage, cov.note
	case talentSetting:
		return proto.CoacTalentStatus_CoacTalentSetting, cov.note
	default:
		return proto.CoacTalentStatus_CoacTalentNotYet, cov.note
	}
}

// CoacTalentTrees are the character's trees, with how the sim plays each talent she has.
func (p *Primalist) CoacTalentTrees() []*proto.CoacTalentTree {
	return p.Coac.TalentTrees(talentStatusOf)
}

// CoacLoadout is what her link switches on, with how the sim plays each talent's conditional and debuff.
func (p *Primalist) CoacLoadout() []*proto.CoacLoadoutEntry {
	return p.Coac.Loadout(talentStatusOf, p.Unmodeled)
}
