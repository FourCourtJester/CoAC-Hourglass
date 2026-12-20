# Boltslinger: notes

Boltslinger is Witch Hunter (class 15) spec 10: a crossbow, and Rage for Witchbane and Damnation. It shares its code, its Rage, traps and Tonics with [Inquisition](inquisition-notes.md); start there. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Witchbane 574320 | A channel of five shots, the first at once, in 2 sec with Rapid. Auto Shot goes on |
| Arbalest Mastery 706240 | 15% for each shot before it, ten at most, for as long as the next comes within 4 sec, as the server has it against a creature. So it carries on into the next Witchbane |
| Heartseeking Bolt 807284 | Rage for what it deals, as a swing's. Bounty Hunter's bolt goes off as it lands |
| Damnation 520217 | Under 35% health or with Slinging Bolts. All the Rage past its cost adds 30 damage and 1.5% of the ranged attack power each, counted in whole points |
| Bolt and Dash 520670 | Every 45 sec: the server has Dead and Gone's shorter cooldown for Pavise alone |
| Silver Bolts 804026 | For Shadowblast too, as the server has it. Doubled against demons and undead, and what Shadow Trap holds |
| Twilight Frenzy 805751 | A channel of ten shots, twenty with Everything You Have, each at twelve enemies near as the server has it outside a battleground. Auto Shot rests |
| Boltslinger 92091 | From Auto Shot too, and its shot brings no other |
| Auto Shot 75 | Rage for what it deals, as a swing's but with no weapon speed in it: about four for a shot of 250 at level 60 (`Unit::DealDamage`, live-2026-12-19.2) |

## The rotation

The default rotation is the server's rules for spec 10 (`CoARotationData.h`). They cast Damnation after Witchbane and Darkslayer, which leaves it no Rage or time. On the test character, in level 60 leather from dungeons and crafting, with a 3 sec crossbow and every talent, against a demon:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,470 | 2,370 |
| Slayer's Mark, Holy Water Tonic and Surging Tonic in turn, Caltrops, Dark Regeneration and Bolt and Dash on cooldown, then Heartseeking Bolt, Damnation, Tormentor kept up, Witchbane, Darkslayer | 3,160 | 3,200 |

Against a humanoid the second one does 2,680.

These were measured before Auto Shot gave Rage. With it, the default's first choice does 2,820.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Arbalest Mastery carries on from one Witchbane into the next.
