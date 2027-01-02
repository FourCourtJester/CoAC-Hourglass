import type { APLAction, APLListItem, APLRotation, APLValue, ActionID, CompareOp, SpellStats, UnitReference } from '../../sim/types.ts'

/**
 * The rotation editor's view of a rotation: a list of actions, each with conditions that must all
 * hold. It reads and writes the sim's own rotation (proto/apl.proto); a condition it can't show as
 * a clause is kept as it is, as a "raw" clause.
 */

export type Op = 'OpLt' | 'OpLe' | 'OpGt' | 'OpGe' | 'OpEq' | 'OpNe'

export const OPS: { op: Op; label: string }[] = [
  { op: 'OpLt', label: '<' },
  { op: 'OpLe', label: '≤' },
  { op: 'OpGt', label: '>' },
  { op: 'OpGe', label: '≥' },
  { op: 'OpEq', label: '=' },
  { op: 'OpNe', label: '≠' },
]

export type Clause =
  | { kind: 'auraActive'; id: number; negate: boolean }
  | { kind: 'dotActive'; id: number; negate: boolean }
  | { kind: 'spellReady'; id: number; negate: boolean }
  | { kind: 'execute'; threshold: 'E20' | 'E25' | 'E35'; negate: boolean }
  | { kind: 'auraStacks'; id: number; op: Op; value: number }
  | { kind: 'auraTime'; id: number; op: Op; value: number }
  | { kind: 'debuffActive'; id: number; negate: boolean }
  | { kind: 'debuffStacks'; id: number; op: Op; value: number }
  | { kind: 'debuffTime'; id: number; op: Op; value: number }
  | { kind: 'dotTime'; id: number; op: Op; value: number }
  | { kind: 'rage'; op: Op; value: number }
  | { kind: 'manaPct'; op: Op; value: number }
  | { kind: 'timeLeft'; op: Op; value: number }
  | { kind: 'raw'; value: APLValue }

export type ClauseKind = Clause['kind']

/** What each clause is about: what it names, and its unit when it compares a number. */
export const CLAUSE_KINDS: { kind: Exclude<ClauseKind, 'raw'>; label: string; target?: 'aura' | 'debuff' | 'dot' | 'spell'; unit?: string }[] = [
  { kind: 'auraActive', label: 'Aura is active', target: 'aura' },
  { kind: 'auraStacks', label: 'Aura stacks', target: 'aura' },
  { kind: 'auraTime', label: 'Aura time left', target: 'aura', unit: 's' },
  { kind: 'debuffActive', label: 'Debuff is active', target: 'debuff' },
  { kind: 'debuffStacks', label: 'Debuff stacks', target: 'debuff' },
  { kind: 'debuffTime', label: 'Debuff time left', target: 'debuff', unit: 's' },
  { kind: 'dotActive', label: 'DoT is ticking', target: 'dot' },
  { kind: 'dotTime', label: 'DoT time left', target: 'dot', unit: 's' },
  { kind: 'spellReady', label: 'Spell is ready', target: 'spell' },
  { kind: 'rage', label: 'Rage' },
  { kind: 'manaPct', label: 'Mana', unit: '%' },
  { kind: 'timeLeft', label: 'Fight time left', unit: 's' },
  { kind: 'execute', label: 'Execute phase' },
]

/** One line of the rotation. */
export interface Row {
  /** Stable while editing, for React's keys and dragging. */
  key: string
  enabled: boolean
  notes?: string
  /** What to do: a spell to cast, "use other cooldowns", or an action kept as it is. */
  action: { kind: 'cast'; id: ActionID } | { kind: 'cooldowns' } | { kind: 'raw'; value: APLAction }
  clauses: Clause[]
}

/**
 * The character's spells by ID, each as the copy a rotation plays (GetAPLSpell in sim/core/apl_helpers.go).
 * A spell can have several, such as a free repeat beside its button: it's the first that can be cast, or
 * else the first.
 */
export function namedSpells(all: SpellStats[]): Map<number, SpellStats> {
  const out = new Map<number, SpellStats>()
  for (const s of all) {
    const id = s.id?.spellId
    if (!id) continue
    const had = out.get(id)
    if (!had || (s.isCastable && !had.isCastable)) out.set(id, s)
  }
  return out
}

/** The name displayed for a selectable rotation action or condition. */
export function rotationSpellName(id: number, name?: string): string {
  // The player proc and the leech on the target have the same name in the spell export.
  if (id === 504588) return 'Umbral Glaive (ready proc)'
  if (id === 501134) return 'Umbral Glaive (target DoT)'
  return name || `Spell ${id}`
}

