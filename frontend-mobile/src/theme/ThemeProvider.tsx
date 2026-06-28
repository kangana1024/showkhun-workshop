import { useCallback, useMemo, useState, type ReactNode } from '@lynx-js/react'

import './theme.css'
import {
  ThemeContext,
  type ThemeContextValue,
  type ThemeName,
} from './theme-context.js'

interface ThemeProviderProps {
  initial?: ThemeName
  children: ReactNode
}

/**
 * ThemeProvider keeps the active theme in state and exposes it through context.
 * The chosen theme is reflected on a wrapping `<view data-theme=...>` so the CSS
 * variable palette in theme.css applies to the whole subtree.
 */
export function ThemeProvider(props: ThemeProviderProps) {
  const [theme, setTheme] = useState<ThemeName>(props.initial ?? 'light')

  const toggle = useCallback(() => {
    setTheme((prev) => (prev === 'light' ? 'dark' : 'light'))
  }, [])

  const value = useMemo<ThemeContextValue>(
    () => ({ theme, toggle, setTheme }),
    [theme, toggle],
  )

  return (
    <ThemeContext.Provider value={value}>
      <view data-theme={theme} className='ThemeRoot'>
        {props.children}
      </view>
    </ThemeContext.Provider>
  )
}
