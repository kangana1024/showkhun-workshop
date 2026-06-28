import { useNavigate, useLocation, Navigate } from 'react-router'
import { Cpu } from 'lucide-react'
import { useAuthStore, selectIsAuthenticated, type Role } from '../stores/auth'
import { signInLocal } from '../auth/session'
import { Card } from '../components/ui/Card'

const ROLES: { role: Role; blurb: string }[] = [
  { role: 'admin', blurb: 'Full access incl. user management' },
  { role: 'operator', blurb: 'Manage devices and alert rules' },
  { role: 'viewer', blurb: 'Read-only access' },
]

// Pre-auth login screen. The Go backend has no auth until step-18, so this
// establishes a local demo session by role. Step-18 replaces it with a real
// email/password form posting to the auth API.
export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const authenticated = useAuthStore(selectIsAuthenticated)
  const initializing = useAuthStore((s) => s.initializing)

  const from = (location.state as { from?: string } | null)?.from ?? '/'

  if (!initializing && authenticated) {
    return <Navigate to={from} replace />
  }

  function chooseRole(role: Role) {
    signInLocal(role)
    navigate(from, { replace: true })
  }

  return (
    <div className="grid min-h-full place-items-center px-6 py-12">
      <Card className="w-full max-w-md">
        <div className="mb-6 flex items-center gap-3">
          <span className="grid size-10 place-items-center rounded-lg bg-brand/15 text-brand">
            <Cpu className="size-6" />
          </span>
          <div>
            <h1 className="text-lg font-semibold text-foreground">
              ShowKhun Admin
            </h1>
            <p className="text-sm text-muted">Sign in to continue</p>
          </div>
        </div>

        <p className="mb-4 rounded-md border border-warning/30 bg-warning/10 px-3 py-2 text-xs text-warning">
          Demo sign-in. The backend gains real authentication in step-18; for
          now pick a role to explore the console.
        </p>

        <div className="space-y-2">
          {ROLES.map(({ role, blurb }) => (
            <button
              key={role}
              type="button"
              onClick={() => chooseRole(role)}
              className="flex w-full items-center justify-between rounded-md border border-border bg-surface-raised px-4 py-3 text-left transition-colors hover:border-brand"
            >
              <span>
                <span className="block text-sm font-medium capitalize text-foreground">
                  {role}
                </span>
                <span className="block text-xs text-muted">{blurb}</span>
              </span>
              <span className="rounded-md border border-border px-2.5 py-1 text-sm text-muted">
                Enter
              </span>
            </button>
          ))}
        </div>
      </Card>
    </div>
  )
}
