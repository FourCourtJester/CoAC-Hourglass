import { createHashRouter, Link, Outlet, RouterProvider } from 'react-router'
import { COAC_CREST, COAC_SITE, MASTERWORK_URL, REPO_URL } from './data/links.ts'
import { Landing } from './landing/Landing.tsx'
import { SpecPage } from './spec/SpecPage.tsx'
import { Icon } from './ui/icons.tsx'
import { TipLayer } from './ui/TipLayer.tsx'

function Layout() {
  return (
    <div className="app">
      <header className="app-header">
        <Link to="/" className="app-title">
          <img className="app-logo" src={`${import.meta.env.BASE_URL}favicon.svg`} alt="" />
          <span>
            Hourglass<span className="app-title-rest"> Raid Sim</span>
          </span>
        </Link>
        <nav className="app-nav" aria-label="Sites">
          <a
            className="app-nav-external"
            href={MASTERWORK_URL}
            target="_blank"
            rel="noopener noreferrer"
            data-tip={'Masterwork Gear Planner\nPlan a character for Conquest of AzerothCore, then copy its share link to sim it here. Opens in a new tab.'}
          >
            Masterwork <Icon name="external" size={12} />
          </a>
        </nav>
        <div className="app-header-end">
          <a
            className="app-site"
            href={COAC_SITE}
            target="_blank"
            rel="noopener noreferrer"
            aria-label="Conquest of AzerothCore's site"
            data-tip="Conquest of AzerothCore (coa-core.org)"
          >
            <img className="app-crest" src={COAC_CREST} alt="" onError={(e) => (e.currentTarget.style.display = 'none')} />
          </a>
          <a className="app-github" href={REPO_URL} target="_blank" rel="noopener noreferrer" aria-label="Source code on GitHub" data-tip="Source code on GitHub">
            <Icon name="github" size={22} />
          </a>
        </div>
      </header>
      <TipLayer />
      <main className="app-main">
        <Outlet />
      </main>
    </div>
  )
}

// Hash routing works on GitHub Pages without a server-side fallback for deep links.
const router = createHashRouter([
  {
    element: <Layout />,
    children: [
      { path: '/', element: <Landing /> },
      { path: '/:slug', element: <SpecPage /> },
    ],
  },
])

export function App() {
  return <RouterProvider router={router} />
}
