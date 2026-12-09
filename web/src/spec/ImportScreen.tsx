import { useState } from 'react'
import { Link } from 'react-router'
import { classBySpecId, specById } from '../data/classes.ts'
import { MASTERWORK_URL } from '../data/links.ts'
import { GameIcon } from '../ui/GameIcon.tsx'
import { Icon } from '../ui/icons.tsx'
import { blankCharacter, statusLabel, type SimSpec } from './specs.ts'
import { forgetCharacter, savedCharacters, setCharacterNote, type SavedCharacter } from './storage.ts'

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
                  onNote={(note) => setSaved(mine(setCharacterNote(c.link, note)))}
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
        , a level 60 {info.name} with no gear and no talents, to try the page with.
      </p>
    </div>
  )
}

function SavedCard({
  c,
  disabled,
  onLoad,
  onNote,
  onForget,
}: {
  c: SavedCharacter
  disabled: boolean
  onLoad: () => void
  onNote: (note: string) => void
  onForget: () => void
}) {
  const info = specById.get(c.specId)
  const [editing, setEditing] = useState(false)
  const label = c.name || 'this character'
  return (
    <div className="saved-card">
      {editing ? (
        <form
          className="saved-load saved-note-form"
          onSubmit={(e) => {
            e.preventDefault()
            onNote(new FormData(e.currentTarget).get('note') as string)
            setEditing(false)
          }}
        >
          <GameIcon name={info?.icon} size={36} />
          <span className="saved-text">
            <span className="saved-name">{c.name || 'Unnamed character'}</span>
            <input
              name="note"
              defaultValue={c.note ?? ''}
              maxLength={80}
              placeholder="A note, such as ZG set"
              aria-label={`Note for ${label}`}
              autoFocus
              onKeyDown={(e) => e.key === 'Escape' && setEditing(false)}
              onBlur={(e) => e.currentTarget.form?.requestSubmit()}
            />
          </span>
        </form>
      ) : (
        <button type="button" className="saved-load" disabled={disabled} onClick={onLoad}>
          <GameIcon name={info?.icon} size={36} />
          <span className="saved-text">
            <span className="saved-name">{c.name || 'Unnamed character'}</span>
            <span className="saved-line">{[c.race, info?.name].filter(Boolean).join(' · ')}</span>
            {c.note && <span className="saved-line saved-note">{c.note}</span>}
            <span className="saved-line muted small">
              {c.fromAddon ? 'From the game' : 'Planned'} {date(c.usedAt)}
            </span>
          </span>
        </button>
      )}
      <div className="saved-actions">
        <button
          type="button"
          className="icon-button"
          aria-label={`${c.note ? 'Edit the' : 'Add a'} note for ${label}`}
          data-tip={c.note ? 'Edit the note' : 'Add a note'}
          onClick={() => setEditing(true)}
        >
          <Icon name="pencil" size={14} />
        </button>
        <button type="button" className="icon-button icon-button-danger" aria-label={`Forget ${label}`} data-tip="Forget" onClick={onForget}>
          <Icon name="trash" size={14} />
        </button>
      </div>
    </div>
  )
}

/** When it was last loaded, such as "Dec 9, 2026, 4:31 PM": the time tells apart characters loaded the same day. */
function date(ms: number): string {
  return new Date(ms).toLocaleString(undefined, { month: 'short', day: 'numeric', year: 'numeric', hour: 'numeric', minute: '2-digit' })
}
