import { SUPPORT_LINKS } from '../data/links.ts'
import { Icon } from './icons.tsx'

/** The Sponsor and Ko-fi panel beside the sim settings; the front page has them in its footer instead. */
export function SupportBox({ className }: { className?: string }) {
  return (
    <section className={`side-box${className ? ` ${className}` : ''}`} aria-label="Support Hourglass">
      <h3>Support Hourglass</h3>
      <div className="side-box-buttons">
        <a className="support-button sponsors" href={SUPPORT_LINKS.sponsors} target="_blank" rel="noopener noreferrer">
          <Icon name="heart" /> Sponsor
        </a>
        <a className="support-button kofi" href={SUPPORT_LINKS.kofi} target="_blank" rel="noopener noreferrer">
          <Icon name="mug" /> Ko-fi
        </a>
      </div>
    </section>
  )
}
