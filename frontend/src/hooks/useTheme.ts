import { useEffect } from 'react'
import { useTheme as useNextTheme } from 'next-themes'
import { useSettingsStore } from '../stores/settingsStore'

/**
 * Theme sync bridge: backend settings.theme is the persistent source of preference;
 * next-themes applies it (html.dark class + localStorage mirror).
 * Sync to next-themes when settings load or change; before the first frame,
 * index.html's pre-hydration script sets it from localStorage first to avoid a white flash.
 */
export function useTheme() {
  const { setTheme } = useNextTheme()
  const theme = useSettingsStore((s) => s.settings?.theme)

  useEffect(() => {
    if (theme) {
      setTheme(theme as 'light' | 'dark' | 'system')
    }
  }, [theme, setTheme])
}
