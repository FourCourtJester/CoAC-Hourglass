import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Ranger', () => {
  it('sims the Ranger specs on the generic player', () => {
    for (const [slug, specId] of [['archery', 28], ['brigand', 30], ['farstrider', 29]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
