"""Writes the CoAC data the web sim embeds (sim/coac/webdata) from Spellbook's data.

    python3 tools/coac_webdata.py [--spellbook <checkout>] [--server <CoAC server checkout>]

It reads the coac-spellbook submodule unless --spellbook names another checkout. The browser can't
read Spellbook's files, so the sim carries a cut of them, gzipped. The cut is
every class's, so a share link of any class reads the same data; the sim then builds only what the
link's character uses.

- items.json.gz: every class and race, and every item, enchant, random property and item set, as
  items.json has them. Also the names of what the sim doesn't play but a link may still have:
  what Spellbook previews from a coming phase (preview.json), and what earlier runs had that the
  data has since dropped, carried over from the file this one replaces.
- spells.json.gz: every class's spells, talents and server rows (coac_fixtures.class_spells), the
  server's rotation rules, and every spell the items and enchants name, with what they all trigger.

--server fills in server.rotationRules when Spellbook's spells.json doesn't have them, by running
Spellbook's own reader (extract/classTables.ts) on the server's source. It needs Node and Spellbook's
npm packages (npm ci in the checkout).

It also writes what the site (web/) shows for those spells and classes. Its icons are Spellbook's,
served from Spellbook's site:

- web/public/data/spells.json: spell ID -> [name, icon], where icon is a file name in Spellbook's
  icons, without .png, or "". A spell's icon is Spellbook's (from SpellIcon.dbc); a spell
  without one takes the icon of the talent that teaches it, of the item that carries it, of a spell
  with the same icon ID, or of the spell that triggers it. A "Damage"-rank spell that shares its
  name with another spell is named "<name> (Damage)", so its hits don't read as casts of the spell.
- web/public/data/tooltips.json: spell ID -> [rank, cost, range, cast time, cooldown, text], the
  spell's in-game tooltip; the text is Spellbook's, with its $-variables filled in.
- web/src/data/classes.json: every class and its specs, with their names, colours and icons, for
  the site's class index.

Run it again whenever the submodule moves to a new data tag, so a link from Masterwork's planner
reads the same IDs.
"""
import argparse
import gzip
import json
import os
import re
import sys
from collections import Counter

sys.path.insert(0, os.path.dirname(__file__))
from coac_fixtures import SPELLBOOK, class_spells, load_spells  # noqa: E402

OUT = "sim/coac/webdata"
ITEM_KEYS = ("dataVersion", "items", "enchants", "enchantments", "randomEnchants", "randomSuffixes",
             "itemSets", "consumables")
NAMED = ("items", "enchants", "consumables")


def write(path, data):
    raw = json.dumps(data, separators=(",", ":"), sort_keys=True).encode()
    with gzip.GzipFile(path, "wb", compresslevel=9, mtime=0) as f:
        f.write(raw)
    print(f"{path}: {len(raw) / 1e6:.1f} MB, {os.path.getsize(path) / 1e6:.1f} MB gzipped")


def names(data):
    """The names of a file's items, enchants and consumables, by kind and ID."""
    return {kind: {str(x["id"]): x["name"] for x in data.get(kind, [])} for kind in NAMED}


def removed(path, cut):
    """The names of what the file at path has, or had listed as removed, that the new cut doesn't."""
    if not os.path.exists(path):
        return {}
    with gzip.open(path) as f:
        old = json.load(f)
    before, now, coming = names(old), names(cut), cut.get("preview", {})
    out = {}
    for kind in NAMED:
        gone = {**old.get("removed", {}).get(kind, {}), **before[kind]}
        out[kind] = {i: name for i, name in gone.items() if i not in now[kind] and i not in coming.get(kind, {})}
    return out


def gear_seeds(items):
    """The gear's spells: on items, enchants, random properties, set bonuses and weapon coatings."""
    seeds = set()
    for item in items["items"]:
        seeds.update(s["id"] for s in item.get("spells", []))
    for e in items["enchants"]:
        seeds.update(e.get("spells", []))
    for e in items["enchantments"].values():
        seeds.update(e.get("spells", []))
    for s in items["itemSets"].values():
        seeds.update(b["spell"] for b in s["bonuses"])
    # What a weapon's coating casts, by its spell ID.
    for c in items.get("consumables", []):
        seeds.update(int(spell) for spell in c.get("procs", {}))
    return seeds


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--spellbook", default=SPELLBOOK, help=f"a Spellbook checkout (default {SPELLBOOK})")
    ap.add_argument("--server", help="a CoAC server checkout, for server tables an older spells.json lacks")
    args = ap.parse_args()
    checkout = args.spellbook

    items = json.load(open(f"{checkout}/data/items.json"))
    spells = load_spells(checkout, args.server)

    cut = {k: items[k] for k in ITEM_KEYS if k in items}
    cut["characters"] = items["characters"]
    if os.path.exists(f"{checkout}/data/preview.json"):
        preview = json.load(open(f"{checkout}/data/preview.json"))
        cut["preview"] = {"name": preview["name"], **names(preview)}
    cut["removed"] = removed(f"{OUT}/items.json.gz", cut)
    write(f"{OUT}/items.json.gz", cut)

    out = class_spells(items, spells, extra=gear_seeds(items))
    write(f"{OUT}/spells.json.gz", out)
    write_ui(checkout, items, spells, out)


