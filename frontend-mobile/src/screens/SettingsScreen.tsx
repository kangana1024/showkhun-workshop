import { API_BASE_URL } from '../api/config.js'
import { Badge } from '../ui/Badge.js'
import { Button } from '../ui/Button.js'
import { Card } from '../ui/Card.js'
import { ScreenHeader } from '../ui/ScreenHeader.js'
import { useTheme } from '../theme/theme-context.js'

/** SettingsScreen exposes appearance and connection info. */
export function SettingsScreen() {
  const { theme, toggle } = useTheme()
  return (
    <view className='Screen'>
      <ScreenHeader title='Settings' subtitle='Appearance and connection' />
      <view className='Screen__body'>
        <Card>
          <text className='Settings__rowLabel'>Appearance</text>
          <view className='Settings__row'>
            <Badge
              label={theme === 'dark' ? 'Dark' : 'Light'}
              tone='info'
            />
            <view style={{ flex: 1 }} />
            <Button
              label={theme === 'dark' ? 'Switch to light' : 'Switch to dark'}
              variant='secondary'
              onTap={toggle}
            />
          </view>
        </Card>

        <Card>
          <text className='Settings__rowLabel'>Backend</text>
          <text className='Settings__value'>{API_BASE_URL}</text>
        </Card>
      </view>
    </view>
  )
}
