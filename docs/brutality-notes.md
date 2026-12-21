# Brutality: notes

Brutality is Barbarian (class 12) spec 2: heavy weapon strikes, and twice the Energy. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/barbarian`, which the other Barbarian specs share ([Headhunting](headhunting-notes.md), [Ancestry](ancestry-notes.md)). Every talent's status is in `sim/barbarian/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionBarbarian*.cpp`), not yet checked by players.

The rolls of the spells, their shares of attack power, the proc chances and seven weapon strikes' whole damage match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/barbarian.json` in the server's source). `values_test.go` holds the numbers.

## What every Barbarian spec shares

### Energy

100 at most, 200 for Brutality, and 10 a second, which haste doesn't change.

### Being Enraged

Unbridled Rage, Onslaught, Battle Vigor, Ramhorn Rage and You Want Axe? are enrages. While one is up:

- Smash, Berserker Axe and Outrage can be cast;
- the GCD is 1 sec instead of 1.5, and half a second for Berserker Axe (Barbaric Rage, which every Barbarian has).

So a rotation's first job is to keep one up.

### Born in Blood

3 Energy a second for 4 sec, from Warband, Strength of Goria and several of Headhunting's talents. Having it again starts its time over, but not its ticks.

### Weapon strikes

A strike has a percent of the weapon and flat damage. The server goes through the spell's effects in order, so for some the flat damage is raised by the percent and for others it isn't (`weaponHit` in `hits.go`). Smash, Throw Weapon, Brutal Swing, Decapitate and the Spears always have the percent first.

| Spell | How the sim plays it |
|---|---|
| Ancestral Strike 802450 | 291 and 40% of attack power, for a weapon of 2.7 sec: a 3.6 sec one makes it a third stronger |
| Smash 501034 | Both weapons. It costs nothing |
| Barbaric Whirl 500453 | Both weapons, on up to five enemies |
| Headhunter's Spear 503406 | Free, and gives back 30% of the most Energy. Every spec can throw it from melee reach, with a thrown weapon |
| Hodir's Wrath 800152 | All the Energy back, at once |

Procs come from what talents and other spells deal as much as from what the character casts: the server says so for each of them.

### Where each spec stands

Throw Weapon, Gutspiller, Berserker Axe and Impaling Spear can't be cast from melee reach, and melee spells only from there. Brutality and Ancestry stand in melee reach, Headhunting out of it.

## Brutality's own

| Talent or spell | How the sim plays it |
|---|---|
| Brutal Swing 501001 | Takes the place of the main hand's next swing, for its Energy. It costs no GCD |
| Rancor 704876 | Two more swings for each enemy Brutal Swing hits |
| Decapitate 573228 | Below 35% health. It takes half of the Energy left after its cost, 55 at most, for 2.5% more damage each against a creature |
| Storm of Steel 800637 | One strike at once and one every half second, while the character goes on with its other spells |
| Maximum Carnage 561359 | A hit on five enemies every second for 7 sec after Unbridled Rage, or 8 with Utter Devastation |
| Utter Devastation 560910 | Crush and Decapitate always crit for 6 sec. Its text has one of them use it up, but the server doesn't |
| Relentless 300505 | 10 Energy, as the server gives. The spell's data has 20 |
| Horde Breaker 804745 | Only Wounded: a raid boss isn't stunned by Headbutt, so it never brings a sure crit |

## The rotation

The default rotation is the server's rules for spec 2 (`CoARotationData.h`). They don't have Unbridled Rage, which half of the spec's talents are about. On the test character, in level 60 leather from dungeons and crafting, with a thrown weapon and every talent:

| Rotation | A two-hander, Crusher, Horde Breaker | A two-hander, Hail of Hammers, Power Swings | Two swords, the first choices |
|---|---|---|---|
| The default | 2,090 | 2,110 | 1,690 |
| The same, with Unbridled Rage on cooldown | 2,750 | 2,800 | |
| Unbridled Rage, War Cry, Onslaught, Warband, Hodir's Wrath and Outrage, then Smash, Crush, Decapitate, Storm of Steel, Headhunter's Spear, Brutal Swing, Ancestral Strike | 3,200 | 3,180 | 2,690 |

## Not played yet

- Killing Spree: a charge, which can't be cast from melee reach.
- Beheader, Born Killer and what Carnage gives for a kill: nothing dies in the sim.
- Savagery and Thick Skull: nothing hurts the character.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Utter Devastation is used up by the first Crush or Decapitate.
- Whether Storm of Steel lets other spells be cast while it strikes.
