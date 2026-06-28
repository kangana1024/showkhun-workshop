import { useCallback, useEffect, useRef, useState } from '@lynx-js/react'

import { ApiError, api, type CommandPayload } from '../api/client.js'
import type { Device } from '../api/types.js'

export interface DeviceDetailState {
  loading: boolean
  error: string | null
  device: Device | null
  sending: boolean
  feedback: string | null
  reload: () => void
  sendCommand: (cmd: CommandPayload) => Promise<boolean>
  clearFeedback: () => void
}

/**
 * useDeviceDetail loads a single device and exposes a guarded command sender.
 * The sender returns whether the command was accepted so callers can drive UI.
 */
export function useDeviceDetail(deviceId: string): DeviceDetailState {
  const [device, setDevice] = useState<Device | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [sending, setSending] = useState(false)
  const [feedback, setFeedback] = useState<string | null>(null)

  const abortRef = useRef<AbortController | null>(null)

  const load = useCallback(async () => {
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller
    setLoading(true)
    setError(null)
    try {
      const d = await api.getDevice(deviceId, controller.signal)
      setDevice(d)
    } catch (err) {
      if (controller.signal.aborted) return
      const message = err instanceof ApiError ? err.message : 'failed to load device'
      setError(message)
    } finally {
      if (!controller.signal.aborted) setLoading(false)
    }
  }, [deviceId])

  useEffect(() => {
    void load()
    return () => abortRef.current?.abort()
  }, [load])

  const sendCommand = useCallback(
    async (cmd: CommandPayload): Promise<boolean> => {
      if (!device) return false
      setSending(true)
      setFeedback(null)
      try {
        // Commands target the human-readable device_id, not the Mongo _id.
        await api.sendCommand(device.device_id, cmd)
        setFeedback(`Command "${cmd.action}" sent.`)
        return true
      } catch (err) {
        const message = err instanceof ApiError ? err.message : 'failed to send command'
        setFeedback(message)
        return false
      } finally {
        setSending(false)
      }
    },
    [device],
  )

  const clearFeedback = useCallback(() => setFeedback(null), [])

  return {
    loading,
    error,
    device,
    sending,
    feedback,
    reload: load,
    sendCommand,
    clearFeedback,
  }
}
