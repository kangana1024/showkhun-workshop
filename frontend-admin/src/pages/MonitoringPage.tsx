import { PageHeader } from '../components/layout/PageHeader'
import { Card } from '../components/ui/Card'
import { StateBlock } from '../components/ui/StateBlock'

export function MonitoringPage() {
  return (
    <>
      <PageHeader
        title="Monitoring"
        description="Live device status and sensor charts."
      />
      <Card>
        <StateBlock
          title="Coming in step-17"
          description="Real-time status grid, readings charts and live updates over the WebSocket hub."
        />
      </Card>
    </>
  )
}
