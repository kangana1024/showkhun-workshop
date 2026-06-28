import './screen.css'

interface ScreenHeaderProps {
  title: string
  subtitle?: string
  action?: { label: string; onTap: () => void }
}

/** ScreenHeader is the consistent title block at the top of every screen. */
export function ScreenHeader(props: ScreenHeaderProps) {
  return (
    <view className='ScreenHeader'>
      <view className='ScreenHeader__titles'>
        <text className='ScreenHeader__title'>{props.title}</text>
        {props.subtitle ? (
          <text className='ScreenHeader__subtitle'>{props.subtitle}</text>
        ) : null}
      </view>
      {props.action ? (
        <view className='ScreenHeader__action' bindtap={props.action.onTap}>
          <text className='ScreenHeader__actionLabel'>{props.action.label}</text>
        </view>
      ) : null}
    </view>
  )
}
