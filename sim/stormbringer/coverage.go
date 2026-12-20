package stormbringer

import "github.com/wowsims/wotlk/sim/coac/generic"

// talentCoverages is how Maelstrom plays each talent of its spec tree, by the spell of its first
// rank, and the class-tree talents its own code plays. The class tree's others are the spec map's.
var talentCoverages = map[int]generic.TalentCoverage{
	// The spec's spells.
	560020: generic.Modeled("Shock casts as Brine and Call Lightning as Torrential Wrath."),
	567555: generic.Modeled("Stormflow channels as a dot; casting anything but Shock, Brine or (with Storm Synergy) Electrocute ends it, as on the server."),
	92098:  generic.Modeled("Brine and Shock grant Conductive; Torrential Wrath casts Conduction, which leaves the stacks, as the server does."),
	806407: generic.Modeled("Drown's blast at the end, with its target's Drowning stacks."),
	806400: generic.Modeled("Deluge, more for each stack of Conductive."),
	532751: generic.Modeled("Stormfury's strikes while it's up."),
	801859: generic.Modeled("Stormcloud's damage taken on its target while it's up."),
	806307: generic.Modeled("Eye of the Storm's zaps each tick and blast on the last."),
	804826: generic.Modeled("Charge speeds the next spell with a cast time."),

	// Changes to them.
	560023: generic.Modeled("Stormflow can crit."),
	578299: generic.Modeled("Brine and Shock deal more while channeling Stormflow."),
	578300: generic.Modeled("Electrocute doesn't end Stormflow, and grants Conductive while channeling it."),
	572310: generic.Modeled("Torrential Wrath crits cast Conduction."),
	300619: generic.Modeled("Electrocute deals more for each stack of Conductive."),
	706661: generic.Modeled("Deluge deals more for each stack of Conductive."),
	806397: generic.Modeled("Drowning stacks are worth 20% more."),
	705666: generic.Modeled("Drown's blast crit chance, from the spell modifier."),
	807657: generic.Modeled("Drown's shorter cooldown, from the spell modifier."),
	801855: generic.Modeled("More crit while Drown is on the target (the sim fights one target)."),
	806409: generic.Modeled("Torrential Wrath and Deluge grant Kinetic Energy, crit per stack, without refreshing it."),
	705663: generic.Modeled("Electrocute's crit chance below 20% health."),
	807196: generic.Modeled("From the spell modifiers."),
	705727: generic.Modeled("From the spell modifiers."),
	706660: generic.Modeled("From the spell modifiers."),
	300611: generic.Modeled("From the spell modifiers."),
	806414: generic.Modeled("From the spell modifiers."),
	705725: generic.Modeled("Counted by the character sheet."),
	300616: generic.Modeled("More damage from crits."),
	300961: generic.Modeled("A stat aura."),

	// Answers to hits and crits (maelstromprocs.go).
	806374: generic.Modeled("Conduit: Frost hits may have the target take more from Electrocute, in stacks."),
	705723: generic.Modeled("Unstable: direct crits have Stormflow tick a fifth faster for 3 sec."),
	524954: generic.Modeled("Static Electricity: a Torrential Wrath crit spawns an Electrified Water Elemental. It does nothing but have Drown ready 2 sec sooner when it goes."),
	573436: generic.Modeled("Electrified Waters: a direct crit on a Drowned enemy spawns one, which has Drown ready 2 sec sooner when it goes."),
	707542: generic.Modeled("Binder of Storms: Conduction may summon a Thunder Orb, at most once a second and three standing: its Static, its Orb Shocks and what they add to Stormflow."),
	706434: generic.Modeled("Spheres of Power: a cast's direct damage, not a triggered spell's or Stormflow's, may send a Power Sphere, one at a time."),

	// Nothing the sim measures.
	561228: generic.NoDamage("Healing."),
	504846: generic.NoDamage("An interrupt."),
	800098: generic.NoDamage("A defensive shield."),
	806411: generic.NoDamage("Extra targets; the sim fights one."),
}