let nextKey = 1
export const newKey = () => `r${nextKey++}`

// ---------- Reading ----------

const spellOf = (id?: ActionID) => id?.spellId ?? 0

function num(v: APLValue | undefined): number | undefined {
  const text = v?.const?.val
  if (text === undefined) return undefined
  const n = parseFloat(text)
  return Number.isFinite(n) ? n : undefined
}

function isOnly(v: APLValue, key: string): boolean {
  return Object.keys(v).length === 1 && key in v
}

/** Whom an aura condition reads: the player (no unit, or Self), the current target, or another unit, which the editor keeps raw. */
function unitOf(u?: UnitReference): 'self' | 'target' | 'other' {
  if (!u) return 'self'
  const { type, ...rest } = u
  if (Object.keys(rest).length > 0) return 'other'
  if (type === undefined || type === 'Unknown' || type === 0 || type === 'Self' || type === 4) return 'self'
  if (type === 'CurrentTarget' || type === 5) return 'target'
  return 'other'
}

function readCompare(v: APLValue): Clause | undefined {
  const cmp = v.cmp
  if (!cmp) return undefined
  const value = num(cmp.rhs)
  const lhs = cmp.lhs
  if (value === undefined || !lhs) return undefined
  const op = cmp.op as Op
  if (lhs.auraNumStacks) {
    const unit = unitOf(lhs.auraNumStacks.sourceUnit)
    if (unit !== 'other') return { kind: unit === 'target' ? 'debuffStacks' : 'auraStacks', id: spellOf(lhs.auraNumStacks.auraId), op, value }
  }
  if (lhs.auraRemainingTime) {
    const unit = unitOf(lhs.auraRemainingTime.sourceUnit)
    if (unit !== 'other') return { kind: unit === 'target' ? 'debuffTime' : 'auraTime', id: spellOf(lhs.auraRemainingTime.auraId), op, value }
  }
  if (lhs.dotRemainingTime) return { kind: 'dotTime', id: spellOf(lhs.dotRemainingTime.spellId), op, value }
  if (lhs.currentRage) return { kind: 'rage', op, value }
  if (lhs.currentManaPercent) return { kind: 'manaPct', op, value }
  if (lhs.remainingTime) return { kind: 'timeLeft', op, value }
  return undefined
}

function readSimple(v: APLValue, negate: boolean): Clause | undefined {
  if (v.auraIsActive && isOnly(v, 'auraIsActive') && v.auraIsActive.auraId?.spellId) {
    const unit = unitOf(v.auraIsActive.sourceUnit)
    if (unit !== 'other') return { kind: unit === 'target' ? 'debuffActive' : 'auraActive', id: v.auraIsActive.auraId.spellId, negate }
  }
  if (v.dotIsActive && isOnly(v, 'dotIsActive') && v.dotIsActive.spellId?.spellId)
    return { kind: 'dotActive', id: v.dotIsActive.spellId.spellId, negate }
  if (v.spellIsReady && isOnly(v, 'spellIsReady') && v.spellIsReady.spellId?.spellId)
    return { kind: 'spellReady', id: v.spellIsReady.spellId.spellId, negate }
  if (v.isExecutePhase && isOnly(v, 'isExecutePhase')) return { kind: 'execute', threshold: v.isExecutePhase.threshold ?? 'E20', negate }
  return undefined
}

/** One condition as a clause; anything else is kept raw. */
export function readClause(v: APLValue): Clause {
  if (v.not?.val && isOnly(v, 'not')) {
    const inner = readSimple(v.not.val, true)
    if (inner) return inner
  }
  return readSimple(v, false) ?? (isOnly(v, 'cmp') ? readCompare(v) : undefined) ?? { kind: 'raw', value: v }
}

/** A condition as clauses that must all hold. */
export function readCondition(v?: APLValue): Clause[] {
  if (!v) return []
  if (v.and && isOnly(v, 'and')) return (v.and.vals ?? []).map(readClause)
  return [readClause(v)]
}

export function readRow(item: APLListItem): Row {
  const { condition, ...rest } = item.action ?? {}
  let action: Row['action']
  if (rest.castSpell && Object.keys(rest).length === 1 && rest.castSpell.spellId && !rest.castSpell.target) action = { kind: 'cast', id: rest.castSpell.spellId }
  else if (rest.autocastOtherCooldowns && Object.keys(rest).length === 1) action = { kind: 'cooldowns' }
  else action = { kind: 'raw', value: rest as APLAction }
  return { key: newKey(), enabled: !item.hide, ...(item.notes && { notes: item.notes }), action, clauses: readCondition(condition) }
}

