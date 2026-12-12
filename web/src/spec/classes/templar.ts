import type { SimSpec } from '../specs.ts'

/**
 * The Templar's specs, on the generic player with the Templar's own code for the Oaths, Scourgebane, Zealotry
 * and the Librams (sim/templar).
 */
const specs: SimSpec[] = [
  {
    slug: 'crusader',
    specId: 24,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'zealot',
    specId: 23,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'oathkeeper',
    specId: 22,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
