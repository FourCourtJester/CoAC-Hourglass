import { useEffect, useRef, useState } from 'react'
import type { APLRotation } from '../../sim/types.ts'
import { Help } from '../../ui/Help.tsx'
import { Icon } from '../../ui/icons.tsx'
import type { SimSpec } from '../specs.ts'
import { CLAUSE_KINDS, newClause, newKey, OPS, type Clause, type ClauseKind, type Op, type Row } from './model.ts'
import { SharePanel, type ShareMode } from './SharePanel.tsx'
import { SpellPicker, type Pickable } from './SpellPicker.tsx'
import { spellOfRow, turnedSpells, withSpell } from './turned.ts'

/** What the rotation can name: the character's spells, its auras, the debuffs it puts on the target and its damage over time. */
export interface Names {
  spells: Pickable[]
  auras: Pickable[]
  debuffs: Pickable[]
  dots: Pickable[]
  /** Any spell ID to a name and icon, for those not in the lists. */
  byId: (id: number) => Pickable
}

/** A rotation of the player's own, kept in this browser. */
export interface Saved {
  id: string
  name: string
  rotation: APLRotation
}

const listFor = (target: 'aura' | 'debuff' | 'dot' | 'spell', names: Names) =>
  target === 'aura' ? names.auras : target === 'debuff' ? names.debuffs : target === 'dot' ? names.dots : names.spells

/** A list that has `id` in it, adding it if the character doesn't have it. */
/** The list, with the chosen ID first if the character doesn't have it: a rotation made for
 * another build can name a talent this one lacks, and the sim skips its row. */
function withId(list: Pickable[], id: number, names: Names): Pickable[] {
  return list.some((p) => p.id === id) ? list : [{ ...names.byId(id), note: 'not on this character', missing: true }, ...list]
}

function OpSelect({ op, onChange }: { op: Op; onChange: (op: Op) => void }) {
  return (
    <select className="clause-op" aria-label="Comparison" value={op} onChange={(e) => onChange(e.target.value as Op)}>
      {OPS.map((o) => (
        <option key={o.op} value={o.op}>
          {o.label}
        </option>
      ))}
    </select>
  )
}

function NumberInput({ value, unit, onChange, label }: { value: number; unit?: string; label: string; onChange: (v: number) => void }) {
  return (
    <span className="clause-num">
      <input
        type="number"
        aria-label={label}
        value={value}
        step="any"
        onChange={(e) => Number.isFinite(e.target.valueAsNumber) && onChange(e.target.valueAsNumber)}
      />
      {unit && <span className="clause-unit">{unit}</span>}
    </span>
  )
}

/** One condition, edited in place. */
function ClauseEditor({ clause, names, onChange, onRemove }: { clause: Clause; names: Names; onChange: (c: Clause) => void; onRemove: () => void }) {
  const meta = CLAUSE_KINDS.find((k) => k.kind === clause.kind)
  let body: React.ReactNode
  switch (clause.kind) {
    case 'raw':
      body = (
        <span className="clause-raw" data-tip={`Custom condition\n${JSON.stringify(clause.value)}`} tabIndex={0}>
          Custom condition
        </span>
      )
      break
    case 'execute':
      body = (
        <>
          <NegateToggle negate={clause.negate} onChange={(negate) => onChange({ ...clause, negate })} positive="in" negative="not in" />
          <select
            className="clause-op"
            aria-label="Execute threshold"
            value={clause.threshold}
            onChange={(e) => onChange({ ...clause, threshold: e.target.value as typeof clause.threshold })}
          >
            <option value="E20">execute (below 20%)</option>
            <option value="E25">execute (below 25%)</option>
            <option value="E35">execute (below 35%)</option>
          </select>
        </>
      )
      break
    case 'auraActive':
    case 'debuffActive':
    case 'dotActive':
    case 'spellReady': {
      const list = withId(listFor(meta!.target!, names), clause.id, names)
      const words = { auraActive: ['is active', 'is not active'], debuffActive: ['is on the target', 'is not on the target'], dotActive: ['is ticking', 'is not ticking'], spellReady: ['is ready', 'is not ready'] }[clause.kind]
      body = (
        <>
          <SpellPicker compact value={clause.id} options={list} label={meta!.label} onPick={(id) => onChange({ ...clause, id })} />
          <NegateToggle negate={clause.negate} onChange={(negate) => onChange({ ...clause, negate })} positive={words[0]!} negative={words[1]!} />
        </>
      )
      break
    }
    case 'auraStacks':
    case 'auraTime':
    case 'debuffStacks':
    case 'debuffTime':
    case 'dotTime': {
      const list = withId(listFor(meta!.target!, names), clause.id, names)
      const what = clause.kind === 'auraStacks' || clause.kind === 'debuffStacks' ? 'stacks' : 'time left'
      body = (
        <>
          <SpellPicker compact value={clause.id} options={list} label={meta!.label} onPick={(id) => onChange({ ...clause, id })} />
          <span className="clause-word">{what}</span>
          <OpSelect op={clause.op} onChange={(op) => onChange({ ...clause, op })} />
          <NumberInput value={clause.value} {...(meta?.unit && { unit: meta.unit })} label={meta!.label} onChange={(value) => onChange({ ...clause, value })} />
        </>
      )
      break
    }
    case 'rage':
    case 'manaPct':
    case 'timeLeft':
      body = (
        <>
          <span className="clause-word">{meta!.label}</span>
          <OpSelect op={clause.op} onChange={(op) => onChange({ ...clause, op })} />
          <NumberInput value={clause.value} {...(meta?.unit && { unit: meta.unit })} label={meta!.label} onChange={(value) => onChange({ ...clause, value })} />
        </>
      )
      break
  }
  return (
    <span className={`clause clause-${clause.kind}`}>
      {body}
      <button type="button" className="clause-remove" aria-label="Remove condition" onClick={onRemove}>
        <Icon name="x" size={12} />
      </button>
    </span>
  )
}

