import { startingRage } from '../options.ts'
import type { SimSpec } from '../specs.ts'

/**
 * The Bloodmage's specs, on the generic player (sim/bloodmage).
 */
const specs: SimSpec[] = [
  {
    slug: 'sanguine',
    specId: 26,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'accursed',
    specId: 27,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'eternal',
    specId: 99,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'fleshweaver',
    specId: 25,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
]

export default specs
