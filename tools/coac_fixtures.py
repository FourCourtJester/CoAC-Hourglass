"""Writes the CoAC import's test fixtures (sim/coac/testdata) from Spellbook's data.

    python3 tools/coac_fixtures.py <share link> [--spellbook <checkout>] [--server <CoAC server checkout>]

Spellbook's data/items.json and spells.json, from the coac-spellbook submodule unless --spellbook
names another checkout, are cut down to what the tests read:

- primalist.json: the Primalist class (31) and every race, as items.json has them.
- ekawa_items.json: the link's gear, enchants, rolls and item sets, in items.json's shape.
- ekawa_spells.json: the spells those refer to (set bonuses, equip spells, uses), what they trigger,
  and the server's bonus, proc and script rows for them, in spells.json's shape.
- grovekeeper_spells.json: the Primalist's class spells and their ranks, the class and Grovekeeper
  talents' spells, the custom resource's spells, everything those trigger, and the server rows for
  them (with the class's classSpells, progression, resources and Grovekeeper's rotation rules), in
  spells.json's shape.

--server fills in server.rotationRules, server.talentReplacements and server.taughtAbilities when spells.json lacks them, as
in coac_webdata.py.
"""
import argparse
import json
import os
import re
import subprocess
import sys
import tempfile
import urllib.parse

# The Spellbook checkout: the submodule, pinned to a data tag.
SPELLBOOK = "coac-spellbook"
PRIMALIST = 31
GROVEKEEPER = 58
# What a tamed pet has at level 60 whatever its family: Claw, Bite or Smack, the Tamed Pet Passives and Hunter Pet
# Scaling. Wildwalker's Spirit Beast is one. Nothing of a class's leads to them, so the cut has to name them.
TAMED_PET_SPELLS = (3009, 17261, 49973, 8875, 17208, 34902, 34903, 34904, 61017)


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


def load_spells(checkout, server=None):
    """Spellbook's spells.json, with what it lacks read from the server's source when a server
    checkout is given: server.rotationRules by Spellbook's own reader (extract/classTables.ts, run
    with Node after npm ci in the checkout), server.talentReplacements (read_talent_replacements) and
    server.taughtAbilities (read_taught_abilities). Spellbook's spells.json carries all three."""
    spells = json.load(open(f"{checkout}/data/spells.json"))
    missing = [k for k in ("rotationRules", "talentReplacements", "taughtAbilities") if k not in spells["server"]]
    if missing and not server:
        print(f"warning: spells.json has no {', '.join(missing)}; pass --server to read them", file=sys.stderr)
        return spells
    if "rotationRules" in missing:
        reader = os.path.abspath(f"{checkout}/extract/classTables.ts")
        with tempfile.TemporaryDirectory() as tmp:
            script, out = f"{tmp}/rules.ts", f"{tmp}/rules.json"
            with open(script, "w") as f:
                f.write(f"import {{ readClassTables }} from {json.dumps(reader)}\n"
                        "import { writeFileSync } from 'node:fs'\n"
                        "writeFileSync(process.argv[3], "
                        "JSON.stringify(readClassTables(process.argv[2]).rotationRules ?? []))\n")
            subprocess.run(["npx", "tsx", script, os.path.abspath(server), out], cwd=checkout, check=True)
            spells["server"]["rotationRules"] = json.load(open(out))
        print(f"rotationRules: {len(spells['server']['rotationRules'])}, from {server}")
    if "talentReplacements" in missing:
        spells["server"]["talentReplacements"] = read_talent_replacements(server)
        print(f"talentReplacements: {len(spells['server']['talentReplacements'])}, from {server}")
    if "taughtAbilities" in missing:
        spells["server"]["taughtAbilities"] = read_taught_abilities(server)
        print(f"taughtAbilities: {len(spells['server']['taughtAbilities'])}, from {server}")
    return spells


REPLACEMENT = re.compile(
    r"\{\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*,\s*\{\{(.*?)\}\}\s*"
    r"(?:,\s*(true|false)\s*)?(?:,\s*(\d+)\s*)?\}", re.S)


def read_taught_abilities(server):
    """The server's AscensionTaughtAbilityData.h: a spell (spellId) the player learns while of the
    spec (specId), at requiredLevel or above, knowing parentSpellId."""
    text = open(f"{server}/src/server/coa/AscensionTaughtAbilityData.h").read()
    body = text[text.index("TaughtAbilities"):]
    fields = ("classId", "specId", "requiredLevel", "parentSpellId", "spellId")
    out = [dict(zip(fields, map(int, row)))
           for row in re.findall(r"\{\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*\}", body)]
    declared = int(re.search(r"std::array<TaughtAbility,\s*(\d+)>", text).group(1))
    if len(out) != declared:
        sys.exit(f"AscensionTaughtAbilityData.h: read {len(out)} rows, the array has {declared}")
    return out


def read_talent_replacements(server):
    """The server's AscensionTalentReplacementData.h: a talent (parentSpellId) that, for its spec (0
    for any), puts its own ranks by level in place of a class spell (originalSpellId, its chain's
    first rank). With requiresAura, the parent is an aura on the player, with minAuraStacks."""
    text = open(f"{server}/src/server/coa/AscensionTalentReplacementData.h").read()
    body = text[text.index("TalentReplacements"):]
    out = []
    for m in REPLACEMENT.finditer(body):
        ranks = [{"spellId": int(a), "requiredLevel": int(b)}
                 for a, b in re.findall(r"\{\s*(\d+)\s*,\s*(\d+)\s*\}", m.group(5))]
        row = {"classId": int(m.group(1)), "specId": int(m.group(2)), "parentSpellId": int(m.group(3)),
               "originalSpellId": int(m.group(4)), "ranks": ranks}
        if m.group(6) == "true":
            row["requiresAura"] = True
        if m.group(7):
            row["minAuraStacks"] = int(m.group(7))
        out.append(row)
    declared = int(re.search(r"std::array<TalentReplacement,\s*(\d+)>", text).group(1))
    if len(out) != declared:
        sys.exit(f"AscensionTalentReplacementData.h: read {len(out)} rows, the array has {declared}")
    return out


