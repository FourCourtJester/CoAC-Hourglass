import type { CSSProperties } from 'react'
import { parseColorCodes } from '../../data/gameText.ts'
import type { SpellBook } from '../../data/spells.ts'
import type { CoacTalent, CoacTalentStatus, CoacTalentTree } from '../../sim/types.ts'
import { GameIcon } from '../../ui/GameIcon.tsx'
import { Help } from '../../ui/Help.tsx'
import { gridLayout, specTrack, statusCounts, trackSpots, talentsOf, treeLinks, type TrackSpot, type TreeCell } from './layout.ts'

/** A talent's icon, as a share of its spot; the rest is the gap to the next (as Masterwork's). */
const NODE_SHARE = 0.8
const ARROW_LENGTH = 0.2
const ARROW_WIDTH = 0.12

/** How the sim plays a talent, as the tab labels it: an icon and a word, never colour alone. */
const STATUS: Record<CoacTalentStatus, { label: string; mark: string; className: string; help: string }> = {
  CoacTalentModeled: { label: 'In the sim', mark: '✓', className: 'is-modeled', help: 'Its spells, procs or modifiers run in the sim.' },
  CoacTalentNoDamage: { label: 'No effect on the sim', mark: '–', className: 'is-nodamage', help: 'Healing, defence or utility: nothing that changes damage.' },
  CoacTalentNotYet: { label: 'Not yet', mark: '!', className: 'is-notyet', help: "It changes damage, but the sim doesn't play it yet." },
  CoacTalentUnknown: { label: 'Unknown', mark: '?', className: 'is-unknown', help: "The spec's sim doesn't say how it plays this talent." },
}
const ORDER: CoacTalentStatus[] = ['CoacTalentModeled', 'CoacTalentNotYet', 'CoacTalentNoDamage', 'CoacTalentUnknown']

const plain = (text: string) =>
  parseColorCodes(text)
    .map((s) => s.text)
    .join('')
    .replace(/\n---\n/g, '\n')

/** A talent's tip: its name and rank, what it does, and what the sim does with it. */
function tipOf(t: CoacTalent): string {
  const lines = [t.name, t.bought || (t.maxRank ?? 1) > 1 ? `Rank ${t.rank ?? 0} of ${t.maxRank ?? 1}` : t.rank ? 'Granted' : 'Not granted']
  if (t.text) lines.push('', ...plain(t.text).split(/\r?\n/))
  if (t.rank) {
    const status = STATUS[t.status ?? 'CoacTalentUnknown']
    lines.push('', `${status.label}${t.note ? `: ${t.note}` : ''}`)
  }
  return lines.join('\n')
}

/** The status mark in a learned talent's corner. */
function StatusMark({ talent }: { talent: CoacTalent }) {
  if (!talent.rank) return null
  const status = STATUS[talent.status ?? 'CoacTalentUnknown']
  return (
    <span className={`talent-status ${status.className}`} aria-hidden="true">
      {status.mark}
    </span>
  )
}

const label = (t: CoacTalent) => `${t.name}, rank ${t.rank ?? 0} of ${t.maxRank ?? 1}${t.rank ? `, ${STATUS[t.status ?? 'CoacTalentUnknown'].label.toLowerCase()}` : ''}`

/** How far from a talent's middle its edge is, toward (ux, uy): a circle, or a square for an ability. */
function edgeOf(c: TreeCell, ux: number, uy: number): number {
  const half = NODE_SHARE / 2
  if (!c.choice && c.talent.ability) return half / Math.max(Math.abs(ux), Math.abs(uy))
  return half
}

const spotAt = (row: number, column: number): CSSProperties => ({
  left: `calc(var(--cell) * ${column})`,
  top: `calc(var(--cell) * ${row})`,
})
const span = (n: number) => `calc(var(--cell) * ${Math.max(n, 1) - 1} + var(--node))`

