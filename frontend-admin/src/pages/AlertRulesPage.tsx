import { useMemo, useState } from 'react'
import { Plus, Pencil, Trash2 } from 'lucide-react'
import { PageHeader } from '../components/layout/PageHeader'
import { Card } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Select } from '../components/ui/Field'
import { DataTable } from '../components/data-table/DataTable'
import { Pagination } from '../components/data-table/Pagination'
import type { Column } from '../components/data-table/types'
import { confirm } from '../stores/confirm'
import { ApiError } from '../api/client'
import {
  ALERT_RULE_TYPES,
  type AlertRule,
  type AlertRuleType,
} from '../api/types'
import { severityTone, humanize } from '../lib/format'
import { useAuthStore, roleAtLeast } from '../stores/auth'
import { toast } from '../stores/toast'
import {
  useAlertRulesQuery,
  useDeleteAlertRule,
  useUpdateAlertRule,
} from '../features/alertRules/queries'
import { AlertRuleForm } from '../features/alertRules/AlertRuleForm'

const PAGE_SIZE = 20

export function AlertRulesPage() {
  const role = useAuthStore((s) => s.user?.role ?? null)
  const canMutate = roleAtLeast(role, 'operator')

  const [typeFilter, setTypeFilter] = useState<AlertRuleType | ''>('')
  const [enabledFilter, setEnabledFilter] = useState<'' | 'true' | 'false'>('')
  const [offset, setOffset] = useState(0)
  const [selected, setSelected] = useState<Set<string>>(new Set())

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<AlertRule | undefined>(undefined)

  const deleteRule = useDeleteAlertRule()
  const updateRule = useUpdateAlertRule()

  const params = useMemo(
    () => ({
      type: typeFilter || undefined,
      enabled:
        enabledFilter === '' ? undefined : enabledFilter === 'true',
      limit: PAGE_SIZE,
      offset,
    }),
    [typeFilter, enabledFilter, offset],
  )

  const { data, isLoading, error, refetch } = useAlertRulesQuery(params)
  const rows = data?.rules ?? []

  function openCreate() {
    setEditing(undefined)
    setFormOpen(true)
  }

  function openEdit(rule: AlertRule) {
    setEditing(rule)
    setFormOpen(true)
  }

  async function onToggleEnabled(rule: AlertRule) {
    try {
      await updateRule.mutateAsync({
        id: rule.id,
        body: { enabled: !rule.enabled },
      })
    } catch {
      /* toast already shown */
    }
  }

  async function onDelete(rule: AlertRule) {
    const ok = await confirm({
      title: 'Delete alert rule',
      message: `Delete “${rule.name}”? This cannot be undone.`,
      confirmLabel: 'Delete',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await deleteRule.mutateAsync(rule.id)
      toast.success(`Rule “${rule.name}” deleted`)
      setSelected((prev) => {
        const next = new Set(prev)
        next.delete(rule.id)
        return next
      })
    } catch {
      /* toast already shown */
    }
  }

  async function onBulkDelete() {
    const ids = Array.from(selected)
    const ok = await confirm({
      title: 'Delete alert rules',
      message: `Delete ${ids.length} selected rule(s)? This cannot be undone.`,
      confirmLabel: `Delete ${ids.length}`,
      tone: 'danger',
    })
    if (!ok) return
    const results = await Promise.allSettled(
      ids.map((id) => deleteRule.mutateAsync(id)),
    )
    const okCount = results.filter((r) => r.status === 'fulfilled').length
    const failed = results.length - okCount
    if (okCount > 0) toast.success(`Deleted ${okCount} rule(s)`)
    if (failed > 0) toast.error(`Failed to delete ${failed} rule(s)`)
    setSelected(new Set())
  }

  const columns: Column<AlertRule>[] = [
    { key: 'name', header: 'Name', cell: (r) => r.name },
    {
      key: 'type',
      header: 'Type',
      cell: (r) => <span className="text-muted">{humanize(r.type)}</span>,
    },
    {
      key: 'severity',
      header: 'Severity',
      cell: (r) => <Badge tone={severityTone(r.severity)}>{r.severity}</Badge>,
    },
    {
      key: 'scope',
      header: 'Scope',
      className: 'font-mono text-xs',
      cell: (r) => (
        <span className="text-muted">{r.device_id || 'all devices'}</span>
      ),
    },
    {
      key: 'enabled',
      header: 'Status',
      cell: (r) =>
        canMutate ? (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation()
              void onToggleEnabled(r)
            }}
          >
            <Badge tone={r.enabled ? 'success' : 'neutral'}>
              {r.enabled ? 'enabled' : 'disabled'}
            </Badge>
          </button>
        ) : (
          <Badge tone={r.enabled ? 'success' : 'neutral'}>
            {r.enabled ? 'enabled' : 'disabled'}
          </Badge>
        ),
    },
  ]

  if (canMutate) {
    columns.push({
      key: 'actions',
      header: '',
      className: 'text-right',
      cell: (r) => (
        <div
          className="flex justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          <Button
            variant="ghost"
            size="sm"
            aria-label="Edit"
            onClick={() => openEdit(r)}
          >
            <Pencil className="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            aria-label="Delete"
            onClick={() => void onDelete(r)}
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
        title="Alert Rules"
        description="Monitoring rules evaluated against incoming sensor data."
        actions={
          canMutate ? (
            <Button onClick={openCreate}>
              <Plus className="size-4" />
              New rule
            </Button>
          ) : undefined
        }
      />

      <div className="mb-4 flex flex-wrap items-center gap-3">
        <Select
          value={typeFilter}
          onChange={(e) => {
            setTypeFilter(e.target.value as AlertRuleType | '')
            setOffset(0)
          }}
          className="w-auto"
          aria-label="Filter by type"
        >
          <option value="">All types</option>
          {ALERT_RULE_TYPES.map((t) => (
            <option key={t} value={t}>
              {humanize(t)}
            </option>
          ))}
        </Select>
        <Select
          value={enabledFilter}
          onChange={(e) => {
            setEnabledFilter(e.target.value as '' | 'true' | 'false')
            setOffset(0)
          }}
          className="w-auto"
          aria-label="Filter by status"
        >
          <option value="">All statuses</option>
          <option value="true">Enabled</option>
          <option value="false">Disabled</option>
        </Select>
      </div>

      {canMutate && selected.size > 0 ? (
        <div className="mb-3 flex items-center justify-between rounded-md border border-border bg-surface-raised px-4 py-2">
          <span className="text-sm text-muted">{selected.size} selected</span>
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
          rowKey={(r) => r.id}
          isLoading={isLoading}
          error={
            error
              ? error instanceof ApiError
                ? error.message
                : 'Failed to load alert rules'
              : undefined
          }
          onRetry={() => void refetch()}
          emptyTitle="No alert rules found"
          emptyDescription="Adjust the filters, or create a rule to get started."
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

      <AlertRuleForm
        open={formOpen}
        onClose={() => setFormOpen(false)}
        rule={editing}
      />
    </>
  )
}
