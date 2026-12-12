import type { SimSpec } from '../specs.ts'

/** Stormbringer's specs, on the sim's generic CoAC player with their own code (sim/stormbringer). */
const specs: SimSpec[] = [
  {
    slug: 'maelstrom',
    specId: 14,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'lightning',
    specId: 15,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'wind',
    specId: 13,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
