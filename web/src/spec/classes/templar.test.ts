import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Templar', () => {
  it('sims the Templar specs on the generic player', () => {
    for (const [slug, specId] of [['crusader', 24], ['zealot', 23], ['oathkeeper', 22]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
