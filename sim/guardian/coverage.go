package guardian

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank, where the data alone doesn't say. A build's Talents tab
// shows these.

// classTreeCoverage is the class tree's, which every Guardian spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	glorious:         generic.Modeled("Peril on the enemies near, and what Pulverize does with it. Five stacks go without a stun, as raid bosses can't be."),
	grandEntrance:    generic.Modeled("The landing and the bleed, 2 sec after the cast. The character swings on meanwhile."),
	pressTheAttack:   generic.Modeled("Its ten strikes, for 10 Energy each."),
	knightsCalling:   generic.Modeled("The Energy."),
	guardbreaker:     generic.Modeled("From Pulverize, Ram and the Ballad of the Conqueror."),
	valiantEffort:    generic.Modeled("From a quarter of auto attacks."),
	energetic:        generic.Modeled("The Energy."),
	knightsAdvantage: generic.Modeled("Against humanoids."),
	valiantWarrior:   generic.Modeled("From half of Ram's crits."),
	705343:           generic.Modeled("The armor that Pulverize and Ram ignore."),
	705370:           generic.Modeled("Counted by the character sheet, and for Knightly Demeanor."),
	knightlyDemeanor: generic.Modeled("The attack power."),

	counterStance: generic.NoDamage("Damage to what attacks the character. Nothing does in the sim."),
	705377:        generic.NoDamage("Strength for blocks. Nothing attacks the character in the sim."),
	801121:        generic.NoDamage("Energy for being hit. Nothing attacks the character in the sim."),
	560093:        generic.NoDamage("Glorious Arena's cooldown for avoiding attacks. Nothing attacks the character in the sim."),
	reflective:    generic.NoDamage("Energy for being hit by spells. Nothing attacks the character in the sim."),

	netThrow:   generic.NoDamage("Raid bosses can't be rooted. The server has Centurion Strike crit a target it's on."),
	rallying:   generic.NoDamage("Damage taken."),
	brace:      generic.NoDamage("Damage taken."),
	shrugItOff: generic.NoDamage("Freedom of movement."),
	706806:     generic.NoDamage("Raise Shield's time."),
	300542:     generic.NoDamage("Movement speed."),
	802296:     generic.NoDamage("Slows."),
	804892:     generic.NoDamage("Raise Shield's cooldown after Advance."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecGladiator:   gladiatorCoverage,
	SpecInspiration: inspirationCoverage,
	SpecVanguard:    vanguardCoverage,
}

var gladiatorCoverage = map[int]generic.TalentCoverage{
	centurion:          generic.Modeled("The blow, and what it does for a sword, an axe, a mace or a polearm: for a polearm, a blow for what it dealt to up to 10 enemies."),
	gloryTalent:        generic.Modeled("Every third stack is for the next Ram."),
	heroicEffort:       generic.Modeled("The stack of Glory."),
	battleForSupremacy: generic.Modeled("Reprisal, and its charge."),
	705329:             generic.Modeled("From the spell modifiers."),
	momentum:           generic.Modeled("From every hit of a swing or a melee ability."),
	upperHand:          generic.Modeled("Two more swings from a fifth of them. Those bring no more."),
	shieldCombat:       generic.Modeled("The attack power, as much as the block rating."),
	deadlyBlow:         generic.Modeled("The bleed, each tick 10% of the blow. A new one takes the place of what's left."),
	heroism:            generic.Modeled("Two free casts of Pulverize or Broad Sweep."),
	favorTalent:        generic.Modeled("The stacks from crits, and the blow at twenty."),
	calculated:         generic.Modeled("For Reprisal and Broad Sweep, by the Energy left once the cast is paid for."),
	earthsplitter:      generic.Modeled("The cost and the enemies struck."),
	finalVerdict:       generic.Modeled("Below 35% health."),
	maceTraining1:      generic.Modeled("The armor penetration, with a mace."),

	spearThrow: generic.NoDamage("It asks for 8 yards between the character and its target, and the sim's fights in melee."),
	504139:     generic.NoDamage("For Spear Throw, which the sim doesn't cast."),
	301252:     generic.NoDamage("Net Throw's time."),
	802300:     generic.NoDamage("Battle Rush's cooldown."),
	300536:     generic.NoDamage("Block rating after Battle Rush, which asks for 8 yards between the character and its target."),
	300972:     generic.NoDamage("Raise Shield's time."),
	802299:     generic.NoDamage("Range."),
}

