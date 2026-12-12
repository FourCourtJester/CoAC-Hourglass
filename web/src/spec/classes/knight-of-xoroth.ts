import { startingRage } from '../options.ts'
import type { SimSpec } from '../specs.ts'

/**
 * Knight of Xoroth's specs, on the generic player with their own code for Demonfire and the Pestilences (sim/xoroth).
 */
const specs: SimSpec[] = [
  {
    slug: 'war',
    specId: 18,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'hellfire',
    specId: 16,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'defiance',
    specId: 17,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
]

export default specs
