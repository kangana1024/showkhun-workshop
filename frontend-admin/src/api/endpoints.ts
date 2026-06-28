import { request, type QueryParams } from './client'
import type {
  AlertRule,
  DataEnvelope,
  Device,
  DeviceStatus,
  ListEnvelope,
  Pagination,
  ReadingsEnvelope,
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
}
