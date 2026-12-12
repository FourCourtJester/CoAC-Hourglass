import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Primalist', () => {
  it("sims Wildwalker as a Primalist, starting from the server's rotation", () => {
    const ww = simSpecBySlug.get('wildwalker')
    expect(ww).toMatchObject({ specId: 59, protoClass: 'ClassPrimalist', specField: 'wildwalker', status: 'Alpha' })
    expect(ww?.presets).toEqual([])
  })
})
