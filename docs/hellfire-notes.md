# Hellfire: notes

Hellfire is Knight of Xoroth (class 17) spec 16: Fire from a two-handed weapon, Hellmaw, and a Greater Imp. It shares its code, and the rules of Demonfire and the Pestilences, with [War](war-notes.md); start there. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| The Greater Imp 92101 | Swings every 2 sec, Burning Slap every 3 and Imp Rush every 30, the whole fight. It hits as often as the character does, and deals 37% more for Hellfire's tuning (ADR 0028 of live-2026-12-20). **Its swings are an estimate**: a level 60 creature's with the character's attack power on top, as its own weapon damage isn't in the server's public data |
| Doom 802602 | The imp deals half as much again for 20 sec, and each tick of its burn is 8% of each of its last six swings |
| Hellfire Embers 807669 | The Greater Imp's Fire deals 30% more against a target above 80% health: the sim takes that as the first fifth of the fight |
| Hellmaw 573336 | A blow and four ticks, six with Shadowflame Forge. Into the Maw bursts for half of what the ticks dealt, only if the burn ends by itself: cast again too soon, the burst is lost |
| Seeking Flame 560668 | Brimstone Flames counts the Demonfire held as it lands. No cooldown in Hellfire Form with Grotesque |
| Pestilence of Apocalypse 804786 | 10% more Fire damage, 15% with Harbinger of Pestilence. Evil Duo has the imp unleash its own |
| Burning targets | Only the character's own Fire counts for Inferno Blast and Seething Strikes. In a raid others' does too |
| Inferno Blast 805697 | Not for auto attacks |
| Hellstorm 802342 | The embers last 2 sec, and 2 more for each Demonfire |

## The rotation

The default rotation is the server's rules for spec 16 (`CoARotationData.h`). They have no Hellfire Form or Unleash Pestilence. On the test character, in level 60 leather from dungeons and crafting, with a 3.5 sec two-handed sword and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,150 | 2,110 |
| Burning Rage, Demon Heart below two Demonfire, Unleash Pestilence, Hellrider once, Hellfire Form, Doom, Hellstorm below three Demonfire, Hellmaw kept up from five, Skulltaker at six, Seeking Flame, Meatsaw (Annihilation), Sever, Chainwhip, Infernal Strike, Flesh Hook | 3,870 | 3,630 |

The gear is for Agility and Strength. A Hellfire Knight also wants Intellect, which the test character has little of.

## For players to check

- A training dummy log against the sim for the same build, the Greater Imp's swings above all.
