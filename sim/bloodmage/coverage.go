package bloodmage

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank, where the data alone doesn't say. A build's Talents tab
// shows these.

const (
	noAttacks = "Nothing attacks the character."
	noHealing = "The sim measures no healing."
)

// classTreeCoverage is the class tree's, which every Bloodmage spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	nightTalent:  generic.Modeled("The raid is in a dungeon."),
	bloodRush:    generic.Modeled("The haste, from any tick, once every 5 sec."),
	mortalWounds: generic.Modeled("The bleed, from direct crits of spells and abilities."),
	crimsonCurse: generic.Modeled("The damage of the character's bleeds."),
	everhungry:   generic.Modeled("The haste, from any direct crit."),
	nightmare:    generic.Modeled("The damage. The sim doesn't count health, so the character always has enough."),
	shadowHowl:   generic.Modeled("For what Eternal's talents make of a Howl."),
	wickedHowl:   generic.Modeled("For what Eternal's talents make of a Howl."),

	801074: generic.NoDamage("Raid bosses can't be feared, and any damage ends it."),
	801952: generic.NoDamage("Heals."),
	801955: generic.NoDamage("Dodges."),
	806310: generic.NoDamage("Keeps the character from being hurt, and from casting."),
	681304: generic.NoDamage("Raid bosses can't be stunned, and the burst needs the stun."),
	560074: generic.NoDamage("Resists curses."),
	504098: generic.NoDamage("Heals."),
	805035: generic.NoDamage("Raid bosses can't be slowed."),
	504263: generic.NoDamage("Absorbs damage."),
	801961: generic.NoDamage("Cleanses the character."),
	504088: generic.NoDamage("It comes as Liquify ends, which has the character do nothing for six seconds."),
	706258: generic.NoDamage("Cleanses the character."),
	804858: generic.NotYet("5% damage for standing in a pool five yards wide under the boss. Whether a player can stay in it isn't known."),
	705734: generic.NoDamage("Health."),
	504627: generic.NoDamage("The Rage comes from damage an ally takes."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecSanguine:    sanguineCoverage,
	SpecAccursed:    accursedCoverage,
	SpecEternal:     eternalCoverage,
	SpecFleshweaver: fleshweaverCoverage,
}

var sanguineCoverage = map[int]generic.TalentCoverage{
	transTalent:   generic.Modeled("A fifth of each direct spell's damage again."),
	fang:          generic.Modeled("The damage for each Thirst, which it uses up."),
	thirstTalent:  generic.Modeled("The Rage, the damage, the cast times and Insatiable."),
	constructor:   generic.Modeled("For each Thirst the character has."),
	nightFeast:    generic.Modeled("For the Rage the character had before the cast."),
	princeCommand: generic.Modeled("While Taldaram's Torment is on the target."),
	swarm:         generic.Modeled("The refresh."),
	soresTalent:   generic.Modeled("From any tick of the character's."),
	malediction:   generic.Modeled("The damage over time, and the next five direct spells."),
	anguish:       generic.Modeled("A share of everything the character itself deals to the target."),
	agony:         generic.Modeled("After the explosion."),
	twisted:       generic.Modeled("The character's Shadow damage."),
	cursedGround:  generic.Modeled("With five enemies at least."),
	parasites:     generic.Modeled("The Rage and the crit chance."),
	reckless:      generic.Modeled("For each Thirst."),
	craving:       generic.Modeled("The Rage."),
	vampyrLord:    generic.Modeled("The amalgams' damage."),
	bloodLord1:    generic.Modeled("The chance that Bloodsores stay."),
	cardiac:       generic.Modeled("Half of the damage again, over 2 sec."),
	crimsonTerror: generic.Modeled("The spell power, for as long as Transgression."),
	thirstFor:     generic.Modeled("The haste, or the damage of crits."),
	council:       generic.Modeled("The Rage, the stacks and Malediction's cooldown."),
	rite:          generic.Modeled("The haste."),
	torture:       generic.Modeled("The longer Transgression."),

	806099: generic.NoDamage("Interrupts."),
	806421: generic.NoDamage(noAttacks),
}

var accursedCoverage = map[int]generic.TalentCoverage{
	accursedTalent: generic.Modeled("The form, with its attack power. Its cooldown starts as it ends."),
	reave:          generic.Modeled("From behind, and for a bleeding or dying target."),
	fangOver:       generic.Modeled("The reset of Reave."),
	veinburst:      generic.Modeled("The damage and the Rage."),
	aortic:         generic.Modeled("The strikes, and the longer form."),
	clotting:       generic.Modeled("As Aortic Assault ends."),
	terrorizer:     generic.Modeled("Under 35% health."),
	scripture:      generic.Modeled("The haste."),
	darkHunt:       generic.Modeled("While the target bleeds for the character."),
	goreTome:       generic.Modeled("For 5 sec after Accursed Form starts."),
	cruelIntent:    generic.Modeled("The three swings."),
	shardTalent:    generic.Modeled("From direct Shadow damage and Shadow ticks, two on a tick that crits, and Veinburst launches them."),
	corrupted:      generic.Modeled("On a Humanoid or a Beast."),
	cursedBlood:    generic.Modeled("On every enemy near."),
	surge:          generic.Modeled("The damage and the haste, then Bloodchaser."),
	killerInstinct: generic.Modeled("For the Rage left after the cast."),
	crimsonFeast:   generic.Modeled("In Accursed Form."),
	darkFrenzy:     generic.Modeled("The haste, and the shorter global cooldown in a Cursed Form."),
	relentless:     generic.Modeled("Aortic Assault's cooldown and pace, and the longer Torment."),
	everlasting:    generic.Modeled("For each Blood Shard that hits."),
	battleweaver:   generic.Modeled("The shards that Cursed Form abilities bring, and the one that Bloodbolt launches."),
	inhumane:       generic.Modeled("A Blood Shard for each strike."),
	nightHunter:    generic.Modeled("Veinburst's cooldown, and half of Bloodbolt's Rage."),
	bloodScent:     generic.Modeled("The damage in Accursed Form, under 35% health."),
	ultra:          generic.Modeled("Each crit adds to it and takes a second off."),
	hunted:         generic.Modeled("The Bloodgale, cast as the form ends."),
	hemoburst:      generic.Modeled("The damage, the sure crit on a bleeding target and the longer form."),
	embrace:        generic.Modeled("Hematoma every second, and Crimson Maw."),

	rageful1:     generic.Modeled("The spell power from attack power, and Reave's damage."),
	barelyHuman1: generic.Modeled("The armor penetration, and the damage of spells that cost health."),
	darkPact:     generic.Modeled("The Rage every 5 sec. The character still holds no more than 100."),

	92113:  generic.NoDamage("Movement."),
	500445: generic.Modeled("The crit and hit rating."),
	707622: generic.NoDamage("Heals."),
	560535: generic.Modeled("The crit chance."),
	807345: generic.Modeled("The cost."),
	681190: generic.NoDamage("Damage taken."),
	706247: generic.NotYet("Rage and Animated Blood for walking over the orbs. How many a player reaches isn't known."),
}

