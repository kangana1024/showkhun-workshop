import { createBrowserRouter, Navigate } from 'react-router'
import { AppLayout } from '../components/layout/AppLayout'
import { ProtectedRoute } from './ProtectedRoute'
import { LoginPage } from '../pages/LoginPage'
import { OverviewPage } from '../pages/OverviewPage'
import { DevicesPage } from '../pages/DevicesPage'
import { AlertRulesPage } from '../pages/AlertRulesPage'
import { MonitoringPage } from '../pages/MonitoringPage'
import { UsersPage } from '../pages/UsersPage'
import { ForbiddenPage, NotFoundPage } from '../pages/ErrorPages'

export const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/forbidden', element: <ForbiddenPage /> },
  {
    path: '/',
    element: (
      <ProtectedRoute>
        <AppLayout />
      </ProtectedRoute>
    ),
    children: [
      { index: true, element: <OverviewPage /> },
      { path: 'devices', element: <DevicesPage /> },
      { path: 'alert-rules', element: <AlertRulesPage /> },
      { path: 'monitoring', element: <MonitoringPage /> },
      {
        path: 'users',
        element: (
          <ProtectedRoute minRole="admin">
            <UsersPage />
          </ProtectedRoute>
        ),
      },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
])
