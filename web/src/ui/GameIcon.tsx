import { useState } from 'react'
import { iconUrl } from '../data/links.ts'

/** A game icon from Masterwork's icon host, or a plain square while it's missing or won't load. */
export function GameIcon({ name, size = 24, className = '', label }: { name?: string; size?: number; className?: string; label?: string }) {
  const [failed, setFailed] = useState(false)
  const style = { width: size, height: size }
  if (!name || failed) return <span className={`game-icon game-icon-blank ${className}`} style={style} role={label ? 'img' : undefined} aria-label={label} />
  return (
    <img
      className={`game-icon ${className}`}
      style={style}
      src={iconUrl(name)}
      alt={label ?? ''}
      loading="lazy"
      onError={() => setFailed(true)}
    />
  )
}
