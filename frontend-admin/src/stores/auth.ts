import { create } from 'zustand'
import { setTokenProvider, setUnauthorizedHandler } from '../api/client'

/** Roles mirror backend model.UserRole (admin > operator > viewer). */
export type Role = 'admin' | 'operator' | 'viewer'

export interface AuthUser {
  id: string
  email: string
  username: string
  role: Role
  display_name?: string
}

interface AuthState {
  /** Access token kept in memory only (never localStorage) so an XSS payload
   * cannot lift a long-lived credential from storage. Refresh is handled out of
   * band in step-18. */
  accessToken: string | null
  user: AuthUser | null
  /** True until the initial session bootstrap resolves, so the router can hold
   * routing decisions and avoid a flash of the login screen. */
  initializing: boolean

  setSession: (token: string, user: AuthUser) => void
  clearSession: () => void
  finishInit: () => void
}

export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  user: null,
  initializing: true,

  setSession: (token, user) => set({ accessToken: token, user }),
  clearSession: () => set({ accessToken: null, user: null }),
  finishInit: () => set({ initializing: false }),
}))

/** Non-reactive accessors for use outside React (e.g. the API client seams). */
export const authActions = {
  getToken: () => useAuthStore.getState().accessToken,
  clear: () => useAuthStore.getState().clearSession(),
}

/** Convenience selectors. */
export const selectIsAuthenticated = (s: AuthState): boolean =>
  s.accessToken !== null
export const selectRole = (s: AuthState): Role | null => s.user?.role ?? null

// Role precedence used for "at least" checks (operator implies viewer, etc.).
const ROLE_RANK: Record<Role, number> = { viewer: 1, operator: 2, admin: 3 }

/** Reports whether `role` meets or exceeds `required`. */
export function roleAtLeast(role: Role | null, required: Role): boolean {
  if (!role) return false
  return ROLE_RANK[role] >= ROLE_RANK[required]
}

// Wire the in-memory token into the API client. The client calls getToken() on
// every request, so it always sees the latest value without re-registration.
setTokenProvider(authActions.getToken)

// Until step-18 there is no silent refresh, so a 401 simply clears the session;
// the router then redirects to the login screen.
setUnauthorizedHandler(async () => {
  authActions.clear()
  return null
})
