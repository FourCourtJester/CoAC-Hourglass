# Necromancer: what the specs share

What the three Necromancer specs play in common: the minions' talents, the class tree, and the numbers from a test character. Each spec's own rotation and spells are in [animation-notes.md](animation-notes.md), [death-notes.md](death-notes.md) and [rime-notes.md](rime-notes.md). The rules come from the server's `AscensionNecromancer*.cpp`, and the tests hold them to the server's own measurements (`conformance/classes/necromancer.json`) where there is one.

## How it's built

- `events.go` is what answers what: a Command, an Animate, any spell, the Necromancer's hits and the minions' hits. What an answer deals starts no other answer, as on the server.
- `army.go` is what the minions have from talents: damage, crit and speed for all of them, or buffs on each.
- `minions.go` has the summons, `minionspells.go` their spells, and `command.go` the Necromancer's orders.
- `classtalents.go`, `animationtalents.go`, `deathtalents.go` and `rimetalents.go` have a function for each talent.

## Numbers

A level 60 test character in cloth with a wand, every talent of both trees, five minutes against a raid boss. The server's rotation is the default one. The better one casts the big Animates, the Champions, Unholy Frenzy and Foul Invocation when they're ready, keeps Raised minions up, and then the spec's own spells with Command: Undead.

| Spec | The server's rotation | Before these talents | A better rotation and choices |
|---|---|---|---|
| Death | 3,920 | 900 | 5,610 |
| Animation | 2,110 | 540 | 4,060 |
| Rime | 2,430 (3,220 with the other choices) | 1,860 (2,270) | 4,790 |

- The server's rotation is measured with the army up at the pull (Life Force, below); the other columns are older, from fights that started without one.
- Mana decides most of it: Overwhelming Force is much better for Death and Animation, whose minions hit often, and Tears of Lordaeron for Rime, which crits.
- The server's rotation for Rime casts no Command and no Army of the North, and raises a Frost Wyrm and Champions for mana it lacks later, so the new talents hardly show there.

## The class tree

| Talent | What the sim plays |
|---|---|
| Overwhelming Force 531128 | 5% of the minions' hits give 2 Runic Power and 2% of maximum mana |
| Tears of Lordaeron 705752 | A direct crit gives 3% of maximum mana and 9% of maximum Runic Power, a periodic one 1% mana |
| Study of Death 704721 | Unholy Frenzy raises five Greater Zombies; the minions' Physical and Frost hits have it ready 0.5 sec sooner, and 1 sec more for an Abomination's or a Colossus' own hit (since live-2026-12-20; before, for any minion's hit while one was up), once a second |
| Frost Runes 705750 | 5% of magic hits give 10% haste for 12 sec |
| Foul Invocation 804371 | For 20 sec, a cloud from the Necromancer and each minion every 2 sec, and 15% more damage from the minions; not its Stamina |
| Putrid Summoner 560595 | 5% crit while every enemy is a Humanoid, in Undead: Assault |
| Create Frozen Reliquary 803772 | Frozen Reliquary 803773, once a fight: 30% of the missing mana. It's in no default rotation |
| The Raises | Abomination and Decaying Colossus (3 Life Force), Crypt Fiend and Banshee (2) |

A Banshee's drain and Command deal what mana they take, and a raid boss has none, so it only swings. Warding, healing and corpse talents do nothing for the damage.

## Undead commands

The minions are under the Undead command switched on in the planner: Undead: Assault 500982, Pacify 500983 or Protect 500985. With none switched on they're in Assault, the one for a fight.

- **Assault** and **Protect** fight alike. Protect's boons are threat and armor, and Putrid Summoner's crit is only in Assault.
- **Pacify** keeps the minions passive: they don't swing or cast, and no Command can be cast (`OnSpellCheckCast`). They're still raised, and March of the Dead still explodes.

## Life Force

Every Necromancer has 3: the 2 that Life Force starts with, and one from Scourge Apprentice Training 680283, a passive learned at level 10. Animation has 5, or 6 with Master Animator. The passive isn't a talent, so the character's spell modifiers don't have it: `trained` in `minions.go` adds it.

Raised minions last until they die, so a fight starts with the army that the rotation raises already up, in the rotation's order, until Life Force is full. To start with other minions, put their Raise first in the rotation.

## Orders

- **Command: Undead** is cast while a minion answers it or a talent does. The server lets it be cast without either.
- **Grave March** costs nothing and has no global cooldown. The minions already attack, but the server rolls what any spell may bring for it (Tundra Warriors, Diabolical, Permafrost), so a rotation with it gets more of those.
- **March of the Dead** sends six corpses that explode. They walk 2.5 yards a second, so from 30 yards the sim has them explode 10 sec after the cast.

## What to know about the server

- **Foul Contagion adds no damage,** a server bug that's filed with its developers. Each Crypt Plague keeps Flesh to Worms on the enemy a second longer, but the server counts a disease's ticks from its first duration, so it stops ticking until it's cast again or refreshed by Virulency. A rotation that waits for it to fall off loses damage.
- **Mindless Fury** gives 1% haste by its text, which doesn't match what the server uses (filed too). The server's data gives 1% to attacks and 10% to casts, and the sim does too.
- **Diabolical**'s stacks last 20 sec, as its text says, not the 30 of its data.

## For players to check

- How long March of the Dead's corpses take to reach the enemy.
- Whether Grave March is used on cooldown in game.
- How many Rotlings and zombies are up over a fight, for Death.
- Whether casts are 10% faster for each stack of Mindless Fury.
