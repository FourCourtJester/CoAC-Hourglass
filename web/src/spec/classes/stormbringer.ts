import type { SimSpec } from '../specs.ts'

/**
 * Stormbringer's Maelstrom, on the sim's generic CoAC player with its own code for Stormflow,
 * Conductive and the cooldowns (sim/stormbringer).
 */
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
]

export default specs
