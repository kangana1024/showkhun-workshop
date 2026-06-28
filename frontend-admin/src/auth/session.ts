import { useAuthStore, type AuthUser, type Role } from '../stores/auth'

// Local session bootstrap for the pre-auth backend.
//
// The Go backend gains real registration/login/JWT/RBAC in step-18. Until then
// the console runs against a local-only "demo session": the chosen identity and
// role live in memory (seeded from sessionStorage so a refresh does not log you
// out mid-task), and no token is sent to the backend (its routes are still
// open). Step-18 replaces this module with calls to the auth API; the rest of
// the app depends only on the auth store, not on this file.

const SESSION_KEY = 'showkhun.admin.demo-session'

interface StoredSession {
  user: AuthUser
}

function readStored(): StoredSession | null {
  try {
    const raw = sessionStorage.getItem(SESSION_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as StoredSession
    if (parsed?.user?.role) return parsed
  } catch {
    // Ignore malformed storage; treat as no session.
  }
  return null
}

function writeStored(session: StoredSession | null): void {
  try {
    if (session) {
      sessionStorage.setItem(SESSION_KEY, JSON.stringify(session))
    } else {
      sessionStorage.removeItem(SESSION_KEY)
    }
  } catch {
    // Storage may be unavailable (private mode); in-memory state still works.
  }
}

/** A non-cryptographic placeholder token. The pre-auth backend ignores it; it
 * only exists so the in-memory token flow is exercised before step-18. */
function demoToken(role: Role): string {
  return `demo.${role}.${Date.now()}`
}

/** Signs in to the local demo session with the chosen role. */
export function signInLocal(role: Role): void {
  const user: AuthUser = {
    id: `demo-${role}`,
    email: `${role}@showkhun.local`,
    username: role,
    role,
    display_name: `Demo ${role[0].toUpperCase()}${role.slice(1)}`,
  }
  writeStored({ user })
  useAuthStore.getState().setSession(demoToken(role), user)
}

/** Clears the local demo session. */
export function signOutLocal(): void {
  writeStored(null)
  useAuthStore.getState().clearSession()
}

/** Restores a persisted demo session (if any) and marks init complete. Called
 * once at startup. */
export function bootstrapSession(): void {
  const stored = readStored()
  if (stored) {
    useAuthStore.getState().setSession(demoToken(stored.user.role), stored.user)
  }
  useAuthStore.getState().finishInit()
}
