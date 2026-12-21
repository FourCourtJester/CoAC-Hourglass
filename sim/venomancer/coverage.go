package venomancer

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank, where the data alone doesn't say. A build's Talents tab
// shows these.

const (
	noAttacks = "Nothing attacks the character."
	heals     = "Heals."
)

// classTreeCoverage is the class tree's, which every Venomancer spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	hive:       generic.Modeled("All the Rage or Energy there can be."),
	weapons:    generic.Modeled("The jets of the character's own damage."),
	300664:     generic.Modeled("The Intellect and the Agility."),
	reinforced: generic.Modeled("No one dodges a spider or a beetle."),
	weakening:  generic.Modeled("The damage, for a character without Adrenal Venom."),
	tome:       generic.Modeled("The next spell for nothing."),
	pinch:      generic.Modeled("For its Weakening Venom. A raid boss can't be disarmed."),
	adrenal:    generic.Modeled("The haste. It's active as the fight starts."),
	expert:     generic.Modeled("The cost."),
	avatar:     generic.Modeled("The curse, and the share of the bites that it deals again."),

	800902: generic.NoDamage(heals),
	800901: generic.NoDamage(heals),
	800899: generic.NoDamage(heals),
	706035: generic.NoDamage(heals),
	504406: generic.NoDamage(noAttacks),
	705949: generic.NoDamage("What the forms cost."),
	705961: generic.NoDamage("Magic damage taken."),
	804962: generic.NoDamage("Movement."),
	503976: generic.NoDamage("Movement."),
	503960: generic.NoDamage(noAttacks),
	806154: generic.NoDamage("Damage taken."),
	800878: generic.NoDamage("For Burrow."),
	804963: generic.NoDamage("Damage taken."),
	804978: generic.NoDamage("Enemies' aim."),
	504347: generic.NoDamage("Silences, and casting on the move."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecRot:       rotCoverage,
	SpecStalking:  stalkingCoverage,
	SpecFortitude: fortitudeCoverage,
	SpecVizier:    vizierCoverage,
}

var rotCoverage = map[int]generic.TalentCoverage{
	wilt:           generic.Modeled("Faster with haste in Weaver Form."),
	rotLich:        generic.Modeled("Serpent's Fang at once and for nothing, and the mana for the character."),
	spore:          generic.Modeled("The hit, the damage over time, and a Mushroom every ten seconds."),
	growth:         generic.Modeled("From any Nature or Shadow damage."),
	rottingAway:    generic.Modeled("The tick again."),
	mycosis:        generic.Modeled("Stronger for each Fungal Growth."),
	lethargy:       generic.Modeled("The Nature damage."),
	embrace1:       generic.Modeled("The damage, and the share of spell power."),
	rotpriest:      generic.Modeled("The bonus of spells' crits, doubled."),
	blightfang:     generic.Modeled("The Mushroom."),
	weaverTalent:   generic.Modeled("The haste of damage over time, and the mana."),
	decay:          generic.Modeled("Wilt, Spore and a Mushroom on five enemies."),
	necessary:      generic.Modeled("Wilt's damage, and the hit chance."),
	sepsis:         generic.Modeled("What the character's poisons had left."),
	snakes:         generic.Modeled("Three times."),
	assailant:      generic.Modeled("The hit, the Fungarian's blows every two seconds, and its Cloud of Rot on five enemies."),
	trauma:         generic.Modeled("From any crit."),
	saturation:     generic.Modeled("Above 50% health, for the Venoms too."),
	infestation:    generic.Modeled("From each tick."),
	venoxis:        generic.Modeled("The Fungarians' damage and haste."),
	intoxicating:   generic.Modeled("Spore's time with Blight Venom, and the second enemy with Adrenal Venom."),
	fromDeath:      generic.Modeled("From Spore's hit and ticks."),
	sporelord:      generic.Modeled("The three Mushrooms."),
	fungic:         generic.Modeled("Two shares at most, as the server has it."),
	prophetic:      generic.Modeled("From each Mushroom, and the five more enemies."),
	coils:          generic.Modeled("The damage, and the Mushroom."),
	ring:           generic.Modeled("The mana, and Mycosis for nothing."),
	cycle:          generic.Modeled("From any cast, and the ticks' crits."),
	mycelialTalent: generic.Modeled("The Mushrooms' damage, and the ring."),
	504855:         generic.NoDamage("Nothing dies before the fight ends."),
}