def write_ui(checkout, items, spells, cut):
    """The spells' names and icons, and the class index, for the site."""
    all_spells, cut_spells, server = spells["spells"], cut["spells"], spells["server"]
    icons = {}

    def give(spell_id, icon):
        if icon and str(spell_id) in cut_spells and spell_id not in icons:
            icons[spell_id] = icon.lower()

    for key, sp in cut_spells.items():
        give(int(key), sp.get("icon"))

    # A spell's ranks, from the server's progression and rank rows.
    chain = {}
    for r in server["progression"]:
        chain.setdefault(r["firstSpellId"], set()).add(r["spellId"])
    for r in server["ranks"]:
        chain.setdefault(r["first_spell_id"], set()).add(r["spell_id"])

    for cls in items["characters"]["classes"]:
        for talent in cls["talents"]:
            for rank in talent["ranks"]:
                give(rank["spell"], talent.get("icon"))
                for other in chain.get(rank["spell"], ()):
                    give(other, talent.get("icon"))
    for item in items["items"]:
        for sp in item.get("spells", []):
            give(sp["id"], item.get("icon"))
    for race in items["characters"]["races"]:
        for trait in race.get("traits", []):
            give(trait["spell"], trait.get("icon"))

    # Spells with the same icon ID as one whose icon is known.
    by_icon_id = {}
    for i, icon in icons.items():
        icon_id = all_spells.get(str(i), {}).get("spellIconID")
        if icon_id:
            by_icon_id.setdefault(icon_id, icon)
    for key, sp in cut_spells.items():
        icon = by_icon_id.get(sp.get("spellIconID"))
        if icon:
            give(int(key), icon)

    # What the spells trigger takes their icon, nearest first.
    linked = {}
    for r in server["linked"]:
        linked.setdefault(abs(r["spell_trigger"]), set()).add(abs(r["spell_effect"]))
    todo = sorted(icons)
    while todo:
        nxt = []
        for i in todo:
            sp = all_spells.get(str(i), {})
            for t in [t for t in sp.get("effectTriggerSpell", []) if t] + sorted(linked.get(i, ())):
                if t not in icons and str(t) in cut_spells:
                    icons[t] = icons[i]
                    nxt.append(t)
        todo = nxt

    write_web(checkout, items, cut, icons)
    write_tooltips(all_spells, cut)


def write_web(checkout, items, cut, icons):
    """Writes the spell names and icons, and the class index, where the site reads them."""
    src = f"{checkout}/icons"
    table = {}
    for key, sp in cut["spells"].items():
        name = sp.get("spellName", "")
        if name:
            icon = icons.get(int(key), "")
            table[key] = [name, icon if icon and os.path.exists(f"{src}/{icon}.png") else ""]
    # A spell's damage part often has its name (Tentacle of C'Thun's hits are "Tentacle of C'Thun"),
    # which reads in the log as the spell being cast again: it's named for its rank, "Damage".
    shared = Counter(name for name, _ in table.values())
    for key, entry in table.items():
        if cut["spells"][key].get("rank") == "Damage" and shared[entry[0]] > 1:
            entry[0] += " (Damage)"
    with open("web/public/data/spells.json", "w") as f:
        json.dump({"dataVersion": cut["dataVersion"], "spells": table}, f, separators=(",", ":"), sort_keys=True)

    def icon(name):
        return name.lower() if name and os.path.exists(f"{src}/{name.lower()}.png") else ""

    classes = [
        {
            "id": c["id"],
            "name": c["name"],
            "color": c["color"],
            "icon": icon(c.get("icon")),
            "specs": [
                {"id": s["id"], "name": s["name"], "icon": icon(s.get("icon")), "description": s.get("description", "")}
                for s in c["specs"]
            ],
        }
        for c in items["characters"]["classes"]
    ]
    with open("web/src/data/classes.json", "w") as f:
        json.dump({"dataVersion": cut["dataVersion"], "classes": classes}, f, indent=1)
        f.write("\n")
    print(f"web/: {len(table)} spell names, {len(classes)} classes")


# The client's power types (SpellEntry.powerType), and how a cost in each reads.
POWER = {0: ("Mana", 1), 1: ("Rage", 10), 2: ("Focus", 1), 3: ("Energy", 1), 6: ("Runic Power", 10)}


