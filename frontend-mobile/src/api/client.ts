import { API_BASE_URL, API_PREFIX, REQUEST_TIMEOUT_MS } from './config.js'
import type {
  AlertRule,
  ApiErrorBody,
  DataEnvelope,
  Device,
  DeviceStatus,
  ListEnvelope,
  Pagination,
  ReadingsEnvelope,
} from './types.js'

/** ApiError carries the HTTP status and a human-readable message from the
 * backend's error envelope so screens can branch on `notFound`/`status`. */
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
}

/** Any object whose values are query-serializable primitives. Typed param
 * interfaces (with no index signature) structurally satisfy this. */
type QueryParams = Record<string, string | number | boolean | undefined>

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  query?: QueryParams
  body?: unknown
  signal?: AbortSignal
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

/**
 * request performs a JSON HTTP call with a bounded timeout and maps the
 * backend's error envelope to an {@link ApiError}. The caller's own
 * AbortSignal (if any) is honoured alongside the timeout.
 */
async function request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS)

  // Abort if the caller cancels too.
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

export interface ListDevicesParams extends QueryParams {
  status?: DeviceStatus
  type?: string
  group_id?: string
  enabled?: boolean
  tags?: string
  search?: string
  sort?: string
  limit?: number
  offset?: number
}

export interface CommandPayload {
  action: string
  payload?: Record<string, unknown>
}

export interface ReadingsParams extends QueryParams {
  range?: string
  field?: string
  window?: string
  aggregate?: string
  limit?: number
  source?: 'downsampled'
}

/** Typed client over the ShowKhun REST API. */
export const api = {
  async listDevices(
    params: ListDevicesParams = {},
    signal?: AbortSignal,
  ): Promise<{ devices: Device[]; pagination: Pagination }> {
    const env = await request<ListEnvelope<Device>>('/devices', {
      query: params,
      signal,
    })
    return { devices: env.data, pagination: env.pagination }
  },

  async getDevice(id: string, signal?: AbortSignal): Promise<Device> {
    const env = await request<DataEnvelope<Device>>(
      `/devices/${encodeURIComponent(id)}`,
      { signal },
    )
    return env.data
  },

  async sendCommand(
    id: string,
    cmd: CommandPayload,
    signal?: AbortSignal,
  ): Promise<{ device_id: string; action: string; status: string }> {
    const env = await request<
      DataEnvelope<{ device_id: string; action: string; status: string }>
    >(`/devices/${encodeURIComponent(id)}/commands`, {
      method: 'POST',
      body: cmd,
      signal,
    })
    return env.data
  },

  async getReadings(
    deviceId: string,
    params: ReadingsParams = {},
    signal?: AbortSignal,
  ): Promise<ReadingsEnvelope> {
    return request<ReadingsEnvelope>(
      `/devices/${encodeURIComponent(deviceId)}/readings`,
      { query: params, signal },
    )
  },

  async listAlertRules(
    params: { enabled?: boolean; type?: string; device_id?: string; limit?: number; offset?: number } = {},
    signal?: AbortSignal,
  ): Promise<{ rules: AlertRule[]; pagination: Pagination }> {
    const env = await request<ListEnvelope<AlertRule>>('/alert-rules', {
      query: params,
      signal,
    })
    return { rules: env.data, pagination: env.pagination }
  },

  async getAlertRule(id: string, signal?: AbortSignal): Promise<AlertRule> {
    const env = await request<DataEnvelope<AlertRule>>(
      `/alert-rules/${encodeURIComponent(id)}`,
      { signal },
    )
    return env.data
  },
}
