/**
 * Simple i18n hook — no external dependencies.
 * Defaults to English, loads from JSON files.
 */

import { useCallback, useEffect, useState } from 'react'
import {
  getInitialLanguage,
  loadMessages,
  type LocaleMessages,
} from '../lib/i18n'

// Re-exported so existing imports of the message type keep working.
export type { LocaleMessages }

export function useTranslation() {
  const [lang, setLangState] = useState(getInitialLanguage)
  const [messages, setMessages] = useState<LocaleMessages>(() => loadMessages(getInitialLanguage()))

  useEffect(() => {
    const m = loadMessages(lang)
    setMessages(m)
    try {
      localStorage.setItem('language', lang)
    } catch { /* ignore */ }
  }, [lang])

  const setLanguage = useCallback((l: string) => {
    setLangState(l)
  }, [])

  const t = useCallback(
    (key: string, fallback?: string): string => {
      return messages[key] ?? fallback ?? key
    },
    [messages],
  )

  return { t, lang, setLanguage }
}
