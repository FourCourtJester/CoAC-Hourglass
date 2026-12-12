import type { SimSpec } from '../specs.ts'

/**
 * The Guardian's specs, on the generic player with the Guardian's own code for formations, Ballads and Standards (sim/guardian).
 */
const specs: SimSpec[] = [
  {
    slug: 'gladiator',
    specId: 19,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'inspiration',
    specId: 20,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'vanguard',
    specId: 21,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
