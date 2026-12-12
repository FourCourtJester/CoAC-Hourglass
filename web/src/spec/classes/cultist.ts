import type { SimSpec } from '../specs.ts'

/**
 * The Cultist's specs, on the generic player with the Cultist's own code for Insanity, the summons
 * and the procs (sim/cultist).
 */
const specs: SimSpec[] = [
  {
    slug: 'corruption',
    specId: 41,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'godblade',
    specId: 42,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'dreadnought',
    specId: 96,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'heretic',
    specId: 40,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