function NegateToggle({ negate, onChange, positive, negative }: { negate: boolean; onChange: (n: boolean) => void; positive: string; negative: string }) {
  return (
    <button type="button" className={`clause-negate${negate ? ' is-negated' : ''}`} aria-pressed={negate} onClick={() => onChange(!negate)} data-tip="Click to flip">
      {negate ? negative : positive}
    </button>
  )
}

/** The kinds of condition to add: those that name something need something to name. */
function AddClause({ names, onAdd }: { names: Names; onAdd: (kind: Exclude<ClauseKind, 'raw'>) => void }) {
  return (
    <select
      className="clause-add"
      aria-label="Add a condition"
      value=""
      onChange={(e) => {
        if (e.target.value) onAdd(e.target.value as Exclude<ClauseKind, 'raw'>)
      }}
    >
      <option value="">+ Condition</option>
      {CLAUSE_KINDS.filter((k) => !k.target || listFor(k.target, names).length > 0).map((k) => (
        <option key={k.kind} value={k.kind}>
          {k.label}
        </option>
      ))}
    </select>
  )
}

/** What an action does, for the row. */
function ActionCell({ row, names, onChange }: { row: Row; names: Names; onChange: (r: Row) => void }) {
  const action = row.action
  if (action.kind === 'cast') {
    const turned = turnedSpells(names.spells, names.auras, names.byId)
    const spells = turned.length ? [...names.spells, ...turned].sort((a, b) => a.name.localeCompare(b.name)) : names.spells
    const id = spellOfRow(row, spells)
    return (
      <SpellPicker
        value={id}
        options={withId(spells, id, names)}
        label="Spell to cast"
        onPick={(spellId) => onChange(withSpell(row, spellId, names.auras))}
      />
    )
  }
  if (action.kind === 'cooldowns')
    return (
      <span className="action-fixed">
        <span className="action-glyph" aria-hidden="true">
          <Icon name="hourglass" />
        </span>
        Use other cooldowns
        <Help tip={'Use other cooldowns\nUses any major cooldown this list doesn’t name, as soon as it’s ready: trinkets, racials and the like.'} />
      </span>
    )
  const kind = Object.keys(action.value).find((k) => k !== 'condition') ?? 'action'
  return (
    <span className="action-fixed" data-tip={`Kept as it is\n${JSON.stringify(action.value)}`} tabIndex={0}>
      <span className="action-glyph" aria-hidden="true">
        {'{}'}
      </span>
      {kind.replace(/([A-Z])/g, ' $1').replace(/^./, (c) => c.toUpperCase())}
    </span>
  )
}

