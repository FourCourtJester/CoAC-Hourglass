import { useMemo, useState } from 'react'
import { Link } from 'react-router'
import { classBySpecId, DATA_VERSION, specById } from '../data/classes.ts'
import { useSpells, withReplaced, type SpellBook } from '../data/spells.ts'
import { sim } from '../sim/client.ts'
import { simRequest, type SimSettings } from '../sim/request.ts'
import type { APLRotation, AuraStats, PlayerStats, ProgressMetrics } from '../sim/types.ts'
import { GameIcon } from '../ui/GameIcon.tsx'
import { Icon } from '../ui/icons.tsx'
import { SupportBox } from '../ui/SupportBox.tsx'
import { fmtOne, fmtWhole } from '../ui/format.ts'
import { CharacterStats } from './CharacterStats.tsx'
import { Loadout } from './Loadout.tsx'
import { loadoutOf } from './missing.ts'
import { MissingGear } from './MissingGear.tsx'
import { TalentTrees } from './talents/TalentTrees.tsx'
import { Results, type Run } from './results/Results.tsx'
import { namedSpells, rotationSpellName, readRotation, writeRotation, type Row } from './rotation/model.ts'
import { RotationEditor, type Names, type Saved } from './rotation/RotationEditor.tsx'
import type { Pickable } from './rotation/SpellPicker.tsx'
import { SettingsCard } from './SettingsCard.tsx'
import { Weights, type WeightsRun } from './Weights.tsx'
import type { LoadedCharacter } from './SpecPage.tsx'
import { blankCharacter, isBlank, simulates, type SimSpec } from './specs.ts'
import { saveSim, useStored } from './storage.ts'

/**
 * The rotation in use, kept in this browser: a preset by its ID, one of the player's own (Saved) by
 * its ID, or "custom", a preset with edits that aren't saved under a name.
 */
interface StoredRotation {
  presetId: string
  rotation: APLRotation
}

const CUSTOM = 'custom'

/** The spells, auras, debuffs and damage over time the character's rotation can name, with names and icons. */
function useNames(stats: PlayerStats, targetAuras: AuraStats[], book: SpellBook): Names {
  return useMemo(() => {
    const byId = (id: number): Pickable => {
      const s = book.get(id)
      return { id, name: s?.name || `Spell ${id}`, ...(s?.icon && { icon: s.icon }), ...(s?.as && { as: s.as }) }
    }
    const conditionName = (p: Pickable): Pickable => ({ ...p, name: rotationSpellName(p.id, p.name) })
    const spells: Pickable[] = []
    const dots: Pickable[] = []
    for (const [id, s] of namedSpells(stats.metadata?.spells ?? [])) {
      const p = byId(id)
      const notes = [s.isMajorCooldown && 'cooldown', s.hasDot && 'DoT', s.isChanneled && 'channel'].filter(Boolean)
      const entry = notes.length ? { ...p, note: notes.join(' · ') } : p
      if (s.isCastable && !s.prepullOnly) spells.push(entry)
      if (s.hasDot) dots.push(conditionName(entry))
    }
    const auraList = (list: AuraStats[]) => {
      const seen = new Set<number>()
      const out: Pickable[] = []
      for (const a of list) {
        const id = a.id?.spellId
        if (!id || seen.has(id)) continue
        seen.add(id)
        const p = conditionName(byId(id))
        out.push(a.maxStacks > 1 ? { ...p, note: `${a.maxStacks} stacks` } : p)
      }
      return out
    }
    const auras = auraList(stats.metadata?.auras ?? [])
    const debuffs = auraList(targetAuras)
    const byName = (a: Pickable, b: Pickable) => a.name.localeCompare(b.name)
    return { spells: spells.sort(byName), dots: dots.sort(byName), auras: auras.sort(byName), debuffs: debuffs.sort(byName), byId }
  }, [stats, targetAuras, book])
}

