import { useState } from 'react'
import { Link } from 'react-router'
import { classBySpecId, specById } from '../data/classes.ts'
import { MASTERWORK_URL } from '../data/links.ts'
import { GameIcon } from '../ui/GameIcon.tsx'
import { Icon } from '../ui/icons.tsx'
import { blankCharacter, statusLabel, type SimSpec } from './specs.ts'
import { forgetCharacter, savedCharacters, type SavedCharacter } from './storage.ts'

/** Before a character is loaded: paste a share link, or pick one loaded before. */
export function ImportScreen({
  spec,
  onLoad,
  loading,
  error,
}: {
  spec: SimSpec
  onLoad: (link: string) => void
  loading?: string
  error?: string
}) {
  const cls = classBySpecId.get(spec.specId)!
  const info = specById.get(spec.specId)!
  const [link, setLink] = useState('')
  // Newest first: Masterwork can give several characters the same name and note.
  const mine = (list: SavedCharacter[]) => list.filter((c) => c.specId === spec.specId).sort((a, b) => b.usedAt - a.usedAt)
  const [saved, setSaved] = useState(() => mine(savedCharacters()))
  const busy = loading !== undefined
  const blank = blankCharacter(spec)

  return (
    <div className="import" style={{ '--class-color': cls.color } as React.CSSProperties}>
      <Link to="/" className="back-link">
        <Icon name="arrow-left" /> All classes
      </Link>
      <header className="spec-hero">
        <GameIcon name={info.icon} size={64} className="spec-hero-icon" />
        <div>
          <div className="spec-hero-class">
            <GameIcon name={cls.icon} size={18} /> {cls.name}
          </div>
          <h1>
            {info.name} <span className={`badge badge-${spec.status.toLowerCase()}`}>{statusLabel(spec)}</span>
          </h1>
          <p className="muted">{info.description}</p>
        </div>
      </header>

      <form
        className="card import-card"
        onSubmit={(e) => {
          e.preventDefault()
          if (link.trim()) onLoad(link.trim())
        }}
      >
        <h2 className="card-title">
          <Icon name="link" /> Load a character
        </h2>
        <div className="card-body">
          <p className="import-help">
            Paste a share link from{' '}
            <a href={MASTERWORK_URL} target="_blank" rel="noopener noreferrer">
              Masterwork
            </a>
            : the planner's <strong>Share</strong> button, or <code>/mw copy</code> in the game with its add-on for the character you play.
            Masterwork's <strong>Sim</strong> button skips this and opens the character here.
          </p>
          <div className="import-row">
            <input
              type="text"
              value={link}
              onChange={(e) => setLink(e.target.value)}
              placeholder="https://fourcourtjester.github.io/CoAC-Masterwork/#/?n=…"
              aria-label="Masterwork share link"
              disabled={busy}
              autoFocus
              spellCheck={false}
            />
            <button type="submit" className="button-primary" disabled={busy || !link.trim()}>
              {busy ? 'Loading…' : 'Load'}
            </button>
          </div>
          {busy && (
            <div className="import-loading" role="status">
              <span className="spinner" /> Loading {loading}. The first time, the sim itself downloads too, which takes a few seconds.
            </div>
          )}
          {error && <div className="error-box">{error}</div>}
        </div>
      </form>

      {saved.length > 0 && (
        <section className="saved" aria-labelledby="saved-title">
          <h2 id="saved-title" className="saved-title">
            Your characters <span className="muted small">kept in this browser</span>
          </h2>
          <ul className="saved-list">
            {saved.map((c) => (
              <li key={c.link}>
                <SavedCard
                  c={c}
                  disabled={busy}
                  onLoad={() => onLoad(c.link)}
                  onForget={() => setSaved(mine(forgetCharacter(c.link)))}
                />
              </li>
            ))}
          </ul>
        </section>
      )}

      <p className="sample muted">
        No character to hand?{' '}
        <button type="button" className="link-button" disabled={busy} onClick={() => onLoad(blank.link)}>
          Try {blank.name}
        </button>
        , a level 60 {info.name} with no gear and every talent, to try the page and its whole rotation with.
      </p>
    </div>
  )
}

function SavedCard({ c, disabled, onLoad, onForget }: { c: SavedCharacter; disabled: boolean; onLoad: () => void; onForget: () => void }) {
  const info = specById.get(c.specId)
  return (
    <div className="saved-card">
      <button type="button" className="saved-load" disabled={disabled} onClick={onLoad}>
        <GameIcon name={info?.icon} size={36} />
        <span className="saved-text">
          <span className="saved-name">
            {c.name || 'Unnamed character'}
            {c.note && <span className="saved-note">{c.note}</span>}
          </span>
          <span className="muted small">
            {c.race && <>{c.race} · </>}
            {c.fromAddon ? 'From the game' : 'Planned'} {date(c.usedAt)}
          </span>
        </span>
      </button>
      <button type="button" className="icon-button icon-button-danger" aria-label={`Forget ${c.name || 'this character'}`} data-tip="Forget" onClick={onForget}>
        <Icon name="trash" size={14} />
      </button>
    </div>
  )
}

/** When it was last loaded, such as "Dec 9, 4:31 PM" (with the year when it isn't this one): the time tells apart characters loaded the same day. */
function date(ms: number): string {
  const d = new Date(ms)
  const year = d.getFullYear() === new Date().getFullYear() ? undefined : 'numeric'
  return d.toLocaleString(undefined, { month: 'short', day: 'numeric', year, hour: 'numeric', minute: '2-digit' })
}
