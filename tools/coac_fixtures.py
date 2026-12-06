"""Writes the CoAC import's test fixtures (sim/coac/testdata) from a Masterwork checkout.

    python3 tools/coac_fixtures.py <masterwork checkout> <share link>

The checkout's public/data/items.json and spells.json are cut down to what the tests read:

- primalist.json: the Primalist class (31) and every race, as items.json has them.
- ekawa_items.json: the link's gear, enchants, rolls and item sets, in items.json's shape.
- ekawa_spells.json: the spells those refer to (set bonuses, equip spells, uses), what they trigger,
  and the server's bonus, proc and script rows for them, in spells.json's shape.
- grovekeeper_spells.json: the Primalist's class spells and their ranks, the class and Grovekeeper
  talents' spells, the custom resource's spells, everything those trigger, and the server rows for
  them (with the class's classSpells, progression and resources), in spells.json's shape.
"""
import json
import re
import sys
import urllib.parse

PRIMALIST = 31
GROVEKEEPER = 58


def write(path, data):
    with open(path, "w") as f:
        json.dump(data, f, indent=1)
        f.write("\n")


def gear_of(link):
    query = link.split("?", 1)[-1]
    params = urllib.parse.parse_qs(query, keep_blank_values=True)
    out = []
    for part in params.get("g", [""])[0].replace(" ", "+").split("."):
        m = re.match(r"^(\d*)(?:-(\d+))?(?:\+(\d+))?$", part)
        if m and m.group(1):
            out.append((int(m.group(1)), int(m.group(2) or 0), int(m.group(3) or 0)))
    return out


def main(checkout, link):
    items = json.load(open(f"{checkout}/public/data/items.json"))
    spells = json.load(open(f"{checkout}/public/data/spells.json"))
    out_dir = "sim/coac/testdata"

    chars = items["characters"]
    write(f"{out_dir}/primalist.json", {
        "dataVersion": items["dataVersion"],
        "characters": {
            "level": chars["level"],
            "classes": [c for c in chars["classes"] if c["id"] == PRIMALIST],
            "races": chars["races"],
        },
    })

    by_id = {i["id"]: i for i in items["items"]}
    enchants_by_id = {e["id"]: e for e in items["enchants"]}
    gear = gear_of(link)
    picked_items, picked_enchants = [], []
    enchantments, random_enchants, item_sets, spell_ids = {}, {}, {}, set()
    for item_id, roll, enchant in gear:
        item = by_id[item_id]
        if item not in picked_items:
            picked_items.append(item)
        spell_ids.update(s["id"] for s in item.get("spells", []))
        random = item.get("randomEnchant")
        if random:
            group = str(random["group"])
            table = items["randomEnchants" if random["kind"] == "property" else "randomSuffixes"]
            random_enchants[group] = table[group]
            for option in table[group]:
                if option.get("id") == roll:
                    for e in option["enchantments"]:
                        enchantments[str(e)] = items["enchantments"][str(e)]
                        spell_ids.update(enchantments[str(e)].get("spells", []))
        if "itemSet" in item:
            s = items["itemSets"][str(item["itemSet"])]
            item_sets[str(item["itemSet"])] = s
            spell_ids.update(b["spell"] for b in s["bonuses"])
        if enchant and enchant in enchants_by_id and enchants_by_id[enchant] not in picked_enchants:
            picked_enchants.append(enchants_by_id[enchant])
            spell_ids.update(enchants_by_id[enchant].get("spells", []))

    write(f"{out_dir}/ekawa_items.json", {
        "dataVersion": items["dataVersion"],
        "items": picked_items,
        "enchants": picked_enchants,
        "enchantments": enchantments,
        "randomEnchants": random_enchants,
        "itemSets": item_sets,
    })
    write(f"{out_dir}/ekawa_spells.json", gear_spells(spells, spell_ids))
    write(f"{out_dir}/grovekeeper_spells.json", grovekeeper_spells(items, spells))


def gear_spells(spells, seeds):
    """The gear's spells, what they trigger (Shadowhide Infusion's strike), and their server rows."""
    ids, todo = set(), sorted(seeds)
    while todo:
        i = todo.pop()
        if i in ids or str(i) not in spells["spells"]:
            continue
        ids.add(i)
        todo += [t for t in spells["spells"][str(i)].get("effectTriggerSpell", []) if t]
    server = spells["server"]
    rows = lambda name, key: [r for r in server[name] if abs(r[key]) in ids]
    return {
        "schemaVersion": spells["schemaVersion"],
        "dataVersion": spells["dataVersion"],
        "spells": {str(i): spells["spells"][str(i)] for i in sorted(ids)},
        "server": {
            "bonus": rows("bonus", "entry"),
            "proc": rows("proc", "SpellId"),
            "scripts": rows("scripts", "spell_id"),
        },
    }


def grovekeeper_spells(items, spells):
    """The Primalist and Grovekeeper's spells, followed through what they trigger, and their rows."""
    server = spells["server"]
    mine = lambda rows: [r for r in rows if r["classId"] == PRIMALIST]
    class_spells, progression = mine(server["classSpells"]), mine(server["progression"])
    resources = {k: mine(v) for k, v in server["resources"].items()}

    seeds = {r["spellId"] for r in class_spells}
    seeds |= {r[k] for r in progression for k in ("firstSpellId", "spellId")}
    cls = next(c for c in items["characters"]["classes"] if c["id"] == PRIMALIST)
    for talent in cls["talents"]:
        if talent.get("spec", 0) in (0, GROVEKEEPER):
            seeds |= {r["spell"] for r in talent["ranks"]}
    for rows in resources.values():
        for r in rows:
            seeds |= {v for k, v in r.items() if k.endswith("SpellId") and isinstance(v, int) and v > 0}
    # The spells the Primalist's own scripts name, such as the Rage that Seismic Crash gives.
    script_spells = [r for r in server.get("scriptSpells", [])
                     if any(f.startswith("AscensionPrimalist") for f in r["files"])]
    seeds |= {r["spellId"] for r in script_spells}

    # Follow what the spells trigger: their effects and the server's linked spells.
    linked = {}
    for r in server["linked"]:
        linked.setdefault(abs(r["spell_trigger"]), set()).add(abs(r["spell_effect"]))
    ids, todo = set(), sorted(seeds)
    while todo:
        i = todo.pop()
        if i in ids or str(i) not in spells["spells"]:
            continue
        ids.add(i)
        sp = spells["spells"][str(i)]
        todo += [t for t in sp.get("effectTriggerSpell", []) if t] + sorted(linked.get(i, ()))

    def rows(name, key):
        return [r for r in server[name] if abs(r[key]) in ids]

    return {
        "schemaVersion": spells["schemaVersion"],
        "dataVersion": spells["dataVersion"],
        "spells": {str(i): spells["spells"][str(i)] for i in sorted(ids)},
        "server": {
            "bonus": rows("bonus", "entry"),
            "proc": rows("proc", "SpellId"),
            "procEvent": rows("procEvent", "entry"),
            "scripts": rows("scripts", "spell_id"),
            "linked": rows("linked", "spell_trigger"),
            "groups": {"members": [m for m in server["groups"]["members"] if m["spell_id"] in ids], "rules": []},
            "overrides": rows("overrides", "ID"),
            "ranks": rows("ranks", "spell_id"),
            "classSpells": class_spells,
            "progression": progression,
            "resources": resources,
            "scriptSpells": [r for r in script_spells if r["spellId"] in ids],
        },
    }


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
