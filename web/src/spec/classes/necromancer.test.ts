import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Necromancer', () => {
  it("sims Rime on the generic player, starting from the server's rotation", () => {
    const rime = simSpecBySlug.get('rime')
    expect(rime).toMatchObject({ specId: 36, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    expect(rime?.presets).toEqual([])
  })
})
