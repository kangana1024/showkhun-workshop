import { api } from '../api/endpoints'
import { setUnauthorizedHandler } from '../api/client'
import { useAuthStore, type AuthUser } from '../stores/auth'
import type { AuthTokens } from '../api/types'

// Session management against the real backend auth API (step-18).
//
// Token storage strategy (deliberately conservative against XSS):
//   - The ACCESS token lives in the Zustand store's in-memory state and is sent
//     as a Bearer header by the API client. It is short-lived (~15m).
//   - The REFRESH token is held in a module-level variable here — in memory
//     only, never localStorage/sessionStorage and never a JS-readable cookie —
//     so an XSS payload cannot lift a long-lived credential from storage, and a
//     full page reload simply requires signing in again.
// The rest of the app depends only on the auth store, not on this module.

let refreshToken: string | null = null

// Coalesce concurrent refreshes: if several API calls 401 at once we must issue
// exactly one /auth/refresh and let them all await its result.
let inflightRefresh: Promise<string | null> | null = null

function toAuthUser(t: AuthTokens): AuthUser {
  return {
    id: t.user.id,
    email: t.user.email,
    username: t.user.username,
    role: t.user.role,
    display_name: t.user.display_name,
  }
}

function applyTokens(t: AuthTokens): void {
  refreshToken = t.refresh_token
  useAuthStore.getState().setSession(t.access_token, toAuthUser(t))
}

/** Signs in with email + password, establishing the session on success. */
export async function signIn(email: string, password: string): Promise<void> {
  const tokens = await api.login({ email, password })
  applyTokens(tokens)
}

/** Clears the in-memory session (both tokens). */
export function signOut(): void {
  refreshToken = null
  inflightRefresh = null
  useAuthStore.getState().clearSession()
}

/**
 * Attempts a silent token refresh. Returns the new access token on success or
 * null if there is no refresh token or the refresh is rejected (in which case
 * the session is cleared). Concurrent callers share a single in-flight request.
 */
export async function refreshSession(): Promise<string | null> {
  if (!refreshToken) return null
  if (inflightRefresh) return inflightRefresh

  const current = refreshToken
  inflightRefresh = (async () => {
    try {
      const tokens = await api.refresh(current)
      applyTokens(tokens)
      return tokens.access_token
    } catch {
      // A failed refresh (expired/revoked token, or the network being down) ends
      // the session; the router then redirects to /login.
      signOut()
      return null
    } finally {
      inflightRefresh = null
    }
  })()

  return inflightRefresh
}

/**
 * Startup bootstrap. The refresh token is in-memory only, so a fresh page load
 * has no session to restore — we simply mark initialization complete and let the
 * router send the user to the login screen if needed.
 */
export function bootstrapSession(): void {
  useAuthStore.getState().finishInit()
}

// On a 401 the API client gives us one chance to silently refresh the access
// token and have the original request retried. We attempt a refresh; on failure
// refreshSession clears the session and the router redirects to /login.
setUnauthorizedHandler(refreshSession)
