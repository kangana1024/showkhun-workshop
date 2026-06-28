import { useEffect, useRef, useState } from 'react'
import {
  RealtimeClient,
  type ConnectionState,
} from '../../api/realtime'
import type { LiveReading } from '../../api/types'

interface UseRealtimeOptions {
  /** Rooms to subscribe to (e.g. device:sensor-1). Changes are diffed. */
  rooms: string[]
  /** Called for each decoded sensor_data message. Kept in a ref so callers can
   * pass an inline closure without forcing reconnects. */
  onReading?: (reading: LiveReading, room: string) => void
  /** When false the client stays closed (e.g. before data has loaded). */
  enabled?: boolean
}

/** Manages a single WebSocket connection for the lifetime of the component,
 * reconciling the desired room set and surfacing the connection state. */
export function useRealtime({
  rooms,
  onReading,
  enabled = true,
}: UseRealtimeOptions): ConnectionState {
  const [state, setState] = useState<ConnectionState>('closed')
  const clientRef = useRef<RealtimeClient | null>(null)
  const onReadingRef = useRef(onReading)

  // Keep the latest callback in a ref (updated in an effect, not during render)
  // so the client can call it without being recreated on every render.
  useEffect(() => {
    onReadingRef.current = onReading
  }, [onReading])

  // Create / tear down the single client when enabled toggles.
  useEffect(() => {
    if (!enabled) return
    const client = new RealtimeClient({
      onSensorData: (reading, room) => onReadingRef.current?.(reading, room),
      onStateChange: setState,
    })
    clientRef.current = client
    client.connect()
    return () => {
      client.close()
      clientRef.current = null
    }
  }, [enabled])

  // Reconcile the desired rooms whenever they change. Serialised so a new array
  // with the same contents doesn't churn subscriptions.
  const roomsKey = rooms.join('|')
  useEffect(() => {
    clientRef.current?.setRooms(roomsKey ? roomsKey.split('|') : [])
  }, [roomsKey])

  return state
}
