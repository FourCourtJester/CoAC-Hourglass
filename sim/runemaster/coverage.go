package runemaster

import "github.com/wowsims/wotlk/sim/coac/generic"

// How each talent is played, by the spell of its first rank, where the data alone doesn't say. A build's Talents tab
// shows these.

const (
	noAttacks  = "Nothing attacks the character."
	noFreezing = "Raid bosses can't be frozen."
	moves      = "Movement."
)

// classTreeCoverage is the class tree's, which every Runemaster spec shares.
var classTreeCoverage = map[int]generic.TalentCoverage{
	zenith:        generic.Modeled("The chance of every Weapon Engraving."),
	warpdagger:    generic.Modeled("Its damage from range. A melee Runemaster's dagger flies past the boss, so it counts only for what its throw brings."),
	800736:        generic.Modeled("The costs."),
	phaseOut:      generic.Modeled("For Runeshroud, which the character's next hit ends."),
	bladeRift:     generic.Modeled("After Phase Out."),
	shroudwalker:  generic.Modeled("After Phase Out."),
	primordialism: generic.Modeled("As the character's hit ends Runeshroud."),
	breakout:      generic.Modeled("As the character's hit ends Runeshroud."),
	powerGlyphs:   generic.Modeled("The mana, from swings and the spells the character casts itself."),
	decoder:       generic.Modeled("It sets off Fire, Ice and Arcane. The server leaves Air and Earth out."),
	powerRune:     generic.Modeled("The character stands in it."),
	convergence:   generic.Modeled("The blasts of the next ten."),
	sigilist:      generic.Modeled("The Palm Sigils' cast time and duration."),

	801103:     generic.NoDamage(moves),
	520229:     generic.NoDamage(noAttacks),
	707653:     generic.NoDamage(moves),
	705581:     generic.NoDamage(moves),
	804060:     generic.NoDamage(noFreezing),
	804232:     generic.NoDamage("Guards against magic."),
	707157:     generic.NoDamage("Heals."),
	windWalker: generic.Modeled("The Runes' cooldowns, with Runic Tattoos: Air on in the planner."),
}

// specCoverage is each spec's own tree.
var specCoverage = map[int]map[int]generic.TalentCoverage{
	SpecEngravement: engravementCoverage,
	SpecGlyphic:     glyphicCoverage,
	SpecRiftblade:   riftbladeCoverage,
}

var glyphicCoverage = map[int]generic.TalentCoverage{
	ruin:           generic.Modeled("With the Glyphs it unleashes."),
	frostTalent:    generic.Modeled("The Glyph and its damage. Raid bosses can't be slowed."),
	flameTalent:    generic.Modeled("The Glyph, its damage and the stacks of its damage over time."),
	arcaneTalent:   generic.Modeled("The Glyph and its damage."),
	705564:         generic.Modeled("The damage, and the mana from Spirit while casting."),
	frigidBlast:    generic.Modeled("With Frigid Fusion, which counts all the character deals to the target."),
	overload:       generic.Modeled("The Glyphs, and what it adds to Flame's and Arcane's. Raid bosses can't be rooted."),
	coldElements:   generic.Modeled("From Elemental Burst, Primordial Blast and Runic Obliteration."),
	frigidElements: generic.Modeled("The share of spell power, the cast time and Frigid Fusion's share."),
	705556:         generic.Modeled("Frigid Fusion's time."),
	runeslinger:    generic.Modeled("The haste, from swings and the spells the character casts itself."),
	salvos:         generic.Modeled("The damage near the target."),
	pulse:          generic.Modeled("Its four pulses."),
	unleashedInk:   generic.Modeled("For the tattoos the planner has on."),
	804557:         generic.Modeled("The share of spell power."),
	thaumaturgy:    generic.Modeled("With the Glyphs it unleashes."),
	leylineMage:    generic.Modeled("For any spell that has Primordial Blast's place too."),
	unleashedPower: generic.Modeled("The Glyphs' shares of spell power, and Ley Mark for the character's own spells."),
	burnedEtching:  generic.Modeled("With Weapon Engraving: Fire on a weapon."),
	harnessing:     generic.Modeled("The stacks, which start again every 15 sec."),
	beholder:       generic.Modeled("The crit chance and the damage."),
	scroll:         generic.Modeled("For each Glyph unleashed."),
	oblivionTalent: generic.Modeled("Its missiles, and the Glyph of each."),
	manuscript:     generic.Modeled("Its damage over time, and the Chapter of the tattoos the planner has on."),
	burstingPulses: generic.Modeled("For a weapon with Weapon Engraving: Earth."),

	802631: generic.NoDamage("Silences."),
	800758: generic.NoDamage(noFreezing),
	805724: generic.NoDamage(moves),
	500250: generic.NoDamage(moves),
	705634: generic.NoDamage("Nothing it makes come back sooner deals damage."),
}