export function readRotation(r: APLRotation): Row[] {
  return (r.priorityList ?? []).map(readRow)
}

// ---------- Writing ----------

const id = (spellId: number): ActionID => ({ spellId })
const cmp = (op: Op, lhs: APLValue, value: number, unit = ''): APLValue => ({ cmp: { op: op as CompareOp, lhs, rhs: { const: { val: `${value}${unit}` } } } })
const maybeNot = (v: APLValue, negate: boolean): APLValue => (negate ? { not: { val: v } } : v)
const onTarget: UnitReference = { type: 'CurrentTarget' }

export function writeClause(c: Clause): APLValue {
  switch (c.kind) {
    case 'auraActive':
      return maybeNot({ auraIsActive: { auraId: id(c.id) } }, c.negate)
    case 'dotActive':
      return maybeNot({ dotIsActive: { spellId: id(c.id) } }, c.negate)
    case 'spellReady':
      return maybeNot({ spellIsReady: { spellId: id(c.id) } }, c.negate)
    case 'execute':
      return maybeNot({ isExecutePhase: { threshold: c.threshold } }, c.negate)
    case 'auraStacks':
      return cmp(c.op, { auraNumStacks: { auraId: id(c.id) } }, c.value)
    case 'auraTime':
      return cmp(c.op, { auraRemainingTime: { auraId: id(c.id) } }, c.value, 's')
    case 'debuffActive':
      return maybeNot({ auraIsActive: { auraId: id(c.id), sourceUnit: onTarget } }, c.negate)
    case 'debuffStacks':
      return cmp(c.op, { auraNumStacks: { auraId: id(c.id), sourceUnit: onTarget } }, c.value)
    case 'debuffTime':
      return cmp(c.op, { auraRemainingTime: { auraId: id(c.id), sourceUnit: onTarget } }, c.value, 's')
    case 'dotTime':
      return cmp(c.op, { dotRemainingTime: { spellId: id(c.id) } }, c.value, 's')
    case 'rage':
      return cmp(c.op, { currentRage: {} }, c.value)
    case 'manaPct':
      return cmp(c.op, { currentManaPercent: {} }, c.value, '%')
    case 'timeLeft':
      return cmp(c.op, { remainingTime: {} }, c.value, 's')
    case 'raw':
      return c.value
  }
}

export function writeCondition(clauses: Clause[]): APLValue | undefined {
  if (clauses.length === 0) return undefined
  if (clauses.length === 1) return writeClause(clauses[0]!)
  return { and: { vals: clauses.map(writeClause) } }
}

export function writeRow(row: Row): APLListItem {
  const condition = writeCondition(row.clauses)
  const action: APLAction =
    row.action.kind === 'cast'
      ? { castSpell: { spellId: row.action.id } }
      : row.action.kind === 'cooldowns'
        ? { autocastOtherCooldowns: {} }
        : { ...row.action.value }
  return {
    ...(row.enabled ? {} : { hide: true }),
    ...(row.notes && { notes: row.notes }),
    action: condition ? { condition, ...action } : action,
  }
}

export function writeRotation(rows: Row[], prepull?: APLRotation['prepullActions']): APLRotation {
  return { type: 'TypeAPL', ...(prepull?.length && { prepullActions: prepull }), priorityList: rows.map(writeRow) }
}

/** A clause of a kind, with a starting value. */
export function newClause(kind: Exclude<ClauseKind, 'raw'>, firstId: number): Clause {
  switch (kind) {
    case 'auraActive':
    case 'debuffActive':
    case 'dotActive':
    case 'spellReady':
      return { kind, id: firstId, negate: false }
    case 'execute':
      return { kind, threshold: 'E20', negate: false }
    case 'auraStacks':
    case 'debuffStacks':
      return { kind, id: firstId, op: 'OpGe', value: 1 }
    case 'auraTime':
    case 'debuffTime':
    case 'dotTime':
      return { kind, id: firstId, op: 'OpLt', value: 2 }
    case 'rage':
      return { kind, op: 'OpGe', value: 30 }
    case 'manaPct':
      return { kind, op: 'OpGe', value: 20 }
    case 'timeLeft':
      return { kind, op: 'OpGt', value: 10 }
  }
}
