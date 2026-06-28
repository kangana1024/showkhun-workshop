import { RouterProvider } from 'react-router'
import { QueryProvider } from './providers/QueryProvider'
import { router } from './routes/router'
import { bootstrapSession } from './auth/session'

// Restore any persisted session before the first render. bootstrapSession is
// synchronous and idempotent, so running it once at module load means the
// router's protected-route decisions always see the real auth state — no effect,
// no flash of the login screen.
bootstrapSession()

export function App() {
  return (
    <QueryProvider>
      <RouterProvider router={router} />
    </QueryProvider>
  )
}
