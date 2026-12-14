import { describe, expect, it } from 'vitest'
import { SIM_SPECS } from '../specs.ts'
import { readClause, readRotation, writeClause, writeRotation } from './model.ts'
import type { APLValue } from '../../sim/types.ts'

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
