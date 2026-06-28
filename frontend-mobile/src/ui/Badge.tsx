import './ui.css'

export type BadgeTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info'

interface BadgeProps {
  label: string
  tone?: BadgeTone
}

/** Badge is a small pill used for statuses and severities. */
export function Badge(props: BadgeProps) {
  const tone = props.tone ?? 'neutral'
  return (
    <view className={`Badge Badge--${tone}`}>
      <text className='Badge__label'>{props.label}</text>
    </view>
  )
}
