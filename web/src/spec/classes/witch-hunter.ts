import { startingRage } from '../options.ts'
import type { SimSpec } from '../specs.ts'

/**
 * Witch Hunter's specs, on the generic player with their own code for Rage, traps and hounds (sim/witchhunter).
 */
const specs: SimSpec[] = [
  {
    slug: 'boltslinger',
    specId: 10,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'houndmaster',
    specId: 11,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'inquisition',
    specId: 12,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'black-knight',
    specId: 97,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
]

export default specs
