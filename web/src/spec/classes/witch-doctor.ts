import type { SimSpec } from '../specs.ts'

/**
 * Witch Doctor's specs, on the generic player with their own code for Spirits and wards (sim/witchdoctor).
 */
const specs: SimSpec[] = [
  {
    slug: 'voodoo',
    specId: 5,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'shadowhunting',
    specId: 4,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'brewing',
    specId: 6,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
