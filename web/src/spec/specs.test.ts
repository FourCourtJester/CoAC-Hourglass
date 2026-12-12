import { describe, expect, it } from 'vitest'
import { CLASSES } from '../data/classes.ts'
import { ALL_SPECS, simSpecById, simSpecBySlug } from './specs.ts'

describe('spec pages', () => {
  it('has a page for every spec, each at its own address', () => {
    const specs = CLASSES.flatMap((c) => c.specs)
    expect(ALL_SPECS).toHaveLength(specs.length)
    expect(simSpecBySlug.size).toBe(specs.length)
    for (const s of specs) expect(simSpecById.get(s.id)?.slug).toMatch(/^[a-z0-9]+(-[a-z0-9]+)*$/)
  })
  it("doesn't take a folder the site already has", () => {
    for (const dir of ['assets', 'data', 'sim']) expect(simSpecBySlug.has(dir)).toBe(false)
  })
  it('keeps Grovekeeper where Masterwork links to it', () => {
    expect(simSpecBySlug.get('grovekeeper')?.specId).toBe(58)
  })
  it('sims Wildwalker as a Primalist, starting from the server\'s rotation', () => {
    const ww = simSpecBySlug.get('wildwalker')
    expect(ww).toMatchObject({ specId: 59, protoClass: 'ClassPrimalist', specField: 'wildwalker', status: 'Alpha' })
    expect(ww?.presets).toEqual([])
  })
  it("sims Maelstrom on the generic player, starting from the server's rotation", () => {
    const ms = simSpecBySlug.get('maelstrom')
    expect(ms).toMatchObject({ specId: 14, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    expect(ms?.presets).toEqual([])
  })
  it('sims the Starcaller specs on the generic player', () => {
    for (const [slug, specId] of [['sentinel', 44], ['warden', 45], ['moon-guard', 100], ['moon-priest', 43]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
