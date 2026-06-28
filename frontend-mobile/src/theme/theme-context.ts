import { createContext, useContext } from '@lynx-js/react'

export type ThemeName = 'light' | 'dark'

export interface ThemeContextValue {
  theme: ThemeName
  toggle: () => void
  setTheme: (t: ThemeName) => void
}

export const ThemeContext = createContext<ThemeContextValue>({
  theme: 'light',
  toggle: () => {},
  setTheme: () => {},
})

export function useTheme(): ThemeContextValue {
  return useContext(ThemeContext)
}
