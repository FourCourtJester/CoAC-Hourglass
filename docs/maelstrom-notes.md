# Maelstrom: notes

Maelstrom is Stormbringer (class 16) spec 14, a caster that channels Stormflow and weaves Brine and Torrential Wrath
into it. It runs on the generic player (`sim/coac/generic`). Its own code is in `sim/stormbringer/maelstrom.go`,
and every spec-tree talent's status is in `sim/stormbringer/coverage.go`. It is **Alpha**: built from the spell
export and the server scripts, not yet checked by players.

## The rotation

The default rotation is the server's rules for spec 14 (`CoARotationData.h`), in order:

1. Discharge below 40% mana, then Torrential Wrath at 40 Static or more.
2. Charge, Stormflow, Shock (Brine with Tempest Sovereign), Call Lightning (Torrential Wrath), Brine.
3. Body of Lightning, Invigorating Winds and Cloudburst; then Stormcloud, Eye of the Storm, Deluge and Drown.
4. The utility spells, Conjure Storm and the wand; Electrocute last.

Brine has a 2.5 sec cast and no cooldown, so the rules never get past it to the cooldowns: Stormcloud, Eye of the
Storm, Deluge, Drown and Stormfury are never cast. Players can move them up in the rotation editor. Numbers are below.

Rules whose spell does nothing in a fight are left out. Windride 804724 is a 5 sec cast that only summons a party
member, and the rules list it above the wand, so a character short on mana would stand casting it. The check is
`Spell.OutOfFight` in `sim/coac/assist.go`: every effect is a summon, a resurrection, an item, a learned spell or
the like.

## Stormflow

Stormflow and Discharge each ask for 20 Static. At level 60 the server's table of costs doesn't list them, but both need an
aura it only puts up from 20 Static.

The server plays Stormflow (567555 → 572866) as a channel (`AscensionStormbringerStormflow.cpp`, and
`Unit::CanCastDuringChannel`). The sim plays it as a dot on its target and a channel aura on the player:

- **Casting through it:** only Shock and Brine, and Electrocute with Storm Synergy 578300, cast without
  ending it, and they cast instantly. Any other cast ends it, as on the server. The sim doesn't flag it as a
  channel, because the APL waits out a channel.
- **Utility spells:** the rotation's spells that deal no damage (buffs and utility) wait while it's up.
  Otherwise a buff the rules list above Stormflow would end it every time.
- **Unbridled Flow 578299:** Brine and Shock deal 15% more while channeling.
- **Prodigy of Lei Shen 560023:** Stormflow can crit. Its crit chance is taken when it starts.

## Conductive

Conductive 92098: Brine and Shock grant a stack (567573), and Torrential Wrath casts Conduction 567560 while it's
up. Each stack adds to Conduction, to Deluge (Voltaic Mastery 706661) and to Electrocute (Hydromatic 300619).
Shockingly Powerful 572310 also casts Conduction on a Torrential Wrath crit.

**Torrential Wrath and Deluge take the stacks off.** Since live-2026-12-17, a Torrential Wrath or Deluge hit while Conductive is up casts Conduction, then spell_proc 567559 (100 ms cooldown) removes the stacks (567577, then 570039) 100 ms later. Conductive itself stays, and Deluge casts Conduction only while it's up. Each Conduction gets the stacks the Brines and Shocks since the last Wrath or Deluge put back.

## The cooldowns

| Spell | How the sim plays it |
|---|---|
| Drown 572764 | 60 sec. At the end of its 8 sec, a blast (806408) of its third effect's value and spell power, plus 80% per stack of Drowning (806406, 20% more with Bursting 806397) on the target, which it spends. Each Conductive stack gained while Drown is up adds a Drowning stack. Undertow 705666 adds crit to the blast and Washed Away 807657 cuts the cooldown, both through the spell modifiers |
| Flow of Wrath 801855 | +15% crit while Drown is on the target. The sim fights one target, so it is crit on the player |
| Deluge 807716 | No cooldown; costs 50 Static |
| Eye of the Storm 807585 | A zap each tick, a blast on the last |
| Stormcloud 801859 | 60 sec, 15 sec: the target takes more damage from the character's spells, not its auto attacks |
| Stormfury 532751 | 90 sec, 20 sec: a strike (532753) each period |
| Charge 804826 | The next spell with a cast time casts faster |

## Other talents

- **Kinetic Energy 806409:** Torrential Wrath and Deluge grant a stack of 806410: +2% crit per stack, 12 sec.
  A new stack doesn't refresh the duration.
- **Lethal Current 705663 / 707797:** Electrocute +30 / 60% crit chance below 20% health.
- **Spell modifiers:** Torrential Rage, Disciple of Thorim, Raining and Pouring, Stormcaller and Cloudsurfer are
  played from their spell modifiers. Whirling Maelstrom and Conductor In Charge are stats.
- **Hydro Powered 300616:** 35% more damage from the crits of every school but Physical.

## Answers to hits and crits

The code is in `sim/stormbringer/maelstromprocs.go`.

| Talent | What the sim plays |
|---|---|
| Conduit 806374 | 60% of Frost hits have the target take 15% more from Electrocute for 10 sec, four times at most |
| Unstable 705723 | A direct crit has Stormflow tick a fifth faster for 3 sec. The channel lasts as long, so it ticks more often. The tick under way comes when it would have |
| Static Electricity 524954, Electrified Waters 573436 | A Torrential Wrath crit, or any direct crit on a Drowned enemy, spawns an Electrified Water Elemental for 20 sec. On the server it attacks nothing: all it does is have Drown ready 2 sec sooner as it goes |
| Binder of Storms 707542 | 60% of Conduction's hits summon a Thunder Orb: 10 Static, and an Orb Shock at once and every 2 sec for 16 sec, on three enemies. Each shock has the target take 10% more from Stormflow, six times at most. At most once a second (spell_proc cooldown 1000 ms), and three orbs at a time: a fourth takes the oldest's place (since live-2026-12-17) |
| Spheres of Power 706434 | 25% of the casts whose direct damage lands send a Power Sphere that takes about 3 sec to arrive (the server holds it at least 1000 ms). Triggered spells (the Orb's, Conduction's) and Stormflow don't, and a cast rolls once however many it hits (since live-2026-12-17). There's one at a time |

## The class tree

Maelstrom has the class tree's spells and talents as Lightning and Wind do (`sim/stormbringer/maelstromtree.go`): Storm Ascendance, Thunder King, Body of Lightning, Eye of the Tornado, Storm Chaser, Waterfall and Conjuration Mastery. Predictable Weather is its own: an instant Torrential Wrath every 30 sec. Thunder King has Torrential Wrath strike two more enemies. Its text says three, but the server counts the target among them.

## Numbers

A level 60 test character in cloth with a wand, every talent of both trees, five minutes against a raid boss:

| Build | Before these talents | Now |
|---|---|---|
| The server's rotation | 2,500 | 4,160 |
| The server's rotation, the other choices | 2,680 | 4,390 |
| With Storm Ascendance, Thunder King, Stormcloud and Electrocute first | | 5,730 |
| That, with the better choices | | 6,020 |

The server's rotation has neither Storm Ascendance nor Thunder King. The better choices are Concentrated Static over Altered Course and Prodigy of Lei Shen over Blessing of Lei Shen.

## For players to check

- Whether Conductive stays at ten stacks through a fight, as the server's code says.
- Whether a cast other than Shock, Brine or Electrocute ends Stormflow in game, and whether those three cast
  instantly while channeling.
- Whether the cooldowns at the top of the rotation beat the server's order, as the sim says.
