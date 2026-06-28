// Runtime configuration derived from the build-time environment. The base URL
// is injected by lynx.config.ts via `process.env.SHOWKHUN_API_BASE_URL`, so no
// host is hard-coded into the bundle.

function readBaseUrl(): string {
  const raw = process.env.SHOWKHUN_API_BASE_URL
  if (typeof raw !== 'string' || raw.trim() === '') {
    return 'http://localhost:3000'
  }
  // Trim a trailing slash so path joins are predictable.
  return raw.trim().replace(/\/+$/, '')
}

/** Base URL of the backend, e.g. `http://localhost:3000`. */
export const API_BASE_URL: string = readBaseUrl()

/** Versioned REST prefix. */
export const API_PREFIX = '/api/v1'

/** Default network timeout (ms) applied to every REST request. */
export const REQUEST_TIMEOUT_MS = 10_000

/**
 * WebSocket endpoint derived from the REST base URL by swapping the scheme.
 * `https` -> `wss`, anything else -> `ws`.
 */
export function websocketUrl(): string {
  const httpUrl = `${API_BASE_URL}${API_PREFIX}/ws`
  if (httpUrl.startsWith('https://')) {
    return `wss://${httpUrl.slice('https://'.length)}`
  }
  if (httpUrl.startsWith('http://')) {
    return `ws://${httpUrl.slice('http://'.length)}`
  }
  return httpUrl
}
