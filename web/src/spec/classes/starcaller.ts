import type { SimSpec } from '../specs.ts'

/**
 * The Starcaller's specs, on the generic player with the Starcaller's own code for Scattered Stars, the
 * Aspects, the weapon strikes and the procs (sim/starcaller).
 */
const specs: SimSpec[] = [
  {
    slug: 'sentinel',
    specId: 44,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'warden',
    specId: 45,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'moon-guard',
    specId: 100,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'moon-priest',
    specId: 43,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