/** One tree as the game draws it, read-only: learned talents in gold with how the sim plays each. */
function TreeGrid({ tree, talents, book }: { tree: CoacTalentTree; talents: CoacTalent[]; book: SpellBook }) {
  const { cells, rows, columns } = gridLayout(talents)
  const links = treeLinks(cells)
  const learned = (c: TreeCell) => talentsOf(c).some((t) => (t.rank ?? 0) > 0)
  const points = talents.filter((t) => t.bought).reduce((n, t) => n + (t.rank ?? 0), 0)
  const center = (c: TreeCell) => ({ x: c.column + NODE_SHARE / 2, y: c.row + NODE_SHARE / 2 })
  const icon = (t: CoacTalent) => (t.spell ? book.get(t.spell)?.icon : undefined)
  return (
    <section className={`talent-tree talent-grid-${tree.kind}`} aria-label={`${tree.name} talents`}>
      <h3 className="talent-grid-head">
        <span>{tree.name}</span>
        <span className="talent-points">{points} ranks bought</span>
      </h3>
      <div className="talent-grid-scroll" style={{ '--span': Math.max(columns, 1) - 1 + NODE_SHARE } as CSSProperties}>
        <div className="talent-grid" style={{ width: span(columns), height: span(rows) }}>
          <svg className="talent-links" viewBox={`0 0 ${columns - 1 + NODE_SHARE} ${rows - 1 + NODE_SHARE}`} aria-hidden="true">
            {links.map(([from, to]) => {
              const a = center(from)
              const b = center(to)
              const length = Math.hypot(b.x - a.x, b.y - a.y) || 1
              const [ux, uy] = [(b.x - a.x) / length, (b.y - a.y) / length]
              const out = edgeOf(from, ux, uy)
              const start = { x: a.x + ux * out, y: a.y + uy * out }
              const tip = edgeOf(to, ux, uy)
              const at = { x: b.x - ux * tip, y: b.y - uy * tip }
              const back = { x: at.x - ux * ARROW_LENGTH, y: at.y - uy * ARROW_LENGTH }
              const arrow = [at, { x: back.x - uy * ARROW_WIDTH, y: back.y + ux * ARROW_WIDTH }, { x: back.x + uy * ARROW_WIDTH, y: back.y - ux * ARROW_WIDTH }]
              return (
                <g key={`${from.talent.id}-${to.talent.id}`} className={learned(from) ? 'met' : undefined}>
                  <line className="under" x1={start.x} y1={start.y} x2={back.x} y2={back.y} />
                  <line x1={start.x} y1={start.y} x2={back.x} y2={back.y} />
                  <polygon points={arrow.map((p) => `${p.x},${p.y}`).join(' ')} />
                </g>
              )
            })}
          </svg>
          {cells.map((cell) => {
            const both = talentsOf(cell)
            const chosen = both.find((t) => (t.rank ?? 0) > 0)
            const t = chosen ?? cell.talent
            const state = chosen ? 'learned' : 'locked'
            return (
              <span
                key={cell.talent.id}
                className={`talent-node ${state}${cell.choice ? ' choice' : t.ability ? ' ability' : ''}${t.bought ? '' : ' granted'}`}
                style={spotAt(cell.row, cell.column)}
                tabIndex={0}
                role="img"
                aria-label={cell.choice && !chosen ? `A choice: ${both.map(label).join(' or ')}` : label(t)}
                data-tip={cell.choice && !chosen ? `A choice, neither learned\n${both.map(tipOf).join('\n\n')}` : tipOf(t)}
              >
                {cell.choice && !chosen ? (
                  <span className="talent-split">
                    {both.map((o) => (
                      <span key={o.id} className="talent-half">
                        <GameIcon name={icon(o)} size={40} />
                      </span>
                    ))}
                  </span>
                ) : (
                  <GameIcon name={icon(t)} size={40} />
                )}
                {(t.bought || (t.maxRank ?? 1) > 1) && (
                  <span className="talent-node-rank">
                    {t.rank ?? 0}/{t.maxRank ?? 1}
                  </span>
                )}
                <StatusMark talent={t} />
              </span>
            )
          })}
        </div>
      </div>
    </section>
  )
}

