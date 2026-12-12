import type { SimSpec } from '../specs.ts'

/**
 * The Necromancer's specs, on the sim's generic CoAC player with their own code (sim/necromancer):
 * Rime's Ice Barrage, Frozen, Glacial Impact, Soulfreeze and Runic Power, Animation's minions, and
 * Death's diseases, Crypt Swarm and Crypt Plague.
 */
const specs: SimSpec[] = [
  {
    slug: 'animation',
    specId: 35,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'death',
    specId: 34,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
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
