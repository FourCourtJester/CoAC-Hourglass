# Glyphic: notes

Glyphic is Runemaster (class 32) spec 62: a caster whose Elemental Burst and Primordial Blast grant Glyphs, which Glyphic Ruin and Thaumaturgy unleash. What it shares with the other Runemaster specs, and where the numbers come from, is in [Engravement's notes](engravement-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| The Glyphs | Frost, then Flame while Frost is up, then Arcane while Flame is up. All three go at once |
| Unleashed Power 807504 | Ten points of spell power for each Glyph, as the server has it. Frost has no other share of it |
| Glyphic Overload 520099 | Arcane twice as hard, and Flame on two more enemies, with another burn |
| Frigid Fusion | 20% of everything the character deals to the target, 30% with Frigid Elements, released as it ends |
| Runic Obliteration 705560 | In Primordial Blast's place for one cast, even while that is on its cooldown. Each of its three missiles grants a Glyph |
| Manuscription 524952 | The next Thaumaturgy or Glyphic Ruin grants the Chapter of the tattoo switched on in the planner: ten spells that each deal its damage, which has no share of spell power on the server |
| Burned Etching 500476 and Bursting Pulses 300584 | Only with Fire, or with Earth, on the weapon |
| Glyphic Destruction 800758 | Nothing: raid bosses can't be frozen |

## The rotation

The default rotation is the server's rules for spec 62 (`CoARotationData.h`). On the test character, in level 60 cloth from dungeons and crafting with a staff, Runic Tattoos: Water and Etching of the Leylines, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 3,730 | 3,800 |
| Every cooldown, Thaumaturgy and Glyphic Ruin with a Flame Glyph, Primordial Blast, Manuscription, Frigid Blast, Glyphic Overload without a Flame Glyph, Elemental Burst | 4,760 | 4,700 |

## For players to check

- A training dummy log against the sim for the same build.
- How long the mana lasts with Runic Tattoos: Water.
- What a Chapter deals with more spell power.
