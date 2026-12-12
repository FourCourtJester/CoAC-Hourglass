# Animation: notes

Animation is Necromancer (class 23) spec 35, which fights through its minions: it raises and animates Undead,
commands them, and fills with Blight and Lichfrost. It runs on the generic player (`sim/coac/generic`). Its own
code is in `sim/necromancer/animation.go` and `sim/necromancer/minions.go`, and every spec-tree talent's status
is in `sim/necromancer/coverage.go`. It is **Alpha**: built from the spell export and the server scripts
(`AscensionNecromancer*.cpp`), not yet checked by players.

## The rotation

The default rotation is the server's rules for spec 35 (`CoARotationData.h`), in order: Harvest Plague, the
Animates (Skeletal Archers, Plaguefather, Graveyard, Frost Wyrm), Unholy Frenzy, Command: Undead at 30 Runic
Power, Death's Due, Blight, Lichfrost, then the Raises, Glacial Tap, the Champions and the rest.

- The test character runs out of mana by about 14 sec (a 3063 mana pool, 2.4 mana every 2 sec), so it raises
  little after that. Its DPS (about 280) says more about the character than the spec.
- Command: Undead is rarely cast: Harvest Plague spends Runic Power before it reaches 30.
- Animate: Bone Wraith isn't in the server's rules; put it in the rotation to raise one.
- Crypt Swarm isn't simmed, so it deals no damage when the rotation reaches it.

## Minions

Each summon raises minions of a NecromancerSummons entry. The sim makes, when the character is built, as many of
each as can be up at once, as pets.

- **Count:** the summon spell's effect value with its EFFECT1 modifiers, as the server's EffectSummonType: 3
  Skeletal Archers, 5 with Skeletal Artillery.
- **Duration and cooldown:** the spells' own, with their modifiers (Summoning Prodigy, Runic Animation).
- **Life Force:** Raised minions (Ghouls, Greater Skeletal Warriors) take Life Force: 2, one more from Scourge
  Apprentice Training (680283, which every Necromancer learns at level 10), and one more each for Summoning
  Adept, Summoning Expert and Master Animator (their MAX_AURA_STACKS modifiers on Life Force). A Raise
  isn't cast when the minions up already fill it; the server would evict the oldest instead.
- **Scale:** each minion takes the Necromancer's stats as the server's Scale: attack power of 0.4 times their
  Intellect and spell power, by its Life Force cost; their hit and crit; their cast speed as its attack speed.
  Its weapon deals level × cost to 1.5 times that, every 2 sec. Its spells take the Necromancer's spell power
  and Intellect by the server's coefficients, and the Necromancer's spell modifiers.
- **Timers:** a minion's spells come on the server's fixed event timers (its attack at 2 sec, then every 3 sec),
  so haste speeds only its auto attacks.
- **Haste:** Unholy Frenzy (its aura on the summons) for its duration, and the passive summon auras of Grave
  Mastery and Depravity (EffectAscensionApplyAuraToSummons: melee haste 138 and 192, cast speed 216) always.

| Minion | What the sim plays |
|---|---|
| Skeletal Archer | Skeletal Arrow on its timer and on Command |
| Ghoul | Swings; its Command (the healing to the Necromancer isn't simmed) |
| Greater Skeletal Warrior | Swings; its Command |
| Bone Wraith | Swings; Bonestorm at 1 sec, then every 10 sec, and on Command |
| Tomb King | Swings; Putrid Claws: while it's up (20 sec from its raise), every minion's hit adds 10% as Plague damage |
| Plaguefather | Swings; every hit emits Zombie Plague |
| Frost Wyrm | Frost Wyrm Breath every 2 sec |
| Gravebound, Spellbound and Icebound Champions | Swings and Zombie Plague; only the Icebound has its own attack |
| Graveyard | A tombstone: the Necromancer's Graveyard bolt every 3 sec |
| Skeletal Rogue | Swings; on Command, 2 to 5 swings, 5 below 35% health (Death's Raise) |
| Abomination | Swings; Zombie Plague on Command (3 Life Force) |

Command: Hook and Phylactery are never cast: they deal no damage.

## Notes on the model

- Putrid Claws is a window on all the minions from the Tomb King's raise, not an aura on each.
- The tombstone's own summon (542065) is ignored.
- The Necromancer's Graveyard bolts are the Necromancer's spells, so they proc the Necromancer's gear (the test
  character's Shadowhide Strike).
- Corpse Wagon's 3% reaches the Necromancer's damage (the shared raid aura code); whether it reaches the minions
  isn't simmed.
- The minions' damage multipliers from the server's Factor() aren't simmed.

## Not played yet

| Talent | What it needs |
|---|---|
| Depravity 638403 | Its haste is simmed; Bone Club from crits isn't |
| Bone King 707175, Deadly Bond 704724, Forbidden Technique 561215, Underking 704701 | Procs from Command spells |
| Mindless Fury 805674 | Haste from Animate and Command casts |
| Scourge Disciple 531126 | Haste for each Skeletal Archer up |
| Sepulchral Might 706472 | Spell power from the Raised minions' Stamina |
| Ghoul Mastery 503740 | Frenzied Ghouls |
| Unrelenting Army 705747 | Lesser Zombies from Harvest Plague |
| Plague Horde 802986 | Minion damage may cast Plague Horde |
| Fetid Mark 706948 | Skeletal Warriors' damage taken from Shadow damage |
| March of the Dead 707007, Long March 704717 | The marching dead |
| Animate: Bone Construct 531130 | The Bone Construct |
| Army of the Dead 525600, Chomp 707283 | The Ghouls' haste with one Abomination up; Chomp from crits |
| Crypt Keeper 560596, Unrelenting 704718, Diabolical 704723 | Crypt Swarm |
| Summoner 706953, Putrifier 302923 | Sacrifice Undead, Ghoulify and Mass Grave |

No damage in the sim: Anti-Magic Shell 504866, Summoning Ritual 805038, Plague Protection 570046, Flesh Symbiosis
301207.

The class tree's talents use the spec map's status, except Glacial Tap, Death's Due and Animate: Frost Wyrm,
which Animation's code plays, and Command: Hook and Phylactery, which it never casts.

## For players to check

- How much of Animation's damage is the minions' in game, and the Skeletal Archers' share of it.
- Whether a minion's swing and spell damage match the sim's Scale (weapon damage, attack power from Intellect and
  spell power).
- Whether Grave Mastery and Depravity's haste and Unholy Frenzy reach every minion.
- Whether a Raise at full Life Force evicts a minion, and which.
- Whether Corpse Wagon raises the minions' damage.
