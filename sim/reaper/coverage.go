package reaper

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank, where the data alone doesn't say. A build's Talents tab
// shows these.

const (
	noAttacks = "Nothing attacks the character."
	opener    = "With \"Start in stealth\" on: "
)

// classTreeCoverage is the class tree's, which every Reaper spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	wraithblade: generic.Modeled("With its three Reaped Souls."),
	tormented:   generic.Modeled("The Runic Power of each Reaped Soul it takes."),
	withering:   generic.Modeled("The armor, and 10% more Magic damage taken."),
	backswing:   generic.Modeled("For Reap and Dirge, and for auto attacks by their weapon. The server has Reap deal 20% more below 25."),
	screech:     generic.Modeled("The damage, as it ends."),
	limbo:       generic.Modeled("The Runic Power."),
	soulTap:     generic.Modeled("The Runic Power."),
	masochism:   generic.Modeled("The damage it gives."),
	harvestSoul: generic.Modeled("The blast."),
	painbringer: generic.Modeled("For 5 sec, or 3 sec longer."),

	500359: generic.NoDamage("Movement: the character is there already."),
	804311: generic.NoDamage("Nothing dies before the fight ends."),
	803990: generic.NoDamage("Movement."),
	805718: generic.NoDamage("Absorbs damage."),
	704357: generic.NoDamage("Absorbs damage."),
	561099: generic.Setting(opener + "as the first attack ends Underwalk."),
	803999: generic.NoDamage("Armor."),
	706786: generic.NoDamage("Movement."),
	704558: generic.NoDamage("For Limbo, every three minutes."),
	560412: generic.Setting(opener + "the Reaped Soul of Spectre Stride."),
	805186: generic.NoDamage("Heals."),
	805185: generic.Setting(opener + "its three Reaped Souls, before anything else is cast."),
	705426: generic.Setting(opener + "half as much damage again for the spell after Sinister Litany, and Spectre Stride for 3 sec."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecHarvest:    harvestCoverage,
	SpecSoul:       soulCoverage,
	SpecDomination: dominationCoverage,
}

var harvestCoverage = map[int]generic.TalentCoverage{
	doomrend:      generic.Modeled("With the Runic Power it gives."),
	crows:         generic.Modeled("On every enemy in front, with three Soul Fragments at most."),
	slaughter:     generic.Modeled("On a dying enemy, or with Extinction."),
	extinctTalent: generic.Modeled("From any direct Physical damage, more often for each Reaped Soul."),
	redWake:       generic.Modeled("From any direct crit."),
	crimsonDeath:  generic.Modeled("Slaughter again, with its Reaped Soul."),
	hemorrhage:    generic.Modeled("Under 35% health."),
	mortalsEnd:    generic.Modeled("From Wraithblade, and the second stack."),
	harvestTime:   generic.Modeled("The damage, the crit chance, and Soul Infusion kept half the time."),
	forSlaughter:  generic.Modeled("The share of each swing."),
	siphon:        generic.Modeled("The damage."),
	executioner:   generic.Modeled("The crit rating, and the armor penetration under 35% health."),
	bloodKnight:   generic.Modeled("The Reaped Soul."),
	unbound:       generic.Modeled("Under 20% health."),
	darkrend:      generic.Modeled("Five stacks, which end together."),
	bloodFrenzy:   generic.Modeled("With Harvest Time."),
	ruin:          generic.Modeled("The damage, and the haste. Shudder Scythe's strikes count as Murder's."),
	redshade:      generic.Modeled("Thresh, then Bloodshatter, on Reap's button."),
	crimsonThirst: generic.Modeled("From any Physical damage. Shudder Scythe has the damage and never uses it up."),
	shudder:       generic.Modeled("Five strikes on Murder's button, each with a Soul Fragment."),
	92145:         generic.NoDamage("Heals."),
	705413:        generic.NoDamage("Raid bosses can't be slowed or held."),
	572879:        generic.NoDamage("Raid bosses can't be slowed."),
	504269:        generic.NoDamage("Slows."),
}