def seconds(ms):
    """A time as the client's tooltip writes it: 1.5 sec, 2 min, 1 hr."""
    for unit, size in (("hr", 3600000), ("min", 60000)):
        if ms >= size and ms % (size // 10) == 0:
            return f"{ms / size:g} {unit}"
    return f"{ms / 1000:g} sec"


def tooltip(sp):
    """A spell's in-game tooltip: [rank, cost, range, cast time, cooldown, text], "" where it has none."""
    rank = sp.get("rank") or ""
    rank = rank if rank.startswith("Rank") else ""
    cost = ""
    pct, flat = sp.get("manaCostPercentage"), sp.get("manaCost")
    power, per = POWER.get(sp.get("powerType") or 0, ("", 1))
    if pct and (sp.get("powerType") or 0) == 0:
        cost = f"{pct}% of base mana"
    elif flat and power:
        cost = f"{flat // per} {power}"
    reach = (sp.get("range") or {}).get("maxHostile") or (sp.get("range") or {}).get("maxFriend") or 0
    rng = "" if not reach else "Melee Range" if reach <= 5 else f"{reach:g} yd range"
    ex = sp.get("attributesEx") or 0
    cast_ms = (sp.get("castTime") or {}).get("base") or 0
    if ex & 0x44:  # SPELL_ATTR1_CHANNELED_1 or _2
        cast = "Channeled"
    elif cast_ms > 0:
        cast = f"{cast_ms / 1000:g} sec cast"
    else:
        cast = "Instant"
    cd_ms = max(sp.get("recoveryTime") or 0, sp.get("categoryRecoveryTime") or 0)
    cd = f"{seconds(cd_ms)} cooldown" if cd_ms else ""
    return [rank, cost, rng, cast, cd, at_level(sp, sp.get("text") or "")]


# The level the site's tooltips are for: CoAC's level cap.
LEVEL = 60
SECTION_BREAK = "\n---\n"


def value_at(sp, i, level=LEVEL):
    """Effect i's value at a caster level, as the server works it out (SpellInfo::CalcValue): the
    level, held between the spell's base and max levels, less its spell level, times the points per
    level, truncated. A product within a hair of a whole number counts as it, as Masterwork reads it."""
    base = (sp.get("effectBasePoints") or [0, 0, 0])[i] + max((sp.get("effectDieSides") or [0, 0, 0])[i], 1)
    per = (sp.get("effectRealPointsPerLevel") or [0, 0, 0])[i]
    if not per:
        return base
    lo, hi = sp.get("baseLevel") or 0, sp.get("maxLevel") or 0
    lvl = max(level, lo)
    if hi:
        lvl = min(lvl, hi)
    points = (lvl - (sp.get("spellLevel") or 0)) * per
    return base + (round(points) if abs(points - round(points)) < 1e-3 else int(points))


def at_level(sp, text):
    """The tooltip text with values that grow with level shown at LEVEL. Masterwork fills $s1 and
    $m1 in at the spell's own level (Rock Barrier's armor reads 100, not 980 at 60). Until it shows
    them at its level cap, swap the number in, but only where that's certain: the effect is named
    once, as a plain $s1 or $m1 or a ${$m1+stat} formula, and its number is in the text once."""
    desc = sp.get("description") or ""
    head, sep, rest = text.partition(SECTION_BREAK)
    for i, per in enumerate(sp.get("effectRealPointsPerLevel") or []):
        if not per or (sp.get("effectDieSides") or [0, 0, 0])[i] > 1:  # a range, "227 to 265": left as is
            continue
        n = i + 1
        names = re.findall(r"\$(?:\d+)?[smMwo]%d\b" % n, desc)
        plain = re.search(r"(?<![\d{*/])\$[smM]%d\b(?!\s*[*/])" % n, desc) or re.search(
            r"\$\{\$[mM]%d\+[^}]*\}" % n, desc)
        if len(names) != 1 or not plain:
            continue
        was = str(abs(value_at(sp, i, 0)))
        now = str(abs(value_at(sp, i)))
        found = re.findall(r"(?<![\d.])%s(?![\d.])" % was, head)
        if was != now and len(found) == 1:
            head = re.sub(r"(?<![\d.])%s(?![\d.])" % was, now, head)
    return head + sep + rest


def write_tooltips(all_spells, cut):
    """The site's spell tooltips, as the game shows them, for the spells it names."""
    table = {key: tooltip(all_spells.get(key, sp)) for key, sp in cut["spells"].items() if sp.get("spellName")}
    with open("web/public/data/tooltips.json", "w") as f:
        json.dump({"dataVersion": cut["dataVersion"], "spells": table}, f, separators=(",", ":"), sort_keys=True)
    print(f"web/: {len(table)} spell tooltips")


if __name__ == "__main__":
    main()
