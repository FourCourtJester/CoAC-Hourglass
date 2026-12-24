import { useMemo, useState } from 'react'
import { describeAction, nameLogLine, tipSpell, type SpellBook } from '../../data/spells.ts'
import type { SimSettings } from '../../sim/request.ts'
import type { ActionMetrics, RaidSimResult, UnitMetrics } from '../../sim/types.ts'
import { GameIcon } from '../../ui/GameIcon.tsx'
import { Help } from '../../ui/Help.tsx'
import { fmtOne, fmtPct, fmtTwo, fmtWhole } from '../../ui/format.ts'
import { Histogram } from './Histogram.tsx'

/** A finished run, with the settings it ran with. */
export interface Run {
  result: RaidSimResult
  settings: SimSettings
  /** The preset or "custom" it ran with. */
  rotationName: string
  /** How long it took to run, in ms. */
  tookMs: number
}

interface ActionRow {
  key: string
  name: string
  icon?: string
  id?: number
  owner?: string
  dps: number
  share: number
  casts: number
  landed: number
  critRate: number
  missRate: number
  avgHit: number
}

/** An action's tip: the spell's in-game tooltip, or its name for a melee swing, an item and the like. */
function tipOf(id: number | undefined, name: string) {
  return id ? { 'data-spell': id, tabIndex: 0 } : { 'data-tip': name, tabIndex: 0 }
}

function sum(m: ActionMetrics, f: (t: ActionMetrics['targets'][number]) => number | undefined): number {
  return (m.targets ?? []).reduce((s, t) => s + (f(t) ?? 0), 0)
}

/** Each damaging action's share of the DPS, per fight. */
function actionRows(player: UnitMetrics, iterations: number, book: SpellBook): ActionRow[] {
  const units: [UnitMetrics, string | undefined][] = [[player, undefined], ...(player.pets ?? []).map((p) => [p, p.name] as [UnitMetrics, string])]
  const all = units.flatMap(([u, owner]) => (u.actions ?? []).map((a) => [a, owner] as const))
  const totalDamage = all.reduce((s, [a]) => s + sum(a, (t) => t.damage), 0)
  const dps = player.dps?.avg ?? 0
  return all
    .map(([a, owner]) => {
      const damage = sum(a, (t) => t.damage)
      const landed = sum(a, (t) => (t.hits ?? 0) + (t.crits ?? 0) + (t.blocks ?? 0) + (t.glances ?? 0))
      const missed = sum(a, (t) => (t.misses ?? 0) + (t.dodges ?? 0) + (t.parries ?? 0))
      const what = describeAction(a.id, book)
      return {
        key: `${owner ?? ''}${what.key}`,
        name: what.name,
        ...(what.icon && { icon: what.icon }),
        ...(a.id.spellId && { id: tipSpell(a.id, book) }),
        ...(owner && { owner }),
        dps: totalDamage ? (dps * damage) / totalDamage : 0,
        share: totalDamage ? damage / totalDamage : 0,
        casts: sum(a, (t) => t.casts) / iterations,
        landed: landed / iterations,
        critRate: landed ? sum(a, (t) => t.crits) / landed : 0,
        missRate: landed + missed ? missed / (landed + missed) : 0,
        avgHit: landed ? damage / landed : 0,
      }
    })
    .filter((r) => r.dps > 0)
}

type SortKey = 'name' | 'share' | 'dps' | 'casts' | 'landed' | 'avgHit' | 'critRate' | 'missRate'

const COLUMNS: { key: SortKey; label: string; tip?: string; fmt: (r: ActionRow) => string }[] = [
  { key: 'share', label: 'Share', tip: 'Share\nThis ability’s part of your total damage, pets included.', fmt: (r) => fmtPct(r.share) },
  { key: 'dps', label: 'DPS', fmt: (r) => fmtOne(r.dps) },
  { key: 'casts', label: 'Casts', tip: 'Casts\nPer fight, on average.', fmt: (r) => fmtOne(r.casts) },
  { key: 'landed', label: 'Hits', tip: 'Hits\nHits and crits that landed per fight, ticks included.', fmt: (r) => (r.landed ? fmtOne(r.landed) : '—') },
  { key: 'avgHit', label: 'Avg hit', tip: 'Average hit\nDamage per landed hit, crits included.', fmt: (r) => (r.landed ? fmtWhole(r.avgHit) : '—') },
  { key: 'critRate', label: 'Crit', tip: 'Crit\nThe share of landed hits that crit.', fmt: (r) => (r.landed ? fmtPct(r.critRate) : '—') },
  { key: 'missRate', label: 'Miss', tip: 'Miss\nThe share of attempts that missed, or were dodged or parried.', fmt: (r) => fmtPct(r.missRate) },
]