var eternalCoverage = map[int]generic.TalentCoverage{
	rotclaw:        generic.Modeled("The strike, the bleed and the Rage, with its two charges."),
	eternalTalent:  generic.Modeled("On all along: the damage it takes off, and the Stamina."),
	enduring:       generic.Modeled("The character stays above 35% health."),
	resolve:        generic.Modeled("The attack speed."),
	packleader:     generic.Modeled("The amalgams' damage."),
	monstrous:      generic.Modeled("Six Bloodfang Bites, each with its bats."),
	howl:           generic.Modeled("The damage."),
	petrified:      generic.Modeled("From the damage the character deals."),
	grimOmen:       generic.Modeled("From crits and Howls."),
	screech:        generic.Modeled("Once a second."),
	appetite:       generic.Modeled("On a Humanoid or a Beast."),
	704661:         generic.Modeled("The attack power."),
	enragingWounds: generic.Modeled("The damage, from melee crits."),
	infection:      generic.Modeled("The crit chance, while the target bleeds for the character."),
	enragingHowls:  generic.Modeled("The damage."),
	shadowStrength: generic.Modeled("The damage of the Howls, and their shorter cooldowns."),
	ironClaws:      generic.Modeled("The stacks, and the armor."),
	moonStrength:   generic.Modeled("The faster ticks, and the dodge rating."),

	704626:    generic.NoDamage(noAttacks),
	bloodHowl: generic.Modeled("For what the talents make of a Howl."),
	704625:    generic.NoDamage("For Blood Pact."),
	570746:    generic.NoDamage(noAttacks),
	707623:    generic.NoDamage("Heals."),
	704662:    generic.NoDamage("Damage taken."),
	575335:    generic.NoDamage("For a target with a disease, which another class would have to bring."),
	706683:    generic.NoDamage("Bite Wound's healing sets it off."),
	bloodMark: generic.Modeled("The Physical damage the target takes. The character stays within five yards."),
	705731:    generic.NoDamage("Attacks on the character."),
	560001:    generic.Modeled("The raid's attack power. Nothing attacks the character for the rest."),
	801959:    generic.NoDamage(noAttacks),
	572800:    generic.Modeled("The Rage. The cooldowns are of spells that deal no damage, but for Animated Blood's."),
}

var fleshweaverCoverage = map[int]generic.TalentCoverage{
	essenceTalent: generic.Modeled("On all along. Each tick of the bleed deals a share of Bloodmoon Blast."),
	pooledTalent:  generic.Modeled("Bloodbolt, Crimson Tide, Heartbreak and Animated Blood take it all."),
	kiss:          generic.Modeled("The bleed, and a quarter of the character's single-target Shadow ticks again."),
	infuse:        generic.Modeled("A tenth of what the character deals. The raid's damage would count too."),
	tide:          generic.Modeled("The bleed."),
	blackHeart:    generic.Modeled("The Rage."),
	acquired:      generic.Modeled("The two stacks."),
	sovereignty:   generic.Modeled("The cost, and the enemies struck."),
	lingering:     generic.Modeled("From any tick."),
	spice:         generic.Modeled("From any tick."),
	gorge:         generic.Modeled("The stacks."),
	heartbreak:    generic.Modeled("The damage, and its attack and spell power for the character itself. Not yet Visceral Power, the extra it gives the caster."),
	adrenaline:    generic.Modeled("The crit chance."),

	680732:        generic.NoDamage("Heals."),
	803681:        generic.NoDamage("Cleanses an ally."),
	806428:        generic.NoDamage("Heals."),
	806274:        generic.NoDamage("Absorbs damage."),
	681077:        generic.NoDamage("Heals."),
	681026:        generic.NoDamage("Heals."),
	681427:        generic.NoDamage("Heals."),
	806424:        generic.NoDamage("Heals."),
	704633:        generic.Modeled("The crit rating."),
	680828:        generic.NoDamage("It needs allies to heal."),
	524907:        generic.NoDamage("Heals."),
	800781:        generic.NoDamage("Heals."),
	680733:        generic.NoDamage("Damage taken."),
	cursedWeapons: generic.Modeled("The haste, for the character itself."),
	redThirst:     generic.Modeled("The haste, for the character itself. A rotation has to cast it."),
}
