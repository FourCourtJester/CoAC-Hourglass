# Checking the sim against a real fight

A combat log from a real fight on a training dummy, put next to the sim of the same character, shows where the sim's numbers drift from the server's. It works for every spec, with pets and minions.

## The fight

1. Take off any buffs, food and flasks from outside the character, so the sim has the same ones.
2. Export the character with the in-game addon: `/mw copy`. Send the link with the log.
3. Delete or rename any old `Logs/WoWCombatLog.txt` in the game's folder. The client adds to the one that's there.
4. Start the log with `/combatlog`.
5. Start at full mana and with no Rage. Stand behind the dummy, so it can't dodge, parry or block, and away from other players.
6. Fight one dummy alone for 3 to 5 minutes. Keep spells that hit an area off any other dummies nearby.
7. Stop, wait 20 seconds, then turn the log off with `/combatlog`.
8. Note the dummy's name and level, its armor if you can find it, whether you started in stealth, and anything that went wrong, such as moving or a death.

Don't put logs in this repository. It's public, and a log names everyone who was nearby.

## Running the check

```bash
go run --tags=with_db ./cmd/coaclog -log path/to/WoWCombatLog.txt -link "<the Masterwork link>"
```

| Flag | What it does |
|---|---|
| `-link` | The character's link, or a file with it |
| `-list` | Lists the log's fights, and stops. A gap of 15 seconds with no damage ends a fight |
| `-fight` | Which of them to read. By default, the longest |
| `-player` | The player to read. By default, the one who wrote the log |
| `-level`, `-armor` | The target's. By default, the Dynamic Training Dummy's: level 60 and 3,750 |
| `-rage` | The Rage the fight began with |
| `-stealth` | `yes` or `no`, whether the fight began in stealth. By default, as the sim has the class |
| `-default-rotation` | Has the sim play the spec's default rotation, and not the log's casts |
| `-report` | A file to write the report to, in Markdown |

The default armor is the base armor of a level 60 warrior-class creature. The server sets the Dynamic Training Dummy to the player's level; its class isn't known, so its armor may differ.

## Reading the report

The sim plays the log's own casts, each at its time or up to three seconds after. Procs and resources fall otherwise in every fight, so it can't make every cast, and its DPS comes out lower than the log's for a class that lives off them. Look at these first:

1. **What the log's hits would deal at the sim's averages.** It leaves out what was cast and when, so it's the fairest single number. A few percent either way can be luck.
2. **The spells listed under it,** whose average hit is 5% or more from the sim's over at least 15 hits.
3. **Crits and misses** in the tables, for spells with many hits.
4. **Auras:** how often each came up, for procs whose chance is off.

Then there's a table for the character's spells, one for the pets' and minions', one for the power each spell gave, and one for auras. Each has the log's number first and the sim's second.

Some numbers can't be compared:

- The log has no line for the Rage that auto attacks give.
- It doesn't say whether a swing came from the main hand or the off hand.
- A pet that was out before the log began is only known in the log of the player it belongs to.
- The sim has names of its own for some minions, and counts a few spells' ticks as no hits. Their average hit shows as "-".
- Buffs that were up before the first damage, and stayed, aren't in the log's auras.

The reader is `sim/coac/combatlog`, for the 3.3.5 client's combat log, and the comparison is `sim/coac/logcheck`. Its test has the sim fight, writes the fight as the client would have, and checks that it comes back the same.
