import { useState } from 'react'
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
import { USER_ROLES, type User, type UserRole } from '../api/types'
import { humanize, formatDateTime } from '../lib/format'
import { useAuthStore } from '../stores/auth'
import { UserForm } from '../features/users/UserForm'
import { useUsersQuery, useDeleteUser } from '../features/users/queries'

const PAGE_SIZE = 20

const ROLE_TONE: Record<UserRole, 'brand' | 'info' | 'neutral'> = {
  admin: 'brand',
  operator: 'info',
  viewer: 'neutral',
}

// Admin-only route (guarded by ProtectedRoute minRole="admin" AND, server-side,
// by the backend's admin RBAC on /users). Manages console accounts and roles.
export function UsersPage() {
  const currentUserId = useAuthStore((s) => s.user?.id ?? null)

  const [roleFilter, setRoleFilter] = useState<UserRole | ''>('')
  const [activeFilter, setActiveFilter] = useState<'' | 'true' | 'false'>('')
  const [offset, setOffset] = useState(0)

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<User | undefined>(undefined)

  const query = useUsersQuery({
    role: roleFilter || undefined,
    is_active: activeFilter === '' ? undefined : activeFilter === 'true',
    limit: PAGE_SIZE,
    offset,
  })
  const del = useDeleteUser()

  function openCreate() {
    setEditing(undefined)
    setFormOpen(true)
  }

  function openEdit(user: User) {
    setEditing(user)
    setFormOpen(true)
  }

  async function onDelete(user: User) {
    const ok = await confirm({
      title: `Delete ${user.username}?`,
      message:
        'This permanently removes the account. They will lose access immediately.',
      confirmLabel: 'Delete',
      tone: 'danger',
    })
    if (ok) {
      await del.mutateAsync(user.id)
    }
  }

  const columns: Column<User>[] = [
    {
      key: 'username',
      header: 'User',
      cell: (u) => (
        <div className="min-w-0">
          <p className="truncate font-medium text-foreground">
            {u.display_name || u.username}
          </p>
          <p className="truncate text-xs text-muted">{u.email}</p>
        </div>
      ),
    },
    {
      key: 'role',
      header: 'Role',
      cell: (u) => <Badge tone={ROLE_TONE[u.role]}>{humanize(u.role)}</Badge>,
    },
    {
      key: 'is_active',
      header: 'Status',
      cell: (u) =>
        u.is_active ? (
          <Badge tone="success">Active</Badge>
        ) : (
          <Badge tone="warning">Disabled</Badge>
        ),
    },
    {
      key: 'last_login_at',
      header: 'Last login',
      cell: (u) =>
        u.last_login_at ? (
          <span className="text-sm text-muted">
            {formatDateTime(u.last_login_at)}
          </span>
        ) : (
          <span className="text-sm text-muted">Never</span>
        ),
    },
    {
      key: 'actions',
      header: '',
      className: 'text-right',
      cell: (u) => (
        <div className="flex justify-end gap-1">
          <Button
            variant="ghost"
            size="sm"
            aria-label={`Edit ${u.username}`}
            onClick={() => openEdit(u)}
          >
            <Pencil className="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            aria-label={`Delete ${u.username}`}
            disabled={u.id === currentUserId}
            title={
              u.id === currentUserId ? 'You cannot delete your own account' : undefined
            }
            onClick={() => void onDelete(u)}
          >
            <Trash2 className="size-4" />
          </Button>
        </div>
      ),
    },
  ]

  const data = query.data
  const errMsg = query.isError ? 'Failed to load users.' : undefined

  return (
    <>
      <PageHeader
        title="Users"
        description="Manage console accounts and roles."
        actions={
          <Button onClick={openCreate}>
            <Plus className="size-4" />
            New user
          </Button>
        }
      />

      <Card>
        <div className="mb-4 flex flex-wrap items-center gap-3">
          <Select
            aria-label="Filter by role"
            value={roleFilter}
            onChange={(e) => {
              setRoleFilter(e.target.value as UserRole | '')
              setOffset(0)
            }}
            className="w-auto"
          >
            <option value="">All roles</option>
            {USER_ROLES.map((r) => (
              <option key={r} value={r}>
                {humanize(r)}
              </option>
            ))}
          </Select>
          <Select
            aria-label="Filter by status"
            value={activeFilter}
            onChange={(e) => {
              setActiveFilter(e.target.value as '' | 'true' | 'false')
              setOffset(0)
            }}
            className="w-auto"
          >
            <option value="">All statuses</option>
            <option value="true">Active</option>
            <option value="false">Disabled</option>
          </Select>
        </div>

        <DataTable
          columns={columns}
          rows={data?.users ?? []}
          rowKey={(u) => u.id}
          isLoading={query.isLoading}
          error={errMsg}
          onRetry={() => void query.refetch()}
          emptyTitle="No users"
          emptyDescription="Create the first console account to get started."
        />

        {data && data.pagination.total > PAGE_SIZE ? (
          <div className="mt-4">
            <Pagination
              total={data.pagination.total}
              limit={PAGE_SIZE}
              offset={offset}
              onOffsetChange={setOffset}
            />
          </div>
        ) : null}
      </Card>

      <UserForm
        open={formOpen}
        onClose={() => setFormOpen(false)}
        user={editing}
      />
    </>
  )
}
