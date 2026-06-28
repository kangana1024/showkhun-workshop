import { WebSocket } from '@lynx-js/websocket'

import { websocketUrl } from './config.js'
import type { LiveReading, WSMessage } from './types.js'

export type ConnectionState =
  | 'connecting'
  | 'open'
  | 'closed'
  | 'reconnecting'

/** Room name for a single device's live data (matches backend ws.DeviceRoom). */
export function deviceRoom(deviceId: string): string {
  return `device:${deviceId}`
}

/** Room name for a device group's live data (matches backend ws.GroupRoom). */
export function groupRoom(groupId: string): string {
  return `group:${groupId}`
}

interface RealtimeHandlers {
  onSensorData?: (reading: LiveReading, room: string) => void
  onStateChange?: (state: ConnectionState) => void
  onError?: (message: string) => void
}

const INITIAL_BACKOFF_MS = 1_000
const MAX_BACKOFF_MS = 30_000

/**
 * RealtimeClient wraps the backend WebSocket hub. It manages a single
 * connection with exponential-backoff auto-reconnect, re-subscribes to the
 * desired rooms on every (re)connect, and decodes `sensor_data` envelopes.
 *
 * The protocol matches backend/internal/ws: the client sends
 * `{action:"subscribe"|"unsubscribe", room}` and receives
 * `{type, room, payload}` messages.
 */
export class RealtimeClient {
  private socket: WebSocket | null = null
  private handlers: RealtimeHandlers
  private desiredRooms = new Set<string>()
  private backoff = INITIAL_BACKOFF_MS
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null
  private closedByUser = false

  constructor(handlers: RealtimeHandlers) {
    this.handlers = handlers
  }

  /** Opens the connection (idempotent while already open/connecting). */
  connect(): void {
    if (this.socket || this.reconnectTimer) return
    this.closedByUser = false
    this.open()
  }

  /** Permanently closes the connection and cancels any pending reconnect. */
  close(): void {
    this.closedByUser = true
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    this.teardownSocket()
    this.setState('closed')
  }

  /** Subscribes to a room, sending the command immediately when connected. */
  subscribe(room: string): void {
    this.desiredRooms.add(room)
    this.sendCommand('subscribe', room)
  }

  /** Unsubscribes from a room. */
  unsubscribe(room: string): void {
    this.desiredRooms.delete(room)
    this.sendCommand('unsubscribe', room)
  }

  /** Replaces the full set of subscribed rooms with `rooms`. */
  setRooms(rooms: string[]): void {
    const next = new Set(rooms)
    const current = Array.from(this.desiredRooms)
    current.forEach((room) => {
      if (!next.has(room)) this.unsubscribe(room)
    })
    rooms.forEach((room) => {
      if (!this.desiredRooms.has(room)) this.subscribe(room)
    })
  }

  private open(): void {
    this.setState(this.backoff === INITIAL_BACKOFF_MS ? 'connecting' : 'reconnecting')
    let socket: WebSocket
    try {
      socket = new WebSocket(websocketUrl())
    } catch {
      this.scheduleReconnect()
      return
    }
    this.socket = socket

    socket.onopen = () => {
      this.backoff = INITIAL_BACKOFF_MS
      this.setState('open')
      // Re-establish all desired subscriptions on (re)connect.
      this.desiredRooms.forEach((room) => {
        this.sendCommand('subscribe', room)
      })
    }

    socket.onmessage = (event) => {
      this.handleMessage(event.data)
    }

    socket.onerror = () => {
      this.handlers.onError?.('websocket error')
    }

    socket.onclose = () => {
      this.teardownSocket()
      if (!this.closedByUser) {
        this.scheduleReconnect()
      }
    }
  }

  private handleMessage(data: unknown): void {
    if (typeof data !== 'string') return
    let msg: WSMessage
    try {
      msg = JSON.parse(data) as WSMessage
    } catch {
      return
    }
    if (msg.type === 'sensor_data') {
      const payload = msg.payload as LiveReading
      if (payload && typeof payload.device_id === 'string') {
        this.handlers.onSensorData?.(payload, msg.room ?? '')
      }
    } else if (msg.type === 'error') {
      const message =
        typeof msg.payload === 'string' ? msg.payload : 'server error'
      this.handlers.onError?.(message)
    }
  }

  private sendCommand(action: 'subscribe' | 'unsubscribe', room: string): void {
    const socket = this.socket
    if (!socket || socket.readyState !== WebSocket.OPEN) return
    try {
      socket.send(JSON.stringify({ action, room }))
    } catch {
      // A failed send means the socket is going away; reconnect will resubscribe.
    }
  }

  private scheduleReconnect(): void {
    this.setState('reconnecting')
    const delay = this.backoff
    this.backoff = Math.min(this.backoff * 2, MAX_BACKOFF_MS)
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null
      if (!this.closedByUser) this.open()
    }, delay)
  }

  private teardownSocket(): void {
    const socket = this.socket
    if (!socket) return
    socket.onopen = null
    socket.onmessage = null
    socket.onerror = null
    socket.onclose = null
    try {
      socket.close()
    } catch {
      // ignore
    }
    this.socket = null
  }

  private setState(state: ConnectionState): void {
    this.handlers.onStateChange?.(state)
  }
}
