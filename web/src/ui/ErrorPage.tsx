import { Link, useRouteError } from 'react-router'

/** What shows in place of a page that broke, rather than the router's own stack trace. */
export function ErrorPage() {
  const error = useRouteError()
  const message = error instanceof Error ? `${error.name}: ${error.message}` : String(error)
  return (
    <div className="error-page" role="alert">
      <h1>Something broke on this page</h1>
      <p>That’s a bug in Hourglass, not something you did. Your characters and rotations are kept in this browser, so reloading should bring you back to them.</p>
      <p className="error-box">{message}</p>
      <div className="error-page-actions">
        <button type="button" className="button-primary" onClick={() => location.reload()}>
          Reload the page
        </button>
        <Link to="/">All classes</Link>
      </div>
      <p className="muted">If it happens again, tell us what you clicked and the message above.</p>
    </div>
  )
}
