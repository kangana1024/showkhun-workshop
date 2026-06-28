import { Badge } from '../../components/ui/Badge'
import type { ConnectionState } from '../../api/realtime'

const LABELS: Record<ConnectionState, { text: string; tone: 'success' | 'warning' | 'neutral' }> = {
  open: { text: 'Live', tone: 'success' },
  connecting: { text: 'Connecting…', tone: 'warning' },
  reconnecting: { text: 'Reconnecting…', tone: 'warning' },
  closed: { text: 'Offline', tone: 'neutral' },
}

export function ConnectionBadge({ state }: { state: ConnectionState }) {
  const { text, tone } = LABELS[state]
  return (
    <Badge tone={tone}>
      <span
        className="mr-1.5 inline-block size-1.5 rounded-full bg-current"
        aria-hidden
      />
      {text}
    </Badge>
  )
}
