// Runtime configuration derived from the build-time environment.
//
// In development the base URL is normally empty: requests go to the same origin
// under /api/v1 and the Vite dev server proxies them to the Go backend (see
// vite.config.ts). For a build that targets a remote backend directly, set
// VITE_API_BASE_URL. No host is ever hard-coded into the bundle.

function readBaseUrl(): string {
  const raw = import.meta.env.VITE_API_BASE_URL
  if (typeof raw !== 'string' || raw.trim() === '') {
    return ''
  }
  // Trim a trailing slash so path joins are predictable.
  return raw.trim().replace(/\/+$/, '')
}

/** Base URL of the backend, e.g. `https://api.example.com` or `''` for the
 * same-origin dev proxy. */
export const API_BASE_URL: string = readBaseUrl()

/** Versioned REST prefix. */
export const API_PREFIX = '/api/v1'

/** Default network timeout (ms) applied to every REST request. */
export const REQUEST_TIMEOUT_MS = 15_000

/**
 * WebSocket endpoint derived from the REST base URL. When the base URL is empty
 * the socket targets the current origin (so the dev proxy upgrades it); when an
 * absolute base URL is configured the scheme is swapped http->ws / https->wss.
 */
export function websocketUrl(): string {
  if (API_BASE_URL === '') {
    const proto = window.location.protocol === 'https:' ? 'wss' : 'ws'
    return `${proto}://${window.location.host}${API_PREFIX}/ws`
  }
  const httpUrl = `${API_BASE_URL}${API_PREFIX}/ws`
  if (httpUrl.startsWith('https://')) {
    return `wss://${httpUrl.slice('https://'.length)}`
  }
  if (httpUrl.startsWith('http://')) {
    return `ws://${httpUrl.slice('http://'.length)}`
  }
  return httpUrl
}