/** The rotation's rows, kept in this browser as they change, and the player's own rotations. */
function useRotation(spec: SimSpec) {
  const first = spec.presets[0]!
  const [stored, setStored] = useStored<StoredRotation>(`${spec.slug}.rotation`, () => ({ presetId: first.id, rotation: first.rotation }))
  const [mine, setMine] = useStored<Saved[]>(`${spec.slug}.rotations`, () => [])
  const own = Array.isArray(mine) ? mine : []
  // A preset is read from the code, so a newer preset replaces what was kept; one since taken out
  // (or a saved rotation since deleted) gives way to the first.
  const preset = spec.presets.find((p) => p.id === stored.presetId)
  const saved = own.find((r) => r.id === stored.presetId)
  const lost = !preset && !saved && stored.presetId !== CUSTOM
  const current = preset?.rotation ?? saved?.rotation ?? (lost ? first.rotation : stored.rotation)
  const [rows, setRowsState] = useState<Row[]>(() => readRotation(current))
  const prepull = current.prepullActions
  const presetId = preset?.id ?? saved?.id ?? (lost ? first.id : CUSTOM)

  const setRows = (next: Row[]) => {
    setRowsState(next)
    const rotation = writeRotation(next, prepull)
    if (saved) {
      setMine(own.map((r) => (r.id === saved.id ? { ...r, rotation } : r)))
      setStored({ presetId: saved.id, rotation })
    } else setStored({ presetId: CUSTOM, rotation })
  }
  const choosePreset = (id: string) => {
    const p = spec.presets.find((x) => x.id === id) ?? own.find((x) => x.id === id)
    if (!p) return
    setRowsState(readRotation(p.rotation))
    setStored({ presetId: p.id, rotation: p.rotation })
  }
  /** Saves the list as it is as a new rotation of the player's own, and moves to it. */
  const saveNew = () => {
    const taken = new Set(own.map((r) => r.name))
    let n = own.length + 1
    while (taken.has(`My rotation ${n}`)) n++
    const r: Saved = { id: `mine-${Date.now().toString(36)}`, name: `My rotation ${n}`, rotation: writeRotation(rows, prepull) }
    setMine([...own, r])
    setStored({ presetId: r.id, rotation: r.rotation })
    return r.id
  }
  const rename = (id: string, name: string) => setMine(own.map((r) => (r.id === id ? { ...r, name } : r)))
  const remove = (id: string) => {
    setMine(own.filter((r) => r.id !== id))
    if (id === presetId) {
      setRowsState(readRotation(first.rotation))
      setStored({ presetId: first.id, rotation: first.rotation })
    }
  }
  /** Saves a shared rotation as one of the player's own, under a name not yet taken, and moves to it. */
  const importRotation = (name: string, rotation: APLRotation) => {
    const taken = new Set([...own.map((r) => r.name), ...spec.presets.map((p) => p.name)])
    let unique = name
    for (let n = 2; taken.has(unique); n++) unique = `${name} (${n})`
    const r: Saved = { id: `mine-${Date.now().toString(36)}`, name: unique, rotation }
    setMine([...own, r])
    setRowsState(readRotation(rotation))
    setStored({ presetId: r.id, rotation })
  }
  const name = preset?.name ?? saved?.name ?? (lost ? first.name : 'Custom')
  return { rows, setRows, presetId, presetName: name, saved: own, choosePreset, saveNew, rename, remove, importRotation, rotation: () => writeRotation(rows, prepull) }
}

