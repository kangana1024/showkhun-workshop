import { type ReactNode } from 'react'
import { ChevronUp, ChevronDown, ChevronsUpDown } from 'lucide-react'
import { LoadingState, ErrorState, StateBlock } from '../ui/StateBlock'
import { Checkbox } from '../ui/Field'
import { cn } from '../../lib/cn'
import type { Column, SortState } from './types'

interface DataTableProps<T> {
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string
  isLoading?: boolean
  error?: string
  onRetry?: () => void
  emptyTitle?: string
  emptyDescription?: ReactNode
  /** Controlled sort. When provided, sortable headers toggle it. */
  sort?: SortState
  onSortChange?: (sort: SortState) => void
  /** Controlled selection for bulk ops. When provided, a checkbox column shows. */
  selectedKeys?: Set<string>
  onSelectionChange?: (keys: Set<string>) => void
  /** Optional per-row click handler (e.g. open detail). */
  onRowClick?: (row: T) => void
}

export function DataTable<T>({
  columns,
  rows,
  rowKey,
  isLoading,
  error,
  onRetry,
  emptyTitle = 'No results',
  emptyDescription,
  sort,
  onSortChange,
  selectedKeys,
  onSelectionChange,
  onRowClick,
}: DataTableProps<T>) {
  const selectable = Boolean(selectedKeys && onSelectionChange)

  function toggleSort(field: string) {
    if (!onSortChange) return
    if (sort?.field === field) {
      onSortChange({
        field,
        direction: sort.direction === 'asc' ? 'desc' : 'asc',
      })
    } else {
      onSortChange({ field, direction: 'asc' })
    }
  }

  function toggleRow(key: string) {
    if (!selectedKeys || !onSelectionChange) return
    const next = new Set(selectedKeys)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    onSelectionChange(next)
  }

  function toggleAll() {
    if (!selectedKeys || !onSelectionChange) return
    const allKeys = rows.map(rowKey)
    const allSelected = allKeys.every((k) => selectedKeys.has(k))
    onSelectionChange(allSelected ? new Set() : new Set(allKeys))
  }

  if (isLoading) return <LoadingState />
  if (error) return <ErrorState message={error} onRetry={onRetry} />
  if (rows.length === 0) {
    return (
      <StateBlock title={emptyTitle} description={emptyDescription ?? undefined} />
    )
  }

  const allSelected =
    selectable &&
    rows.length > 0 &&
    rows.every((r) => selectedKeys?.has(rowKey(r)))

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-sm">
        <thead className="border-b border-border text-xs uppercase tracking-wide text-muted">
          <tr>
            {selectable ? (
              <th className="w-10 px-4 py-3">
                <Checkbox
                  checked={allSelected}
                  onChange={toggleAll}
                  aria-label="Select all rows"
                />
              </th>
            ) : null}
            {columns.map((col) => {
              const isSorted = sort?.field === col.key
              return (
                <th
                  key={col.key}
                  className={cn('px-4 py-3 font-medium', col.className)}
                >
                  {col.sortable && onSortChange ? (
                    <button
                      type="button"
                      onClick={() => toggleSort(col.key)}
                      className="inline-flex items-center gap-1 transition-colors hover:text-foreground"
                    >
                      {col.header}
                      {isSorted ? (
                        sort?.direction === 'asc' ? (
                          <ChevronUp className="size-3.5" />
                        ) : (
                          <ChevronDown className="size-3.5" />
                        )
                      ) : (
                        <ChevronsUpDown className="size-3.5 opacity-50" />
                      )}
                    </button>
                  ) : (
                    col.header
                  )}
                </th>
              )
            })}
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {rows.map((row) => {
            const key = rowKey(row)
            const selected = selectedKeys?.has(key) ?? false
            return (
              <tr
                key={key}
                className={cn(
                  'transition-colors hover:bg-surface-raised',
                  selected && 'bg-surface-raised',
                  onRowClick && 'cursor-pointer',
                )}
                onClick={
                  onRowClick ? () => onRowClick(row) : undefined
                }
              >
                {selectable ? (
                  <td
                    className="px-4 py-3"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <Checkbox
                      checked={selected}
                      onChange={() => toggleRow(key)}
                      aria-label="Select row"
                    />
                  </td>
                ) : null}
                {columns.map((col) => (
                  <td key={col.key} className={cn('px-4 py-3', col.className)}>
                    {col.cell(row)}
                  </td>
                ))}
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
