// Domain types mirroring the backend JSON contract (Go structs in
// backend/internal/model). Field names match the `json:"..."` tags exactly so
// responses deserialize without any remapping.

export type DeviceStatus = 'online' | 'offline' | 'error' | 'maintenance'

export const DEVICE_STATUSES: DeviceStatus[] = [
  'online',
  'offline',
  'error',
  'maintenance',
]

export type DeviceType =
  | 'temperature_humidity'
  | 'motion'
  | 'relay'
  | 'gateway'

export const DEVICE_TYPES: DeviceType[] = [
  'temperature_humidity',
  'motion',
  'relay',
  'gateway',
]

export interface Location {
  building?: string
  floor?: number
  room?: string
  latitude?: number
  longitude?: number
}

export interface Device {
  id: string
  device_id: string
  name: string
  description?: string
  type: DeviceType
  status: DeviceStatus
  group_id?: string
  owner_id?: string
  location?: Location
  tags?: string[]
  enabled: boolean
  last_seen_at?: string
  created_at: string
  updated_at: string
}

export type AlertSeverity = 'info' | 'warning' | 'critical'

export const ALERT_SEVERITIES: AlertSeverity[] = ['info', 'warning', 'critical']

export type AlertOperator = 'gt' | 'gte' | 'lt' | 'lte' | 'eq' | 'neq'

export const ALERT_OPERATORS: AlertOperator[] = [
  'gt',
  'gte',
  'lt',
  'lte',
  'eq',
  'neq',
]

export type AlertRuleType = 'threshold' | 'offline' | 'anomaly'

export const ALERT_RULE_TYPES: AlertRuleType[] = [
  'threshold',
  'offline',
  'anomaly',
]

export interface AlertCondition {
  metric?: string
  operator?: AlertOperator
  value?: number
  duration_seconds?: number
  offline_after_seconds?: number
  zscore_threshold?: number
}

export interface AlertRule {
  id: string
  name: string
  description?: string
  type: AlertRuleType
  condition: AlertCondition
  severity: AlertSeverity
  device_id?: string
  cooldown_seconds?: number
  enabled: boolean
  owner_id?: string
  created_at: string
  updated_at: string
}

// ReadingRow is the flat projection returned by the readings endpoints
// (backend/internal/database/influx_query.go).
export interface ReadingRow {
  time: string
  field: string
  value: number | string | boolean | null
  tags?: Record<string, unknown>
}

export interface ReadingMeta {
  bucket: string
  measurement: string
  range: string
  limit: number
  count: number
  field?: string
  window?: string
  aggregate?: string
}

export interface Pagination {
  total: number
  limit: number
  offset: number
}

// Wire envelopes used by the backend (backend/internal/httpx/response.go).
export interface DataEnvelope<T> {
  data: T
}

export interface ListEnvelope<T> {
  data: T[]
  pagination: Pagination
}

export interface ReadingsEnvelope {
  data: ReadingRow[]
  meta: ReadingMeta
}

export interface ApiErrorBody {
  error: {
    code: number
    message: string
    fields?: Record<string, string>
  }
}

// --- Mutation payloads (match backend/internal/model request structs) -------

// CreateDeviceRequest mirrors model.CreateDeviceRequest.
export interface CreateDeviceRequest {
  device_id: string
  name: string
  description?: string
  type: DeviceType
  group_id?: string
  location?: Location
  tags?: string[]
  enabled?: boolean
}

// UpdateDeviceRequest mirrors model.UpdateDeviceRequest (all fields optional).
export interface UpdateDeviceRequest {
  name?: string
  description?: string
  type?: DeviceType
  status?: DeviceStatus
  group_id?: string
  location?: Location
  tags?: string[]
  enabled?: boolean
}

export interface UpdateDeviceStatusRequest {
  status: DeviceStatus
}

export interface BulkCreateResult {
  inserted: number
  requested: number
}

// AlertConditionRequest mirrors model.AlertConditionRequest.
export interface AlertConditionRequest {
  metric?: string
  operator?: AlertOperator
  value?: number
  duration_seconds?: number
  offline_after_seconds?: number
  zscore_threshold?: number
}

// CreateAlertRuleRequest mirrors model.CreateAlertRuleRequest.
export interface CreateAlertRuleRequest {
  name: string
  description?: string
  type: AlertRuleType
  condition: AlertConditionRequest
  severity: AlertSeverity
  device_id?: string
  cooldown_seconds?: number
  enabled?: boolean
}

// UpdateAlertRuleRequest mirrors model.UpdateAlertRuleRequest.
export interface UpdateAlertRuleRequest {
  name?: string
  description?: string
  type?: AlertRuleType
  condition?: AlertConditionRequest
  severity?: AlertSeverity
  device_id?: string
  cooldown_seconds?: number
  enabled?: boolean
}

// LiveReading is the payload carried by a `sensor_data` WebSocket message
// (backend/internal/service/sensor.go).
export interface LiveReading {
  device_id: string
  group_id?: string
  fields: Record<string, number>
  tags?: Record<string, string>
  timestamp: string
}

// WSMessage is the envelope broadcast by the hub (backend/internal/ws/hub.go).
export interface WSMessage<T = unknown> {
  type: string
  room?: string
  payload: T
}

// --- Auth (backend/internal/model/user.go + user_request.go) ----------------

export type UserRole = 'admin' | 'operator' | 'viewer'

export const USER_ROLES: UserRole[] = ['admin', 'operator', 'viewer']

// User mirrors model.User (the password hash is `json:"-"` and never sent).
export interface User {
  id: string
  email: string
  username: string
  role: UserRole
  display_name?: string
  is_active: boolean
  last_login_at?: string
  created_at: string
  updated_at: string
}

// LoginRequest / RegisterRequest mirror the backend request structs.
export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  email: string
  username: string
  password: string
  display_name?: string
}

export interface RefreshRequest {
  refresh_token: string
}

// AuthTokens is the `data` payload returned by /auth/login and /auth/refresh.
export interface AuthTokens {
  user: User
  access_token: string
  refresh_token: string
  token_type: 'Bearer'
  expires_in: number
}

// CreateUserRequest / UpdateUserRequest mirror the admin user-management structs.
export interface CreateUserRequest {
  email: string
  username: string
  password: string
  role: UserRole
  display_name?: string
}

export interface UpdateUserRequest {
  role?: UserRole
  display_name?: string
  is_active?: boolean
  password?: string
}
