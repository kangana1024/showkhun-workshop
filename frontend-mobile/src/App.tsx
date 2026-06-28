import { useState } from '@lynx-js/react'

import './App.css'
import './screens/settings.css'
import { TabBar } from './navigation/TabBar.js'
import type { TabKey } from './navigation/tabs.js'
import { AlertsScreen } from './screens/AlertsScreen.js'
import { DashboardScreen } from './screens/DashboardScreen.js'
import { DevicesScreen } from './screens/DevicesScreen.js'
import { SettingsScreen } from './screens/SettingsScreen.js'
import {
  NotificationPrefsContext,
  useNotificationPrefsState,
} from './screens/notificationPrefs.js'
import { ThemeProvider } from './theme/ThemeProvider.js'

function ActiveScreen(props: { tab: TabKey }) {
  switch (props.tab) {
    case 'dashboard':
      return <DashboardScreen />
    case 'devices':
      return <DevicesScreen />
    case 'alerts':
      return <AlertsScreen />
    case 'settings':
      return <SettingsScreen />
    default:
      return <DashboardScreen />
  }
}

export function App() {
  const [tab, setTab] = useState<TabKey>('dashboard')
  const prefs = useNotificationPrefsState()

  return (
    <ThemeProvider initial='light'>
      <NotificationPrefsContext.Provider value={prefs}>
        <view className='AppShell'>
          <view className='AppShell__content'>
            <ActiveScreen tab={tab} />
          </view>
          <TabBar active={tab} onChange={setTab} />
        </view>
      </NotificationPrefsContext.Provider>
    </ThemeProvider>
  )
}
