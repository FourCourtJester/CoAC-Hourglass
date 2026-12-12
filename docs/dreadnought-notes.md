# Dreadnought: notes

Dreadnought is Cultist (class 25) spec 96, a tank that throws its shield. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/cultist`, mostly `dreadnought.go`. Every talent's status is in `sim/cultist/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionCultist*.cpp`), not yet checked by players.

Insanity, the tuning auras, the coefficients, the Presences, the tentacles and the class tree are shared with the other specs: see [corruption-notes.md](corruption-notes.md).

## What the sim measures

The damage Dreadnought deals to a boss that doesn't hit back. Nothing attacks it, so it never avoids, blocks or absorbs, and what those bring isn't played: Bulwark of Horror's charges, Inner Darkness's Insanity, Entropic Retaliation's crit, Void Reaver and Embodiment of Y'shaarj. A tank in a raid has more Insanity and deals more than the sim says.

## The rotation

The default rotation is the server's rules for spec 96 (`CoARotationData.h`): Twilight Shieldtoss, then shields, control, Tentacle of Y'shaarj and Dreadfall. It never casts Blade of the Empire, Dreadnought, Satiate or a Presence. Hammer of Twilight and Gaze of C'Thun are at the bottom, under Sanity Tap.

On the test character, with a plain shield (Aegis of Stormwind) and every talent, the default deals about 280 DPS. With Blade of the Empire and Gaze of C'Thun moved up, Satiate below 40% mana, a Presence, and nothing that spends Insanity, it deals about 1,010.

Insanity is worth keeping: each point makes Twilight Shieldtoss stronger and, with Deep Secrets, the instant spells cheaper. Hammer of Twilight and Entropic Slam spend it for less than they bring (about 880 DPS with Hammer in that rotation), and Dreadnought empties it when it ends (also about 880), so in the sim it's worth its absorb, not its damage.

## The spells

| Spell | How the sim plays it |
|---|---|
| Twilight Shieldtoss 524876 | 8 sec, 3 enemies, 1% more for each point of Insanity. It rolls as a ranged attack and needs a shield |
| Dreadnought 567524 | At 80 Insanity, 45 sec cooldown, 20 sec: 20% more damage (Strength of the Black Empire with Blessing of Y'Shaarj). All the Insanity goes at the end |
| Tentacle of Y'shaarj 802044 | A slam when it comes and with each Gaze of C'Thun: the Cultist's Stamina in Physical damage, less armor |
| Dreadfall 806175 | Half of attack power, once, on the target |

## The procs and passives

| Talent | How the sim plays it |
|---|---|
| Deep Secrets 582307 | Instant Cultist spells cost 1% less for each point of Insanity |
| Wavering Hope 560502 | Over 60 Insanity, a quarter off the cooldown of Shieldtoss and Gaze of C'Thun |
| Eldritch Bastion 560091 | 5 or 10% of Shadow hits ready Shieldtoss |
| Eldritch Force 681474 | Every fifth ability crit turns the next Gaze of C'Thun into 680576, with 30 Insanity. Gaze's own cooldown carries on |
| Eldritch Entities 681425 | An ability crit summons a Manifestation of Y'shaarj for 10 sec: 5 swings, each 30% of the main hand's damage |
| Void Strikes 680609 | The gear's defense rating, added to Blade of the Empire and Entropic Slam |
| Dreadful 680579 | The gear's dodge and parry rating as crit rating; crits take 2 sec off Dreadfall and Dreadnought |
| Malignant Armor 680569 | 1 attack power for each 50 armor |
| Eldritch Strength 680600 | 25% more from Hammer of Twilight and Entropic Slam, and twice the threat (the server's 100%, not the data's 15%) |

## For players to check

- A training dummy log against the sim for the same build, above all for the 11% and 12% tuning auras.
- Whether a tank standing in melee can use Dreadfall on cooldown. Its data asks for 8 yards. The sim lets it.
- How hard a Manifestation of Y'shaarj hits. The sim leaves out the creature's own attack power, which the data hasn't got.
- Whether Gaze of C'Thun's cooldown runs on while Eldritch Force replaces it.
