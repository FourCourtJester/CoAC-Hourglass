# Artificer: notes

Artificer is Chronomancer (class 22) spec 33, a caster that fights with its wand. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/chronomancer`, mostly `artificer.go`. Every talent's status is in `sim/chronomancer/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionChronomancerTime.cpp` and `AscensionChronomancerTalents.cpp`), not yet checked by players.

The coefficients, the damage over time rules, Time Out! and the class tree are shared with the other specs: see [infinite-notes.md](infinite-notes.md).

## The tuning aura

Artificer carries 887055, 21% more damage to creatures (`AscensionClassTuningData.h`). The Chronomancer's class aura and its other specs' auras add no damage. The shared code applies them (`sim/coac/tuning.go`), as it does every class's.

## Wand attacks

A wand attack is the ranged weapon's normalized damage with ranged attack power, and crits for twice as much. Wand Expert turns all the Spirit into ranged attack power. Without a ranged weapon they deal only what's on top.

| Attack | Damage | Notes |
|---|---|---|
| Wand of Time 520707 | The wand + 121 to 140 and 85.7% (3/3.5) of spell power | Always crits the undead and demons. The site's raid boss is a giant |
| Artificer's Wand 561357 | Twice, the wand + 52 | The second a hasted second after the first. Chromatic, so never partly resisted |
| Crystal Cannon 560134 | Twice the wand | Half a second apart. Unleashed again, it starts over |
| Shatter Echo 572417 | 90% of the wand, + 230 and 30% of spell power | The percent leaves the rest alone. Its percent damage modifiers add up, not multiply |
| Singularity Core 804437 | 50% of (the wand + 2) | After Wand of Time, Artificer's Wand, and Shatter Echo with Pulse Driver. Not Crystal Cannon |
| Discovery 806201 | The **main hand** weapon with melee attack power, + 63, 21.2% of spell power, 25% of Spirit and 10% of ranged attack power | The server has a spell of the magic class swing the main hand, whatever its tooltip says |

The auto attacks with the wand are off: any cast stops them, and Artificer always has one.

## Echo Fragments

Up to 5, the class's custom resource. Wand of Time gives one for each hit and Artificer's Wand one for each cast; Caverns of Time, Clocked In and Paradox Cannon add to that.

- **Distortion** spells take them all: Shatter Echo deals 40% more for each, Decomposition 25% more, and Arc Collision lasts 2 sec longer.
- **Continuum** spells take them all too, and last 5 sec longer for each on top of their 5. Aether Compression reads them but doesn't take them. Only one is up at a time. Time Is A Circle and Cheating Time extend them, to their full length at most.

Concentrated Fate raises what each fragment gives by a fifth, the Continuum spells' time too.

## The rotation

The default rotation is the server's rules for spec 33 (`CoARotationData.h`). It has two problems that players can fix in the rotation editor:

- **No Continuum spell.** No rule casts one. Singularity Core is the best for one enemy.
- **Decomposition takes the fragments** Shatter Echo would have used.

The spec runs on its mana: Archaeology gives 3% of base mana for each wand cast, which costs 10 to 14%. On the test character, with every talent, the default deals about 570 DPS. With Singularity Core at 3 fragments and the cooldowns on top:

| Rotation | DPS |
|---|---|
| Shatter Echo at 3 fragments | 940 |
| Shatter Echo at 5 | 990 |
| Paradox Cannon in place of Singularity Core | 750 |
| Reverse Engineering in place of Erode Armaments, with Decomposition to set it off | 1,140 |

These were measured before the server's update of December 20, 2026, which gave Wand of Time spell power, took it off Singularity Core's strike, had Shatter Echo add its modifiers and brought Splitting Time's burst back. On the tests' character, with every talent, the default went from about 645 to 815 DPS; the table isn't measured again yet.

## The procs

| Talent | On | What |
|---|---|---|
| Discovery 500116 | Wand of Time and Artificer's Wand | A stack for each cast. A cast with three strikes again as it hits, and takes them |
| Elder Wand 560129 | Wand attacks but Singularity Core's, 30% | 3% more from Artificer's Wand on the target, 10 stacks |
| Temporal Convergence 807588 | Wand of Time, 40% | Its cooldown gone |
| Wand Mastery 806216 | Wand of Time and Shatter Echo, 25% (35% under Paradox Cannon) | Crystal Cannon |
| Crystal Cannon 806204, Clocked In 706076, Threads of Eternity 806209 | Discordance, on each enemy it hits | Two wand attacks; the next Artificer's Wand instant with a fragment more; a Thread of Eternity |
| Magic Sensitivity 520171 | Shatter Echo's crits | 10% more damage from the character's spells, 8 sec |
| Resonance 706079 | Artificer's Wand and Crystal Cannon, 35% | 1 sec off Hasten |
| Reverse Engineering 520875 | Periodic damage, 15% | 15% haste for 6 sec, and Replenishment: 5% of maximum mana every 5 sec. Another proc starts that wait over |
| Splitting Time 706130 | Artificer's Wand's hits, 33% | A burst of 75% of (the **main hand** weapon with melee attack power + 53), Arcane |

**Thread of Eternity** has the target take 30% more from Wand of Time, which consumes it by the Continuum spell that's up: three strikes of Singularity Core; under Flux Emitter, half the hit again on every enemy near; under Paradox Cannon, 25% more from the next Shatter Echo, added to its other percent modifiers. Neither copy gets PvE Power again. The sim's data has none of those spells, so their numbers are from the server's conformance runs.

## Several enemies

Flux Emitter has the wand attacks strike 2 more enemies (3 with Sporadic Incantations), each for 70% of the one before. Splitting Time gives Crystal Cannon 2 more, each for 75%.

## For players to check

- A training dummy log against the sim for the same build, above all for the 21% tuning aura.
- Whether Arc Collision ticks as it lands. Its spell data says so; its tooltip counts one tick fewer.
- Whether Discovery's strike grows with the main hand weapon.
- Whether the burst of a consumed Thread of Eternity under Flux Emitter hits the target itself.
