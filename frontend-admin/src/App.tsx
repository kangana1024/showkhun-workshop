import { RouterProvider } from 'react-router'
import { QueryProvider } from './providers/QueryProvider'
import { router } from './routes/router'
import { bootstrapSession } from './auth/session'
import { Toaster } from './components/ui/Toaster'
import { ConfirmDialogHost } from './components/ui/ConfirmDialog'

// Mark session initialization complete before the first render. Tokens live in
// memory only (no persisted refresh token), so a fresh load has nothing to
// restore; running this once at module load means the router's protected-route
// decisions always see a settled auth state without a flash of the login screen.
bootstrapSession()

export function App() {
  return (
    <QueryProvider>
      <RouterProvider router={router} />
      <Toaster />
      <ConfirmDialogHost />
    </QueryProvider>
  )
}
