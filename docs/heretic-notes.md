# Heretic: notes

Heretic is Cultist (class 25) spec 40, a healer that fights in melee. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/cultist`, mostly `heretic.go`. Every talent's status is in `sim/cultist/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionCultist*.cpp`), not yet checked by players.

Insanity, the tuning auras, the coefficients, the Presences, the tentacles and the class tree are shared with the other specs: see [corruption-notes.md](corruption-notes.md).

## What the sim measures

Its damage, as for Grovekeeper. Much of Heretic's healing is a share of that damage (Abyssal Covenant, Blade of Yogg-Saron, Shadow Pennant, Saronite Blessing), but the site has nowhere to show healing yet, so none is worked out, and the talents that only heal say so on the Talents tab. A higher number here isn't by itself a better healer.

## It fights with its weapons

Heretic's main stat is Intellect, which the generic player reads as a spec that stands back and shoots. Its strikes, and the talents that run on its swings and melee crits, say otherwise, so `swingWeapons` gives it its melee auto attacks.

## The rotation

The default rotation is the server's rules for spec 40 (`CoARotationData.h`). Most of it is shields and heals, and it casts neither Malevolence nor Blade of the Empire by name; Malevolence comes in as the server's fallback.

On the test character, with every talent, the default deals about 660 DPS, and about 760 with Blade of the Empire, Hammer of Twilight and Herald of the Depths added and a Presence.

## The spells

| Spell | How the sim plays it |
|---|---|
| Malevolence 500714 | A melee strike with a 1.5 sec cast, 10 Insanity |
| Eldritch Eye 802049 | 3 (5 with Saronite Mind) instant Malevolences that always crit |
| Herald of the Depths 520326 | At 80 Insanity, 20 sec: 15% more from Cultist spells and melee. 20% crit chance and 5 sec less with Blessing of Yogg-Saron. All the Insanity goes at the end |
| Hand of Yogg-Saron 704476 | 5 Insanity a second for 15 sec with Horrific Revelations. The ally's 15% damage isn't in the sim |

## The procs and passives

| Talent | How the sim plays it |
|---|---|
| As The Prophecy Foretold 504642 | Melee crits give a charge of Blade of the Empire and 5% of base mana |
| Saronite Blessing 301262 | Melee crits bring 25% melee haste for 10 auto attacks or 15 sec |
| Forbidden Strength 301258 | 10% crit for Blade of the Empire during Herald |
| Power of Yogg-Saron 806264 | Attack power of 2.5 times the gear's spell crit rating |
| Shadow Training 805607 | No misses, dodges or parries, from the character sheet |

## For players to check

- A training dummy log against the sim for the same build. Its tuning auras are 12% damage for the class and 20% less healing for the spec.
- Whether Hand of Yogg-Saron gives 5 Insanity a second or 10. The server's own test notes say its aura ticks on both the ally and the Cultist.
- What a Heretic casts between heals: the default rotation is a guess at that.
