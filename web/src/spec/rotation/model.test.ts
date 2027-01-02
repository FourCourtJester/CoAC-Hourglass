import { describe, expect, it } from 'vitest'
import { SIM_SPECS } from '../specs.ts'
import { namedSpells, rotationSpellName, readClause, readRotation, writeClause, writeRotation } from './model.ts'
import type { APLValue, SpellStats } from '../../sim/types.ts'

describe('rotation model', () => {
  it('reads and writes every preset unchanged', () => {
    for (const spec of SIM_SPECS)
      for (const preset of spec.presets) {
        const { prepullActions, priorityList } = preset.rotation
        expect(writeRotation(readRotation(preset.rotation), prepullActions).priorityList).toEqual(priorityList)
      }
  })

  it('reads the clauses it knows', () => {
    const cases: [APLValue, string][] = [
      [{ not: { val: { dotIsActive: { spellId: { spellId: 5 } } } } }, 'dotActive'],
      [{ cmp: { op: 'OpGe', lhs: { currentRage: {} }, rhs: { const: { val: '30' } } } }, 'rage'],
      [{ cmp: { op: 'OpLt', lhs: { auraRemainingTime: { auraId: { spellId: 7 } } }, rhs: { const: { val: '2s' } } } }, 'auraTime'],
      [{ isExecutePhase: { threshold: 'E35' } }, 'execute'],
      [{ auraIsActive: { auraId: { spellId: 9 }, sourceUnit: { type: 'CurrentTarget' } } }, 'debuffActive'],
      [{ not: { val: { auraIsActive: { auraId: { spellId: 9 }, sourceUnit: { type: 'CurrentTarget' } } } } }, 'debuffActive'],
      [{ cmp: { op: 'OpGe', lhs: { auraNumStacks: { auraId: { spellId: 9 }, sourceUnit: { type: 'CurrentTarget' } } }, rhs: { const: { val: '3' } } } }, 'debuffStacks'],
      [{ cmp: { op: 'OpLt', lhs: { auraRemainingTime: { auraId: { spellId: 9 }, sourceUnit: { type: 'CurrentTarget' } } }, rhs: { const: { val: '2s' } } } }, 'debuffTime'],
    ]
    for (const [value, kind] of cases) {
      const clause = readClause(value)
      expect(clause.kind).toBe(kind)
      expect(writeClause(clause)).toEqual(value)
    }
  })

  it('keeps what it cannot read', () => {
    const odd: APLValue = { or: { vals: [{ currentTime: {} }] } }
    expect(readClause(odd)).toEqual({ kind: 'raw', value: odd })
    expect(writeClause(readClause(odd))).toEqual(odd)
  })

  it('keeps aura conditions on other units as they are', () => {
    const pet: APLValue = { auraIsActive: { auraId: { spellId: 9 }, sourceUnit: { type: 'Pet', index: 0 } } }
    expect(readClause(pet)).toEqual({ kind: 'raw', value: pet })
    const numbered: APLValue = { auraIsActive: { auraId: { spellId: 9 }, sourceUnit: { type: 5 } } }
    expect(readClause(numbered)).toEqual({ kind: 'debuffActive', id: 9, negate: false })
    const self: APLValue = { auraIsActive: { auraId: { spellId: 9 }, sourceUnit: { type: 'Self' } } }
    expect(readClause(self).kind).toBe('auraActive')
  })
})

describe('namedSpells', () => {
  const spell = (spellId: number, has: Partial<SpellStats>) => ({ id: { spellId }, ...has }) as SpellStats

  it('takes the copy that can be cast, wherever it is', () => {
    const repeat = spell(1, { hasDot: true })
    const button = spell(1, { isCastable: true })
    expect(namedSpells([repeat, button]).get(1)).toBe(button)
    expect(namedSpells([button, repeat]).get(1)).toBe(button)
  })

  it('takes the first of several alike', () => {
    const [first, second] = [spell(2, {}), spell(2, {})]
    const [button, other] = [spell(3, { isCastable: true }), spell(3, { isCastable: true })]
    const named = namedSpells([first, second, button, other])
    expect(named.get(2)).toBe(first)
    expect(named.get(3)).toBe(button)
  })
})


describe('Umbral Glaive condition labels', () => {
  it('distinguishes the ready proc from the target leech', () => {
    expect(rotationSpellName(504588, 'Umbral Glaive')).toBe('Umbral Glaive (ready proc)')
    expect(rotationSpellName(501134, 'Umbral Glaive')).toBe('Umbral Glaive (target DoT)')
    expect(rotationSpellName(504608, 'Hex of Malice')).toBe('Hex of Malice')
  })
  it('round trips the distinct ready and remaining-time clauses', () => {
    const ready: APLValue = { auraIsActive: { auraId: { spellId: 504588 } } }
    const leech: APLValue = { cmp: { op: 'OpLt', lhs: { dotRemainingTime: { spellId: { spellId: 501134 } } }, rhs: { const: { val: '2s' } } } }
    expect(readClause(ready)).toEqual({ kind: 'auraActive', id: 504588, negate: false })
    expect(readClause(leech)).toEqual({ kind: 'dotTime', id: 501134, op: 'OpLt', value: 2 })
    expect(writeClause(readClause(ready))).toEqual(ready)
    expect(writeClause(readClause(leech))).toEqual(leech)
  })
})
