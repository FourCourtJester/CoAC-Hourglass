# Riftblade: notes

Riftblade is Runemaster (class 32) spec 63: Smolder, Hurricane and Hoarfrost between Runeblades, with a two-handed weapon. What it shares with the other Runemaster specs, and where the numbers come from, is in [Engravement's notes](engravement-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| The weapon | Smolder, Hoarfrost, Hurricane and Fracture need a two-hander. With two one-handed weapons the spec can't cast them |
| Runic Omen 705580 | The Runeblade after each third one deals 30% more, not the third itself, as the server's runs measured |
| Surging Slash 705579 | In Runeblade's place after three of them. It takes no charge and has its own cooldown of 6 sec, and hits each enemy after the first for 5% less |
| Windsage 705568 | 75% of each of the next three Runeblades again |
| Leyfrost 712308 | A crit of Hoarfrost has the next Smolder or Primordial Blast count Frost Spectre, as if the target were frozen. Raid bosses can't be frozen otherwise |
| Waveforged 705565 | Fracture and the Palm Sigils for the 4 sec after Hurricane: four casts |
| Earthen Codex 707460 | Three sure crits after a Palm Sigil |
| Genesis 500501 | Half of everything the character deals to the target in 8 sec |
| Turbulence 705575 | Every spiral keeps hitting the enemies in it, six at once at most |
| Warpdagger 500287 | Only its throw, for Spellfire Runes: the dagger lands behind the boss |
| Rift Clones 707463 | Not played: they run off in random directions |

## The rotation

The default rotation is the server's rules for spec 63 (`CoARotationData.h`), which never cast Zenith, Convergence, Power Engraving, Primordial Fury, Phase Out, Fracture, Turbulence or a Palm Sigil. On the test character, in level 60 leather from dungeons and crafting with a staff, Runic Tattoos: Water and Etching of the Leylines, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 3,470 | 3,500 |
| Every cooldown, Phase Out and Hurricane apart from each other, Palm Sigil: Fire and then Fracture after each, Hoarfrost kept up, Turbulence, Smolder, Runeblade, Primordial Blast, Glacial Rune, Elemental Burst | 7,470 | 7,530 |

Without Palm Sigil: Fire it deals about 5,400. **The sigil is worth a closer look in game**: it deals 120% of a Fracture again, twice with Elements of Fury, each a sure crit with Earthen Codex, and the server scales that copy by PvE Power a second time.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Palm Sigil: Fire deals a Fracture's damage again as often, and as hard, as the sim has it.
- How many Fractures fit after a Hurricane.
