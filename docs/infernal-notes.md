# Infernal: notes

Infernal is Felsworn (class 14) spec 7: Fel Fireball for Felfury, Ruin and Sargeron Smite to spend it, and crits that burn. Its code is in `sim/felsworn`. What it shares with the other Felsworn specs, Felfury and Inner Demon first of all, is in [Slayer's notes](slayer-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Ruin 501298 | 132% of spell power: the server multiplies Shadow spell power by that, and takes the Fire one only when it's higher. With Inner Demon it burns for 30% again, and a new burn starts over |
| Malice of Gul'dan 800214 | From 60% of direct crits: a Felstrike, 5 Energy and 10% crit chance |
| Felstrike 802678 | Three stacks at most, each for its own tick a second |
| Sculptor of Doom 801235 | Every third direct crit has the next Ruin instant |
| Sargeras Embrace 800355 | For 5.5 sec Fel Fireball and Ruin are free and instant. Its own damage comes as it ends |
| Reckoning 802058 | For 10 sec, on four enemies, a tenth less for each |
| Bane of Chaos 706420 | Only this rank's ticks can crit, with the chance it was cast with. With Inner Demon every other tick brings a burst |
| Infernal 560284 | The Infernal swings every 2 sec for 15 sec, with a share of the character's attack and spell power. There can be several |
| Archimonde's Wrath 300489 | 1% crit chance for every 10 Energy before the cast |
| Felshock 806235 | The hit chance of its debuff, not all the time as the character sheet has it |

## The rotation

The default rotation is the server's rules for spec 7 (`CoARotationData.h`). On the test character, in level 60 cloth from dungeons and crafting with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 4,510 | 4,080 |
| Blood of Mannoroth, Annihilation, Infernal, Sargeras Embrace and Reckoning on cooldown, Inner Demon at four Felfury, Bane of Fire kept up, Ruin when it's instant, Sargeron Smite, Fel Fireball | 5,720 | 5,280 |

Bane of Fire beats Bane of Chaos: it raises all of the spec's damage, which is Fire or half Fire, by a fifth, and its crit chance by 20%.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Fel Fireball and Ruin can be cast back to back during Sargeras Embrace, for nothing.
- How fast an Infernal swings.
