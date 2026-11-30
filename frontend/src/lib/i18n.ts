/**
 * Locale data and non-React translation helpers.
 *
 * Components use the `useTranslation` hook; imperative code (stores, services) uses `translate`.
 */

import en from '../locales/en.json'
import zh from '../locales/zh.json'

export type LocaleMessages = Record<string, string>

const locales: Record<string, LocaleMessages> = { en, zh }

// The JSON modules are typed by their exact keys; the fallback needs a string index signature.
const englishMessages: LocaleMessages = en

export function loadMessages(lang: string): LocaleMessages {
  return locales[lang] ?? en
}

export function getInitialLanguage(): string {
  try {
    return localStorage.getItem('language') || 'en'
  } catch {
    return 'en'
  }
}

/**
 * Translate a key outside React, substituting `{name}`-style placeholders.
 * Reads the language from localStorage, the same source the hook uses.
 */
export function translate(key: string, vars?: Record<string, string>): string {
  const messages = loadMessages(getInitialLanguage())
  const text = messages[key] ?? englishMessages[key] ?? key
  return vars ? fillTemplate(text, vars) : text
}

/** Fills `{name}` placeholders in an already-translated message (components' `t()` takes no vars). */
export function fillTemplate(template: string, vars: Record<string, string>): string {
  let text = template
  for (const [name, value] of Object.entries(vars)) {
    text = text.split(`{${name}}`).join(value)
  }
  return text
}
