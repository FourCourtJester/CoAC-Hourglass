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

- The fight starts with the Greater Skeletal Warriors up (see Standing army), so the test character casts no Raise in it.
  Its mana (a 3063 pool) still runs out in a long fight. Its DPS says more about the character than the spec.
- Command: Undead is rarely cast: Harvest Plague spends Runic Power before it reaches 30.
- Animate: Bone Wraith isn't in the server's rules; put it in the rotation to raise one.

## Minions

Each summon raises minions of a NecromancerSummons entry. The sim makes, when the character is built, as many of
each as can be up at once, as pets.

- **Count:** the summon spell's effect value with its EFFECT1 modifiers, as the server's EffectSummonType: 3
  Skeletal Archers, 5 with Skeletal Artillery.
- **Duration and cooldown:** the spells' own, with their modifiers (Summoning Prodigy, Runic Animation).
- **Life Force:** Raised minions (Ghouls, Greater Skeletal Warriors) take Life Force: 3 for every Necromancer, and one more each for
  Summoning Adept, Summoning Expert and Master Animator (their MAX_AURA_STACKS modifiers on Life Force). A Raise
  isn't cast when the minions up already fill it; the server would evict the oldest instead.
- **Standing army:** Raised minions stay until they die, so a fight starts with those that the rotation raises
  already up: in the rotation's order, until the Life Force is full, with mana full too (`stand` in `minions.go`).
  Hidden lines don't count, a Raise's conditions aren't read, and a rotation without a Raise starts with none.
- **Scale:** each minion takes the Necromancer's stats as the server's Scale: attack power of 0.4 times their
  Intellect and spell power, by its Life Force cost; their hit and crit; their cast speed as its attack speed.
  Its weapon deals level × cost to 1.5 times that, and attack power / 14, both times its attack time: 2 sec, or 3
  for a Decaying Colossus since live-2026-12-20. The server's minions are Creatures to it (Guardian::UpdateDamagePhysical
  hands them to Creature::CalculateMinMaxDamage), and a Creature's weapon damage is times its attack time too, normalized
  or not; the sim had only the attack power times it before. Its spells take the Necromancer's spell power
  and Intellect by the server's coefficients, and the Necromancer's spell modifiers. A minion's Zombie Plague, since
  live-2026-12-20, takes the minion's own spell power instead: a fifth of the Necromancer's Intellect and spell power,
  times the server's SpellPowerWeight for it (0.55 for a Greater Zombie, 1 for the other zombies, 1.45 for a Greater
  Skeletal Warrior, 1.9 for a Tomb King, 2.15 for a Plaguefather, else its Life Force cost).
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
| Abomination | Swings; a stronger Zombie Plague on Command (3 Life Force) |
| Decaying Colossus | Swings every 3 sec; Bone Smash on all enemies 3 sec after a Command (3 Life Force) |
| Crypt Fiend, Skeletal Mage | Their shots, and their Commands (2 Life Force) |
| Bone Construct | Swings; its first one brings a blow |
| Zombies (Lesser, Greater and Harvest Plague's) | Swings; Zombie Plague every 3 sec and on Command |

Command: Hook and Phylactery are never cast: they deal no damage.

## Notes on the model

- Putrid Claws is a window on all the minions from the Tomb King's raise, not an aura on each.
- The tombstone's own summon (542065) is ignored.
- The Necromancer's Graveyard bolts are the Necromancer's spells, so they proc the Necromancer's gear (the test
  character's Shadowhide Strike).
- Corpse Wagon's 3% reaches the Necromancer's damage (the shared raid aura code); whether it reaches the minions
  isn't simmed.

## Talents

| Talent | What the sim plays |
|---|---|
| Bone King 707175 | 15% of Commands make the next Lichfrost or Blight free and instant |
| Deadly Bond 704724 | 30% of Commands make the next one free |
| Forbidden Technique 561215 | A Command has the Animates ready 1 sec sooner |
| Underking 704701 | The tenth Command raises a Greater Zombie and has one of the great Animates ready 15 sec sooner |
| Mindless Fury 805674 | Haste from Animates and Commands, five times at most |
| Scourge Disciple 531126 | 5% spell haste for each Skeletal Archer up |
| Sepulchral Might 706472 | 15% or 30% of the Raised minions' Stamina as spell power |
| Ghoul Mastery 503740 | 15% of a Ghoul's hits make it 40% faster for 10 sec |
| Unrelenting Army 705747 | 20% or 40% of Harvest Plague's ticks raise a zombie for 15 sec |
| Plague Horde 802986 | 10% of a minion's hits give it 10% crit for 5 sec and spread Zombie Plague; a cast rolls once, however many it hits (since live-2026-12-20) |
| Depravity 638403 | Haste; half of the minions' swings that crit deal 40% again as Shadow |
| Fetid Mark 706948 | Shadow hits have the enemy take 1% more from Skeletal Warriors, ten times at most |
| Army of the Dead 525600 | The Ghouls have 10% crit and haste while just one Abomination is up |
| Chomp 707283 | An Abomination's and a Colossus's crits bite again |
| March of the Dead 707007, Long March 704717 | See the shared notes |
| Crypt Keeper 560596, Unrelenting 704718 | Crypt Swarm hits two more enemies for 30% less each; a quarter less time for its channel and its ticks |
| Diabolical 704723 | 10% more from a Crypt Swarm hit for each of up to 15 stacks, one used by each hit |

Summoner 706953 and Putrifier 302923 change Sacrifice Undead, Ghoulify and Mass Grave, which do nothing for the damage.

No damage in the sim: Anti-Magic Shell 504866, Summoning Ritual 805038, Plague Protection 570046, Flesh Symbiosis
301207.

The class tree's talents, and numbers, are in [necromancer-notes.md](necromancer-notes.md).

## For players to check

- How much of Animation's damage is the minions' in game, and the Skeletal Archers' share of it.
- Whether a minion's swing and spell damage match the sim's Scale (weapon damage, attack power from Intellect and
  spell power).
- Whether Grave Mastery and Depravity's haste and Unholy Frenzy reach every minion.
- Whether a Raise at full Life Force evicts a minion, and which.
- Whether Corpse Wagon raises the minions' damage.
