import type { ReactNode } from 'react'

export interface Column<T> {
  /** Stable key; also used as the sort field sent to the backend when sortable. */
  key: string
  header: ReactNode
  /** Cell renderer. */
  cell: (row: T) => ReactNode
  /** When true the header is a sort toggle. The backend sort param is `key`. */
  sortable?: boolean
  /** Optional className for the cell/header (alignment, width). */
  className?: string
}

export type SortDirection = 'asc' | 'desc'

export interface SortState {
  field: string
  direction: SortDirection
}
