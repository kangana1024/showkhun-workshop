import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
} from '@lynx-js/react'

import type { AlertSeverity } from '../api/types.js'

/**
 * Notification preferences are local app settings. The backend dispatches alert
 * notifications through an operator-configured webhook; there is no per-user
 * notification routing API, so these preferences govern in-app behaviour only.
 */
export interface NotificationPrefs {
  enabled: boolean
  bySeverity: Record<AlertSeverity, boolean>
}

export const DEFAULT_PREFS: NotificationPrefs = {
  enabled: true,
  bySeverity: { info: false, warning: true, critical: true },
}

interface NotificationPrefsContextValue {
  prefs: NotificationPrefs
  setEnabled: (value: boolean) => void
  setSeverity: (severity: AlertSeverity, value: boolean) => void
}

export const NotificationPrefsContext =
  createContext<NotificationPrefsContextValue>({
    prefs: DEFAULT_PREFS,
    setEnabled: () => {},
    setSeverity: () => {},
  })

export function useNotificationPrefsState(): NotificationPrefsContextValue {
  const [prefs, setPrefs] = useState<NotificationPrefs>(DEFAULT_PREFS)

  const setEnabled = useCallback((value: boolean) => {
    setPrefs((prev) => ({ ...prev, enabled: value }))
  }, [])

  const setSeverity = useCallback((severity: AlertSeverity, value: boolean) => {
    setPrefs((prev) => ({
      ...prev,
      bySeverity: { ...prev.bySeverity, [severity]: value },
    }))
  }, [])

  return useMemo(
    () => ({ prefs, setEnabled, setSeverity }),
    [prefs, setEnabled, setSeverity],
  )
}

export function useNotificationPrefs(): NotificationPrefsContextValue {
  return useContext(NotificationPrefsContext)
}
