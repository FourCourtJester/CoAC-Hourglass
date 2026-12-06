# Checking the sim against a dummy fight

A combat log from a real fight on a training dummy, put next to the sim over the same time, shows
where the sim's numbers drift from the server's.

## The fight

1. Export the character with the in-game addon just before the fight, and send the link with the
   log. The check reads it with `COAC_DUMMY_LINK` (below). Without one, it uses the saved build
   in `sim/coac/testdata/ekawa.link`.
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
| `COAC_DUMMY_LINK` | A file holding the character's link, from Masterwork or the in-game addon. Give its full path. |
| `COAC_DUMMY_LEVEL` | The dummy's level. The default is 60. |
| `COAC_DUMMY_ARMOR` | The dummy's armor. The default is 3,750. |
| `COAC_DUMMY_REPORT` | A file to write the tables to, in Markdown. |

The defaults are for the Dynamic Training Dummy. The server sets it to the player's level and
gives it the base armor of a creature of that level. 3,750 is the base armor of a level 60
warrior-class creature. The dummy's class isn't known, so its armor may differ.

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