function Breakdown({ rows }: { rows: ActionRow[] }) {
  const [sort, setSort] = useState<{ key: SortKey; desc: boolean }>({ key: 'dps', desc: true })
  const sorted = useMemo(() => {
    const out = [...rows].sort((a, b) => (sort.key === 'name' ? a.name.localeCompare(b.name) : a[sort.key] - b[sort.key]))
    return sort.desc ? out.reverse() : out
  }, [rows, sort])
  const top = Math.max(...rows.map((r) => r.share), 0)
  const header = (key: SortKey, label: string, tip?: string, num = true) => {
    const on = sort.key === key
    return (
      <th key={key} scope="col" className={num ? 'num' : undefined} aria-sort={on ? (sort.desc ? 'descending' : 'ascending') : 'none'}>
        <button type="button" className={`sort${on ? ' is-on' : ''}`} onClick={() => setSort({ key, desc: on ? !sort.desc : key !== 'name' })}>
          {label}
          <span className="sort-mark" aria-hidden="true">
            {on ? (sort.desc ? '▾' : '▴') : ''}
          </span>
        </button>
        {tip && <Help tip={tip} />}
      </th>
    )
  }
  return (
    <div className="table-scroll">
      <table className="data-table breakdown">
        <thead>
          <tr>
            {header('name', 'Ability', undefined, false)}
            {COLUMNS.map((c) => header(c.key, c.label, c.tip))}
          </tr>
        </thead>
        <tbody>
          {sorted.map((r) => (
            <tr key={r.key}>
              <th scope="row" className="ability" {...tipOf(r.id, r.name)}>
                <GameIcon name={r.icon} size={22} />
                <span className="ability-text">
                  <span className="ability-name">
                    {r.name}
                    {r.owner && <span className="ability-owner"> · {r.owner}</span>}
                  </span>
                  <span className="share-bar" aria-hidden="true">
                    <span style={{ width: `${top ? (r.share / top) * 100 : 0}%` }} />
                  </span>
                </span>
              </th>
              {COLUMNS.map((c) => (
                <td key={c.key} className="num">
                  {c.fmt(r)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function Auras({ player, fight, book }: { player: UnitMetrics; fight: number; book: SpellBook }) {
  const rows = (player.auras ?? [])
    .map((a) => ({ ...describeAction(a.id, book), uptime: (a.uptimeSecondsAvg ?? 0) / fight, procs: a.procsAvg ?? 0, id: tipSpell(a.id, book) }))
    .filter((a) => a.uptime > 0.0005 || a.procs > 0)
    .sort((a, b) => b.uptime - a.uptime)
  if (rows.length === 0) return <p className="muted">No buffs were tracked.</p>
  return (
    <div className="table-scroll">
      <table className="data-table">
        <thead>
          <tr>
            <th scope="col">Aura</th>
            <th scope="col" className="num">
              Uptime
            </th>
            <th scope="col" className="num">
              Procs <Help tip={'Procs\nTimes it started per fight, on average.'} />
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((a) => (
            <tr key={a.key}>
              <th scope="row" className="ability" {...tipOf(a.id, a.name)}>
                <GameIcon name={a.icon} size={22} />
                <span className="ability-text">
                  <span className="ability-name">{a.name}</span>
                  <span className="share-bar" aria-hidden="true">
                    <span style={{ width: `${Math.min(1, a.uptime) * 100}%` }} />
                  </span>
                </span>
              </th>
              <td className="num">{fmtPct(Math.min(1, a.uptime))}</td>
              <td className="num">{fmtOne(a.procs)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

const RESOURCE_NAMES: Record<string, string> = {
  ResourceTypeMana: 'Mana',
  ResourceTypeEnergy: 'Energy',
  ResourceTypeRage: 'Rage',
  ResourceTypeComboPoints: 'Combo points',
  ResourceTypeFocus: 'Focus',
  ResourceTypeHealth: 'Health',
  ResourceTypeRunicPower: 'Runic power',
}

function Resources({ player, iterations, book }: { player: UnitMetrics; iterations: number; book: SpellBook }) {
  const rows = (player.resources ?? [])
    .map((r) => {
      const gain = (r.gain ?? 0) / iterations
      const actual = (r.actualGain ?? 0) / iterations
      return { ...describeAction(r.id, book), id: tipSpell(r.id, book), type: RESOURCE_NAMES[r.type] ?? r.type.replace(/^ResourceType/, ''), events: (r.events ?? 0) / iterations, gain, wasted: Math.max(0, gain - actual) }
    })
    .filter((r) => r.gain > 0)
    .sort((a, b) => a.type.localeCompare(b.type) || b.gain - a.gain)
  if (rows.length === 0) return <p className="muted">No resources were gained.</p>
  return (
    <div className="table-scroll">
      <table className="data-table">
        <thead>
          <tr>
            <th scope="col">Source</th>
            <th scope="col">Resource</th>
            <th scope="col" className="num">
              Times
            </th>
            <th scope="col" className="num">
              Gained
            </th>
            <th scope="col" className="num">
              Wasted <Help tip={'Wasted\nGained while already full, so lost.'} />
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={`${r.type}${r.key}`}>
              <th scope="row" className="ability" {...tipOf(r.id, r.name)}>
                <GameIcon name={r.icon} size={22} />
                <span className="ability-name">{r.name}</span>
              </th>
              <td>{r.type}</td>
              <td className="num">{fmtOne(r.events)}</td>
              <td className="num">{fmtWhole(r.gain)}</td>
              <td className={`num${r.wasted > 0.05 * r.gain ? ' warn' : ''}`}>{fmtWhole(r.wasted)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

/** How many log lines to show before "Show more". */
const LOG_PAGE = 400

function CombatLog({ logs, book }: { logs: string; book: SpellBook }) {
  const [filter, setFilter] = useState('')
  const [limit, setLimit] = useState(LOG_PAGE)
  const lines = useMemo(() => logs.split('\n').filter((l) => l.trim()).map((l) => nameLogLine(l, book)), [logs, book])
  const shown = useMemo(() => {
    const q = filter.trim().toLowerCase()
    return q ? lines.filter((l) => l.toLowerCase().includes(q)) : lines
  }, [lines, filter])
  return (
    <div className="log">
      <div className="log-bar">
        <input
          type="search"
          placeholder="Filter, e.g. a spell name or “crit”"
          aria-label="Filter the combat log"
          value={filter}
          onChange={(e) => {
            setFilter(e.target.value)
            setLimit(LOG_PAGE)
          }}
        />
        <span className="muted">
          {fmtWhole(shown.length)} of {fmtWhole(lines.length)} lines
        </span>
      </div>
      <pre className="log-lines" tabIndex={0} aria-label="Combat log of the first fight">
        {shown.slice(0, limit).join('\n')}
      </pre>
      {shown.length > limit && (
        <button type="button" className="link-button" onClick={() => setLimit((l) => l + LOG_PAGE * 5)}>
          Show more ({fmtWhole(shown.length - limit)} left)
        </button>
      )}
    </div>
  )
}

/** A finished run: the headline DPS, its spread, and where the damage came from. */
export function Results({ run, book }: { run: Run; book: SpellBook }) {
  const player = run.result.raidMetrics.parties[0]?.players[0]
  const [section, setSection] = useState<'damage' | 'auras' | 'resources' | 'log'>('damage')
  if (!player) return <p className="error-box">The sim returned no player.</p>
  const dps = player.dps
  const iterations = Object.values(dps.hist ?? {}).reduce((s, n) => s + n, 0) || run.settings.iterations
  const rows = actionRows(player, iterations, book)
  /** The average fight's length in seconds, as the sim ran it. */
  const fight = run.result.avgIterationDuration || run.settings.duration
  const sections = [
    ['damage', 'Damage'],
    ['auras', 'Buffs'],
    ['resources', 'Resources'],
    ['log', 'Combat log'],
  ] as const

  return (
    <div className="results">
      <div className="results-top">
        <section className="card dps-tile" aria-label="Damage per second">
          <div className="dps-label">Damage per second</div>
          <div className="dps-value">{fmtOne(dps.avg ?? 0)}</div>
          <div className="dps-spread">
            ± {fmtOne(dps.stdev ?? 0)} <Help tip={'Spread\nOne standard deviation: about two fights in three land within this much of the average.'} />
          </div>
          <dl className="dps-facts">
            <div>
              <dt>Worst</dt>
              <dd>{fmtWhole(dps.min ?? 0)}</dd>
            </div>
            <div>
              <dt>Best</dt>
              <dd>{fmtWhole(dps.max ?? 0)}</dd>
            </div>
            <div>
              <dt>Fights</dt>
              <dd>{fmtWhole(iterations)}</dd>
            </div>
            <div>
              <dt>Avg length</dt>
              <dd>
                {fmtOne(fight)}s
              </dd>
            </div>
          </dl>
          <div className="dps-foot muted">
            {run.rotationName} · target level {run.settings.targetLevel} · ran in {fmtTwo(run.tookMs / 1000)}s
          </div>
        </section>
        <section className="card hist-card" aria-labelledby="hist-title">
          <h2 className="card-title" id="hist-title">
            DPS over {fmtWhole(iterations)} fights
          </h2>
          <div className="card-body">
            <Histogram dps={dps} />
          </div>
        </section>
      </div>

      <section className="card">
        <div className="subtabs" role="tablist" aria-label="Result details">
          {sections.map(([key, label]) => (
            <button key={key} type="button" role="tab" aria-selected={section === key} className={`subtab${section === key ? ' is-on' : ''}`} onClick={() => setSection(key)}>
              {label}
            </button>
          ))}
        </div>
        <div className="card-body" role="tabpanel">
          {section === 'damage' && <Breakdown rows={rows} />}
          {section === 'auras' && <Auras player={player} fight={fight} book={book} />}
          {section === 'resources' && <Resources player={player} iterations={iterations} book={book} />}
          {section === 'log' && <CombatLog logs={run.result.logs ?? ''} book={book} />}
        </div>
      </section>
    </div>
  )
}
