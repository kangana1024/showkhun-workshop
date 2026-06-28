export interface RangeOption {
  range: string
  window?: string
  aggregate?: 'mean' | 'max' | 'min'
  label: string
}

// Each preset maps to the backend's readings query params: a lookback `range`
// and, for the wider windows, server-side downsampling (window + aggregate) so
// the chart stays light. Bounds are clamped server-side regardless.
export const RANGE_OPTIONS: RangeOption[] = [
  { range: '1h', label: '1h' },
  { range: '6h', window: '5m', aggregate: 'mean', label: '6h' },
  { range: '24h', window: '15m', aggregate: 'mean', label: '24h' },
  { range: '168h', window: '1h', aggregate: 'mean', label: '7d' },
]
