package stormbringer

import "github.com/wowsims/wotlk/sim/coac/generic"

// How Lightning and Wind play each talent, by the spell of one of its ranks, where the data alone doesn't say. A build's
// Talents tab shows these. Maelstrom's are in coverage.go.

const (
	noAttacks = "Nothing attacks the character."
	moves     = "Movement."
	guards    = "Guards an ally."
	draws     = "Pulls enemies together."
)

// classTreeCoverage is the class tree's, which the specs share. Maelstrom has a few of its own (maelstromStatuses).
var classTreeCoverage = map[int]generic.TalentCoverage{
	charge:             generic.Modeled("The Static, and the haste of the next spell with a cast time."),
	bodyOfLightning:    generic.Modeled("On the character itself: the mana, and a hit with all the damage it deals."),
	705693:             generic.Modeled("The cooldown."),
	300596:             generic.Modeled("The mana."),
	conjurationMastery: generic.Modeled("Wind's Updraft gives it back too."),
	eyeOfTheStorm:      generic.Modeled("The four hits and the last, big one."),
	707652:             generic.Modeled("The mana."),
	eyeOfTheTornado:    generic.Modeled("From the crits of what the character casts itself."),
	stormChaser:        generic.Modeled("The server doesn't use it up, so it stays for its 10 sec."),
	ascendance:         generic.Modeled("The damage, and Static at most once a second."),
	800699:             generic.Modeled("The damage, which the server has for every school of magic."),
	waterfall:          generic.Modeled("Every cooldown of the class's spells, but not charges."),
	thunderKing:        generic.Modeled("On the server Raging Storm stays after it ends, so the sim keeps it too. Two more enemies, not three: the server counts the target among them."),
	705660:             generic.Modeled("The Aegis switched on in the planner."),
	570722:             generic.Modeled("Discharge and Ride the Lightning."),

	801838: generic.NoDamage("It only knocks enemies away."),
	707053: generic.NoDamage(moves),
	705661: generic.NoDamage(guards),
	705672: generic.NoDamage(guards),
	804833: generic.NoDamage(noAttacks),
	804040: generic.NoDamage(noAttacks),
	806100: generic.NoDamage("A barrier."),
	301219: generic.NoDamage("It only slows enemies."),
	807233: generic.NoDamage("Only for Storm Alert and Maelstrom's Torrential Wrath."),
	707619: generic.NoDamage("A raid boss has nothing to dispel."),
	705668: generic.NoDamage("A raid boss has nothing to dispel."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecLightning: {
		armOfThorim:      generic.Modeled("Longer to cast and stronger for the Static there is as it begins."),
		electrocutioner:  generic.Modeled("Each Static raises its chance by a twentieth: 30% with a hundred."),
		superconductor:   generic.Modeled("For the Static there is as it lands."),
		forkedLightning:  generic.Modeled("Every enemy it strikes."),
		volt:             generic.Modeled("The ticks, and their Static."),
		thunderous:       generic.Modeled("The damage of every crit but a Physical one."),
		thorimsGift:      generic.Modeled("Three ticks, which nothing raises and don't crit."),
		707055:           generic.Modeled("On a target with Volt."),
		570057:           generic.Modeled("With Electrocutioner."),
		lightningCage:    generic.Modeled("The Static, once for each cast."),
		strikesTwice:     generic.Modeled("The second strike."),
		lightningRod:     generic.Modeled("To one enemy near. Each Static raises its chance by a twentieth."),
		thundershocker:   generic.Modeled("For 4 sec after Eye of the Storm. A raid boss can't be rooted, but by the server's code it still takes the damage."),
		criticalCircuit:  generic.Modeled("Once for each cast of a spell that uses Static up, Discharge too."),
		sparks:           generic.Modeled("The crit chance, and 10% more Nature damage, which its text doesn't name."),
		titanstorm:       generic.Modeled("Both cooldowns."),
		darkSkies:        generic.Modeled("The crit chance."),
		fluxArc:          generic.Modeled("The target and the other marked enemies."),
		electricCharge:   generic.Modeled("The character stands still, and starts the fight with none."),
		301260:           generic.Modeled("The duration."),
		lordOfLightning:  generic.Modeled("With Storm Ascendance."),
		rideTheLightning: generic.Modeled("Through the target."),
		thunderWave:      generic.Modeled("The hit, and Volt's time."),

		707204: generic.NoDamage(noAttacks),
		570191: generic.NoDamage("Raid bosses can't be stunned."),
	},
	SpecWind: {
		tempestCalling:   generic.Modeled("Updraft, and Aeroblast with its second hit."),
		airElemental:     generic.Modeled("Windpelt, over and over. None of the character's stats reach it on the server."),
		705721:           generic.Modeled("Windpelt's damage, and the character's Nature damage."),
		stormBond:        generic.Modeled("Every hit and tick of the Air Elemental's."),
		invigoration:     generic.Modeled("From Aeroblast too."),
		707548:           generic.Modeled("The cast time."),
		gale:             generic.Modeled("Its charges and Static."),
		kissOfTheClouds:  generic.Modeled("Only for Gift of Air."),
		evergale:         generic.Modeled("A charge of Gale for each Aeroblast."),
		masterAirbender:  generic.Modeled("Kiss of the Clouds, Skyfall and Body of Lightning."),
		unshackle:        generic.Modeled("The Air Elemental's damage and haste."),
		giftOfAir:        generic.Modeled("What Kiss of the Clouds gives the Air Elemental."),
		cyclonesRecharge: generic.Modeled("Kiss of the Clouds' cooldown."),
		aeromancy:        generic.Modeled("The Air Elemental's own Updraft is of the first rank, with no spell power."),
		wrathOfAlAkir:    generic.Modeled("Every spell that uses Static up, Discharge and Unshackle too."),
		705702:           generic.Modeled("Unshackle's damage and haste."),
		705686:           generic.Modeled("Body of Lightning's damage."),
		comfortingWinds:  generic.Modeled("Both ways."),
		hurricanes:       generic.Modeled("The character's damage."),
		skyfall:          generic.Modeled("At the Air Elemental's next hit."),
		nimbus:           generic.Modeled("Unshackle's cooldown."),
		auratScripts:     generic.Modeled("Invigoration, and a Gale three times as strong."),

		301318:          generic.NoDamage("A shield."),
		707719:          generic.NoDamage(moves),
		705709:          generic.NoDamage(moves),
		804038:          generic.NoDamage("Neither Cloudburst nor Windsurf deals damage."),
		pullingWindsurf: generic.NoDamage("The character never moves, and nothing attacks it."),
		520087:          generic.NoDamage("The Air Elemental is there from the start."),
		504401:          generic.NoDamage(moves),
		704222:          generic.NoDamage(draws),
	},
}
