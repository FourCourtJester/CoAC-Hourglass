import { useMemo, useState } from 'react'
import { Link } from 'react-router'
import { classBySpecId, specById } from '../data/classes.ts'
import { useSpells, type SpellBook } from '../data/spells.ts'
import { sim } from '../sim/client.ts'
import { simRequest, type SimSettings } from '../sim/request.ts'
import type { APLRotation, PlayerStats, ProgressMetrics } from '../sim/types.ts'
import { GameIcon } from '../ui/GameIcon.tsx'
import { Icon } from '../ui/icons.tsx'
import { fmtOne, fmtWhole } from '../ui/format.ts'
import { CharacterStats } from './CharacterStats.tsx'
import { Results, type Run } from './results/Results.tsx'
import { readRotation, writeRotation, type Row } from './rotation/model.ts'
import { RotationEditor, type Names } from './rotation/RotationEditor.tsx'
import type { Pickable } from './rotation/SpellPicker.tsx'
import { SettingsCard } from './SettingsCard.tsx'
import type { LoadedCharacter } from './SpecPage.tsx'
import type { SimSpec } from './specs.ts'
import { useStored } from './storage.ts'

/** The rotation kept in this browser: a preset by its ID, or "custom" with the edited list. */
interface StoredRotation {
  presetId: string
  rotation: APLRotation
}

const CUSTOM = 'custom'

/** The spells, auras and damage over time the character's rotation can name, with names and icons. */
function useNames(stats: PlayerStats, book: SpellBook): Names {
  return useMemo(() => {
    const byId = (id: number): Pickable => {
      const s = book.get(id)
      return { id, name: s?.name || `Spell ${id}`, ...(s?.icon && { icon: s.icon }) }
    }
    const seen = new Set<number>()
    const spells: Pickable[] = []
    const dots: Pickable[] = []
    for (const s of stats.metadata?.spells ?? []) {
      const id = s.id?.spellId
      if (!id || seen.has(id)) continue
      seen.add(id)
      const p = byId(id)
      const notes = [s.isMajorCooldown && 'cooldown', s.hasDot && 'DoT', s.isChanneled && 'channel'].filter(Boolean)
      const entry = notes.length ? { ...p, note: notes.join(' · ') } : p
      if (s.isCastable && !s.prepullOnly) spells.push(entry)
      if (s.hasDot) dots.push(entry)
    }
    const auraSeen = new Set<number>()
    const auras: Pickable[] = []
    for (const a of stats.metadata?.auras ?? []) {
      const id = a.id?.spellId
      if (!id || auraSeen.has(id)) continue
      auraSeen.add(id)
      const p = byId(id)
      auras.push(a.maxStacks > 1 ? { ...p, note: `${a.maxStacks} stacks` } : p)
    }
    const byName = (a: Pickable, b: Pickable) => a.name.localeCompare(b.name)
    return { spells: spells.sort(byName), dots: dots.sort(byName), auras: auras.sort(byName), byId }
  }, [stats, book])
}

/** The rotation's rows, kept in this browser as they change. */
function useRotation(spec: SimSpec) {
  const first = spec.presets[0]!
  const [stored, setStored] = useStored<StoredRotation>(`${spec.slug}.rotation`, () => ({ presetId: first.id, rotation: first.rotation }))
  // A preset is read from the code, so a newer preset replaces what was kept.
  const preset = spec.presets.find((p) => p.id === stored.presetId)
  const [rows, setRowsState] = useState<Row[]>(() => readRotation(preset?.rotation ?? stored.rotation))
  const prepull = (preset?.rotation ?? stored.rotation).prepullActions

  const setRows = (next: Row[]) => {
    setRowsState(next)
    setStored({ presetId: CUSTOM, rotation: writeRotation(next, prepull) })
  }
  const choosePreset = (id: string) => {
    const p = spec.presets.find((x) => x.id === id)
    if (!p) return
    setRowsState(readRotation(p.rotation))
    setStored({ presetId: p.id, rotation: p.rotation })
  }
  return { rows, setRows, presetId: preset ? preset.id : CUSTOM, presetName: preset?.name ?? 'Custom rotation', choosePreset, rotation: () => writeRotation(rows, prepull) }
}

type Tab = 'results' | 'rotation' | 'character'

