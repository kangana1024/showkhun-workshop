import { useCallback, useEffect, useRef, useState } from '@lynx-js/react'

import { ApiError, api } from '../api/client.js'
import { RealtimeClient, deviceRoom, type ConnectionState } from '../api/realtime.js'
import type { Device, LiveReading } from '../api/types.js'

export interface DeviceLive {
  device: Device
  fields?: Record<string, number>
  updatedAt?: string
}

export interface DashboardState {
  loading: boolean
  refreshing: boolean
  error: string | null
  connection: ConnectionState
  items: DeviceLive[]
  refresh: () => void
}

/**
 * useDashboard loads the device registry over REST, then keeps a live view of
 * each device's latest reading by subscribing to its WebSocket room. Live
 * messages are merged into the device list without re-fetching.
 */
export function useDashboard(): DashboardState {
  const [devices, setDevices] = useState<Device[]>([])
  const [live, setLive] = useState<Record<string, { fields: Record<string, number>; updatedAt: string }>>({})
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [connection, setConnection] = useState<ConnectionState>('connecting')

  const clientRef = useRef<RealtimeClient | null>(null)
  const abortRef = useRef<AbortController | null>(null)

  const load = useCallback(async (isRefresh: boolean) => {
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller

    if (isRefresh) setRefreshing(true)
    else setLoading(true)
    setError(null)

    try {
      const { devices: list } = await api.listDevices(
        { limit: 100, sort: 'name' },
        controller.signal,
      )
      setDevices(list)
      // Subscribe to the live room of every device.
      clientRef.current?.setRooms(list.map((d) => deviceRoom(d.device_id)))
    } catch (err) {
      const message = err instanceof ApiError ? err.message : 'failed to load devices'
      setError(message)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }, [])

  useEffect(() => {
    const client = new RealtimeClient({
      onStateChange: setConnection,
      onSensorData: (reading: LiveReading) => {
        setLive((prev) => ({
          ...prev,
          [reading.device_id]: {
            fields: reading.fields,
            updatedAt: reading.timestamp,
          },
        }))
      },
    })
    clientRef.current = client
    client.connect()

    void load(false)

    return () => {
      abortRef.current?.abort()
      client.close()
      clientRef.current = null
    }
  }, [load])

  const refresh = useCallback(() => {
    void load(true)
  }, [load])

  const items: DeviceLive[] = devices.map((device) => {
    const l = live[device.device_id]
    return { device, fields: l?.fields, updatedAt: l?.updatedAt }
  })

  return { loading, refreshing, error, connection, items, refresh }
}
