import type { SimSpec } from '../specs.ts'

/**
 * Sun Cleric's specs, on the generic player with their own code in sim/suncleric.
 */
const specs: SimSpec[] = [
  {
    slug: 'piety',
    specId: 46,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'valkyrie',
    specId: 47,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'seraphim',
    specId: 48,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'blessings',
    specId: 98,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