/** The priority list: the sim does the first action whose conditions all hold, again and again. */
export function RotationEditor({
  spec,
  rows,
  onRows,
  presetId,
  onPreset,
  saved,
  onSaveNew,
  onRename,
  onRemove,
  onImport,
  current,
  names,
}: {
  spec: SimSpec
  rows: Row[]
  onRows: (rows: Row[]) => void
  presetId: string
  onPreset: (id: string) => void
  saved: Saved[]
  /** Saves the list as a new rotation of the player's own; its ID. */
  onSaveNew: () => string
  onRename: (id: string, name: string) => void
  onRemove: (id: string) => void
  /** Saves a shared rotation as one of the player's own and moves to it. */
  onImport: (name: string, rotation: APLRotation) => void
  /** The rotation in use, as the sim gets it. */
  current: () => APLRotation
  names: Names
}) {
  const [dragging, setDragging] = useState<number>()
  const [over, setOver] = useState<number>()
  const [armed, setArmed] = useState<number>()

  const update = (i: number, row: Row) => onRows(rows.map((r, j) => (j === i ? row : r)))
  const move = (from: number, to: number) => {
    if (from === to || to < 0 || to >= rows.length) return
    const next = [...rows]
    const [row] = next.splice(from, 1)
    next.splice(to, 0, row!)
    onRows(next)
  }
  const preset = spec.presets.find((p) => p.id === presetId)
  const mine = saved.find((r) => r.id === presetId)
  const enabledCount = rows.filter((r) => r.enabled).length
  // A rotation just made has its name selected, to type over.
  const [named, setNamed] = useState<string>()
  const [deleting, setDeleting] = useState(false)
  const [sharing, setSharing] = useState<ShareMode>()
  const nameBox = useRef<HTMLInputElement>(null)
  useEffect(() => {
    if (named && named === mine?.id) nameBox.current?.select()
  }, [named, mine?.id])
  useEffect(() => setDeleting(false), [presetId])

  return (
    <div className="rotation">
      <div className="rotation-presets" role="radiogroup" aria-label="Rotation">
        {spec.presets.map((p) => (
          <button
            key={p.id}
            type="button"
            role="radio"
            aria-checked={p.id === presetId}
            className={`chip${p.id === presetId ? ' is-on' : ''}`}
            data-tip={`${p.name}\n${p.description}`}
            onClick={() => onPreset(p.id)}
          >
            {p.name}
          </button>
        ))}
        {saved.map((r) => (
          <button
            key={r.id}
            type="button"
            role="radio"
            aria-checked={r.id === presetId}
            className={`chip${r.id === presetId ? ' is-on' : ''}`}
            data-tip={`${r.name}\nYour own rotation, kept in this browser.`}
            onClick={() => onPreset(r.id)}
          >
            {r.name}
          </button>
        ))}
        {!preset && !mine && (
          <span className="chip is-on chip-static" role="radio" aria-checked="true">
            <Icon name="pencil" size={12} /> Custom
          </span>
        )}
        <button
          type="button"
          className="chip chip-new"
          data-tip={`New rotation\nSaves the list below as a rotation of your own, kept in this browser to use again. Its changes are saved as you make them.`}
          onClick={() => setNamed(onSaveNew())}
        >
          <Icon name="plus" size={12} /> New rotation
        </button>
        <span className="rotation-share">
          <button type="button" className="button-secondary button-small" aria-pressed={sharing === 'export'} onClick={() => setSharing(sharing === 'export' ? undefined : 'export')} data-tip={"Export\nThe rotation in use as JSON, to share with other players."}>
            <Icon name="download" size={12} /> Export
          </button>
          <button type="button" className="button-secondary button-small" aria-pressed={sharing === 'import'} onClick={() => setSharing(sharing === 'import' ? undefined : 'import')} data-tip={"Import\nA rotation another player exported, saved as one of your own."}>
            <Icon name="upload" size={12} /> Import
          </button>
        </span>
      </div>
      {sharing && (
        <SharePanel
          key={`${sharing}-${presetId}`}
          mode={sharing}
          spec={spec.slug}
          name={preset?.name ?? mine?.name ?? 'Custom'}
          rotation={current}
          onImport={onImport}
          onClose={() => setSharing(undefined)}
        />
      )}
      {mine && (
        <div className="rotation-own">
          <label className="field-label" htmlFor="rotation-name">
            Name
          </label>
          <input
            id="rotation-name"
            ref={nameBox}
            className="rotation-name"
            value={mine.name}
            maxLength={40}
            onChange={(e) => onRename(mine.id, e.target.value)}
            onBlur={(e) => {
              if (!e.target.value.trim()) onRename(mine.id, 'My rotation')
            }}
          />
          {deleting ? (
            <>
              <button type="button" className="button-danger" onClick={() => onRemove(mine.id)}>
                <Icon name="trash" /> Delete it
              </button>
              <button type="button" className="link-button" onClick={() => setDeleting(false)}>
                Keep it
              </button>
            </>
          ) : (
            <button type="button" className="icon-button icon-button-danger" aria-label="Delete this rotation" data-tip="Delete this rotation" onClick={() => setDeleting(true)}>
              <Icon name="trash" />
            </button>
          )}
        </div>
      )}
      <p className="rotation-help muted">
        {preset
          ? preset.description
          : mine
            ? 'Your own rotation, kept in this browser: changes are saved as you make them.'
            : `Your changes to ${spec.presets[0]!.name}, kept until you pick another rotation. Press New rotation to save them under a name.`}{' '}
        The sim casts the first spell in the list that’s ready and whose conditions all hold, then looks again from the top.
      </p>

      <ol className="rotation-list">
        {rows.map((row, i) => (
          <li
            key={row.key}
            className={`rotation-row${row.enabled ? '' : ' is-off'}${dragging === i ? ' is-dragging' : ''}${over === i && dragging !== undefined && dragging !== i ? (dragging < i ? ' drop-after' : ' drop-before') : ''}`}
            draggable={armed === i}
            onDragStart={(e) => {
              setDragging(i)
              e.dataTransfer.effectAllowed = 'move'
              e.dataTransfer.setData('text/plain', String(i))
            }}
            onDragOver={(e) => {
              if (dragging === undefined) return
              e.preventDefault()
              setOver(i)
            }}
            onDrop={(e) => {
              e.preventDefault()
              if (dragging !== undefined) move(dragging, i)
              setDragging(undefined)
              setOver(undefined)
            }}
            onDragEnd={() => {
              setDragging(undefined)
              setOver(undefined)
              setArmed(undefined)
            }}
          >
            <span
              className="row-grab"
              aria-hidden="true"
              onPointerDown={() => setArmed(i)}
              onPointerUp={() => setArmed(undefined)}
              data-tip="Drag to reorder"
            >
              <Icon name="grabber" />
            </span>
            <span className="row-num">{i + 1}</span>
            <label className="switch" data-tip={row.enabled ? 'On: the sim uses this line' : 'Off: the sim skips this line'}>
              <input type="checkbox" checked={row.enabled} onChange={(e) => update(i, { ...row, enabled: e.target.checked })} aria-label={`Use line ${i + 1}`} />
              <span className="switch-track" aria-hidden="true" />
            </label>
            <div className="row-main">
              <ActionCell row={row} names={names} onChange={(r) => update(i, r)} />
              <div className="row-clauses">
                {row.clauses.length > 0 && <span className="row-when">when</span>}
                {row.clauses.map((c, ci) => (
                  <span key={ci} className="clause-wrap">
                    {ci > 0 && <span className="clause-and">and</span>}
                    <ClauseEditor
                      clause={c}
                      names={names}
                      onChange={(nc) => update(i, { ...row, clauses: row.clauses.map((old, k) => (k === ci ? nc : old)) })}
                      onRemove={() => update(i, { ...row, clauses: row.clauses.filter((_, k) => k !== ci) })}
                    />
                  </span>
                ))}
                <AddClause
                  names={names}
                  onAdd={(kind) => {
                    const target = CLAUSE_KINDS.find((k) => k.kind === kind)?.target
                    const own = row.action.kind === 'cast' ? row.action.id.spellId : undefined
                    const first =
                      target === 'aura'
                        ? names.auras[0]?.id
                        : target === 'debuff'
                          ? (own && names.debuffs.some((d) => d.id === own) ? own : names.debuffs[0]?.id)
                          : target === 'dot'
                            ? (own && names.dots.some((d) => d.id === own) ? own : names.dots[0]?.id)
                            : (own ?? names.spells[0]?.id)
                    update(i, { ...row, clauses: [...row.clauses, newClause(kind, first ?? 0)] })
                  }}
                />
              </div>
            </div>
            <div className="row-tools">
              <button type="button" className="icon-button" aria-label="Move up" disabled={i === 0} onClick={() => move(i, i - 1)}>
                <Icon name="chevron-up" />
              </button>
              <button type="button" className="icon-button" aria-label="Move down" disabled={i === rows.length - 1} onClick={() => move(i, i + 1)}>
                <Icon name="chevron-down" />
              </button>
              <button type="button" className="icon-button icon-button-danger" aria-label="Remove line" onClick={() => onRows(rows.filter((_, j) => j !== i))}>
                <Icon name="trash" />
              </button>
            </div>
          </li>
        ))}
      </ol>
      {rows.length === 0 && <p className="rotation-empty muted">No lines: the sim will use {spec.slug}’s built-in rotation.</p>}
      {rows.length > 0 && enabledCount === 0 && <p className="rotation-empty muted">Every line is off: the sim will use the built-in rotation.</p>}

      <div className="rotation-footer">
        <button
          type="button"
          className="button-secondary"
          onClick={() => {
            const first = names.spells[0]
            if (first) onRows([...rows, { key: newKey(), enabled: true, action: { kind: 'cast', id: { spellId: first.id } }, clauses: [] }])
          }}
          disabled={names.spells.length === 0}
        >
          <Icon name="plus" /> Add a spell
        </button>
        {!preset && !mine && (
          <button type="button" className="link-button" onClick={() => onPreset(spec.presets[0]!.id)}>
            Reset to {spec.presets[0]!.name}
          </button>
        )}
      </div>
    </div>
  )
}
