# Hourglass: CoA Hourglass Raid Sim

A combat simulator and rotation builder for [Conquest of AzerothCore](https://coa-core.org/) (CoAC)
characters. It's the companion to the [Masterwork Gear Planner](https://fourcourtjester.github.io/CoAC-Masterwork/):
you plan a build in Masterwork, open it in Hourglass, and see how it plays.

**Live at [fourcourtjester.github.io/CoAC-Hourglass](https://fourcourtjester.github.io/CoAC-Hourglass/).**
It's a fan project, not made or endorsed by Blizzard or the CoAC team.

## What it does

- **Opens your Masterwork build.** In Masterwork, press **Sim this build in Hourglass** (or
  **Open in Hourglass**). Hourglass loads that character's class, spec, gear, enchants, talents
  and buffs. You can also paste a Masterwork link straight into Hourglass. Characters you've opened
  are kept in your browser.
- **Builds rotations.** Every CoAC class and spec has a page with a priority list (an *APL*) you
  can edit: which ability to use, and when. Each spec starts from the server's own default
  rotation. Rotations export and import as JSON, so you can share them.
- **Sims the fight.** For specs with sim support, Hourglass plays your rotation against a target
  dummy many times over and reports your DPS, along with a breakdown by ability.
- **Works out stat weights.** It measures how much each stat is worth to *your* build and rotation.
  **Open in Masterwork with these weights** takes them back to the planner, which ranks gear by
  them; import the new link and measure again.

Everything runs in your browser: the sim is compiled to WebAssembly, and there's no server and no
account.

## Where each spec is

| Spec | State |
| --- | --- |
| Primalist / Grovekeeper | Sims (Alpha): abilities, talents, procs and gear on-uses are modelled |
| Primalist / Wildwalker | Sims (Alpha): abilities and talents are modelled; the Spirit Beast pet and the Boons aren't yet |
| Primalist / Mountain King | Sims (Alpha): its damage, with Quake, Earth's Rage, Earthen Avatar, the Three Hammers, Mountain Fury and the proc talents modelled; nothing hits it, so what avoiding attacks brings isn't yet |
| Primalist / Geomancy | Sims (Alpha): Earthshaping, Seismic Tremor, Terrasurge, Lithic Lance, Eruption and the proc talents are modelled |
| Stormbringer / Maelstrom | Sims (Alpha): Stormflow, Conductive, the cooldowns and most talents are modelled; the elementals and orbs aren't yet |
| Stormbringer / Lightning | Sims (Alpha): Static, Arm of Thorim, Electrocutioner, Electrical Charge, Thunder King, the cooldowns and the proc talents are modelled |
| Stormbringer / Wind | Sims (Alpha): Aeroblast, Gale and Updraft, the Air Elemental with Unshackle and Invigoration, and the proc talents are modelled |
| Chronomancer / Infinite | Sims (Alpha): the spells, their haste rules, Anomaly Spikes, Chromatic Shard, Incarnation of Chaos and the proc talents are modelled |
| Chronomancer / Artificer | Sims (Alpha): the wand attacks, Echo Fragments, the Continuum and Distortion spells and the proc talents are modelled |
| Chronomancer / Time | Sims (Alpha): its damage, with Aeon of Oblivion's Epoch and Ripple modelled; its healing isn't yet |
| Cultist / Corruption | Sims (Alpha): Insanity, the spells, the Presences, the tentacles, the void portals and the proc talents are modelled |
| Cultist / Godblade | Sims (Alpha): Insanity, the strikes, the cooldowns, the tentacles and the proc talents are modelled |
| Cultist / Dreadnought | Sims (Alpha): its damage, with the shield, the cooldowns and the proc talents modelled; nothing hits it, so what avoiding attacks brings isn't yet |
| Cultist / Heretic | Sims (Alpha): its damage, with Malevolence, Herald of the Depths and the melee procs modelled; its healing isn't yet |
| Starcaller / Sentinel | Sims (Alpha): the bow, Scattered Stars, the Aspects, Lunar Eclipse, Starfire Barrage and the proc talents are modelled |
| Starcaller / Warden | Sims (Alpha): the blade with Lunar Combatant, Scattered Stars, Aspect of the Warden, the cooldowns and the proc talents are modelled |
| Starcaller / Moon Guard | Sims (Alpha): its damage, with Starburst, Starsweep and Moonblade modelled; nothing attacks it yet, so its blocks and parries bring nothing |
| Starcaller / Moon Priest | Sims (Alpha): its damage, with its Lunar spells and star talents modelled; its healing isn't yet |
| Ranger / Archery | Sims (Alpha): the bow, Advantage, Skirmish, the quivers and the proc talents are modelled |
| Ranger / Brigand | Sims (Alpha): daggers or a polearm, Advantage, Dirty Blades, Sucker Punch, the cooldowns and the proc talents are modelled |
| Ranger / Farstrider | Sims (Alpha): Falconstrike, the War Falcons, the Horns, the arrows and the proc talents are modelled |
| Pyromancer / Incineration | Sims (Alpha): Heat and Embers, Explode, the burns and what spreads them, Fired Up!, Pyroclasm and the proc talents are modelled |
| Pyromancer / Draconic | Sims (Alpha): Heat and Embers, Echo of Nozdormu, the Aspects, Destroyer's Maw and the proc talents are modelled |
| Pyromancer / Flameweaving | Sims (Alpha): the healer's damage, with Heat and Embers, Cleansing Flames and Flamecasting |
| Guardian / Gladiator | Sims (Alpha): Centurion Strike for each weapon, Glory, Favor, Calculated Strike, the Standards and the proc talents are modelled |
| Guardian / Inspiration | Sims (Alpha): its own damage, with the Ballads, Sounds of War, Harrowing Melody, Battle Drums and the Banners |
| Guardian / Vanguard | Sims (Alpha): the tank's damage, with Heavy Blow, Hammer of the Law, the Standards and the proc talents |
| Felsworn / Slayer | Sims (Alpha): Felfury, Inner Demon, strikes with both weapons, Dancing Blades, Fury of the Illidari and the proc talents are modelled |
| Felsworn / Infernal | Sims (Alpha): Felfury, Inner Demon, Ruin, the Felstrikes, the Infernals, Sargeras Embrace and the proc talents are modelled |
| Felsworn / Tyrant | Sims (Alpha): the tank's damage, with Felfury, Inner Demon, Carve, Burning Hatred and the proc talents |
| Sun Cleric / Piety | Sims (Alpha): Solar Power, Dawn, the Vows, Sunrise and Sunset, Radiant Flame and the Solar Flares are modelled |
| Sun Cleric / Valkyrie | Sims (Alpha): strikes with both weapons, the attacks Vow of the Valkyr brings, Champion of the Sun and Sunstorm are modelled |
| Sun Cleric / Seraphim | Sims (Alpha): Dawnbreak, Hammer of Kings and Justicar's Wrath, for a tank's damage, are modelled |
| Sun Cleric / Blessings | Sims (Alpha): the Gavels, Blessing of Absolution and Battle Cleric, for a healer's damage, are modelled |
| Knight of Xoroth / War | Sims (Alpha): Demonfire, the Pestilence of Death, Skulltaker, Gore, Brimstone Bludgeon, Burning Blade and the proc talents are modelled |
| Knight of Xoroth / Hellfire | Sims (Alpha): Demonfire, Hellmaw, Seeking Flame, the Pestilence of Apocalypse, the Greater Imp and the proc talents are modelled |
| Knight of Xoroth / Defiance | Sims (Alpha): Shieldgore, the Hellfire Imps, Implosion and Hellfire Bellows, for a tank's damage, are modelled |
| Witch Doctor / Voodoo | Sims (Alpha): Shadow Puppets and their threads, Spirits, Hexfire Wrath, Soul Marionette, the wards and the proc talents are modelled |
| Witch Doctor / Shadowhunting | Sims (Alpha): Malefic Arrow, Reclamation, Spirits, Spirit Eclipse, Umbral Glaive, the Serpent Wards and the proc talents are modelled |
| Witch Doctor / Brewing | Sims (Alpha): the damage it shares with the other specs is modelled, and no healing |
| Witch Hunter / Boltslinger | Sims (Alpha): Witchbane, Damnation, Heartseeking Bolt, Bounty Hunter, the Rage beside the mana and the proc talents are modelled |
| Witch Hunter / Houndmaster | Sims (Alpha): the Shadow Hounds, their leaps and Shadow Rage, Sixfold Shot and the proc talents are modelled |
| Witch Hunter / Inquisition | Sims (Alpha): Flames of Sin, strikes with both hands, Stake, Dawn and Dusk and the proc talents are modelled |
| Witch Hunter / Black Knight | Sims (Alpha): Dawn Blade, Noctis Blade, Shadow Brand, the Tonics' spells and the proc talents are modelled, and nothing that needs attacks on the character |
| Venomancer / Rot | Sims (Alpha): the damage over time, Mushrooms, Fungarians, the Venoms and the proc talents are modelled |
| Venomancer / Stalking | Sims (Alpha): Energy, Brood Marks and what takes them, Withering Venom, the Venoms and the proc talents are modelled |
| Venomancer / Fortitude | Sims (Alpha): Rage, the Venoms, Expulsion, Barbed Stinger, the Scarabs and the proc talents are modelled, and nothing that needs attacks on the character |
| Venomancer / Vizier | Sims (Alpha): the damage it shares with the other specs is modelled, and no healing |
| Reaper / Harvest | Sims (Alpha): Runic Power, Reaped Souls, Slaughter, Doomrend, the bleeds and the proc talents are modelled |
| Reaper / Soul | Sims (Alpha): Runic Power, Reaped Souls, Dirge, Deathchaser, Ghostly Weapon, the double and the proc talents are modelled |
| Reaper / Domination | Sims (Alpha): Runic Power, Reaped Souls, Requiem, the Spectral Scythes and Wardens and the proc talents are modelled, and nothing that needs attacks on the character |
| Tinker / Demolition | Sims (Alpha): bombs, rockets, Napalm, the marks, the Sentry Turret and the proc talents are modelled |
| Tinker / Mechanics | Sims (Alpha): Scrap, the Mechsuit, Makeshift Dynamite, the turret, the Scrapmaw and the proc talents are modelled |
| Tinker / Invention | Sims (Alpha): the damage it shares with the other specs is modelled, and no healing |
| Bloodmage / Sanguine | Sims (Alpha): Rage, Thirst, Insatiable, the bleeds, Transgression and the proc talents are modelled, and no health costs |
| Bloodmage / Accursed | Sims (Alpha): Rage, Accursed Form, the Blood Shards, the claws and the proc talents are modelled, and no health costs |
| Bloodmage / Eternal | Sims (Alpha): Rage, Rotclaw, the Howls, the bats and the proc talents are modelled, and nothing that needs attacks on the character |
| Bloodmage / Fleshweaver | Sims (Alpha): the damage, Pooled Vitality and Infuse are modelled, and no healing |
| Runemaster / Engravement | Sims (Alpha): the Weapon Engravings, Runic Brand and its mark, the cooldowns and the proc talents are modelled |
| Runemaster / Riftblade | Sims (Alpha): the Weapon Engravings, Hurricane, Surging Slash, Fracture, the Palm Sigils and the proc talents are modelled |
| Runemaster / Glyphic | Sims (Alpha): the Weapon Engravings, the Glyphs, Frigid Fusion, the Chapters and the proc talents are modelled |
| Barbarian / Brutality | Sims (Alpha): the weapon strikes, Brutal Swing, Decapitate, the enrages, the cooldowns and the proc talents are modelled |
| Barbarian / Headhunting | Sims (Alpha): the Spears, Berserker Axe, Gutspiller, the enrages, the bleeds and the proc talents are modelled |
| Barbarian / Ancestry | Sims (Alpha): the Tankard, the Honored Ancestor, the Frost damage, the cooldowns and the proc talents are modelled |
| Necromancer / Animation | Sims (Alpha): the minions (Skeletal Archers, Ghouls, Greater Skeletal Warriors, the Wraith, Tomb King, Plaguefather, Frost Wyrm, Champions and Graveyard), Command: Undead, Unholy Frenzy and Blight are modelled; some minion talents aren't yet |
| Necromancer / Death | Sims (Alpha): the diseases, Crypt Swarm, Crypt Plague, Virulency and most talents are modelled, with the minions Animation sims; Mutation, Expunge and the Rotlings aren't yet |
| Necromancer / Rime | Sims (Alpha): Ice Barrage, Frozen, Glacial Impact, Soulfreeze, Runic Power and most talents are modelled; the minions aren't yet |
| Templar / Crusader | Sims (Alpha): the Oaths, Argent Blade, Scourgebane, Righteous Tempest, the Librams and the proc talents are modelled |
| Templar / Zealot | Sims (Alpha): the Oaths, Zealotry, Divine Fury, Righteous Upheaval, the Librams and the proc talents are modelled |
| Templar / Oathkeeper | Sims (Alpha): the tank's damage, with the Oaths, Reckoning, the Librams and Eternal Blessing |
| Every other spec | Rotation builder only: you can build and share an APL; the sim comes later |

Specs gain sims one at a time, starting with the ones people send rotations for. A spec that sims
stays Alpha until players have checked it against what they see in game. Masterwork's
button says **Sim this build** for specs that sim and **Open in Hourglass** for the rest.

## Help wanted: rotations

The quickest way to get your spec simmed is a good rotation. Build one on your spec's page, export
it, and send it in, either through an [issue](https://github.com/FourCourtJester/CoAC-Hourglass/issues)
or to FourCourtJester directly. Say why it's in that order: what each line is for helps as much as the
list itself.

If a sim result looks wrong next to what you see in game, an issue with your Masterwork link and
a combat log (or the numbers you saw) is the most useful report.

## How it fits with Masterwork

[Masterwork](https://github.com/FourCourtJester/CoAC-Masterwork) is the gear planner, plus an
in-game add-on (`/mw copy`) that copies your character as a planner link. Hourglass reads the same
links and the same item and spell data, so the two always agree on what your character is. See
[docs/masterwork-import.md](docs/masterwork-import.md) for the link format and how the data is cut.

## Development

Hourglass is a fork of [wowsims](https://github.com/wowsims/wotlk) by way of
oomshroom/wowsims335, under the MIT license (`LICENSE`). Its sim core is wowsims', rescaled to
CoAC's level 60 rules ([docs/combat-rules.md](docs/combat-rules.md)); its classes, data and site
are CoAC's.

### Running it locally

The repo has a dev container with everything it needs (Go and Node). In VS Code, with Docker
running, open the repo and pick **Reopen in Container** (or open it in a GitHub Codespace). Then:

```bash
cd web
npm run dev
```

`npm run dev` builds the sim first, and rebuilds it whenever the Go code has changed, so a
`git pull` and another `npm run dev` is all an update takes. Vite opens the site on port 5180.

Without the container you need Go 1.24 and Node 22; then the same `npm run dev` in `web/`.
`make web` builds the site into `web/dist`, and `make test` runs the Go and web tests. Pushes to
`master` deploy the site to GitHub Pages.

### Layout

- `web/`: the site (React, TypeScript, Vite).
- `sim/`: the sim. `sim/coac` reads Masterwork's data and links; `sim/primalist` is the
  Primalist class; `sim/wasm` is the browser entry point.
- `proto/`: the messages between the site and the sim.
- `tools/coac_webdata.py`: cuts the sim's and the site's data from a Masterwork checkout.
- `docs/`: how the import, the combat rules and each spec's spells work.
  [docs/rotation-coverage.md](docs/rotation-coverage.md) lists every spec's default rotation and
  which of its spells the data covers.
  [docs/adding-a-spec.md](docs/adding-a-spec.md) is how to add the next spec to the sim, and
  [docs/contributing.md](docs/contributing.md) is how to claim a class and work on it alongside
  others.

## Support

If Hourglass helps you, you can support it through
[GitHub Sponsors](https://github.com/sponsors/FourCourtJester) or
[Ko-fi](https://ko-fi.com/fourcourtjester).
