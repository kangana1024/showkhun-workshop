import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import {
  useAuthStore,
  selectIsAuthenticated,
  roleAtLeast,
  type Role,
} from '../stores/auth'
import { LoadingState } from '../components/ui/StateBlock'

/**
 * ProtectedRoute gates a subtree behind authentication and (optionally) a
 * minimum role. While the session is still initializing it shows a spinner so
 * the login screen never flashes for an already-authenticated user.
 */
export function ProtectedRoute({
  children,
  minRole,
}: {
  children: ReactNode
  minRole?: Role
}) {
  const initializing = useAuthStore((s) => s.initializing)
  const authenticated = useAuthStore(selectIsAuthenticated)
  const role = useAuthStore((s) => s.user?.role ?? null)
  const location = useLocation()

  if (initializing) {
    return <LoadingState label="Restoring session…" />
  }

  if (!authenticated) {
    // Preserve where the user was headed so login can send them back.
    return <Navigate to="/login" replace state={{ from: location.pathname }} />
  }

  if (minRole && !roleAtLeast(role, minRole)) {
    return <Navigate to="/forbidden" replace />
  }

  return <>{children}</>
}
