import { createHashRouter, Link, Outlet, RouterProvider } from 'react-router'
import { useCallback, useState } from 'react'
import { COAC_CREST, COAC_DOMAIN, COAC_SITE, REPO_URL, SIBLING_SITES, siteLogoUrl } from './data/links.ts'
import { Landing } from './landing/Landing.tsx'
import { SpecPage } from './spec/SpecPage.tsx'
import { ErrorPage } from './ui/ErrorPage.tsx'
import { HelpDialog } from './ui/HelpDialog.tsx'
import { Icon } from './ui/icons.tsx'
import { TipLayer } from './ui/TipLayer.tsx'

function Layout() {
  const [help, setHelp] = useState(false)
  const closeHelp = useCallback(() => setHelp(false), [])
  return (
    <div className="app">
      <header className="app-header">
        <Link to="/" className="app-title">
          <img className="app-logo" src={`${import.meta.env.BASE_URL}favicon.svg`} alt="" />
          <span>
            Hourglass<span className="app-title-rest"> Raid Sim</span>
          </span>
        </Link>
        <div className="app-header-end">
          {SIBLING_SITES.map((site) => (
            <a
              key={site.logo}
              className="app-sibling"
              href={site.url}
              target="_blank"
              rel="noopener noreferrer"
              aria-label={`${site.name}, in a new tab`}
              data-tip={`${site.name}\n${site.tip} Opens in a new tab.`}
            >
              <img src={siteLogoUrl(site.logo)} alt="" width={26} height={26} />
            </a>
          ))}
          <span className="app-divider" aria-hidden="true" />
          <button type="button" className="app-help" aria-label="Help and about" data-tip="Help and about" onClick={() => setHelp(true)}>
            <Icon name="question" size={20} />
          </button>
          <a
            className="app-site"
            href={COAC_SITE}
            target="_blank"
            rel="noopener noreferrer"
            aria-label={`Conquest of AzerothCore's site, ${COAC_DOMAIN}`}
            data-tip={`Conquest of AzerothCore (${COAC_DOMAIN})`}
          >
            <img className="app-crest" src={COAC_CREST} alt="" onError={(e) => (e.currentTarget.style.display = 'none')} />
          </a>
          <a className="app-github" href={REPO_URL} target="_blank" rel="noopener noreferrer" aria-label="Source code on GitHub" data-tip="Source code on GitHub">
            <Icon name="github" size={22} />
          </a>
        </div>
      </header>
      {help && <HelpDialog onClose={closeHelp} />}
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
    errorElement: <ErrorPage />,
    children: [
      {
        // Inside the layout, so a page that breaks keeps the site's header around it.
        errorElement: <ErrorPage />,
        children: [
          { path: '/', element: <Landing /> },
          { path: '/:slug', element: <SpecPage /> },
        ],
      },
    ],
  },
])

export function App() {
  return <RouterProvider router={router} />
}
