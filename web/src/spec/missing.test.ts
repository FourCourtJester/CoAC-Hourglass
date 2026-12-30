import { describe, expect, it } from 'vitest'
import type { PlayerStats } from '../sim/types.ts'
import { loadoutOf, missingOf } from './missing.ts'

const stats = {
  coacLoadout: [
    { kind: 'missing', id: 999999, slot: 'trinket1', name: 'Item 999999', note: 'Not in the game data.' },
    { kind: 'missing', id: 19577, slot: 'neck', name: 'Rage of Mugamba', note: "Not out yet: from the Zul'Gurub preview." },
    { kind: 'consumable', id: 13447, slot: 'guardian', name: 'Elixir of the Sages' },
  ],
} as PlayerStats

describe("gear the sim doesn't have", () => {
  it('is listed by slot, apart from what the link switches on', () => {
    expect(missingOf(stats)).toEqual([
      { slot: 'Trinket 1', name: 'Item 999999', note: 'Not in the game data.' },
      { slot: 'Neck', name: 'Rage of Mugamba', note: "Not out yet: from the Zul'Gurub preview." },
    ])
    expect(loadoutOf(stats).map((e) => e.name)).toEqual(['Elixir of the Sages'])
  })

  it('is nothing for a character without any', () => {
    expect(missingOf({} as PlayerStats)).toEqual([])
    expect(loadoutOf({} as PlayerStats)).toEqual([])
  })
})