def main(checkout, link, server=None):
    items = json.load(open(f"{checkout}/data/items.json"))
    spells = load_spells(checkout, server)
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
        **{k: spells[k] for k in ("release",) if k in spells},
        "spells": {str(i): spells["spells"][str(i)] for i in sorted(ids)},
        "server": {
            "bonus": rows("bonus", "entry"),
            "proc": rows("proc", "SpellId"),
            "scripts": rows("scripts", "spell_id"),
        },
    }


def grovekeeper_spells(items, spells):
    """The Primalist and Grovekeeper's spells, followed through what they trigger, and their rows."""
    return class_spells(items, spells, classes={PRIMALIST}, specs={0, GROVEKEEPER})


def class_spells(items, spells, classes=None, specs=None, extra=()):
    """The classes' spells, followed through what they trigger, and their server rows.

    classes is a set of class IDs and specs a set of spec IDs (0 for the talents every spec of the
    class can take); None means all of them. A class's spells are those it learns by level, every rank
    of them, its talents, its stances and buffs, its resources' spells and the spells its own
    scripts name (the server's Ascension<Class>*.cpp files, such as the Rage a Primalist's Seismic
    Crash gives). With every class, every script's spells are kept. extra are more spells to start from, such as the gear's.
    """
    server = spells["server"]
    all_classes = items["characters"]["classes"]
    chosen = [c for c in all_classes if classes is None or c["id"] in classes]
    ids_of = {c["id"] for c in chosen}
    mine = lambda rows: [r for r in rows if r["classId"] in ids_of]
    class_spells, progression = mine(server["classSpells"]), mine(server["progression"])
    resources = {k: mine(v) for k, v in server["resources"].items()}
    spec_ids = {s["id"] for c in chosen for s in c.get("specs", [])}
    if specs is not None:
        spec_ids &= set(specs)
    rules = [r for r in server.get("rotationRules", []) if r["specialization"] in spec_ids]
    replacements = [r for r in mine(server.get("talentReplacements", []))
                    if specs is None or r["specId"] in specs or r["specId"] == 0]
    taught = [r for r in mine(server.get("taughtAbilities", [])) if specs is None or r["specId"] in specs]

    seeds = {r["spellId"] for r in class_spells}
    seeds |= {r[k] for r in progression for k in ("firstSpellId", "spellId")}
    for cls in chosen:
        for talent in cls["talents"]:
            if specs is None or talent.get("spec", 0) in specs:
                seeds |= {r["spell"] for r in talent["ranks"]}
        # The class's stances and buffs, the sim's pre-buffs, at the rank the data's level gives.
        seeds |= {b[k] for b in cls.get("buffs", []) for k in ("id", "spell")}
    for rows in resources.values():
        for r in rows:
            seeds |= {v for k, v in r.items() if k.endswith("SpellId") and isinstance(v, int) and v > 0}
    # The spells the classes' own scripts name.
    if classes is None:
        script_spells = list(server.get("scriptSpells", []))
    else:
        prefixes = tuple("Ascension" + c["name"].replace(" ", "") for c in chosen)
        script_spells = [r for r in server.get("scriptSpells", [])
                         if any(f.startswith(prefixes) for f in r["files"])]
    seeds |= {r["spellId"] for r in script_spells}
    for r in replacements:
        seeds |= {r["parentSpellId"], r["originalSpellId"]} | {k["spellId"] for k in r["ranks"]}
    for r in taught:
        seeds |= {r["parentSpellId"], r["spellId"]}
    if any(c["id"] == PRIMALIST for c in chosen):
        seeds |= set(TAMED_PET_SPELLS)
    seeds |= set(extra)

    # Follow what the spells trigger: their effects, the server's linked spells and the auras they put on the pet.
    linked = {}
    for r in server["linked"]:
        linked.setdefault(abs(r["spell_trigger"]), set()).add(abs(r["spell_effect"]))
    for r in server.get("petAuras", []):
        linked.setdefault(r["spell"], set()).add(r["aura"])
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

    out = {
        "schemaVersion": spells["schemaVersion"],
        "dataVersion": spells["dataVersion"],
        **{k: spells[k] for k in ("release",) if k in spells},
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
    if "rotationRules" in server:
        out["server"]["rotationRules"] = rules
    if "talentReplacements" in server:
        out["server"]["talentReplacements"] = replacements
    if "taughtAbilities" in server:
        out["server"]["taughtAbilities"] = taught
    if "customAttributes" in server:
        out["server"]["customAttributes"] = rows("customAttributes", "spell_id")
    if "petAuras" in server:
        out["server"]["petAuras"] = rows("petAuras", "spell")
    if "spellAffects" in spells:
        out["spellAffects"] = [r for r in spells["spellAffects"] if r["modifier"] in ids]
    return out


if __name__ == "__main__":
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("link", help="the share link of the test character")
    ap.add_argument("--spellbook", default=SPELLBOOK, help=f"a Spellbook checkout (default {SPELLBOOK})")
    ap.add_argument("--server", help="a CoAC server checkout, for server tables an older spells.json lacks")
    args = ap.parse_args()
    main(args.spellbook, args.link, args.server)