var engravementCoverage = map[int]generic.TalentCoverage{
	brand:              generic.Modeled("A hit with each weapon, the mark and its explosion."),
	fistsTalent:        generic.Modeled("Half of Runeblade's hit again, with a weapon in the off hand."),
	eternalMagic:       generic.Modeled("The cooldown and the charges."),
	leystone:           generic.Modeled("The mana, more with Runic Tattoos: Water."),
	ancients:           generic.Modeled("Its damage, on two enemies."),
	primordialStrength: generic.Modeled("The spell power and the hit."),
	mastery:            generic.Modeled("The four versions, as the server has them: without the attack power their tooltips name."),
	ancientWarrior:     generic.Modeled("For any spell that has Primordial Blast's place too."),
	elementalStrikes:   generic.Modeled("The crit chance of spells, and the expertise."),
	uncovered:          generic.Modeled("The chance of every engraving."),
	carvings:           generic.Modeled("Fire's armor penetration, Water's mana and Air's haste. Earth's heals."),
	steamTalent:        generic.Modeled("Once for each five enemies the explosion strikes."),
	overwhelming:       generic.Modeled("Runic Brand's cooldown. The server's buff for its crit is over before the next cast."),
	magicEtchings:      generic.Modeled("The target's armor."),
	skyAndStone:        generic.Modeled("The haste, from any hit of Air or Earth."),
	echoes:             generic.Modeled("The second charge, which can't be used while the first is up."),
	tempest:            generic.Modeled("Fist of the Ancients, and the Palm Sigils."),
	earthFists:         generic.Modeled("The stacks of Earthen Fists."),
	expansive:          generic.Modeled("What each engraving makes of another."),
	runelord:           generic.Modeled("The blow, and the damage of Runic Brand and the engravings."),
	leyPower:           generic.Modeled("The share of all damage, and Harnessed Leylines."),
	steamConjurer:      generic.Modeled("With Weapon Engraving: Earth on a weapon."),
	stoneSavant:        generic.Modeled("Two swings, whose own don't bring more."),
	windSurge:          generic.Modeled("On two more enemies."),
	forbidden:          generic.Modeled("The damage, and the shares of both powers."),

	500464: generic.NoDamage("Guards against magic."),
	806996: generic.NoDamage("Absorbs damage."),
	800756: generic.NoDamage(noAttacks),
	707423: generic.NoDamage(moves),
	524697: generic.NoDamage("Raid bosses have no mana to take."),
}

var riftbladeCoverage = map[int]generic.TalentCoverage{
	smolder:          generic.Modeled("Its damage, and what its cast brings."),
	riftTalent:       generic.Modeled("Runeblade's charges and the mana."),
	omen:             generic.Modeled("For the Runeblade after each third one, as the server has it."),
	hurricane:        generic.Modeled("Its strikes, with nothing else cast meanwhile."),
	cinderstorm:      generic.Modeled("For the last fifth of the fight."),
	hoarfrost:        generic.Modeled("Its ticks, the first as it's cast."),
	waterRunes:       generic.Modeled("With Weapon Engraving: Ice on a weapon."),
	frostSpectre1:    generic.Modeled("With Leyfrost, since raid bosses can't be frozen."),
	leyfrost:         generic.Modeled("For the next Smolder, Primordial Blast or Fracture, which it has crit."),
	windsageTalent:   generic.Modeled("Three more hits, and what they save in mana."),
	primordialFury:   generic.Modeled("Runeblade's targets, and the double of Runic Tattoos: Fire."),
	heedMyCall:       generic.Modeled("The crit damage, of Hurricane's strikes too."),
	primordialEchoes: generic.Modeled("The second hit."),
	earthenCodex:     generic.Modeled("Three sure crits, and their damage."),
	disappearance:    generic.Modeled("A second Phase Out within 15 sec."),
	swiftTalent:      generic.Modeled("The speed and the crit chance."),
	runicPower:       generic.Modeled("The character's own damage, and the target's chance to be crit."),
	fracture:         generic.Modeled("After Hurricane or Phase Out. Raid bosses have no mana to burn."),
	spellfire:        generic.Modeled("Smolder's cooldown and damage."),
	inscription:      generic.Modeled("The cooldowns of Zenith and Primordial Fury."),
	surgingTalent:    generic.Modeled("In Runeblade's place, for every enemy near, 5% less for each after the first."),
	waveforged:       generic.Modeled("The window for Fracture and the Palm Sigils."),
	genesis:          generic.Modeled("Half of all the character deals to the target, and the engravings it sets off."),
	turbulence:       generic.Modeled("The gusts and the spirals they leave."),
	706671:           generic.Modeled("The damage, and Runeblade's share of attack power."),
	804094:           generic.Modeled("With Weapon Engraving: Air on a weapon."),

	803013: generic.NoDamage(noFreezing),
	500270: generic.NoDamage("Heals and carries the character."),
	705594: generic.Modeled("Glacial Rune's cast time."),
	804061: generic.NoDamage("Damage taken."),
	rifts:  generic.NotYet("The clones run off in random directions, so how often one is near the boss as it explodes isn't known."),
}
