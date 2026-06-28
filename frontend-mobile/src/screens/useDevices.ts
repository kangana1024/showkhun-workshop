import { useCallback, useEffect, useRef, useState } from '@lynx-js/react'

import { ApiError, api, type ListDevicesParams } from '../api/client.js'
import type { Device, DeviceStatus } from '../api/types.js'

export type StatusFilter = 'all' | DeviceStatus

export interface DevicesState {
  loading: boolean
  refreshing: boolean
  error: string | null
  devices: Device[]
  search: string
  status: StatusFilter
  setSearch: (value: string) => void
  setStatus: (value: StatusFilter) => void
  refresh: () => void
}

/**
 * useDevices loads the device registry with server-side search and status
 * filtering. Filters are debounced via a fresh request whenever they change;
 * an in-flight request is aborted so only the latest result is applied.
 */
export function useDevices(): DevicesState {
  const [devices, setDevices] = useState<Device[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState<StatusFilter>('all')

  const abortRef = useRef<AbortController | null>(null)

  const load = useCallback(
    async (opts: { search: string; status: StatusFilter; refresh: boolean }) => {
      abortRef.current?.abort()
      const controller = new AbortController()
      abortRef.current = controller

      if (opts.refresh) setRefreshing(true)
      else setLoading(true)
      setError(null)

      const params: ListDevicesParams = { limit: 100, sort: 'name' }
      const trimmed = opts.search.trim()
      if (trimmed) params.search = trimmed
      if (opts.status !== 'all') params.status = opts.status

      try {
        const { devices: list } = await api.listDevices(params, controller.signal)
        setDevices(list)
      } catch (err) {
        if (controller.signal.aborted) return
        const message = err instanceof ApiError ? err.message : 'failed to load devices'
        setError(message)
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false)
          setRefreshing(false)
        }
      }
    },
    [],
  )

  // Reload whenever the search term or status filter changes (debounced).
  useEffect(() => {
    const handle = setTimeout(() => {
      void load({ search, status, refresh: false })
    }, 250)
    return () => clearTimeout(handle)
  }, [search, status, load])

  useEffect(() => {
    return () => abortRef.current?.abort()
  }, [])

  const refresh = useCallback(() => {
    void load({ search, status, refresh: true })
  }, [load, search, status])

  return {
    loading,
    refreshing,
    error,
    devices,
    search,
    status,
    setSearch,
    setStatus,
    refresh,
  }
}