var soulCoverage = map[int]generic.TalentCoverage{
	deathchaser:      generic.Modeled("Four ticks, which can crit, with the Runic Power."),
	weakened:         generic.Modeled("From Soulrend, and 30% again of Murder, Wraithblade, Soulrend and Soulslam on Soulrot."),
	soulRender:       generic.Modeled("The damage of every crit."),
	crimsonWraith1:   generic.Modeled("The damage of every crit."),
	spectreStrength1: generic.Modeled("The Strength and the armor penetration rating."),
	soulforged1:      generic.Modeled("The off hand's damage, and a Murder for nothing."),
	dirge:            generic.Modeled("A strike with each hand, stronger with a dagger in either."),
	ghostly:          generic.Modeled("The share of each melee hit and Deathchaser tick, with its two charges."),
	generator:        generic.Modeled("The Runic Power and the Reaped Soul."),
	soulbender:       generic.Modeled("Ten Runic Power for each Deathchaser."),
	piercer:          generic.Modeled("All three Reaped Souls."),
	chasing:          generic.Modeled("For 5 sec, under 20% health."),
	purgatory:        generic.Modeled("From each Soul Infusion."),
	jailersCall:      generic.Modeled("From swings and melee spells, under 20% health."),
	endbringer:       generic.Modeled("Dirge's damage and its Reaped Souls."),
	endIsNear:        generic.Modeled("The double's Dirge, Murder and swings, with the character's attack power and weapons."),
	lordOfDeath:      generic.Modeled("For the enemies past the first."),
	gravesite:        generic.Modeled("From direct crits, for as long as Endbringer."),
	soulrot:          generic.Modeled("As it ends, for each tick of Deathchaser, with the attack power."),
	beyondDeath:      generic.Modeled("One more bolt at times."),
	705424:           generic.Modeled("Five ticks after Spectre Stride, from Shade or \"Start in stealth\"."),
	705389:           generic.Modeled("For Spectre Stride, from Shade or \"Start in stealth\"."),
	561170:           generic.NoDamage("Slows."),
	573038:           generic.Modeled("Underwalk again, for Sinister Litany and Spectre Stride. A rotation has to cast it."),
	705436:           generic.NoDamage(noAttacks),
	renewal:          generic.Modeled("Limbo and Soulslam are ready again. Cast it once both are on cooldown."),
}

var dominationCoverage = map[int]generic.TalentCoverage{
	tormentor:    generic.Modeled("From each spell that takes Soul Infusion. The fourth Tormented Soul only protects."),
	soultaker:    generic.Modeled("From each Dreadwake."),
	requiem:      generic.Modeled("On every enemy near, with the Runic Power it gives."),
	bolstered:    generic.Modeled("The Runic Power."),
	scythe:       generic.Modeled("One for each Reaped Soul: its swings, its sweeps, and a Spectral Sweep for each Soul Strike."),
	intimidating: generic.Modeled("The damage."),
	binder:       generic.Modeled("The Strength."),
	soulsight:    generic.Modeled("The crit chance, and the Soul Fragments."),
	wellOfSouls:  generic.Modeled("From Soul Strike and Murder."),
	jailersWill:  generic.Modeled("Four tenths of the Strength, on Decimate too."),
	warden:       generic.Modeled("The guardians' swings. Not Spectral Smash yet."),
	hardBargain:  generic.Modeled("For all of Tormented Souls' time: nothing takes its stacks."),
	finalReq1:    generic.Modeled("For Shadow spells, under 20% health."),
	soulstorm:    generic.Modeled("The Reaped Soul."),
	splinters:    generic.Modeled("On every enemy near, with the Stamina."),
	wardenOfLost: generic.Modeled("From each hit of the scythes and the wardens."),
	decimation:   generic.Modeled("Decimate on Soul Strike's button after six of them, with Soul Strike's damage."),
	culling:      generic.Modeled("The damage of Soul Strike, and the scythes."),
	706795:       generic.NoDamage(noAttacks),
	500286:       generic.NoDamage(noAttacks),
	705442:       generic.NoDamage("Damage taken."),
	705404:       generic.NoDamage("Healing, and attacks on the character."),
	706784:       generic.NoDamage("Stamina."),
	706788:       generic.NoDamage("Heals."),
	560487:       generic.NoDamage(noAttacks),
	504309:       generic.NoDamage("Heals."),
	801325:       generic.NoDamage("Damage taken."),
	805181:       generic.NoDamage("Damage taken."),
}
