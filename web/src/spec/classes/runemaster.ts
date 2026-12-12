import { startInStealth } from '../options.ts'
import type { SimSpec } from '../specs.ts'

const stealth = startInStealth('Runeshroud', 'It lets you open with Fracture and the Palm Sigils.')

/**
 * The Runemaster's specs, on the generic player (sim/runemaster).
 */
const specs: SimSpec[] = [
  {
    slug: 'engravement',
    specId: 61,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
  {
    slug: 'riftblade',
    specId: 63,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
  {
    slug: 'glyphic',
    specId: 62,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
]

export default specs