var inspirationCoverage = map[int]generic.TalentCoverage{
	inspiringLeader: generic.Modeled("The Ballads, on Pulverize's and Broad Sweep's buttons."),
	tempo:           generic.Modeled("The crit chance, and a Sound of War for every third Ballad."),
	inUnison:        generic.Modeled("1% for each other character in the raid."),
	intoTheFray:     generic.Modeled("The swing, at once. Not for the Sounds of War of Hero's March, Song of Battle or Battle Drums."),
	harrowingMelody: generic.Modeled("Its damage, and the free and stronger Ballads. It asks for Line Formation."),
	herosMarch:      generic.Modeled("The haste, and a Sound of War for each swing. The allies' aren't played."),
	704526:          generic.Modeled("From the spell modifiers."),
	warbringers:     generic.Modeled("For each crit of a swing or an ability."),
	minstrel:        generic.Modeled("The haste."),
	piedPiper:       generic.Modeled("For the next Ram after a Sound of War."),
	reverberations:  generic.Modeled("Three melee attacks after each Ram."),
	elegantCombat:   generic.Modeled("For the next Ram."),
	battleDrums:     generic.Modeled("The crits, the haste and the Sounds of War for the character's own hits. Its allies' aren't played."),
	echoesOfWar:     generic.Modeled("For the first hit of the character's own next cast. Its allies' aren't played."),
	songOfBattle:    generic.Modeled("A Sound of War every 1.5 sec."),
	voiceOfAnAngel:  generic.Modeled("Harrowing Melody's and Hero's March's cooldowns."),
	warDrums:        generic.Modeled("The second Sound of War, and the stronger Echoes."),
	fieldCommander:  generic.Modeled("Standard of Might's armor and Standard of Supremacy's crits."),
	herosTale1:      generic.Modeled("The Energy."),
	conquest:        generic.Modeled("The crit chance. A rotation has to cast it once."),
	swiftness:       generic.Modeled("The haste. A rotation has to cast it once."),
	bannerman:       generic.Modeled("The first blow of Standard of Valiance, with a Banner."),
	dissonanceTalent: generic.Modeled("2% more Magic damage taken, as the server has it. Resistance isn't played, as Ballads and Sounds of War " +
		"ignore it."),
	inspiring:     generic.Modeled("The Holy damage of the character's own hits. Its allies' isn't played."),
	championsCall: generic.Modeled("The haste."),

	505228: generic.NoDamage("Armor."),
	504782: generic.NoDamage("Movement speed."),
	505199: generic.NoDamage("Damage taken."),
	300540: generic.NoDamage("Healing."),
	573047: generic.NoDamage("Dispels."),
	806142: generic.NoDamage("Damage taken."),
	505200: generic.NoDamage("Crowd control."),
	803963: generic.NoDamage("Freedom from crowd control."),
}

var vanguardCoverage = map[int]generic.TalentCoverage{
	heavyBlow:     generic.Modeled("Its damage, with half the defense rating."),
	hammer:        generic.Modeled("Its damage, to every enemy near. Raid bosses can't be silenced."),
	92105:         generic.Modeled("The server has it lower the damage taken in Tower or Line Formation, which is nothing here."),
	bulwark:       generic.Modeled("The block value and the hit rating."),
	footmansCall:  generic.Modeled("Pulverize's damage, with the block value."),
	bringDown:     generic.Modeled("The bleed, each tick 20% of Heavy Blow. A new one takes the place of what's left."),
	valorous:      generic.Modeled("One more swing from a fifth of them. Those bring no more."),
	valiantKnight: generic.Modeled("The free and stronger Pulverize."),
	kingsGuard:    generic.Modeled("Raise Shield, for High Guard."),
	wreck:         generic.Modeled("Hammer of the Law from half the melee crits, and Standard of Valiance's attack power."),
	highGuard:     generic.Modeled("From Raise Shield, which asks for Tower Formation."),
	paragon:       generic.Modeled("The stacks from Heavy Blow, and Paragon Smash. Nothing attacks the character, so blocks give none."),
	shieldlord:    generic.Modeled("The Stamina, and Heavy Blow's and Hammer of the Law's damage."),

	582901:      generic.NoDamage("Damage for blocks. Nothing attacks the character in the sim."),
	804891:      generic.NoDamage("Attack power for being hit. Nothing attacks the character in the sim."),
	804383:      generic.NoDamage("Damage taken."),
	707137:      generic.NoDamage("Health."),
	705332:      generic.NoDamage("Movement."),
	570713:      generic.NoDamage("Brace's cooldown."),
	705346:      generic.NoDamage("Brace's time."),
	705333:      generic.NoDamage("Hold the Line's cooldown."),
	705345:      generic.NoDamage("Damage taken."),
	707716:      generic.NoDamage("Damage taken."),
	503837:      generic.NoDamage("Damage taken."),
	holdTheLine: generic.NoDamage("Crowd control."),
	bastion:     generic.NoDamage("Damage taken."),
}
