import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Reaper', () => {
  it('sims the Reaper specs on the generic player', () => {
    for (const [slug, specId] of [['harvest', 56], ['soul', 55], ['domination', 57]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
