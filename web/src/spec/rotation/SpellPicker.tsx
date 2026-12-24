import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { GameIcon } from '../../ui/GameIcon.tsx'
import { Icon } from '../../ui/icons.tsx'

/** Something to pick: a spell or an aura, by its spell ID. */
export interface Pickable {
  id: number
  name: string
  icon?: string
  /** The spell whose tooltip it shows, when a talent has replaced it. */
  as?: number
  /** What sets it apart from others with the same name ("cooldown", "DoT"). */
  note?: string
  /** Not one of the character's: the sim skips a row that names it. */
  missing?: boolean
}

/** A button showing the picked spell; it opens a searchable list. */
export function SpellPicker({
  value,
  options,
  onPick,
  label,
  compact,
}: {
  value: number
  options: Pickable[]
  onPick: (id: number) => void
  /** What is picked, for screen readers ("Spell to cast"). */
  label: string
  compact?: boolean
}) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [active, setActive] = useState(0)
  const root = useRef<HTMLDivElement>(null)
  const button = useRef<HTMLButtonElement>(null)
  const listId = useId()

  const current = options.find((o) => o.id === value)
  const shown = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return options
    return options.filter((o) => o.name.toLowerCase().includes(q) || String(o.id).includes(q))
  }, [options, query])

  useEffect(() => {
    if (!open) return
    const close = (e: PointerEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false)
    }
    document.addEventListener('pointerdown', close)
    return () => document.removeEventListener('pointerdown', close)
  }, [open])

  useEffect(() => setActive(0), [query])

  const pick = (o: Pickable) => {
    onPick(o.id)
    setOpen(false)
    setQuery('')
    button.current?.focus()
  }

  return (
    <div className={`picker${compact ? ' picker-compact' : ''}`} ref={root}>
      <button
        type="button"
        ref={button}
        className={`picker-button${current?.missing ? ' is-missing' : ''}`}
        title={current?.missing ? 'Not on this character: the sim skips this' : undefined}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={`${label}: ${current?.name ?? `Spell ${value}`}${current?.missing ? ' (not on this character)' : ''}`}
        data-spell={open ? undefined : (current?.as ?? value)}
        onClick={() => setOpen((o) => !o)}
      >
        <GameIcon name={current?.icon} size={compact ? 18 : 24} />
        <span className="picker-name">{current?.name ?? `Spell ${value}`}</span>
        <Icon name="chevron-down" size={12} />
      </button>
      {open && (
        <div className="picker-pop" role="dialog" aria-label={label}>
          <input
            autoFocus
            className="picker-search"
            placeholder="Search by name or ID"
            value={query}
            role="combobox"
            aria-controls={listId}
            aria-expanded="true"
            aria-activedescendant={shown[active] ? `${listId}-${shown[active].id}` : undefined}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'ArrowDown') {
                e.preventDefault()
                setActive((a) => Math.min(shown.length - 1, a + 1))
              } else if (e.key === 'ArrowUp') {
                e.preventDefault()
                setActive((a) => Math.max(0, a - 1))
              } else if (e.key === 'Enter') {
                e.preventDefault()
                if (shown[active]) pick(shown[active])
              } else if (e.key === 'Escape') {
                setOpen(false)
                button.current?.focus()
              }
            }}
          />
          <ul className="picker-list" role="listbox" id={listId}>
            {shown.length === 0 && <li className="picker-empty">Nothing matches.</li>}
            {shown.map((o, i) => (
              <li
                key={o.id}
                id={`${listId}-${o.id}`}
                role="option"
                aria-selected={o.id === value}
                className={`picker-option${i === active ? ' is-active' : ''}${o.id === value ? ' is-picked' : ''}`}
                onPointerEnter={() => setActive(i)}
                onClick={() => pick(o)}
              >
                <span className="picker-option-icon" data-spell={o.as ?? o.id}>
                  <GameIcon name={o.icon} size={22} />
                </span>
                <span className="picker-option-name">{o.name}</span>
                {o.note && <span className="picker-note">{o.note}</span>}
                <span className="picker-id">{o.id}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}
