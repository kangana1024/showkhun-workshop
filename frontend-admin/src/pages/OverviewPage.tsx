import { PageHeader } from '../components/layout/PageHeader'
import { OverviewStats } from '../features/monitoring/OverviewStats'

export function OverviewPage() {
  return (
    <>
      <PageHeader
        title="Overview"
        description="A snapshot of the device fleet and alerting configuration."
      />
      <OverviewStats />
    </>
  )
}
