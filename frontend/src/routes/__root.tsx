import { Link, Outlet, createRootRoute } from '@tanstack/react-router'

export const Route = createRootRoute({
  component: RootLayout,
})

function RootLayout() {
  return (
    <div className="shell">
      <header className="topbar">
        <span className="brand">EVE Wingman</span>
        <nav className="nav">
          <Link to="/" className="nav-link" activeProps={{ className: 'nav-link active' }}>
            Trade Finder
          </Link>
          <Link to="/status" className="nav-link" activeProps={{ className: 'nav-link active' }}>
            Status
          </Link>
        </nav>
      </header>
      <main className="content">
        <Outlet />
      </main>
    </div>
  )
}