type Tab = 'results' | 'weights' | 'rotation' | 'character' | 'talents'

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
  const played = useMemo(() => withReplaced(book, character.stats.coacTalents ?? []), [book, character.stats])
  const names = useNames(character.stats, character.targetAuras, played)
  const rotation = useRotation(spec)
  const fights = simulates(spec)
  const blank = isBlank(spec, character.saved.link) ? blankCharacter(spec) : undefined
  const [tab, setTab] = useState<Tab>(fights ? 'results' : 'rotation')
  const [progress, setProgress] = useState<ProgressMetrics>()
  const [running, setRunning] = useState(false)
  const [error, setError] = useState<string>()
  const [run, setRun] = useState<Run>()
  const [previous, setPrevious] = useState<Run>()
  const [weights, setWeights] = useState<WeightsRun>()
  const [weighing, setWeighing] = useState(false)
  const [weightsProgress, setWeightsProgress] = useState<ProgressMetrics>()
  const [weightsError, setWeightsError] = useState<string>()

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
      const dps = result.raidMetrics.parties[0]?.players[0]?.dps.avg
      if (dps !== undefined)
        saveSim(character.saved.link, {
          dps,
          at: Date.now(),
          duration: settings.duration,
          iterations: settings.iterations,
          targetLevel: settings.targetLevel,
          rotation: rotation.presetName,
          data: DATA_VERSION,
        })
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setRunning(false)
    }
  }

  const measureWeights = async () => {
    setWeighing(true)
    setWeightsError(undefined)
    setWeightsProgress(undefined)
    try {
      const req = simRequest(spec, character.saved.link, settings, rotation.rotation())
      const result = await sim().coacWeights({ sim: { ...req, simOptions: { ...req.simOptions, debugFirstIteration: false } } }, setWeightsProgress)
      setWeights({ result, settings, rotationName: rotation.presetName })
    } catch (err) {
      setWeightsError(err instanceof Error ? err.message : String(err))
    } finally {
      setWeighing(false)
    }
  }
  const busy = running || weighing

  const done = progress?.completedIterations ?? 0
  const total = progress?.totalIterations || settings.iterations
  const lastDps = run?.result.raidMetrics.parties[0]?.players[0]?.dps.avg
  const prevDps = previous?.result.raidMetrics.parties[0]?.players[0]?.dps.avg
  const delta = lastDps !== undefined && prevDps !== undefined ? lastDps - prevDps : undefined
  const tabs: [Tab, string][] = [
    ...(fights ? ([['results', 'Results'], ['weights', 'Weights']] as [Tab, string][]) : []),
    ['rotation', 'Rotation'],
    ['character', 'Character'],
    ['talents', 'Talents'],
  ]

  return (
    <div className="workspace" style={{ '--class-color': cls.color } as React.CSSProperties}>
      <header className="char-bar">
        <GameIcon name={info.icon} size={44} className="char-icon" />
        <div className="char-text">
          <div className="char-name">
            {character.saved.name || 'Unnamed character'}
            {character.saved.note && <span className="char-note">{character.saved.note}</span>}
          </div>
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
          <a className="button-secondary" href={blank?.planner ?? character.saved.link} target="_blank" rel="noopener noreferrer">
            Open in Masterwork <Icon name="external" size={14} />
          </a>
          <button type="button" className="button-secondary" onClick={onChange}>
            Change character
          </button>
        </div>
      </header>

      {blank && (
        <div className="blank-note" role="note">
          <Icon name="question" size={16} />
          <p>
            This is a blank {info.name}: no gear and every talent at top rank (the first of each choice), more than a character can buy, so
            the whole rotation can be tried. To use your own gear and talents,{' '}
            <a href={blank.planner} target="_blank" rel="noopener noreferrer">
              build the character in Masterwork
            </a>{' '}
            and press its <strong>Sim</strong> button (or copy its <strong>Share</strong> link and load it with Change character).
          </p>
        </div>
      )}

      <MissingGear stats={character.stats} />

      <div className="workspace-grid">
        <aside className="workspace-side">
          {fights ? (
            <>
              <section className="card run-card" aria-label="Run the sim">
                <div className="card-body">
                  <button type="button" className="button-primary run-button" onClick={() => void simulate()} disabled={busy}>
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
              <SettingsCard spec={spec} settings={settings} onSettings={onSettings} wand={character.stats.coacWand} disabled={busy} />
            </>
          ) : (
            <RotationsOnly name={info.name} />
          )}
          <SupportBox />
        </aside>

        <main className="workspace-main">
          <div className="tabs" role="tablist" aria-label="Workspace">
            {tabs.map(([key, label]) => (
              <button key={key} type="button" role="tab" aria-selected={tab === key} className={`tab${tab === key ? ' is-on' : ''}`} onClick={() => setTab(key)}>
                {label}
                {key === 'rotation' && rotation.presetId === CUSTOM && <span className="tab-dot" aria-label="edited" />}
                {key === 'weights' && weighing && <span className="spinner tab-spinner" aria-label="measuring" />}
              </button>
            ))}
          </div>
          <div role="tabpanel" className="tab-panel">
            {tab === 'results' &&
              (run ? (
                <Results key={run.tookMs} run={run} book={played} />
              ) : (
                <div className="empty card">
                  <div className="card-body">
                    <Icon name="hourglass" size={32} />
                    <h2>No results yet</h2>
                    <p className="muted">
                      Press Simulate to run {fmtWhole(settings.iterations)} fights of {settings.duration} seconds with the rotation{' '}
                      <button type="button" className="link-button" onClick={() => setTab('rotation')}>
                        {rotation.presetName}
                      </button>
                      .
                    </p>
                    <button type="button" className="button-primary" onClick={() => void simulate()} disabled={busy}>
                      <Icon name="play" /> Simulate
                    </button>
                  </div>
                </div>
              ))}
            {tab === 'weights' && (
              <Weights
                run={weights}
                running={weighing}
                progress={weightsProgress}
                error={weightsError}
                settings={settings}
                rotationName={rotation.presetName}
                disabled={busy}
                onRun={() => void measureWeights()}
              />
            )}
            {tab === 'rotation' && (
              <RotationEditor
                spec={spec}
                rows={rotation.rows}
                onRows={rotation.setRows}
                presetId={rotation.presetId}
                onPreset={rotation.choosePreset}
                saved={rotation.saved}
                onSaveNew={rotation.saveNew}
                onRename={rotation.rename}
                onRemove={rotation.remove}
                onImport={rotation.importRotation}
                current={rotation.rotation}
                names={names}
              />
            )}
            {tab === 'character' && (
              <div className="character-tab">
                <Loadout entries={loadoutOf(character.stats)} book={book} marks={fights} />
                <CharacterStats stats={character.stats} />
              </div>
            )}
            {tab === 'talents' && <TalentTrees trees={character.stats.coacTalents ?? []} book={book} marks={fights} />}
          </div>
          <p className="workspace-foot muted">
            Not your spec? <Link to="/">Pick another</Link>.
          </p>
        </main>
      </div>
    </div>
  )
}

/** In place of the Simulate button, for a spec the sim doesn't fight with yet. */
function RotationsOnly({ name }: { name: string }) {
  return (
    <section className="card run-card" aria-label="Rotations only">
      <h2 className="card-title">
        <Icon name="hourglass" /> Rotations only
      </h2>
      <div className="card-body">
        <p>Hourglass doesn't sim {name} yet. Its page builds rotations: start from the server's, change it, then export it to share.</p>
        <p className="muted">Rotations you build here are kept in this browser, and work in the sim once it fights as {name}.</p>
      </div>
    </section>
  )
}
