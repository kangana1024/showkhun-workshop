import { useMemo, useState } from 'react'
import { Plus, Pencil, Trash2, Power } from 'lucide-react'
import { PageHeader } from '../components/layout/PageHeader'
import { Card } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Select } from '../components/ui/Field'
import { SearchInput } from '../components/ui/SearchInput'
import { DataTable } from '../components/data-table/DataTable'
import { Pagination } from '../components/data-table/Pagination'
import type { Column, SortState } from '../components/data-table/types'
import { confirm } from '../stores/confirm'
import { ApiError } from '../api/client'
import {
  DEVICE_STATUSES,
  DEVICE_TYPES,
  type Device,
  type DeviceStatus,
  type DeviceType,
} from '../api/types'
import { deviceStatusTone, humanize, formatDateTime } from '../lib/format'
import { useDebounced } from '../lib/useDebounced'
import { useAuthStore, roleAtLeast } from '../stores/auth'
import { toast } from '../stores/toast'
import {
  useDevicesQuery,
  useDeleteDevice,
  useUpdateDeviceStatus,
} from '../features/devices/queries'
import { DeviceForm } from '../features/devices/DeviceForm'

const PAGE_SIZE = 20

export function DevicesPage() {
  const role = useAuthStore((s) => s.user?.role ?? null)
  const canMutate = roleAtLeast(role, 'operator')

  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search, 300)
  const [statusFilter, setStatusFilter] = useState<DeviceStatus | ''>('')
  const [typeFilter, setTypeFilter] = useState<DeviceType | ''>('')
  const [sort, setSort] = useState<SortState>({
    field: 'created_at',
    direction: 'desc',
  })
  const [offset, setOffset] = useState(0)
  const [selected, setSelected] = useState<Set<string>>(new Set())

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Device | undefined>(undefined)

  const deleteDevice = useDeleteDevice()
  const updateStatus = useUpdateDeviceStatus()

  const params = useMemo(
    () => ({
      search: debouncedSearch || undefined,
      status: statusFilter || undefined,
      type: typeFilter || undefined,
      sort: `${sort.direction === 'desc' ? '-' : ''}${sort.field}`,
      limit: PAGE_SIZE,
      offset,
    }),
    [debouncedSearch, statusFilter, typeFilter, sort, offset],
  )

  const { data, isLoading, error, refetch } = useDevicesQuery(params)
  const rows = data?.devices ?? []

  function openCreate() {
    setEditing(undefined)
    setFormOpen(true)
  }

  function openEdit(device: Device) {
    setEditing(device)
    setFormOpen(true)
  }

  async function onDelete(device: Device) {
    const ok = await confirm({
      title: 'Delete device',
      message: `Delete “${device.name}” (${device.device_id})? This cannot be undone.`,
      confirmLabel: 'Delete',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await deleteDevice.mutateAsync(device.id)
      toast.success(`Device “${device.name}” deleted`)
      setSelected((prev) => {
        const next = new Set(prev)
        next.delete(device.id)
        return next
      })
    } catch {
      /* toast already shown */
    }
  }

  async function onToggleEnabledStatus(device: Device) {
    const next: DeviceStatus =
      device.status === 'maintenance' ? 'offline' : 'maintenance'
    try {
      await updateStatus.mutateAsync({ id: device.id, status: next })
      toast.success(`Status set to ${next}`)
    } catch {
      /* toast already shown */
    }
  }

  async function onBulkDelete() {
    const ids = Array.from(selected)
    const ok = await confirm({
      title: 'Delete devices',
      message: `Delete ${ids.length} selected device(s)? This cannot be undone.`,
      confirmLabel: `Delete ${ids.length}`,
      tone: 'danger',
    })
    if (!ok) return
    const results = await Promise.allSettled(
      ids.map((id) => deleteDevice.mutateAsync(id)),
    )
    const ok2 = results.filter((r) => r.status === 'fulfilled').length
    const failed = results.length - ok2
    if (ok2 > 0) toast.success(`Deleted ${ok2} device(s)`)
    if (failed > 0) toast.error(`Failed to delete ${failed} device(s)`)
    setSelected(new Set())
  }

  const columns: Column<Device>[] = [
    {
      key: 'device_id',
      header: 'Device ID',
      sortable: true,
      className: 'font-mono text-xs',
      cell: (d) => d.device_id,
    },
    { key: 'name', header: 'Name', sortable: true, cell: (d) => d.name },
    {
      key: 'type',
      header: 'Type',
      sortable: true,
      cell: (d) => <span className="text-muted">{humanize(d.type)}</span>,
    },
    {
      key: 'status',
      header: 'Status',
      sortable: true,
      cell: (d) => <Badge tone={deviceStatusTone(d.status)}>{d.status}</Badge>,
    },
    {
      key: 'enabled',
      header: 'Enabled',
      cell: (d) => (
        <span className="text-muted">{d.enabled ? 'Yes' : 'No'}</span>
      ),
    },
    {
      key: 'last_seen_at',
      header: 'Last seen',
      sortable: false,
      cell: (d) => (
        <span className="text-muted">{formatDateTime(d.last_seen_at)}</span>
      ),
    },
  ]

  if (canMutate) {
    columns.push({
      key: 'actions',
      header: '',
      className: 'text-right',
      cell: (d) => (
        <div
          className="flex justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          <Button
            variant="ghost"
            size="sm"
            aria-label="Toggle maintenance"
            title="Toggle maintenance"
            onClick={() => void onToggleEnabledStatus(d)}
          >
            <Power className="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            aria-label="Edit"
            onClick={() => openEdit(d)}
          >
            <Pencil className="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            aria-label="Delete"
            onClick={() => void onDelete(d)}
          >
            <Trash2 className="size-4 text-critical" />
          </Button>
        </div>
      ),
    })
  }

  return (
    <>
      <PageHeader
        title="Devices"
        description="Registered devices from the platform registry."
        actions={
          canMutate ? (
            <Button onClick={openCreate}>
              <Plus className="size-4" />
              New device
            </Button>
          ) : undefined
        }
      />

      <div className="mb-4 flex flex-wrap items-center gap-3">
        <div className="min-w-56 flex-1">
          <SearchInput
            value={search}
            onChange={(v) => {
              setSearch(v)
              setOffset(0)
            }}
            placeholder="Search name or device ID"
          />
        </div>
        <Select
          value={statusFilter}
          onChange={(e) => {
            setStatusFilter(e.target.value as DeviceStatus | '')
            setOffset(0)
          }}
          className="w-auto"
          aria-label="Filter by status"
        >
          <option value="">All statuses</option>
          {DEVICE_STATUSES.map((s) => (
            <option key={s} value={s}>
              {humanize(s)}
            </option>
          ))}
        </Select>
        <Select
          value={typeFilter}
          onChange={(e) => {
            setTypeFilter(e.target.value as DeviceType | '')
            setOffset(0)
          }}
          className="w-auto"
          aria-label="Filter by type"
        >
          <option value="">All types</option>
          {DEVICE_TYPES.map((t) => (
            <option key={t} value={t}>
              {humanize(t)}
            </option>
          ))}
        </Select>
      </div>

      {canMutate && selected.size > 0 ? (
        <div className="mb-3 flex items-center justify-between rounded-md border border-border bg-surface-raised px-4 py-2">
          <span className="text-sm text-muted">
            {selected.size} selected
          </span>
          <Button variant="danger" size="sm" onClick={() => void onBulkDelete()}>
            <Trash2 className="size-4" />
            Delete selected
          </Button>
        </div>
      ) : null}

      <Card className="p-0">
        <DataTable
          columns={columns}
          rows={rows}
          rowKey={(d) => d.id}
          isLoading={isLoading}
          error={
            error
              ? error instanceof ApiError
                ? error.message
                : 'Failed to load devices'
              : undefined
          }
          onRetry={() => void refetch()}
          emptyTitle="No devices found"
          emptyDescription="Adjust the filters, or register a device to get started."
          sort={sort}
          onSortChange={(s) => {
            setSort(s)
            setOffset(0)
          }}
          selectedKeys={canMutate ? selected : undefined}
          onSelectionChange={canMutate ? setSelected : undefined}
        />
        {data ? (
          <div className="border-t border-border px-3">
            <Pagination
              total={data.pagination.total}
              limit={PAGE_SIZE}
              offset={offset}
              onOffsetChange={setOffset}
            />
          </div>
        ) : null}
      </Card>

      <DeviceForm
        open={formOpen}
        onClose={() => setFormOpen(false)}
        device={editing}
      />
    </>
  )
}
