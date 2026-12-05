#!/usr/bin/env python3
"""Reads the CoAC server's class spell, rank and custom resource tables for one class, in the shape
Masterwork's spells.json puts them under `server` (docs/masterwork-spell-request.md):
classSpells, progression and resources.

    python3 tools/coac_server_tables.py <server source> <class id> > sim/coac/testdata/primalist_server.json

The sim's tests read the output; it is also a check on Masterwork's export of the same rows.
"""
import json
import re
import sys

ROW = re.compile(r'\{([^{}]*)\}')


def array(text, name):
    """The rows of `inline constexpr std::array<..., N> name = {{ ... }};`, each a list of fields."""
    m = re.search(r'std::array<[^>]*>\s+' + name + r'\s*=\s*\{\{(.*?)\}\};', text, re.S)
    if not m:
        sys.exit(f'no array {name}')
    rows = []
    for body in ROW.findall(m.group(1)):
        fields = [f.strip() for f in body.split(',') if f.strip()]
        rows.append(fields)
    return rows


def value(field):
    """A field as JSON: a number, a string, or an enum value's name."""
    if field.startswith('"'):
        return field.strip('"')
    if '::' in field:
        return field.split('::')[-1]
    return int(field)


def rows(text, name, fields, defaults, class_id):
    out = []
    for r in array(text, name):
        row = {}
        for i, key in enumerate(fields):
            row[key] = value(r[i]) if i < len(r) else defaults[key]
        if row['classId'] == class_id:
            out.append(row)
    return out


def main():
    source, class_id = sys.argv[1], int(sys.argv[2])
    coa = source.rstrip('/') + '/src/server/coa/'
    class_data = open(coa + 'AscensionCustomClassData.h').read()
    progression = open(coa + 'AscensionSpellProgressionData.h').read()
    resources = open(coa + 'AscensionCustomResourceData.h').read()

    gain_defaults = {'event': 'Cast', 'requiredAuraSpellId': 0, 'forbiddenAuraSpellId': 0, 'chancePercent': 100}
    out = {
        'classSpells': rows(class_data, 'ClassSpells', ['classId', 'requiredLevel', 'spellId'], {}, class_id),
        'progression': rows(progression, 'Ranks', ['classId', 'firstSpellId', 'spellId', 'requiredLevel'], {}, class_id),
        'resources': {
            'displays': rows(resources, 'ResourceDisplays',
                             ['classId', 'spellId', 'displayMaximum', 'name'], {}, class_id),
            'thresholds': rows(resources, 'ResourceThresholdRules',
                               ['classId', 'resourceSpellId', 'amount', 'thresholdSpellId'], {}, class_id),
            'gains': rows(resources, 'ResourceGainRules',
                          ['classId', 'firstSpellId', 'lastSpellId', 'resourceSpellId', 'amount', 'mutation',
                           'event', 'requiredAuraSpellId', 'forbiddenAuraSpellId', 'chancePercent'],
                          gain_defaults, class_id),
            'nativePowerGains': rows(resources, 'NativePowerGainRules',
                                     ['classId', 'firstSpellId', 'lastSpellId', 'powerType', 'internalAmount',
                                      'event', 'requiredAuraSpellId', 'forbiddenAuraSpellId', 'amountSpellId'],
                                     {'event': 'Cast', 'requiredAuraSpellId': 0, 'forbiddenAuraSpellId': 0,
                                      'amountSpellId': 0}, class_id),
            'costs': rows(resources, 'ResourceCostRules',
                          ['classId', 'firstSpellId', 'lastSpellId', 'resourceSpellId', 'amount', 'consumption',
                           'preserveCostAuraSpellId', 'preserveCostChancePercent'],
                          {'preserveCostAuraSpellId': 0, 'preserveCostChancePercent': 0}, class_id),
        },
    }
    json.dump(out, sys.stdout, indent=1)
    sys.stdout.write('\n')


if __name__ == '__main__':
    main()
