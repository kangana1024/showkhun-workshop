import type { ComponentType } from 'react'
import {
  LayoutDashboard,
  HardDrive,
  BellRing,
  Activity,
  Users,
} from 'lucide-react'
import type { Role } from '../stores/auth'

export interface NavItem {
  to: string
  label: string
  icon: ComponentType<{ className?: string }>
  /** Minimum role required to see the item; absent means any authenticated user. */
  minRole?: Role
  /** Match the route as a prefix (for nested detail routes). */
  end?: boolean
}

export const NAV_ITEMS: NavItem[] = [
  { to: '/', label: 'Overview', icon: LayoutDashboard, end: true },
  { to: '/devices', label: 'Devices', icon: HardDrive },
  { to: '/alert-rules', label: 'Alert Rules', icon: BellRing },
  { to: '/monitoring', label: 'Monitoring', icon: Activity },
  { to: '/users', label: 'Users', icon: Users, minRole: 'admin' },
]
