import { useCallback, useEffect, useRef, useState } from '@lynx-js/react'

import { ApiError, api, type ReadingsParams } from '../api/client.js'
import type { ReadingMeta, ReadingRow } from '../api/types.js'

export interface TimePoint {
  t: number
  v: number
}

export interface ReadingsState {
  loading: boolean
  error: string | null
  points: TimePoint[]
  meta: ReadingMeta | null
  reload: () => void
}

/** Pulls numeric values out of reading rows, sorted ascending by time. */
function toPoints(rows: ReadingRow[]): TimePoint[] {
  const points: TimePoint[] = []
  for (const row of rows) {
    const value = typeof row.value === 'number' ? row.value : Number(row.value)
    const time = Date.parse(row.time)
    if (Number.isFinite(value) && !Number.isNaN(time)) {
      points.push({ t: time, v: value })
    }
  }
  points.sort((a, b) => a.t - b.t)
  return points
}

/**
 * useReadings fetches time-series readings for one device/field over a range,
 * optionally downsampled into a window. The backend clamps range/window/limit,
 * so the client only needs to pass intent.
 */
export function useReadings(
  deviceId: string,
  params: ReadingsParams,
): ReadingsState {
  const [points, setPoints] = useState<TimePoint[]>([])
  const [meta, setMeta] = useState<ReadingMeta | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const abortRef = useRef<AbortController | null>(null)

  // Serialise params so the effect re-runs only on real changes.
  const key = JSON.stringify({ deviceId, params })

  const load = useCallback(async () => {
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller
    setLoading(true)
    setError(null)
    try {
      const env = await api.getReadings(deviceId, params, controller.signal)
      setPoints(toPoints(env.data))
      setMeta(env.meta)
    } catch (err) {
      if (controller.signal.aborted) return
      const message = err instanceof ApiError ? err.message : 'failed to load readings'
      setError(message)
    } finally {
      if (!controller.signal.aborted) setLoading(false)
    }
    // params is captured via `key`; intentionally not in deps.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key])

  useEffect(() => {
    void load()
    return () => abortRef.current?.abort()
  }, [load])

  return { loading, error, points, meta, reload: load }
}
