import { useId, useState } from 'react'
import { classBySpecId, DATA_VERSION, specById } from '../data/classes.ts'
import { GameIcon } from '../ui/GameIcon.tsx'
import { fmtClock, fmtOne, fmtWhole } from '../ui/format.ts'
import { Icon } from '../ui/icons.tsx'
import { groupCharacters, type Attempt, type CharacterGroup, type SavedSim, type SortBy } from './characters.ts'
import { simSpecById, simulates } from './specs.ts'
import { forgetCharacters, savedCharacters, useStored } from './storage.ts'

const SORTS: [SortBy, string][] = [
  ['used', 'Last used'],
  ['dps', 'Highest DPS'],
  ['name', 'Name'],
]

/** How many characters the front page shows before "Show all", so its classes stay in reach. */
const FRONT_PAGE = 6

/** The characters kept in this browser, each a folder of its attempts: one spec's, or every spec's. */
export function Characters({ specId, disabled, onLoad }: { specId?: number; disabled?: boolean; onLoad: (link: string, specId: number) => void }) {
  const [all, setAll] = useState(savedCharacters)
  const [stored, setSort] = useStored<SortBy>('characters.sort', () => 'used')
  const sort = SORTS.some(([key]) => key === stored) ? stored : 'used'
  const groups = groupCharacters(specId === undefined ? all : all.filter((c) => c.specId === specId), sort)
  const [showAll, setShowAll] = useState(specId !== undefined)
  const shown = showAll ? groups : groups.slice(0, FRONT_PAGE)
  const titleId = useId()
  if (!groups.length) return null
  return (
    <section className="saved" aria-labelledby={titleId}>
      <div className="saved-head">
        <h2 id={titleId} className="saved-title">
          Your characters <span className="muted small">kept in this browser</span>
        </h2>
        <label className="saved-sort">
          <span className="muted small">Sort by</span>
          <select aria-label="Sort by" value={sort} onChange={(e) => setSort(e.target.value as SortBy)}>
            {SORTS.map(([key, label]) => (
              <option key={key} value={key}>
                {label}
              </option>
            ))}
          </select>
        </label>
      </div>
      <ul className={specId === undefined ? 'saved-list saved-columns' : 'saved-list'}>
        {shown.map((g) => (
          <li key={g.key}>
            <Folder
              group={g}
              startOpen={specId !== undefined && groups.length === 1}
              disabled={disabled}
              onLoad={onLoad}
              onForget={(links) => setAll(forgetCharacters(links))}
            />
          </li>
        ))}
      </ul>
      {shown.length < groups.length && (
        <button type="button" className="link-button saved-more" onClick={() => setShowAll(true)}>
          Show all {groups.length} characters
        </button>
      )}
    </section>
  )
}