/** A loaded character: run the sim, edit the rotation, read the results. */
export function Workspace({
  spec,
  character,
  settings,
  onSettings,
  onChange,
}: {
  spec: SimSpec
  character: LoadedCharacter
  settings: SimSettings
  onSettings: (s: SimSettings) => void
  onChange: () => void
}) {
  const cls = classBySpecId.get(spec.specId)!
  const info = specById.get(spec.specId)!
  const book = useSpells()
  const names = useNames(character.stats, book)
  const rotation = useRotation(spec)
  const [tab, setTab] = useState<Tab>('results')
  const [progress, setProgress] = useState<ProgressMetrics>()
  const [running, setRunning] = useState(false)
  const [error, setError] = useState<string>()
  const [run, setRun] = useState<Run>()
  const [previous, setPrevious] = useState<Run>()

  const simulate = async () => {
    setRunning(true)
    setError(undefined)
    setProgress(undefined)
    const start = performance.now()
    try {
      const result = await sim().raidSim(simRequest(spec, character.saved.link, settings, rotation.rotation()), setProgress)
      setPrevious(run)
      setRun({ result, settings, rotationName: rotation.presetName, tookMs: performance.now() - start })
      setTab('results')
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setRunning(false)
    }
  }

  const done = progress?.completedIterations ?? 0
  const total = progress?.totalIterations || settings.iterations
  const lastDps = run?.result.raidMetrics.parties[0]?.players[0]?.dps.avg
  const prevDps = previous?.result.raidMetrics.parties[0]?.players[0]?.dps.avg
  const delta = lastDps !== undefined && prevDps !== undefined ? lastDps - prevDps : undefined
  const tabs: [Tab, string][] = [
    ['results', 'Results'],
    ['rotation', 'Rotation'],
    ['character', 'Character'],
  ]

  return (
    <div className="workspace" style={{ '--class-color': cls.color } as React.CSSProperties}>
      <header className="char-bar">
        <GameIcon name={info.icon} size={44} className="char-icon" />
        <div className="char-text">
          <div className="char-name">{character.saved.name || 'Unnamed character'}</div>
          <div className="char-meta">
            <GameIcon name={cls.icon} size={14} /> {info.name} {cls.name}
            {character.saved.race && <> · {character.saved.race}</>}
            {character.saved.fromAddon && (
              <span className="char-addon" data-tip={'From the add-on\nThis character was exported from the game by the Masterwork add-on.'}>
                <Icon name="check" size={12} /> from the add-on
              </span>
            )}
          </div>
        </div>
        <div className="char-actions">
          <a className="button-secondary" href={character.saved.link} target="_blank" rel="noopener noreferrer">
            Open in Masterwork <Icon name="external" size={14} />
          </a>
          <button type="button" className="button-secondary" onClick={onChange}>
            Change character
          </button>
        </div>
      </header>

      <div className="workspace-grid">
        <aside className="workspace-side">
          <section className="card run-card" aria-label="Run the sim">
            <div className="card-body">
              <button type="button" className="button-primary run-button" onClick={() => void simulate()} disabled={running}>
                {running ? <span className="spinner" aria-hidden="true" /> : <Icon name="play" />}
                {running ? 'Simulating…' : 'Simulate'}
              </button>
              {running && (
                <div className="run-progress" role="progressbar" aria-valuemin={0} aria-valuemax={total} aria-valuenow={done} aria-label="Fights simmed">
                  <div className="run-progress-track">
                    <div className="run-progress-fill" style={{ width: `${total ? (done / total) * 100 : 0}%` }} />
                  </div>
                  <div className="run-progress-text muted">
                    {progress ? `${fmtWhole(done)} / ${fmtWhole(total)} fights` : 'Starting the sim…'}
                    {progress?.dps ? ` · ${fmtOne(progress.dps)} DPS so far` : ''}
                  </div>
                </div>
              )}
              {!running && lastDps !== undefined && (
                <div className="run-last">
                  <span className="muted">Last run</span>
                  <strong>{fmtOne(lastDps)} DPS</strong>
                  {delta !== undefined && Math.abs(delta) >= 0.05 && (
                    <span className={`run-delta ${delta > 0 ? 'is-up' : 'is-down'}`} data-tip={'Change\nAgainst the run before it.'}>
                      {delta > 0 ? '▲' : '▼'} {fmtOne(Math.abs(delta))}
                    </span>
                  )}
                </div>
              )}
              {error && (
                <p className="error-box" role="alert">
                  {error}
                </p>
              )}
            </div>
          </section>
          <SettingsCard spec={spec} settings={settings} onSettings={onSettings} disabled={running} />
        </aside>

        <main className="workspace-main">
          <div className="tabs" role="tablist" aria-label="Workspace">
            {tabs.map(([key, label]) => (
              <button key={key} type="button" role="tab" aria-selected={tab === key} className={`tab${tab === key ? ' is-on' : ''}`} onClick={() => setTab(key)}>
                {label}
                {key === 'rotation' && rotation.presetId === CUSTOM && <span className="tab-dot" aria-label="edited" />}
              </button>
            ))}
          </div>
          <div role="tabpanel" className="tab-panel">
            {tab === 'results' &&
              (run ? (
                <Results key={run.tookMs} run={run} book={book} />
              ) : (
                <div className="empty card">
                  <div className="card-body">
                    <Icon name="hourglass" size={32} />
                    <h2>No results yet</h2>
                    <p className="muted">
                      Press Simulate to run {fmtWhole(settings.iterations)} fights of {settings.duration} seconds with the{' '}
                      <button type="button" className="link-button" onClick={() => setTab('rotation')}>
                        {rotation.presetName.toLowerCase()}
                      </button>
                      .
                    </p>
                    <button type="button" className="button-primary" onClick={() => void simulate()} disabled={running}>
                      <Icon name="play" /> Simulate
                    </button>
                  </div>
                </div>
              ))}
            {tab === 'rotation' && (
              <RotationEditor
                spec={spec}
                rows={rotation.rows}
                onRows={rotation.setRows}
                presetId={rotation.presetId}
                onPreset={rotation.choosePreset}
                names={names}
              />
            )}
            {tab === 'character' && <CharacterStats stats={character.stats} />}
          </div>
        </main>
      </div>
      <p className="workspace-foot muted">
        Not your spec? <Link to="/">Pick another</Link>.
      </p>
    </div>
  )
}
