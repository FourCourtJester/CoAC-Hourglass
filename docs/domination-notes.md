# Domination: notes

Domination is Reaper (class 30) spec 57, a tank: Requiem, Soul Strike, Spectral Scythes and Wardens. What it shares with the other Reaper specs, and where the numbers come from, is in [Harvest's notes](harvest-notes.md). The sim plays its damage, and nothing that needs attacks on the character. It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Spectral Scythe 500484 | One for each Reaped Soul, for 20 sec: a swing every 2 sec and a Scythe Sweep every 1.3 sec, with a creature's own strength. Since live-2026-12-20, a Scythe Sweep has 8% of the character's attack power more and never crits, and each scythe sweeps at what a Soul Strike hits, a Spectral Sweep with 8.5% of it that never crits |
| Spectral Warden 805716 | One for 20 sec, or three for 12 sec with Spirit Army. Its swings only: not Spectral Smash 500492 yet |
| Decimation 704193 | Soul Strike's button turns to Decimate after six Soul Strikes, each within 15 sec of the last. It costs nothing and hits up to ten enemies as a Soul Strike does, Jailer's Will and all, as Shadow. One that lands gives a Reaped Soul and a Soul Fragment, and each enemy 5 Runic Power |
| Hard Bargain 300569 | For all of Tormented Souls' 20 sec: without attacks on the character nothing takes its stacks |
| Spirit Culling 301986 | A scythe for 10 sec at times, and Soul Strike's damage while there's any |
| Jailer's Will 524939 | Four tenths of the Strength on Soul Strike, which has 85% of the weapon besides where the data has 75%, and on Decimate |
| Intimidating Presence 560478 | The damage, after Bolstered Form |
| The guardians | Since live-2026-12-20 they hit as often as the character does, and their magic as its spells do with the Reaper Passive. They don't have its expertise |
| Soul Splinters 805719 | With its share of Stamina, which a tank's gear has more of than the test character's |

## The rotation

The default rotation is the server's rules for spec 57 (`CoARotationData.h`). On the test character, in level 60 leather from dungeons and crafting with a two-handed sword, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,330 | 1,150 |
| Every cooldown when ready, Tormented Souls for Hard Bargain, Withering Touch kept up, Spectral Scythe with three Reaped Souls, then Wraithblade, Soulrend, Soul Strike, Reap | 1,660 | 1,500 |

## For players to check

- A training dummy log against the sim for the same build.
- How hard the Spectral Scythes and Wardens hit, and how often a Scythe Sweep comes.
- How often a Spectral Sweep comes, since the server waits for a scythe out of reach.