/** The spec's track: the passives it grants as it levels, then each free pick, in order. */
function Track({ spots, book }: { spots: TrackSpot[]; book: SpellBook }) {
  if (!spots.length) return null
  return (
    <section className="talent-tree talent-track" aria-label="Track">
      <h3 className="talent-grid-head">
        <span>Track</span>
        <span className="talent-points">granted as you level; one of each pair</span>
      </h3>
      <ol className="talent-track-spots">
        {spots.map((spot, i) => {
          const picked = spot.options.find((t) => (t.rank ?? 0) > 0)
          const shown = picked ?? spot.options[0]!
          const pick = spot.options.length > 1
          return (
            <li key={i} className="talent-track-spot">
              <span
                className={`talent-node ${picked ? 'learned' : 'locked'}${pick ? ' choice' : shown.ability ? ' ability' : ''}`}
                tabIndex={0}
                role="img"
                aria-label={label(shown)}
                data-tip={pick && !picked ? `A free pick, none chosen\n${spot.options.map(tipOf).join('\n\n')}` : tipOf(shown)}
              >
                <GameIcon name={shown.spell ? book.get(shown.spell)?.icon : undefined} size={40} />
                <StatusMark talent={shown} />
              </span>
              <span className="talent-track-text">
                <span className="talent-track-name">{pick && !picked ? 'None picked' : shown.name}</span>
                <span className="talent-track-sub">{spot.level ? `Level ${spot.level}` : pick ? 'Free pick' : 'Granted'}</span>
              </span>
            </li>
          )
        })}
      </ol>
    </section>
  )
}

/** The learned talents by how the sim plays them: a table of what the grids show. */
function Coverage({ trees }: { trees: CoacTalentTree[] }) {
  const learned = trees.flatMap((tree) => (tree.talents ?? []).filter((t) => (t.rank ?? 0) > 0).map((t) => ({ t, tree })))
  learned.sort((a, b) => ORDER.indexOf(a.t.status ?? 'CoacTalentUnknown') - ORDER.indexOf(b.t.status ?? 'CoacTalentUnknown') || a.t.name.localeCompare(b.t.name))
  return (
    <section className="card">
      <h2 className="card-title">
        Learned talents in the sim{' '}
        <Help tip={'Learned talents\nEvery talent this character has, and what the sim does with it. Hover a talent in the trees for the same.'} />
      </h2>
      <div className="card-body table-scroll">
        <table className="data-table talent-coverage">
          <thead>
            <tr>
              <th>Talent</th>
              <th>Tree</th>
              <th className="num">Rank</th>
              <th>In the sim</th>
            </tr>
          </thead>
          <tbody>
            {learned.map(({ t, tree }) => {
              const status = STATUS[t.status ?? 'CoacTalentUnknown']
              return (
                <tr key={`${tree.kind}-${t.id}`}>
                  <td>{t.name}</td>
                  <td className="muted">{tree.name}</td>
                  <td className="num">
                    {t.rank}/{t.maxRank ?? 1}
                  </td>
                  <td>
                    <span className={`talent-status-label ${status.className}`}>
                      <span className={`talent-status ${status.className}`} aria-hidden="true">
                        {status.mark}
                      </span>
                      {status.label}
                    </span>
                    {t.note && <span className="muted"> · {t.note}</span>}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </section>
  )
}

/**
 * The character's talent trees as Masterwork draws them, read-only: what's learned, and for each
 * learned talent how the sim plays it. Change talents in Masterwork, then load the link again.
 */
export function TalentTrees({ trees, book }: { trees: CoacTalentTree[]; book: SpellBook }) {
  if (!trees.length) {
    return (
      <div className="empty card">
        <div className="card-body">
          <p className="muted">The sim has no talent trees for this character.</p>
        </div>
      </div>
    )
  }
  const classTree = trees.find((t) => t.kind === 'class')
  const specTree = trees.find((t) => t.kind === 'spec')
  const { grid, track } = specTrack(specTree?.talents ?? [])
  const spots = trackSpots(track, trees.find((t) => t.kind === 'track'))
  const counts = statusCounts(trees)
  return (
    <div className="talent-view">
      <div className="talent-legend" aria-label="How the sim plays the learned talents">
        {ORDER.filter((s) => counts[s]).map((s) => (
          <span key={s} className={`talent-status-label ${STATUS[s].className}`} data-tip={`${STATUS[s].label}\n${STATUS[s].help}`} tabIndex={0}>
            <span className={`talent-status ${STATUS[s].className}`} aria-hidden="true">
              {STATUS[s].mark}
            </span>
            {counts[s]} {STATUS[s].label.toLowerCase()}
          </span>
        ))}
        <span className="muted talent-legend-hint">Talents come from the Masterwork link: change them there, then load it again.</span>
      </div>
      <div className="talent-pair">
        {classTree && <TreeGrid tree={classTree} talents={classTree.talents ?? []} book={book} />}
        {specTree && <TreeGrid tree={specTree} talents={grid} book={book} />}
      </div>
      <Track spots={spots} book={book} />
      <Coverage trees={trees} />
    </div>
  )
}
