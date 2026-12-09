import { Icon } from './icons.tsx'

/**
 * A (?) beside a setting: its tip says what the setting does. Focusable, so the tip shows by
 * keyboard too. The first line of `tip` is its heading. `info` makes it blue: help for a whole
 * page or card rather than one setting.
 */
export function Help({ tip, info }: { tip: string; info?: boolean }) {
  return (
    <span
      className={`help${info ? ' help-info' : ''}`}
      tabIndex={0}
      role="img"
      aria-label={tip.replace(/\n/g, ' ')}
      data-tip={tip}
    >
      <Icon name="question" size={info ? 16 : 14} />
    </span>
  )
}
