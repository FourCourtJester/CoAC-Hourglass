import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Witch Doctor', () => {
  it('sims the Witch Doctor specs on the generic player', () => {
    for (const [slug, specId] of [['voodoo', 5], ['shadowhunting', 4], ['brewing', 6]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
