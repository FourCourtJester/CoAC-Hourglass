# Checking the sim against a dummy fight

A combat log from a real fight on a training dummy, put next to the sim over the same time, shows
where the sim's numbers drift from the server's.

## The fight

1. Fight on Ekawa in the gear that matches her Masterwork link (`sim/coac/testdata/ekawa.link`).
   If anything has changed, send a new link with the log.
2. Take off any buffs, food and flasks the sim doesn't have. The sim's Ekawa has none, so a
   fight with none is the cleanest match.
3. Start the log with `/combatlog`. The client writes `Logs/WoWCombatLog.txt`.
4. Start at full mana and 0 Rage. Stand behind the dummy, so it can't dodge, parry or block.
5. Fight one dummy alone for 3 minutes. Keep Seismic Wave, Earthquake and Geode Barrage off any
   other dummies nearby.
6. Stop, wait 20 seconds, then turn the log off with `/combatlog`.
7. Note:
   - the dummy's name and level, and its armor if you can find it;
   - what you pressed, and in what order;
   - anything that went wrong during the fight, such as moving, a missed key or a death.

The log can hold more than one fight. A gap of 15 seconds with no damage ends a fight, and the
check uses the longest one.

## Running the check

```bash
COAC_DUMMY_LOG=path/to/WoWCombatLog.txt go test ./sim/primalist/grovekeeper -run TestDummyLog -v
```

The check also reads these settings:

| Setting | What it does |
|---|---|
| `COAC_DUMMY_PLAYER` | The player to read. By default, the one who wrote the log. |
| `COAC_DUMMY_LEVEL` | The dummy's level. The default is 63. |
| `COAC_DUMMY_ARMOR` | The dummy's armor. The default is the raid boss armor. |
| `COAC_DUMMY_REPORT` | A file to write the tables to, in Markdown. |

The check prints three tables, each with the log and the sim side by side:

- **Spells.** Casts, landed hits, crit rate, the share that missed (misses, dodges and parries),
  the average hit and DPS. The sim's numbers are the average over 200 runs.
- **Gains.** The Rage and mana each spell gave.
- **Auras.** How often each aura came up and how long it stayed up.

Some numbers can't be compared:

- The log has no line for the Rage that auto attacks give.
- It doesn't say whether a swing came from the main hand or the off hand.
- The sim doesn't count Earthquake's ticks as hits. Its average hit shows as "-".

The reader is `sim/coac/combatlog`. It reads the 3.3.5 combat log format.
