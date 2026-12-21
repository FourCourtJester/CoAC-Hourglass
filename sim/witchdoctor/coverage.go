package witchdoctor

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank, where the data alone doesn't say. A build's Talents tab
// shows these.

// classTreeCoverage is the class tree's, which every Witch Doctor spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	mirage:      generic.Modeled("The five Spirits, which is all a raid boss leaves of it."),
	mimic:       generic.Modeled("The wards' casts, with the character's spell power and attack power."),
	spirituals:  generic.Modeled("The mana."),
	mojoMadness: generic.Modeled("The next spell for nothing."),
	wizened1:    generic.Modeled("The mana, and what spells cost."),
	warden:      generic.Modeled("From Spirit Idol."),
	veil:        generic.Modeled("The damage, and its blows every 1.5 sec."),
	705907:      generic.Modeled("For Veil of Darkness' blows."),

	500957: generic.NoDamage("Heals."),
	602220: generic.NoDamage("Threat."),
	504840: generic.NoDamage("Dispels."),
	500952: generic.NoDamage("Raid bosses can't be transformed."),
	504465: generic.NoDamage("Damage taken."),
	804226: generic.NoDamage("Movement."),
	500947: generic.NoDamage("Movement."),
	806283: generic.NoDamage("For a Jinx that's dispelled: nothing dispels it."),
	802756: generic.NoDamage("Heals."),
	706542: generic.NoDamage("Damage taken."),
	705906: generic.NoDamage("Dispels."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecVoodoo:        voodooCoverage,
	SpecShadowhunting: hunterCoverage,
	SpecBrewing:       brewingCoverage,
}

var voodooCoverage = map[int]generic.TalentCoverage{
	puppets:       generic.Modeled("Blows that start at once, each with a Spirit."),
	threadsTalent: generic.Modeled("The damage stored, and dealt as they end."),
	loaSpirits1:   generic.Modeled("From any damage, and the Spirit for each."),
	juju:          generic.Modeled("Its damage."),
	ritual1:       generic.Modeled("On a target with Hex of Malice."),
	grasp:         generic.Modeled("A Spirit every 2 sec."),
	overflow:      generic.Modeled("From the puppets' damage and their threads'."),
	overflowing:   generic.Modeled("The shares of spell power."),
	growing:       generic.Modeled("From each tick of Hex of Malice."),
	hexplosion:    generic.Modeled("From any crit."),
	strings:       generic.Modeled("Three times, for a tenth of Bad Juju each."),
	malignant:     generic.Modeled("On one more enemy."),
	voodooMind:    generic.Modeled("For the Spirits there as the puppets are summoned."),
	hollow:        generic.Modeled("From Shadowflare's hits and Hexfire's."),
	voodooSpirits: generic.Modeled("The Threads' damage at once, and the Spirit."),
	unleashed:     generic.Modeled("The wards' Bad Juju, and Shadow Puppets' cooldown."),
	golem:         generic.Modeled("For Malicious Golems' haste."),
	voice:         generic.Modeled("From each tick of damage over time, and each puppet's blow."),
	darkEffigy:    generic.Modeled("The two more enemies, and Shadowflare on a target with Threads."),
	marionette:    generic.Modeled("The haste, the form after 8 sec, and the clones' blasts."),
	adept:         generic.Modeled("Hexfire Wrath in Malefic Wrath's place, with its curse and its Serpent Ward."),
	price:         generic.Modeled("The Spirit."),
	otherSide:     generic.Modeled("From each puppet's blow."),
	golems:        generic.Modeled("The haste, and War Golem's cooldown."),
	803678:        generic.NoDamage("Silences."),
}

