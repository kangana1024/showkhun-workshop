import './tabbar.css'
import { TABS, type TabKey } from './tabs.js'

interface TabBarProps {
  active: TabKey
  onChange: (key: TabKey) => void
}

/** TabBar renders the bottom tab navigation. */
export function TabBar(props: TabBarProps) {
  return (
    <view className='TabBar'>
      {TABS.map((tab) => {
        const isActive = tab.key === props.active
        return (
          <view
            key={tab.key}
            className={isActive ? 'TabBar__item TabBar__item--active' : 'TabBar__item'}
            bindtap={() => props.onChange(tab.key)}
          >
            <text className='TabBar__icon'>{tab.icon}</text>
            <text className='TabBar__label'>{tab.label}</text>
          </view>
        )
      })}
    </view>
  )
}
