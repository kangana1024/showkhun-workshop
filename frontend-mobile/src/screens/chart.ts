import type { TimePoint } from './useReadings.js'

export interface ChartColors {
  line: string
  fill: string
  axis: string
}

export interface ChartDimensions {
  width: number
  height: number
}

/** Rounds to 2 decimals so the emitted SVG stays compact. */
function r(n: number): number {
  return Math.round(n * 100) / 100
}

/**
 * Validates a CSS color token. Only a conservative set of shapes is allowed so
 * a color value can never break out of the SVG attribute it is placed in. The
 * colors here come from the app's own theme, never from server data, but this
 * keeps the SVG builder safe by construction.
 */
function safeColor(color: string): string {
  return /^(#[0-9a-fA-F]{3,8}|rgba?\([\d.,\s]+\)|[a-zA-Z]+)$/.test(color)
    ? color
    : '#888888'
}

/**
 * buildLineChartSvg renders numeric points as a line chart SVG string. Only
 * numbers are interpolated into the path/coordinate data, so server-supplied
 * values cannot inject markup. An empty/short series yields a baseline only.
 */
export function buildLineChartSvg(
  points: TimePoint[],
  dim: ChartDimensions,
  colors: ChartColors,
): string {
  const w = Math.max(1, Math.floor(dim.width))
  const h = Math.max(1, Math.floor(dim.height))
  const padX = 6
  const padY = 8
  const innerW = Math.max(1, w - padX * 2)
  const innerH = Math.max(1, h - padY * 2)

  const line = safeColor(colors.line)
  const fill = safeColor(colors.fill)
  const axis = safeColor(colors.axis)

  const baseline = `<line x1="${padX}" y1="${r(h - padY)}" x2="${r(w - padX)}" y2="${r(
    h - padY,
  )}" stroke="${axis}" stroke-width="1" />`

  if (points.length < 2) {
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}">${baseline}</svg>`
  }

  const tMin = points[0].t
  const tMax = points[points.length - 1].t
  const tSpan = tMax - tMin || 1

  let vMin = points[0].v
  let vMax = points[0].v
  for (const p of points) {
    if (p.v < vMin) vMin = p.v
    if (p.v > vMax) vMax = p.v
  }
  const vSpan = vMax - vMin || 1

  const x = (t: number) => padX + ((t - tMin) / tSpan) * innerW
  const y = (v: number) => padY + (1 - (v - vMin) / vSpan) * innerH

  let d = ''
  for (let i = 0; i < points.length; i++) {
    const px = r(x(points[i].t))
    const py = r(y(points[i].v))
    d += `${i === 0 ? 'M' : 'L'}${px} ${py} `
  }

  const areaD =
    `M${r(x(points[0].t))} ${r(h - padY)} ` +
    d.replace(/^M/, 'L').trim() +
    ` L${r(x(points[points.length - 1].t))} ${r(h - padY)} Z`

  const area = `<path d="${areaD}" fill="${fill}" stroke="none" />`
  const path = `<path d="${d.trim()}" fill="none" stroke="${line}" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />`

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}">${area}${path}${baseline}</svg>`
}

/** Summary statistics for a series, used to label the chart. */
export interface SeriesStats {
  min: number
  max: number
  last: number
  count: number
}

export function seriesStats(points: TimePoint[]): SeriesStats | null {
  if (points.length === 0) return null
  let min = points[0].v
  let max = points[0].v
  for (const p of points) {
    if (p.v < min) min = p.v
    if (p.v > max) max = p.v
  }
  return { min, max, last: points[points.length - 1].v, count: points.length }
}
