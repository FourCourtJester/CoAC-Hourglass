import type { SimSpec } from '../specs.ts'

/**
 * The Necromancer's specs, on the sim's generic CoAC player with Rime's own code for Ice Barrage,
 * Frozen, Glacial Impact, Soulfreeze and Runic Power (sim/necromancer).
 */
const specs: SimSpec[] = [
  {
    slug: 'rime',
    specId: 36,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
