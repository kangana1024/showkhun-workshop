import { useTheme } from '../theme/theme-context.js'
import { buildLineChartSvg } from './chart.js'
import type { TimePoint } from './useReadings.js'

import './charts.css'

// Nominal drawing surface; the SVG viewBox makes it scale responsively to the
// container width via CSS, so it adapts to any device width.
const VIEW_WIDTH = 320
const VIEW_HEIGHT = 160

interface LineChartProps {
  points: TimePoint[]
}

/** LineChart renders a responsive line chart from numeric time points. */
export function LineChart(props: LineChartProps) {
  const { theme } = useTheme()
  const colors =
    theme === 'dark'
      ? { line: '#5b8dff', fill: 'rgba(91,141,255,0.18)', axis: '#2a3548' }
      : { line: '#2f6df6', fill: 'rgba(47,109,246,0.12)', axis: '#dfe3ec' }

  const svg = buildLineChartSvg(
    props.points,
    { width: VIEW_WIDTH, height: VIEW_HEIGHT },
    colors,
  )

  return <svg className='LineChart' content={svg} />
}
