import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Stormbringer', () => {
  it("sims Maelstrom on the generic player, starting from the server's rotation", () => {
    const ms = simSpecBySlug.get('maelstrom')
    expect(ms).toMatchObject({ specId: 14, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    expect(ms?.presets).toEqual([])
  })
})
