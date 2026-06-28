import type { ReadingRow } from '../../api/types'

export interface ChartPoint {
  /** Epoch milliseconds, used as the numeric X axis domain. */
  t: number
  /** Pre-formatted time label for the axis/tooltip. */
  label: string
  /** One numeric entry per field present at this timestamp. */
  [field: string]: number | string
}

/**
 * Pivots the backend's flat ReadingRow projection ({time, field, value}) into
 * one row per timestamp with a column per field — the shape recharts wants.
 * Non-numeric values are dropped (charts only plot numbers).
 */
export function pivotReadings(rows: ReadingRow[]): {
  points: ChartPoint[]
  fields: string[]
} {
  const byTime = new Map<string, ChartPoint>()
  const fields = new Set<string>()

  for (const row of rows) {
    if (typeof row.value !== 'number' || Number.isNaN(row.value)) continue
    fields.add(row.field)
    let point = byTime.get(row.time)
    if (!point) {
      const d = new Date(row.time)
      point = {
        t: d.getTime(),
        label: d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
      }
      byTime.set(row.time, point)
    }
    point[row.field] = row.value
  }

  const points = Array.from(byTime.values()).sort((a, b) => a.t - b.t)
  return { points, fields: Array.from(fields).sort() }
}

/** Stable colour per field index, drawn from the design-token palette. */
export const SERIES_COLORS = [
  'var(--color-brand)',
  'var(--color-info)',
  'var(--color-warning)',
  'var(--color-success)',
  'var(--color-critical)',
]