var stalkingCoverage = map[int]generic.TalentCoverage{
	widowmaker:    generic.Modeled("Stronger for each Brood Mark it takes."),
	broodMarks:    generic.Modeled("Five at most."),
	kissTalent:    generic.Modeled("After two Venom Fangs, with its haste."),
	withering:     generic.Modeled("Each tick deals as much more as the first."),
	sting:         generic.Modeled("The hit, and the damage over time, which stacks."),
	804342:        generic.Modeled("The spell power and the hit rating."),
	vile:          generic.Modeled("From each tick."),
	resonance:     generic.Modeled("What the Brood Marks add, and the hit chance."),
	dread1:        generic.Modeled("The Shadow damage, and the crit chance of Shadow spells."),
	corrosive:     generic.Modeled("As it ends by itself."),
	withered:      generic.Modeled("The share of spell power."),
	potency:       generic.Modeled("The damage, and the spells' crit chance."),
	essence:       generic.Modeled("The Brood Mark."),
	rotfang:       generic.Modeled("Stronger for each Brood Mark it takes."),
	acidfang:      generic.Modeled("Ten at most, for the next of three spells."),
	facemelter:    generic.Modeled("On every enemy near."),
	deathSpray:    generic.Modeled("Every 2 sec at most."),
	noxious:       generic.Modeled("The damage, the Energy and the Venoms."),
	blistering:    generic.Modeled("The Energy."),
	opening:       generic.Modeled("Above 75% health."),
	blackWidow:    generic.Modeled("Both, under 35% health."),
	deadlyKiss:    generic.Modeled("While a poison of the character's is on the target."),
	lethality:     generic.Modeled("While Rotfang is on the target."),
	vulnerability: generic.Modeled("Blight Venom from swings, and the spell damage from crits."),
	bile:          generic.Modeled("The damage, and the copies on two more enemies."),
	contagion:     generic.Modeled("From each tick."),
	eruption:      generic.Modeled("The Energy."),
	tunneler:      generic.Modeled("The two charges and the damage."),
	against:       generic.Modeled("For each stack on the target."),
	neurotoxins:   generic.Modeled("The copy, and Rotfang's time."),
	widowPassive:  generic.Modeled("While Widow's Kiss' haste lasts."),
	serpentLord:   generic.Modeled("Withering Venom's damage and Miasma. The character stays within ten yards, so it has none of the 30%."),
	broodLord:     generic.Modeled("The Spiderlings, and the Venoms their bites bring."),
	cunning:       generic.Modeled("The damage, and one more stack of Nerubian Sting."),
	706026:        generic.Setting("With \"Start in stealth\" on: in Skulk, and 4 sec after it."),
}

var fortitudeCoverage = map[int]generic.TalentCoverage{
	expulsion:     generic.Modeled("Longer for the Exposed Flesh of Molt."),
	exposedFlesh:  generic.NoDamage("Nothing attacks the character: only Molt brings it."),
	shell:         generic.Modeled("The attributes, and the hit rating."),
	venomtip:      generic.Modeled("The damage."),
	slimyStingers: generic.Modeled("Under each enemy struck."),
	catalyst:      generic.Modeled("The Rage and the cost."),
	deadlySting:   generic.Modeled("From each tick."),
	wickedPoison:  generic.Modeled("From crits."),
	stinger:       generic.Modeled("Ripped out after nine seconds at least, for the most it can deal."),
	impale:        generic.Modeled("The damage. A raid boss can't be stunned."),
	wickedBarbs:   generic.Modeled("From any hit of the two."),
	toxic:         generic.Modeled("For 2 sec of Venomtip Poison."),
	venomics:      generic.Modeled("The Venoms' damage and haste."),
	shadrasGift:   generic.Modeled("The Nature damage."),
	locust:        generic.Modeled("The damage."),
	protogenesis:  generic.Modeled("Expulsion's cooldown."),
	molt:          generic.Modeled("The fifteen stacks."),
	spiderLord:    generic.Modeled("The Scarabs, and Locust Swarm making them, the Spiderlings and the Fungarians hit harder. Only the Fungarians swing faster in the sim."),
	805931:        generic.NoDamage("Damage taken."),
	705969:        generic.NoDamage(noAttacks),
	803197:        generic.NoDamage("Damage taken."),
	705998:        generic.NoDamage(noAttacks),
	705980:        generic.NoDamage("Attacks on the character."),
	300680:        generic.NoDamage("For Harden."),
	803210:        generic.NoDamage("Damage taken."),
}

var vizierCoverage = map[int]generic.TalentCoverage{
	504342: generic.NoDamage(heals), 680800: generic.NoDamage(heals), 806449: generic.NoDamage(heals),
	520153: generic.NoDamage("Dispels."), 706015: generic.NoDamage(heals), 503918: generic.NoDamage("For Green Salve, which heals."),
	706945: generic.NoDamage(heals), 504798: generic.NoDamage(heals), 706016: generic.NoDamage(heals),
	refresh: generic.Modeled("The crit chance and the mana."), 680768: generic.NoDamage(heals),
	680767: generic.NoDamage(heals), 808082: generic.NoDamage(heals), 504339: generic.NoDamage(heals),
	706938: generic.NoDamage(heals), extraction: generic.Modeled("The Intellect and the Spirit, and the mana they bring back."),
	681320: generic.NoDamage("For Green Salve, which heals."), 504352: generic.NoDamage("Damage taken."),
	504736: generic.NoDamage(heals), amulet: generic.Modeled("The haste and the mana costs."), 681047: generic.NoDamage("Allies' mana."),
	504356: generic.NoDamage(heals), 560200: generic.NoDamage(heals), 706018: generic.NoDamage(heals),
}
