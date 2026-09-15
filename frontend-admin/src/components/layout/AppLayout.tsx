import { NavLink, Outlet, useNavigate } from 'react-router'
import { LogOut, Cpu } from 'lucide-react'
import { NAV_ITEMS } from '../../routes/nav'
import { useAuthStore, roleAtLeast } from '../../stores/auth'
import { signOut } from '../../auth/session'
import { Badge } from '../ui/Badge'
import { cn } from '../../lib/cn'

export function AppLayout() {
  const user = useAuthStore((s) => s.user)
  const role = user?.role ?? null
  const navigate = useNavigate()

  const visibleItems = NAV_ITEMS.filter(
    (item) => !item.minRole || roleAtLeast(role, item.minRole),
  )

  function onSignOut() {
    signOut()
    navigate('/login', { replace: true })
  }

  return (
    <div className="flex h-full">
      <aside className="flex w-60 shrink-0 flex-col border-r border-border bg-surface">
        <div className="flex items-center gap-2 px-5 py-4">
          <span className="grid size-8 place-items-center rounded-md bg-brand/15 text-brand">
            <Cpu className="size-5" />
          </span>
          <div>
            <p className="text-sm font-semibold text-foreground">ShowKhun</p>
            <p className="text-xs text-muted">Admin console</p>
          </div>
        </div>

        <nav className="flex-1 space-y-1 px-3 py-2">
          {visibleItems.map((item) => {
            const Icon = item.icon
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  cn(
                    'flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors',
                    isActive
                      ? 'bg-surface-raised text-foreground'
                      : 'text-muted hover:bg-surface-raised hover:text-foreground',
                  )
                }
              >
                <Icon className="size-4" />
                {item.label}
              </NavLink>
            )
          })}
        </nav>

        <div className="border-t border-border px-4 py-3">
          <div className="flex items-center justify-between gap-2">
            <div className="min-w-0">
              <p className="truncate text-sm text-foreground">
                {user?.display_name ?? user?.username}
              </p>
              <p className="truncate text-xs text-muted">{user?.email}</p>
            </div>
            {role ? <Badge tone="brand">{role}</Badge> : null}
          </div>
          <button
            type="button"
            onClick={onSignOut}
            className="mt-3 flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-sm text-muted transition-colors hover:bg-surface-raised hover:text-foreground"
          >
            <LogOut className="size-4" />
            Sign out
          </button>
        </div>
      </aside>

      <main className="min-w-0 flex-1 overflow-y-auto">
        <div className="mx-auto max-w-6xl px-6 py-6">
          <Outlet />
        </div>
      </main>
    </div>
  )
}
