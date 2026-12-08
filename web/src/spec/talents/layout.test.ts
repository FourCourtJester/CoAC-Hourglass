import { describe, expect, it } from 'vitest'
import type { CoacTalent } from '../../sim/types.ts'
import { choicePairs, gridLayout, specTrack, statusCounts, trackSpots, treeLinks } from './layout.ts'

const at = (id: number, row: number, column: number, more: Partial<CoacTalent> = {}): CoacTalent => ({ id, name: `T${id}`, placed: true, row, column, bought: true, ...more })

describe('gridLayout', () => {
  it('puts a choice pair in one spot and shifts the top left to 0', () => {
    const tree = [at(1, 2, 3), at(2, 3, 3, { connects: [1] }), at(3, 3, 3), at(4, 3, 4)]
    expect(choicePairs(tree).get(2)?.id).toBe(3)
    const { cells, rows, columns } = gridLayout(tree)
    expect(cells).toHaveLength(3)
    expect(cells[1]).toMatchObject({ row: 1, column: 0, talent: { id: 2 }, choice: { id: 3 } })
    expect([rows, columns]).toEqual([2, 2])
    expect(treeLinks(cells).map(([a, b]) => [a.talent.id, b.talent.id])).toEqual([[1, 2]])
  })

  it('lays out talents without places four to a row', () => {
    const tree = [1, 2, 3, 4, 5].map((id) => ({ id, name: `T${id}` }))
    const { rows, columns } = gridLayout(tree)
    expect([rows, columns]).toEqual([2, 4])
  })
})

describe('specTrack', () => {
  it('moves a last column of granted passives to the track', () => {
    const tree = [at(1, 0, 0), at(2, 1, 0), at(3, 0, 5, { bought: false, level: 10 }), at(4, 1, 5, { bought: false, level: 20 })]
    const { grid, track } = specTrack(tree)
    expect(grid.map((t) => t.id)).toEqual([1, 2])
    const spots = trackSpots(track, { name: 'Track', kind: 'track', talents: [{ id: 9, name: 'A', choiceGroup: 7, level: 30 }, { id: 10, name: 'B', choiceGroup: 7, level: 30, rank: 1 }] })
    expect(spots.map((s) => s.options.map((t) => t.id))).toEqual([[3], [4], [9, 10]])
  })

  it('keeps a last column with bought talents in the grid', () => {
    const tree = [at(1, 0, 0), at(2, 0, 5)]
    expect(specTrack(tree).track).toEqual([])
  })
})

it('counts learned talents by status', () => {
  const counts = statusCounts([{ name: 'C', kind: 'class', talents: [at(1, 0, 0, { rank: 1, status: 'CoacTalentModeled' }), at(2, 0, 1, { rank: 2, status: 'CoacTalentNotYet' }), at(3, 0, 2)] }])
  expect(counts).toEqual({ CoacTalentModeled: 1, CoacTalentNotYet: 1 })
})
