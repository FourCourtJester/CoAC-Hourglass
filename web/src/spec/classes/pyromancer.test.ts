import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Pyromancer', () => {
  it('sims the Pyromancer specs on the generic player', () => {
    for (const [slug, specId] of [['incineration', 38], ['draconic', 39], ['flameweaving', 37]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
