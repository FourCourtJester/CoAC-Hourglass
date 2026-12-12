import type { SimSpec } from '../specs.ts'

/**
 * The Ranger's specs, on the generic player with the Ranger's own code for Advantage, Elude, the
 * quivers, the damage over time and the War Falcons (sim/ranger).
 */
const specs: SimSpec[] = [
  {
    slug: 'archery',
    specId: 28,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'brigand',
    specId: 30,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'farstrider',
    specId: 29,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
