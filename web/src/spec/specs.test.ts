import { describe, expect, it } from 'vitest'
import { CLASSES } from '../data/classes.ts'
import { ALL_SPECS, SIM_SPECS, simSpecById, simSpecBySlug } from './specs.ts'

describe('spec pages', () => {
  it('has a page for every spec, each at its own address', () => {
    const specs = CLASSES.flatMap((c) => c.specs)
    expect(ALL_SPECS).toHaveLength(specs.length)
    expect(simSpecBySlug.size).toBe(specs.length)
    for (const s of specs) expect(simSpecById.get(s.id)?.slug).toMatch(/^[a-z0-9]+(-[a-z0-9]+)*$/)
  })
  it('sims each spec once, at a spec the classes have', () => {
    const ids = SIM_SPECS.map((s) => s.specId)
    expect(new Set(ids).size).toBe(ids.length)
    expect(new Set(SIM_SPECS.map((s) => s.slug)).size).toBe(ids.length)
    const known = new Set(CLASSES.flatMap((c) => c.specs.map((s) => s.id)))
    for (const id of ids) expect(known.has(id)).toBe(true)
  })
  it("doesn't take a folder the site already has", () => {
    for (const dir of ['assets', 'data', 'sim']) expect(simSpecBySlug.has(dir)).toBe(false)
  })
  it('keeps Grovekeeper where Masterwork links to it', () => {
    expect(simSpecBySlug.get('grovekeeper')?.specId).toBe(58)
  })
})
