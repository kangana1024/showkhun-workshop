import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, type ListDevicesParams } from '../../api/endpoints'
import type {
  CreateDeviceRequest,
  DeviceStatus,
  UpdateDeviceRequest,
} from '../../api/types'
import { ApiError } from '../../api/client'
import { toast } from '../../stores/toast'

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

/** Surfaces an ApiError's field map (if any) so a form can map server-side
 * validation back onto inputs; falls back to a toast for everything else. */
function reportMutationError(err: unknown, fallback: string) {
  if (err instanceof ApiError) {
    toast.error(err.message || fallback)
  } else {
    toast.error(fallback)
  }
}

export function useCreateDevice() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateDeviceRequest) => api.createDevice(body),
    onSuccess: (device) => {
      void qc.invalidateQueries({ queryKey: deviceKeys.all })
      toast.success(`Device “${device.name}” created`)
    },
    onError: (err) => reportMutationError(err, 'Failed to create device'),
  })
}

export function useUpdateDevice() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: UpdateDeviceRequest }) =>
      api.updateDevice(id, body),
    onSuccess: (device) => {
      void qc.invalidateQueries({ queryKey: deviceKeys.all })
      toast.success(`Device “${device.name}” updated`)
    },
    onError: (err) => reportMutationError(err, 'Failed to update device'),
  })
}

export function useUpdateDeviceStatus() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: DeviceStatus }) =>
      api.updateDeviceStatus(id, status),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: deviceKeys.all })
    },
    onError: (err) => reportMutationError(err, 'Failed to update status'),
  })
}

export function useDeleteDevice() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.deleteDevice(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: deviceKeys.all })
    },
    onError: (err) => reportMutationError(err, 'Failed to delete device'),
  })
}
