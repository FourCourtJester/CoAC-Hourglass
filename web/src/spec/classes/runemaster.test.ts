import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Runemaster', () => {
  it('sims the Runemaster specs on the generic player', () => {
    for (const [slug, specId] of [['engravement', 61], ['riftblade', 63], ['glyphic', 62]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
