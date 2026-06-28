import { PageHeader } from '../components/layout/PageHeader'
import { Card } from '../components/ui/Card'
import { StateBlock } from '../components/ui/StateBlock'

// Admin-only route (guarded by ProtectedRoute minRole="admin"). User management
// lands in step-18 alongside backend auth + RBAC.
export function UsersPage() {
  return (
    <>
      <PageHeader
        title="Users"
        description="Manage console accounts and roles."
      />
      <Card>
        <StateBlock
          title="Coming in step-18"
          description="User management arrives with backend authentication, JWT and role-based access control."
        />
      </Card>
    </>
  )
}
