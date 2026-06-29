import { request, type QueryParams } from './client'
import type {
  AlertRule,
  AuthTokens,
  BulkCreateResult,
  CreateAlertRuleRequest,
  CreateDeviceRequest,
  CreateUserRequest,
  DataEnvelope,
  Device,
  DeviceStatus,
  ListEnvelope,
  LoginRequest,
  Pagination,
  ReadingsEnvelope,
  UpdateAlertRuleRequest,
  UpdateDeviceRequest,
  UpdateUserRequest,
  User,
  UserRole,
} from './types'

// Param interfaces extend QueryParams so they structurally satisfy the client's
// query serializer (it requires an index signature of serializable primitives).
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

export interface ListAlertRulesParams extends QueryParams {
  enabled?: boolean
  type?: string
  device_id?: string
  limit?: number
  offset?: number
}

export interface ReadingsParams extends QueryParams {
  range?: string
  field?: string
  window?: string
  aggregate?: string
  limit?: number
  source?: 'downsampled'
}

export interface ListUsersParams extends QueryParams {
  role?: UserRole
  is_active?: boolean
  limit?: number
  offset?: number
}

/** Typed client over the ShowKhun REST API. Read methods land here in
 * step-15; mutating CRUD is added in step-16. */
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

  async createDevice(body: CreateDeviceRequest): Promise<Device> {
    const env = await request<DataEnvelope<Device>>('/devices', {
      method: 'POST',
      body,
    })
    return env.data
  },

  async updateDevice(id: string, body: UpdateDeviceRequest): Promise<Device> {
    const env = await request<DataEnvelope<Device>>(
      `/devices/${encodeURIComponent(id)}`,
      { method: 'PUT', body },
    )
    return env.data
  },

  async updateDeviceStatus(
    id: string,
    status: DeviceStatus,
  ): Promise<Device> {
    const env = await request<DataEnvelope<Device>>(
      `/devices/${encodeURIComponent(id)}/status`,
      { method: 'PATCH', body: { status } },
    )
    return env.data
  },

  async deleteDevice(id: string): Promise<void> {
    await request<void>(`/devices/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  async bulkCreateDevices(
    devices: CreateDeviceRequest[],
  ): Promise<BulkCreateResult> {
    const env = await request<DataEnvelope<BulkCreateResult>>(
      '/devices/bulk',
      { method: 'POST', body: devices },
    )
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
    params: ListAlertRulesParams = {},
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

  async createAlertRule(body: CreateAlertRuleRequest): Promise<AlertRule> {
    const env = await request<DataEnvelope<AlertRule>>('/alert-rules', {
      method: 'POST',
      body,
    })
    return env.data
  },

  async updateAlertRule(
    id: string,
    body: UpdateAlertRuleRequest,
  ): Promise<AlertRule> {
    const env = await request<DataEnvelope<AlertRule>>(
      `/alert-rules/${encodeURIComponent(id)}`,
      { method: 'PUT', body },
    )
    return env.data
  },

  async deleteAlertRule(id: string): Promise<void> {
    await request<void>(`/alert-rules/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  // --- Auth -----------------------------------------------------------------

  /** Exchange credentials for a token pair. Sent anonymously so a stale token
   * cannot interfere with login. */
  async login(body: LoginRequest): Promise<AuthTokens> {
    const env = await request<DataEnvelope<AuthTokens>>('/auth/login', {
      method: 'POST',
      body,
      anonymous: true,
    })
    return env.data
  },

  /** Rotate the token pair using a refresh token. Anonymous + no 401-retry so it
   * can never recurse through the unauthorized handler. */
  async refresh(refreshToken: string, signal?: AbortSignal): Promise<AuthTokens> {
    const env = await request<DataEnvelope<AuthTokens>>('/auth/refresh', {
      method: 'POST',
      body: { refresh_token: refreshToken },
      anonymous: true,
      signal,
    })
    return env.data
  },

  /** Resolve the authenticated user's profile from the access token. */
  async me(signal?: AbortSignal): Promise<User> {
    const env = await request<DataEnvelope<User>>('/auth/me', { signal })
    return env.data
  },

  // --- Users (admin only) ---------------------------------------------------

  async listUsers(
    params: ListUsersParams = {},
    signal?: AbortSignal,
  ): Promise<{ users: User[]; pagination: Pagination }> {
    const env = await request<ListEnvelope<User>>('/users', {
      query: params,
      signal,
    })
    return { users: env.data, pagination: env.pagination }
  },

  async createUser(body: CreateUserRequest): Promise<User> {
    const env = await request<DataEnvelope<User>>('/users', {
      method: 'POST',
      body,
    })
    return env.data
  },

  async updateUser(id: string, body: UpdateUserRequest): Promise<User> {
    const env = await request<DataEnvelope<User>>(
      `/users/${encodeURIComponent(id)}`,
      { method: 'PATCH', body },
    )
    return env.data
  },

  async deleteUser(id: string): Promise<void> {
    await request<void>(`/users/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },
}