function Folder({
  group,
  startOpen,
  disabled,
  onLoad,
  onForget,
}: {
  group: CharacterGroup
  startOpen: boolean
  disabled?: boolean
  onLoad: (link: string, specId: number) => void
  onForget: (links: string[]) => void
}) {
  const [open, setOpen] = useState(startOpen)
  const [asking, setAsking] = useState(false)
  const listId = useId()
  const { latest, attempts, best } = group
  const name = latest.name || 'Unnamed character'
  const count = attempts.length === 1 ? '1 attempt' : `${attempts.length} attempts`
  return (
    <article className="saved-folder" style={{ '--class-color': classBySpecId.get(latest.specId)?.color } as React.CSSProperties}>
      <div className="saved-folder-head">
        <button type="button" className="saved-toggle" aria-expanded={open} aria-controls={open ? listId : undefined} onClick={() => setOpen(!open)}>
          <Icon name={open ? 'chevron-up' : 'chevron-down'} />
          <GameIcon name={specById.get(latest.specId)?.icon} size={36} />
          <span className="saved-text">
            <span className="saved-name">{name}</span>
            <span className="muted small">
              {[specById.get(latest.specId)?.name, latest.race].filter(Boolean).join(' · ')} ·{' '}
              <span className="saved-when">
                {count} · {date(latest.usedAt, false)}
              </span>
            </span>
          </span>
          {best?.sim && (
            <span className="saved-dps">
              <strong>{fmtOne((latest.sim ?? best.sim).dps)} DPS</strong>
              <span className="muted small">{!latest.sim ? 'best' : attempts.length === 1 ? 'last sim' : best === latest ? 'last used, and best' : `last used · best ${fmtOne(best.sim.dps)}`}</span>
            </span>
          )}
        </button>
        <button type="button" className="button-secondary saved-load" disabled={disabled} onClick={() => onLoad(latest.link, latest.specId)}>
          {attempts.length === 1 ? 'Load' : 'Load last used'}
        </button>
      </div>
      {open && (
        <div id={listId}>
          <ul className="attempts">
            {attempts.map((a) => (
              <li key={a.character.link}>
                <AttemptRow
                  attempt={a}
                  showSpec={attempts.some((other) => other.character.specId !== a.character.specId)}
                  disabled={disabled}
                  onLoad={() => onLoad(a.character.link, a.character.specId)}
                  onForget={() => onForget([a.character.link])}
                />
              </li>
            ))}
          </ul>
          {attempts.length > 1 && (
            <div className="saved-forget small">
              {asking ? (
                <>
                  Forget {name} and all {attempts.length} attempts?
                  <button type="button" className="link-button" onClick={() => onForget(attempts.map((a) => a.character.link))}>
                    Forget all
                  </button>
                  <button type="button" className="link-button" onClick={() => setAsking(false)}>
                    Keep
                  </button>
                </>
              ) : (
                <button type="button" className="link-button" onClick={() => setAsking(true)}>
                  Forget this character
                </button>
              )}
            </div>
          )}
        </div>
      )}
    </article>
  )
}

function AttemptRow({
  attempt,
  showSpec,
  disabled,
  onLoad,
  onForget,
}: {
  attempt: Attempt
  showSpec: boolean
  disabled?: boolean
  onLoad: () => void
  onForget: () => void
}) {
  const { character: c, number, changes } = attempt
  const spec = simSpecById.get(c.specId)
  return (
    <div className="attempt">
      <button type="button" className="attempt-load" disabled={disabled} onClick={onLoad}>
        <span className="attempt-number muted">#{number}</span>
        <span className="saved-text">
          <span>{c.note || (changes === undefined ? 'First attempt' : `Changed: ${changes}`)}</span>
          <span className="muted small">
            {[
              showSpec && specById.get(c.specId)?.name,
              c.note && changes && `Changed: ${changes}`,
              `${c.fromAddon ? 'From the game' : 'Planned'}, ${date(c.usedAt)}`,
            ]
              .filter(Boolean)
              .join(' · ')}
          </span>
        </span>
        {c.sim ? <SimSummary sim={c.sim} /> : spec && simulates(spec) && <span className="saved-dps muted small">Not simmed yet</span>}
      </button>
      <button type="button" className="icon-button icon-button-danger" aria-label={`Forget attempt ${number}`} data-tip="Forget" onClick={onForget}>
        <Icon name="trash" size={14} />
      </button>
    </div>
  )
}

function SimSummary({ sim }: { sim: SavedSim }) {
  const old = sim.data !== DATA_VERSION
  const tip = [
    'Last sim',
    `${date(sim.at)}: ${fmtWhole(sim.iterations)} fights of ${fmtClock(sim.duration)} against a level ${sim.targetLevel} target.`,
    ...(old ? ['The game data has been updated since, so a new sim may land elsewhere.'] : []),
  ].join('\n')
  return (
    <span className="saved-dps" data-tip={tip}>
      <strong>{fmtOne(sim.dps)} DPS</strong>
      <span className="muted small">
        {sim.rotation} · {fmtClock(sim.duration)}
        {old && ' · older data'}
      </span>
    </span>
  )
}

/** Such as "Dec 9, 4:31 PM" (with the year when it isn't this one): the time tells apart attempts of the same day. */
function date(ms: number, time = true): string {
  const d = new Date(ms)
  const year = d.getFullYear() === new Date().getFullYear() ? undefined : 'numeric'
  return d.toLocaleString(undefined, { month: 'short', day: 'numeric', year, ...(time && { hour: 'numeric', minute: '2-digit' }) })
}
