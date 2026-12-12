import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Starcaller', () => {
  it('sims the Starcaller specs on the generic player', () => {
    for (const [slug, specId] of [['sentinel', 44], ['warden', 45], ['moon-guard', 100], ['moon-priest', 43]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
