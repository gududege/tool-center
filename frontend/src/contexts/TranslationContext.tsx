import { createContext, useContext, useMemo, type ReactNode } from 'react'
import { useTranslation } from '../hooks/useTranslation'

interface TranslationContextValue {
  t: (key: string, fallback?: string) => string
  lang: string
  setLanguage: (lang: string) => void
}

// Export the Context itself: RJSF forms render in a separate Shadow DOM React root,
// so the main tree's translation value must be bridged in explicitly (see ShadowFormHost).
export const TranslationContext = createContext<TranslationContextValue>({
  t: (k) => k,
  lang: 'en',
  setLanguage: () => {},
})

export function TranslationProvider({ children }: { children: ReactNode }) {
  const { t, lang, setLanguage } = useTranslation()
  const value = useMemo(() => ({ t, lang, setLanguage }), [t, lang, setLanguage])

  return (
    <TranslationContext.Provider value={value}>
      {children}
    </TranslationContext.Provider>
  )
}

export function useT() {
  return useContext(TranslationContext)
}