var hunterCoverage = map[int]generic.TalentCoverage{
	arrowTalent:  generic.Modeled("On Malefic Wrath's button."),
	reclamation:  generic.Modeled("The shot and the Spirit."),
	shadowhunter: generic.Modeled("The character shoots, and Mimic Wards shoot with it. The server gives none of the mana."),
	705936:       generic.Modeled("The Agility and the damage."),
	glaive:       generic.Modeled("On every enemy in its way."),
	eclipse:      generic.Modeled("A blow for each Spirit, which it doesn't take, and the blast on the target and four others near."),
	echo:         generic.Modeled("For the Spirits there before the shot."),
	soulFeeder:   generic.Modeled("For the Spirits there as each lands."),
	mojoHigh:     generic.Modeled("One more ward, for longer."),
	devotee:      generic.Modeled("The mana."),
	voljin:       generic.Modeled("A fifth of what's left, every second."),
	sseratus:     generic.Modeled("The wards' attacks."),
	umbralTalent: generic.Modeled("From ranged attacks: its leech, and Hex of Malice for its whole time again."),
	godslayer:    generic.Modeled("After 5 sec, on each enemy the glaive struck."),
	trueSpirit:   generic.Modeled("From each Spirit and each ward."),
	residual:     generic.Modeled("The magic damage. What it does for Spirit Glaive isn't played."),
	fire1:        generic.Modeled("From the wards' attacks."),
	hunting:      generic.Modeled("For the Spirits there before the arrow."),
	incantation:  generic.Modeled("From three enemies struck."),
	traditional:  generic.Modeled("The haste, for the character itself, and the Spirits."),
	mass:         generic.Modeled("From Hex of Malice's hit and its ticks, every 3 sec at most."),
	dambala:      generic.Modeled("For the next Shadowflare."),
	kimbul:       generic.Modeled("The damage and the crit chance, while any enemy has it."),
	berserking:   generic.Modeled("From any damage over time."),
	handler:      generic.Modeled("Two more wards."),
	viperTalent:  generic.Modeled("On Call of Sseratus' button, with its Hexfire Blasts."),
	guile:        generic.Modeled("Four times, for 15% of the arrow each."),
	volleyTalent: generic.Modeled("In Reclamation's place."),
	priceToPay:   generic.Modeled("Spirit Glaive at once, for a sure crit."),
	frenzied:     generic.Modeled("The crit rating and the crit damage, and a Spirit every second."),
	gift:         generic.Modeled("While a Mimic Ward is there, and on the wards' Spirit Volleys too."),
	807040:       generic.Modeled("In the fight when a rotation casts it, or from before it with \"Start in stealth\"."),
	705942:       generic.Modeled("A stack every half second of Shadowstalker or Mirage, all ten with \"Start in stealth\"."),
	706557:       generic.NoDamage("Healing the target takes."),
	807743:       generic.NoDamage("Silences."),
	681007:       generic.NoDamage("Raid bosses can't be copied."),
}

var brewingCoverage = map[int]generic.TalentCoverage{
	801660: generic.NoDamage("Heals."), 92085: generic.NoDamage("Heals."), 561069: generic.NoDamage("Heals."),
	801663: generic.NoDamage("Damage taken."), 707212: generic.NoDamage("Heals."), 801664: generic.NoDamage("Heals."),
	705848: generic.NoDamage("Heals."), 578295: generic.NoDamage("From Spirit in a Bottle, which heals."),
	500950: generic.NoDamage("Heals."), 705850: generic.NoDamage("Heals."), 705851: generic.NoDamage("Heals."),
	500472: generic.NoDamage("Heals."), 802219: generic.NoDamage("Heals."), 707617: generic.NoDamage("Heals."),
	560544: generic.NoDamage("Heals."), 705870: generic.NoDamage("Damage taken."), 804684: generic.NoDamage("Heals."),
	801690: generic.NoDamage("Heals."), 500962: generic.NoDamage("Absorbs damage."), 706369: generic.NoDamage("Heals."),
	802487: generic.NoDamage("Heals."), 705864: generic.NoDamage("Heals."), 500053: generic.NoDamage("Heals."),
	503750: generic.NoDamage("Rage, Energy and Focus, of which a Witch Doctor has none, and attack power for an ally."),
}
