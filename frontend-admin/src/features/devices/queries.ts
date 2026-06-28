import { useQuery } from '@tanstack/react-query'
import { api, type ListDevicesParams } from '../../api/endpoints'

export const deviceKeys = {
  all: ['devices'] as const,
  list: (params: ListDevicesParams) => ['devices', 'list', params] as const,
  detail: (id: string) => ['devices', 'detail', id] as const,
}

export function useDevicesQuery(params: ListDevicesParams = {}) {
  return useQuery({
    queryKey: deviceKeys.list(params),
    queryFn: ({ signal }) => api.listDevices(params, signal),
  })
}

export function useDeviceQuery(id: string | undefined) {
  return useQuery({
    queryKey: deviceKeys.detail(id ?? ''),
    queryFn: ({ signal }) => api.getDevice(id as string, signal),
    enabled: Boolean(id),
  })
}
