import { describe, expect, it } from 'vitest'
import { changesBetween, groupCharacters, keepCharacter, keepSim, KEEP, type SavedCharacter, type SavedSim } from './characters.ts'

const char = (query: string, usedAt: number, more: Partial<SavedCharacter> = {}): SavedCharacter => ({
  link: `https://example.com/#/?${query}`,
  name: 'Primal Ekawa',
  specId: 58,
  race: 'Draenei',
  fromAddon: false,
  usedAt,
  ...more,
})
const sim = (dps: number, at = 1): SavedSim => ({ dps, at, duration: 180, iterations: 1000, targetLevel: 63, rotation: 'Default', data: 'x' })

describe('keepCharacter', () => {
  it('keeps each build as an attempt, newest first', () => {
    const list = keepCharacter(keepCharacter([], char('i=a&s=58&g=1', 1, { id: 'a' })), char('i=a&s=58&g=2', 2, { id: 'a' }))
    expect(list.map((c) => c.usedAt)).toEqual([2, 1])
  })

  it('keeps one attempt, with its first date and its sim, when the same build comes back', () => {
    const first = keepCharacter([], char('i=a&s=58&g=1&v=1', 1, { id: 'a' }))
    const simmed = keepSim(first, first[0]!.link, sim(800))
    const list = keepCharacter(simmed, char('i=a&s=58&g=1&d=note&v=2', 5, { id: 'a', note: 'note' }))
    expect(list).toHaveLength(1)
    expect(list[0]).toMatchObject({ addedAt: 1, usedAt: 5, note: 'note', sim: { dps: 800 } })
  })

  it('keeps the same build of two characters apart, and no more than the limit', () => {
    expect(keepCharacter([char('i=a&g=1', 1, { id: 'a' })], char('i=b&g=1', 2, { id: 'b' }))).toHaveLength(2)
    let list: SavedCharacter[] = []
    for (let i = 0; i < KEEP + 5; i++) list = keepCharacter(list, char(`i=a&g=${i}`, i, { id: 'a' }))
    expect(list).toHaveLength(KEEP)
    expect(list[0]!.usedAt).toBe(KEEP + 4)
  })
})

describe('groupCharacters', () => {
  it("gathers attempts by Masterwork's ID, even once renamed", () => {
    const groups = groupCharacters(
      [char('i=a&g=1', 1, { id: 'a' }), char('i=b&g=1', 2, { id: 'b' }), char('i=a&g=2', 3, { id: 'a', name: 'Renamed' })],
      'used',
    )
    expect(groups.map((g) => [g.latest.name, g.attempts.map((a) => a.number)])).toEqual([
      ['Renamed', [2, 1]],
      ['Primal Ekawa', [1]],
    ])
  })

  it('puts an attempt without an ID with the only character it can be', () => {
    const old = char('g=1', 1)
    expect(groupCharacters([old, char('i=a&g=2', 2, { id: 'a' })], 'used')).toHaveLength(1)
    expect(groupCharacters([old, char('i=a&g=2', 2, { id: 'a' }), char('i=b&g=2', 3, { id: 'b' })], 'used')).toHaveLength(3)
    expect(groupCharacters([old, char('g=2', 2)], 'used')).toHaveLength(1)
    expect(groupCharacters([old, char('g=2', 2, { specId: 57 })], 'used')).toHaveLength(2)
  })

  it('sorts characters and attempts, and finds the best', () => {
    const list = [
      char('i=a&g=1', 1, { id: 'a', name: 'Zed', sim: sim(900) }),
      char('i=a&g=2', 4, { id: 'a', name: 'Zed', sim: sim(700) }),
      char('i=a&g=3', 2, { id: 'a', name: 'Zed' }),
      char('i=b&g=1', 5, { id: 'b', name: 'Amy', sim: sim(800) }),
    ]
    const order = (sort: 'used' | 'dps' | 'name') => groupCharacters(list, sort).map((g) => g.latest.name)
    expect(order('used')).toEqual(['Amy', 'Zed'])
    expect(order('dps')).toEqual(['Zed', 'Amy'])
    expect(order('name')).toEqual(['Amy', 'Zed'])
    const zed = groupCharacters(list, 'dps')[0]!
    expect(zed.best?.sim?.dps).toBe(900)
    expect(zed.attempts.map((a) => [a.number, a.character.sim?.dps])).toEqual([[1, 900], [3, 700], [2, undefined]])
  })
})

describe('changesBetween', () => {
  it('names what differs', () => {
    expect(changesBetween('#/?g=1.2.3&t=5-1_6-2', '#/?g=1.9.3.4&t=5-1_6-1_7s-1')).toBe('Neck, Back, 1 talent, Class buffs')
    expect(changesBetween('#/?g=1.2.3.4.5', '#/?g=6.7.8.9.10&k=1')).toBe('5 gear slots, Consumables')
    expect(changesBetween('#/?g=1+20&t=5b-1', '#/?g=1%2B20&d=note')).toBe('Nothing the sim uses')
  })
})
