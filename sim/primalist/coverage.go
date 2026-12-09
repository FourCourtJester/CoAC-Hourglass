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
	803973: {talentModeled, "Hammer of Life: damage to nearby enemies (proc)"},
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
	806536: {talentModeled, "Primordial Earth: Lesser Spirit Charge on melee crits (proc; its heal isn't played)"},
	800144: {talentModeled, "Spirit Charge: Nature damage to up to 5 enemies near the ally (ability; the ally is taken to be in melee, its heal counts as a heal for the Effective healing setting)"},
	504220: {talentModeled, "Spiritual Warrior: 25% crit on Spirit Charge and Lesser Spirit Charge (spell modifier)"},
	802888: {talentModeled, "Eternally Chosen: 2 Lesser Spirit Charges from each Spirit Charge or Primal Rush, once per 1.5 sec (proc; their heals aren't played)"},
	560305: {talentModeled, "Verdant Chase: every 2.5 sec, 5% of what's left of Spirit Charge's and Primal Rush's cooldowns (periodic)"},
	574326: {talentModeled, "Tears of the Earthmother: Seismic Spike jumps to 4 more targets (spell modifier)"},
	807558: {talentModeled, "Douse: Frost damage and Doused from Seismic hits (proc)"},
	807467: {talentModeled, "Neptulon's Wrath: Froststorm damage on direct hits for 15 sec (ability; the raid's buff isn't played)"},
	300744: {talentModeled, "Running on Instinct: 5% Wildclaw and Seismic damage for 20 sec from each Primal Rush (one stack, as the 12/5 log; its heal isn't played)"},
	503721: {talentModeled, "Grove Guardian: one Nature tick as the grove ends, as the 12/5 log (ability; its heal and root aren't played)"},
	504222: {talentModeled, "Ancient of War: 20% crit and 30% more Hammer of Life for 20 sec (ability)"},
	802782: {talentModeled, "Protective Roar: 20 Rage (ability; the party's health isn't played)"},

	500696: {talentModeled, "Primal Rush: Rage and Nature damage to up to 5 enemies (ability; the rush itself isn't played)"},
	706204: {talentModeled, "Bountiful Boons: 10% or 20% more from each Boon and Instinct she has on (Masterwork's buff boosts)"},
	800181: {talentModeled, "Primal Convergence: the Boons she has up count twice for 30 sec (ability)"},
	504198: {talentModeled, "Protector of the Grove: direct hits cut Boulder Dash's, Primal Convergence's and Bearskin's cooldowns (proc)"},
	500692: {talentModeled, "Boulder Dash: 21 Physical pulses over 10 sec, no casts or swings meanwhile (ability; its movement isn't played)"},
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
	806549: {talentModeled, "Savage Frenzy: 20% damage and 30% attack speed for 18 sec (ability; the movement speed isn't played)"},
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
	706176: {talentModeled, "Son of Ursoc: 50% more from Savage Frenzy and 60 sec off its cooldown (spell modifiers; the shapeshift isn't played)"},
	704096: {talentModeled, "Raptor Talons: Strength and expertise (Masterwork's effects)"},
	707812: {talentModeled, "Raptor Talons rank 2: Strength and expertise (Masterwork's effects)"},
	504197: {talentModeled, "Wild Rampage: attack power and hit (Masterwork's effects)"},
	504881: {talentModeled, "Wild Rampage rank 2: attack power and hit (Masterwork's effects)"},
	706633: {talentModeled, "Killer's Path: attack power and crit (Masterwork's effects; the party's isn't played)"},
	// The pet and the Boons aren't played yet.
	92148:  {talentNotYet, "Spirit Beast Master: the pet (Seismic Spike's cast time and the health are played)"},
	801234: {talentNotYet, "Fury of the Wild: Boons on the pet"},
	500940: {talentNotYet, "Primal Shred: the pet's bleed"},
	806552: {talentNotYet, "Bring Me Their Bones: the pet's mark"},
	707367: {talentNotYet, "Spiritual Frenzy: the pet's cleave"},
	803347: {talentNotYet, "Bestial Wrath: the pet's crits and Focus"},
	802595: {talentNotYet, "Rylak's Blessing: the pet's damage and crit"},
	806559: {talentNotYet, "Rexxar's Might: the pet's bleed (the 4% crit is Masterwork's effects)"},
	800184: {talentNotYet, "Legacy of Rexxar: Misha's Rage, Leokk's Fury and Huffer's Speed from crits"},
	704099: {talentNotYet, "Totem Warrior: Wildclaw's extra strike while Boon of the Bear is up"},
	706340: {talentNotYet, "Empowered Boons: Totemic Smash's Empowered Boon"},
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
