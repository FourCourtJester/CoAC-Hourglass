# Infinite: notes

Infinite is Chronomancer (class 22) spec 32, a caster of Chromatic damage, most of it over time. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/chronomancer`, which the other Chronomancer specs share ([Artificer](artificer-notes.md), [Time](time-notes.md)). Every talent's status is in `sim/chronomancer/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionChronomancer*.cpp`), not yet checked by players.

The base damage of every spell, the proc chances and the ticks of Decomposition, Timerend, Melt Reality and Unmake, with haste and without, match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/chronomancer.json` in the server's source). `values_test.go` and `periodic_test.go` hold the numbers.

## What every Chronomancer spec shares

### Coefficients

Discordance, Timerend, Arc Collision and Epoch got their spell power in server updates of December 8 and 9, 2026. Melt Reality and Decomposition have no spell power at all. Timerend's last rank is level 52, so it keeps 58/60 of its coefficient (`Unit::CalculateLevelPenalty`).

### No partial resists

Every Chromatic spell but the copies has `SPELL_ATTR5_NO_PARTIAL_RESISTS`: it hits or misses, and the boss never resists a share of it. The wand attacks of Artificer are Arcane, and are resisted as usual.

### Damage over time

Each spell has a rule of its own (`chronomancer_hasted_periods`), so the sim's dot is only the debuff and `periodic.go` deals the ticks.

| Spell | Ticks |
|---|---|
| Unmake 574345 | As it lands, then every 0.25 sec for 1.5 sec: 7. Cast again before it's over, the ticks go on at the same pace, so a cast faster than 1.5 sec loses some. Haste shortens the whole thing only with Gift of the Timeways |
| Timerend 572578, Melt Reality 572835 | Haste at the cast shortens the time between ticks, never the duration |
| Decomposition 802597 | The first tick after 4 sec, each one sooner than the last, the last ones 1.3 sec apart: 10 in 21 sec, more with haste |

### The class tree

Impeccable Timing, Unmaker of Realities, Ahead of the Game, Unearthed Pools and Gravity Bomb are played. Ahead of the Game counts two instances of damage a second at most, so its 60 spell power comes every 5 sec at best. The rest are stats, modifiers, or nothing the sim measures.

Time Out! 803897 gives 15% of maximum mana and 5% more every half second, 75% in all, in a 6 sec stasis in which the character can do nothing. Only Time's default rotation casts it.

A Wisdom, Accelerate and Infinite Shield go on allies. The sim has none, so a cast is only its mana and its GCD, and none is cast again while it's up.

## The rotation

The default rotation is the server's rules for spec 32 (`CoARotationData.h`). Three things hold it back, which players can fix in the rotation editor:

- **No Incarnation of Chaos.** No rule casts it.
- **Chromatic Shard at once.** The rules cast it whenever it's ready, a 3.5 sec cast with no stacks. Ten stacks make it instant, with 60% more damage and crit chance.
- **Mana.** Unmake takes it all, and Time Out! isn't in the rules. Melt Reality, at 23% of base mana, is then often out of reach.

On the test character, in level 60 cloth from dungeons and crafting and with every talent, the default deals about 1,020 DPS. With Incarnation, Past Mistakes, Hasten and Time Out! at the top, it depends on the choice between Chaos Fusion and Pure Chaos, and on how many stacks Chromatic Shard waits for:

| Chromatic Shard at | Chaos Fusion | Pure Chaos |
|---|---|---|
| No stacks | 1,690 | 2,460 |
| 5 stacks | 1,720 | 2,850 |
| 8 stacks | 1,720 | 3,090 |
| 10 stacks | 1,720 | 3,270 |

Pure Chaos gains from holding the stacks because Time Loop's shards use them without spending them.

## The spells

| Spell | How the sim plays it |
|---|---|
| Chromatic Shard 567544 | Each stack of 503829 takes 10% off the cast, and adds 6% damage and crit chance with Unearthed Power. The hit is rolled with the stacks, then they go |
| Incarnation of Chaos 570067 | 15% damage, and Chromatic Shard is ready now and after the next one |
| Melt Reality 572835 | The enemies near its target take 20% of every tick the character's own Melt Reality deals it (40% during Incarnation with Chaotic Time) |
| Discordance 582760 | Its target and 3 more, 6 with Timelost Power |
| Gravity Bomb 801281 | Explodes after 6 sec (3 with Chaos Omen) on everyone near |

## The procs

| Talent | On | What |
|---|---|---|
| Infinite Power 92118 | Casting a damage spell | 10% off what's left of Timerend's, Chromatic Shard's and Melt Reality's cooldowns, its own fresh one too |
| Anomaly Spikes 503825 | Periodic damage, 15% (20% with Erasion) | Anomaly Spike 503826, a stack of Chromatic Shard each time it hits |
| Shifting Chaos 706059 | Chromatic Shard and Anomaly Spike, once a second for both | 20% of the damage again on up to 8 enemies, the target among them |
| Aeon Rend 583248 | Chromatic Shard, 25% | Another at once, and its cooldown gone. The second can't do it again |
| Pure Chaos 807569 | Damage during Incarnation, 10%, not during a Time Loop nor within 3 sec of the last one's start | Time Loop: a Chromatic Shard at once and one a second for 3 sec, and no other cast |
| Infinite Keeper 806312 | Unmake on a target with Timerend | A 6 sec vortex. An enemy takes the ticks of one at a time |
| Null Orbs 572722 | Periodic crits, 20% | For 8 sec, a crit of Chromatic Shard or Anomaly Spike is multiplied by 1 + its crit chance, twice at most |
| Chaotic Time 583245 | Periodic damage | 1 sec off Incarnation of Chaos |
| End of Time 704490 | Mind Melt, a stack each time Melt Reality's own 4 sec beat comes (3 with Crown of Power) | 6% more periodic damage from the character for each of 5 stacks |
| Chronological 592008 | Every 20 sec | The next Discordance is instant, and always crits with Excruciating Discord |
| Gift of the Timeways 704487, Paradox 680946 | Melt Reality | 10 sec of haste for Unmake; the next Unmake is instant and free |
| Time Means Nothing 572357 | Any Chromatic Shard, Time Loop's and Aeon Rend's too | The target takes 10% more spell damage, 30 sec |
| Unmaker of Realities 706107 | Direct hits during Hasten, 25% | 30% of the hit again |

An Anomaly Spike counts as a spell the character cast for what procs from it (`SPELL_ATTR3_NOT_A_PROC`); Time Loop's and Aeon Rend's shards don't.

The damage that's a share of another hit (Shifting Chaos, Melt Reality's copies, Hasty Strike) takes no modifier, resist or crit of its own. Since the server's update of December 19, 2026, Shifting Chaos and Melt Reality's copies keep the scaling of the hit they copy (`AscensionInheritsPowerScaling`), so PvE Power doesn't scale them again; Hasty Strike does too since the update of December 20.

## What raid bosses take away

Bosses can't be slowed or rooted. So Black Hole does nothing, and neither does Clasp of Infinity, nor End of Time 807690 and Eternity, which need it to hold.

## Not played yet

- The flight of Chromatic Shard and Anomaly Spike: they land as they're cast.

## For players to check

- A training dummy log against the sim for the same build, above all for Time Loop: how many Chromatic Shards one throws (the sim has four) and whether they leave the stacks alone.
- Whether Shifting Chaos hits the target itself, or only the enemies around it.
- Whether Infinite Power shortens the cooldown of the spell that's just been cast.
