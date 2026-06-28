import { useState } from '@lynx-js/react'

import { FilterChips, type ChipOption } from '../ui/FilterChips.js'
import { ScreenHeader } from '../ui/ScreenHeader.js'
import { StateBlock } from '../ui/StateBlock.js'
import { AlertDetail } from './AlertDetail.js'
import { AlertRow } from './AlertRow.js'
import { NotificationPreferences } from './NotificationPreferences.js'
import { useAlertRules, type SeverityFilter } from './useAlertRules.js'
import { useReadState } from './useReadState.js'
import type { AlertRule } from '../api/types.js'

import './alerts.css'

type AlertsTab = 'rules' | 'preferences'

const SEVERITY_OPTIONS: ChipOption<SeverityFilter>[] = [
  { value: 'all', label: 'All' },
  { value: 'critical', label: 'Critical' },
  { value: 'warning', label: 'Warning' },
  { value: 'info', label: 'Info' },
]

/** AlertsScreen lists alert rules, drills into detail, and exposes prefs. */
export function AlertsScreen() {
  const state = useAlertRules()
  const readState = useReadState()
  const [selected, setSelected] = useState<AlertRule | null>(null)
  const [tab, setTab] = useState<AlertsTab>('rules')

  if (selected) {
    return (
      <AlertDetail
        rule={selected}
        read={readState.isRead(selected.id)}
        onBack={() => setSelected(null)}
        onMarkRead={() => readState.markRead(selected.id)}
        onToggleRead={() => readState.toggleRead(selected.id)}
      />
    )
  }

  return (
    <view className='Screen'>
      <ScreenHeader
        title='Alerts'
        subtitle='Monitoring rules and notifications'
        action={
          tab === 'rules'
            ? {
                label: 'Mark all read',
                onTap: () => readState.markAllRead(state.rules.map((r) => r.id)),
              }
            : undefined
        }
      />

      <view className='Screen__body'>
        <view className='Alerts__segment'>
          <view
            className={tab === 'rules' ? 'Alerts__segItem Alerts__segItem--active' : 'Alerts__segItem'}
            bindtap={() => setTab('rules')}
          >
            <text className={tab === 'rules' ? 'Alerts__segLabel Alerts__segLabel--active' : 'Alerts__segLabel'}>
              Rules
            </text>
          </view>
          <view
            className={tab === 'preferences' ? 'Alerts__segItem Alerts__segItem--active' : 'Alerts__segItem'}
            bindtap={() => setTab('preferences')}
          >
            <text className={tab === 'preferences' ? 'Alerts__segLabel Alerts__segLabel--active' : 'Alerts__segLabel'}>
              Preferences
            </text>
          </view>
        </view>
      </view>

      {tab === 'preferences' ? (
        <scroll-view className='Alerts__scroll' scroll-orientation='vertical'>
          <NotificationPreferences />
        </scroll-view>
      ) : (
        <RulesList state={state} readState={readState} onSelect={setSelected} />
      )}
    </view>
  )
}

function RulesList(props: {
  state: ReturnType<typeof useAlertRules>
  readState: ReturnType<typeof useReadState>
  onSelect: (rule: AlertRule) => void
}) {
  const { state, readState } = props
  return (
    <>
      <view className='Screen__body'>
        <FilterChips
          options={SEVERITY_OPTIONS}
          active={state.severity}
          onSelect={state.setSeverity}
        />
      </view>

      {state.loading ? (
        <StateBlock title='Loading alert rules…' />
      ) : state.error ? (
        <StateBlock
          title='Could not load alerts'
          text={state.error}
          action={{ label: 'Try again', onTap: state.refresh }}
        />
      ) : state.rules.length === 0 ? (
        <StateBlock
          title='No alert rules'
          text='Alert rules configured on the backend will appear here.'
          action={{ label: 'Refresh', onTap: state.refresh }}
        />
      ) : (
        <scroll-view className='Alerts__scroll' scroll-orientation='vertical'>
          <view className='Screen__body'>
            {state.rules.map((rule) => (
              <AlertRow
                key={rule.id}
                rule={rule}
                read={readState.isRead(rule.id)}
                onTap={() => props.onSelect(rule)}
              />
            ))}
          </view>
        </scroll-view>
      )}
    </>
  )
}
