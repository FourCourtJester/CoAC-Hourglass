import type { SimSpec } from '../specs.ts'

/**
 * The Pyromancer's specs, on the generic player with the Pyromancer's own code for Heat and Embers (sim/pyromancer).
 */
const specs: SimSpec[] = [
  {
    slug: 'incineration',
    specId: 38,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'draconic',
    specId: 39,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'flameweaving',
    specId: 37,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
