import { Icon } from './icons.tsx'

/**
 * A (?) beside a setting: its tip says what the setting does. Focusable, so the tip shows by
 * keyboard too. The first line of `tip` is its heading.
 */
export function Help({ tip }: { tip: string }) {
  return (
    <span className="help" tabIndex={0} role="img" aria-label={tip.replace(/\n/g, ' ')} data-tip={tip}>
      <Icon name="question" size={14} />
    </span>
  )
}
