import { Link, Navigate } from 'react-router'
import { CLASSES, classBySpecId, type ClassInfo } from '../data/classes.ts'
import { ISSUES_URL, MASTERWORK_URL, REPO_URL, SUPPORT_LINKS } from '../data/links.ts'
import { readLink } from '../spec/link.ts'
import { SIM_SPECS, simSpecById, statusLabel } from '../spec/specs.ts'
import { GameIcon } from '../ui/GameIcon.tsx'
import { Icon } from '../ui/icons.tsx'

/** The front page: what Hourglass is, how to use it, and every class's specs to pick from. */
export function Landing() {
  // Masterwork's Sim button may open the site itself: on to the character's spec, link and all.
  const sent = new URLSearchParams(location.search).get('masterwork')
  const to = sent ? simSpecById.get(readLink(sent)?.specId ?? -1) : undefined
  if (to) return <Navigate to={`/${to.slug}`} replace />
  return (
    <div className="landing">
      <section className="hero">
        <img className="hero-logo" src={`${import.meta.env.BASE_URL}favicon.svg`} alt="" />
        <div className="hero-text">
          <h1>Hourglass</h1>
          <p className="hero-tagline">A raid simulator for Conquest of AzerothCore.</p>
          <p className="hero-body">
            Hourglass fights your character against a raid boss thousands of times over and tells you what it can do: damage per second,
            where the damage comes from, how long your buffs stay up and what your rotation is worth. It sims the gear and talents you plan in
            Masterwork, so you can try a build before you spend on it.
          </p>
        </div>
      </section>

      <ol className="steps" aria-label="How it works">
        <li>
          <span className="step-num">1</span>
          <div>
            <h3>Build your character</h3>
            <p>
              Plan gear and talents in{' '}
              <a href={MASTERWORK_URL} target="_blank" rel="noopener noreferrer">
                Masterwork
              </a>
              , or copy the character you play with its add-on (<code>/mw copy</code>).
            </p>
          </div>
        </li>
        <li>
          <span className="step-num">2</span>
          <div>
            <h3>Bring its share link</h3>
            <p>Masterwork's Sim button opens it here, or paste the link on your spec's page.</p>
          </div>
        </li>
        <li>
          <span className="step-num">3</span>
          <div>
            <h3>Simulate</h3>
            <p>Set the fight, tune the rotation and run it. Your characters are kept in this browser for next time.</p>
          </div>
        </li>
      </ol>

      {SIM_SPECS.map((spec) => {
        const cls = classBySpecId.get(spec.specId)
        const info = cls?.specs.find((s) => s.id === spec.specId)
        if (!cls || !info) return null
        return (
          <Link key={spec.slug} to={`/${spec.slug}`} className="featured" style={{ '--class-color': cls.color } as React.CSSProperties}>
            <GameIcon name={info.icon} size={56} className="featured-icon" />
            <div className="featured-text">
              <div className="featured-head">
                <h2>{info.name}</h2>
                <span className="featured-class">{cls.name}</span>
                <span className={`badge badge-${spec.status.toLowerCase()}`}>{statusLabel(spec)}</span>
              </div>
              <p>{info.description}</p>
            </div>
            <span className="featured-go">
              Sim {info.name} <Icon name="play" size={14} />
            </span>
          </Link>
        )
      })}

      <section className="class-index" aria-labelledby="class-index-title">
        <div className="section-head">
          <h2 id="class-index-title">Classes</h2>
          <p className="muted">
            Every class of Conquest of AzerothCore. Hourglass sims the specs with a badge; for every other, build and share its rotation
            until it does.
          </p>
        </div>
        <div className="class-grid">
          {CLASSES.map((cls) => (
            <ClassCard key={cls.id} cls={cls} />
          ))}
        </div>
      </section>

      <footer className="landing-foot">
        <div className="foot-support">
          <a className="support-button sponsors" href={SUPPORT_LINKS.sponsors} target="_blank" rel="noopener noreferrer">
            <Icon name="heart" /> Sponsor
          </a>
          <a className="support-button kofi" href={SUPPORT_LINKS.kofi} target="_blank" rel="noopener noreferrer">
            <Icon name="mug" /> Ko-fi
          </a>
          <a className="support-button" href={REPO_URL} target="_blank" rel="noopener noreferrer">
            <Icon name="github" /> Source
          </a>
          <a className="support-button" href={ISSUES_URL} target="_blank" rel="noopener noreferrer">
            Report a problem
          </a>
        </div>
        <p className="muted small">
          Hourglass is a fan project for Conquest of AzerothCore, not made or endorsed by its team. Its simulator is built on wowsims (MIT
          licence). Game icons are shown from Masterwork.
        </p>
      </footer>
    </div>
  )
}

function ClassCard({ cls }: { cls: ClassInfo }) {
  return (
    <article className="class-card" style={{ '--class-color': cls.color } as React.CSSProperties}>
      <header className="class-card-head">
        <GameIcon name={cls.icon} size={32} />
        <h3>{cls.name}</h3>
      </header>
      <ul className="spec-list">
        {cls.specs.map((spec) => {
          const sim = simSpecById.get(spec.id)
          const body = (
            <>
              <GameIcon name={spec.icon} size={22} />
              <span className="spec-name">{spec.name}</span>
              {sim && sim.status !== 'Rotations' && <span className={`badge badge-${sim.status.toLowerCase()}`}>{statusLabel(sim)}</span>}
            </>
          )
          return (
            <li key={spec.id}>
              {sim ? (
                <Link to={`/${sim.slug}`} className="spec-row spec-row-live" data-tip={`${spec.name}\n${spec.description}`}>
                  {body}
                </Link>
              ) : (
                <span className="spec-row" data-tip={`${spec.name}\n${spec.description}`}>
                  {body}
                </span>
              )}
            </li>
          )
        })}
      </ul>
    </article>
  )
}
