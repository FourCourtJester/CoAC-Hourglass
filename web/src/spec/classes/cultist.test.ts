import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Cultist', () => {
  it('sims the Cultist specs on the generic player', () => {
    for (const [slug, specId] of [['corruption', 41], ['godblade', 42], ['dreadnought', 96], ['heretic', 40]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
