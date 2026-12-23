# Death: notes

Death is Necromancer (class 23) spec 34, which fights with diseases: Flesh to Worms, Plague of Undeath and
Lichplague tick, Crypt Swarm channels, and Crypt Plague stacks from both. It runs on the generic player
(`sim/coac/generic`). Its own code is in `sim/necromancer/death.go`; the minions it raises are Animation's
(`sim/necromancer/minions.go`), and every spec-tree talent's status is in `sim/necromancer/coverage.go`. It is
**Alpha**: built from the spell export and the server scripts (`AscensionNecromancer*.cpp`), not yet checked by
players.

## The rotation

The default rotation is the server's rules for spec 34 (`CoARotationData.h`), in order: Unholy Frenzy, Flesh to
Worms, Plague of Undeath and Lichplague when they're off the target, Death's Due below 25% health, Command: Undead
at 30 Runic Power, Virulency while Lichplague is up, Crypt Swarm, Lichfrost, then the Raises (Skeletal Rogue,
Abomination), Graveyard, Glacial Tap, the Champions and the rest.

- The fight starts with three Skeletal Rogues up, the first Raise in the rules. Their swings, and the 2 to 5 more on each
  Command, bring back mana with Overwhelming Force.
- The test character still runs out of mana in a long fight (a 3063 mana pool; Crypt Swarm costs 17% of base mana a
  channel). Its DPS says more about the character than the spec.
- Harvest Plague is last in the server's rules, so the rotation rarely reaches it.

## Spells

| Spell | What the sim plays |
|---|---|
| Flesh to Worms | Its ticks can crit at the spell crit, and give Runic Power (Parasitic Infestation); hasted with Rotting Flesh |
| Plague of Undeath | Its ticks, hasted |
| Lichplague | Its ticks, more for each Necromancer disease on the target |
| Crypt Swarm | A channel: each tick hits for its first effect's value in Shadow (800343) and gives Runic Power (800344, with Swarmer) |
| Crypt Plague | A disease of stacks: its ticks scale with the stacks, up to its most (more with Withering) |
| Virulency | No damage: refreshes the diseases on the target, keeping their damage; needs a disease on the target |
| Harvest Plague | Its ticks, more as the target's health falls (the server's Factor: × (2 − health)) |

Crypt Plague's stacks come from Crypt Swarm's hits (one) and Lichfrost's (two) with the Crypt Plague talent, from
crits with Plague Revenant, and from Command: Undead with Master of Death. With Foul Contagion each application
keeps Flesh to Worms up longer, with no more ticks for it: the server counts those from its first duration.

## The server's damage factor

The server's Factor() multiplies the Necromancer's damage after the spell's own modifiers. The sim plays it as a
damage-taken modifier on the target:

- Damnation: its Shadow damage bonus doubled below 35% health.
- Plague Science: the diseases and Crypt Swarm deal 125% more below 20% health.
- Fiend: Lichfrost deals 30% more to a diseased target, and its crits have 30% more crit damage.
- Lichplague: its value per disease on the target.
- Waking Crypts: Crypt Swarm 4% more per disease on the target.

The sim's fight has no health: the health is the share of the fight left.

## Talents on Command: Undead and Virulency

- **Master of Death:** Command: Undead applies a stack of Crypt Plague.
- **Festering Decay:** Command: Undead gives its target 10% more damage taken from the magic schools for 15 sec
  (806325).
- **Rot Fetishist:** Virulency gives the Necromancer Rot Fetishist for 10 sec; while it's up, each periodic hit
  of the Necromancer's deals 20% of its damage again as Shadow (573242), which can't crit and takes no modifiers.

## Minions

Death raises Animation's minions, plus two of its own: Skeletal Rogues (Raise: Skeletal Rogue, 1 Life Force)
swing, and on Command swing 2 to 5 times, 5 below 35% health; Abominations (Raise: Abomination, 3 Life Force)
swing, and on Command emit Zombie Plague. With Death's 3 Life Force there's room for one Abomination,
or one Gargoyle, and nothing beside it. See
[animation-notes.md](animation-notes.md) for how a minion is simmed.

## Other talents

| Talent | What the sim plays |
|---|---|
| Expunge 705754, Touch of Death 707113 | A Command on a diseased enemy: 10% more from the diseases for 10 sec, twice or three times |
| Expediting Death 300236 | 5% more from Plague of Undeath for each of those, multiplied |
| Mutation 500342 | For 15 sec, new diseases tick twice as fast, for as long as they last |
| Creeping Crypt 300960 | 25% crit for Flesh to Worms below 35% health |
| Crypt Explosion 500572 | A Command puts Crypt Plague on three enemies, its target among them |
| Infest 803781, Creeping Plagues 572130 | After Virulency, its diseases go on another enemy, or two |
| Pandemic 560798 | Each of the minions' hits has Virulency ready 1 sec sooner |
| Rotting Flesh 574138 | Each Crypt Plague gives the minions 2% damage for 5 sec, ten times at most |
| Parasite Plague 560730 | 5% of hits: for 8 sec, the minions deal 15% of their damage again |
| Putricide's Formula 707001 | 10% or 20% of the minions' hits blast up to three enemies |
| Death Commander 300235 | 10% of periodic hits give 20% spell haste for 8 sec |
| Fleshcrafting 300941 | Unholy Frenzy lasts 5 sec longer, and a Command has it ready 1 sec sooner |
| Muck Summoner 806086, Wormfood 560800 | Two Rotlings from 5% of periodic hits; one from a full Crypt Swarm. They swing, then explode after 5 sec |
| Unholy Erosion 807700 | A Lesser Zombie for 10 sec from 3% of periodic hits |

Raise: Gargoyle 500329 takes all 3 of Death's Life Force. It swings, claws from its timer, and on Command its bile deals half as much again for each disease on the target.

The class tree's talents, and numbers, are in [necromancer-notes.md](necromancer-notes.md).

## For players to check

- How often Crypt Swarm is channelled in game, and whether mana limits it as much as the sim says.
- Crypt Plague's stacks over a fight, and whether Plague Revenant's crits include the diseases' ticks.
- Whether Rot Fetishist's copy counts Crypt Plague's and the other diseases' ticks alike.
- Whether Festering Decay's debuff raises the diseases' damage on the target.
