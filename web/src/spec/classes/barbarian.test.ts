import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Barbarian', () => {
  it('sims the Barbarian specs on the generic player', () => {
    for (const [slug, specId] of [['brutality', 2], ['headhunting', 1], ['ancestry', 3]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
