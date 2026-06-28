import { API_BASE_URL, API_PREFIX, REQUEST_TIMEOUT_MS } from './config'
import type { ApiErrorBody } from './types'

/** ApiError carries the HTTP status and a human-readable message from the
 * backend's error envelope so callers can branch on `notFound`/`unauthorized`
 * and surface per-field validation messages. */
export class ApiError extends Error {
  readonly status: number
  readonly fields?: Record<string, string>

  constructor(status: number, message: string, fields?: Record<string, string>) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.fields = fields
  }

  get notFound(): boolean {
    return this.status === 404
  }

  get unauthorized(): boolean {
    return this.status === 401
  }

  get forbidden(): boolean {
    return this.status === 403
  }
}

/** Any object whose values are query-serializable primitives. Typed param
 * interfaces (with no index signature) structurally satisfy this. */
export type QueryParams = Record<string, string | number | boolean | undefined>

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  query?: QueryParams
  body?: unknown
  signal?: AbortSignal
  /** Skip attaching the Authorization header (used by the auth endpoints
   * themselves so a stale token never interferes with login/refresh). */
  anonymous?: boolean
}

// --- Auth integration seams ----------------------------------------------
//
// The client must not import the auth store directly (that would create a
// circular dependency: store -> client -> store). Instead the store registers
// callbacks here. This keeps the token in memory and lets a later step plug in
// silent refresh + logout-on-401 without touching every call site.

type TokenProvider = () => string | null
type Unauthorized = (() => Promise<string | null>) | null

let tokenProvider: TokenProvider = () => null
let onUnauthorized: Unauthorized = null

/** Registers a function returning the current in-memory access token. */
export function setTokenProvider(provider: TokenProvider): void {
  tokenProvider = provider
}

/**
 * Registers a handler invoked once when a request gets 401. It may attempt a
 * silent token refresh and resolve with a fresh token to retry the request, or
 * resolve with null to give up (the original 401 is then surfaced).
 */
export function setUnauthorizedHandler(handler: Unauthorized): void {
  onUnauthorized = handler
}

function buildUrl(path: string, query?: QueryParams): string {
  let url = `${API_BASE_URL}${API_PREFIX}${path}`
  if (query) {
    const parts: string[] = []
    for (const [key, value] of Object.entries(query)) {
      if (value === undefined) continue
      parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`)
    }
    if (parts.length > 0) {
      url += `?${parts.join('&')}`
    }
  }
  return url
}

function isErrorBody(value: unknown): value is ApiErrorBody {
  return (
    typeof value === 'object' &&
    value !== null &&
    'error' in value &&
    typeof (value as ApiErrorBody).error === 'object'
  )
}

async function rawRequest<T>(
  path: string,
  opts: RequestOptions,
  token: string | null,
): Promise<T> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS)

  if (opts.signal) {
    if (opts.signal.aborted) {
      controller.abort()
    } else {
      opts.signal.addEventListener('abort', () => controller.abort(), {
        once: true,
      })
    }
  }

  const headers: Record<string, string> = { Accept: 'application/json' }
  if (token && !opts.anonymous) {
    headers.Authorization = `Bearer ${token}`
  }
  let serializedBody: string | undefined
  if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    serializedBody = JSON.stringify(opts.body)
  }

  try {
    const response = await fetch(buildUrl(path, opts.query), {
      method: opts.method ?? 'GET',
      headers,
      body: serializedBody,
      signal: controller.signal,
    })

    if (response.status === 204) {
      return undefined as T
    }

    const text = await response.text()
    const parsed: unknown = text ? JSON.parse(text) : undefined

    if (!response.ok) {
      if (isErrorBody(parsed)) {
        throw new ApiError(
          response.status,
          parsed.error.message,
          parsed.error.fields,
        )
      }
      throw new ApiError(response.status, `request failed (${response.status})`)
    }

    return parsed as T
  } catch (err) {
    if (err instanceof ApiError) throw err
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw new ApiError(0, 'request timed out')
    }
    throw new ApiError(0, 'network error')
  } finally {
    clearTimeout(timer)
  }
}

/**
 * request performs a JSON HTTP call with a bounded timeout, attaches the bearer
 * token, and maps the backend's error envelope to an {@link ApiError}. On a 401
 * it gives the registered handler one chance to refresh the token and retries.
 */
export async function request<T>(
  path: string,
  opts: RequestOptions = {},
): Promise<T> {
  try {
    return await rawRequest<T>(path, opts, tokenProvider())
  } catch (err) {
    if (
      err instanceof ApiError &&
      err.unauthorized &&
      !opts.anonymous &&
      onUnauthorized
    ) {
      const refreshed = await onUnauthorized()
      if (refreshed) {
        return rawRequest<T>(path, opts, refreshed)
      }
    }
    throw err
  }
}
