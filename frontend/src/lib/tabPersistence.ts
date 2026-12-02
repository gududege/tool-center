/**
 * Persists the workspace tab layout into settings.json through `SaveOpenTabs`.
 *
 * Write policy:
 * - structural changes (add / close / rename / reorder) are written immediately, because losing
 *   them is painful and they are rare;
 * - parameter edits and active-tab switches use a 5s debounce that restarts on every change, so
 *   typing in a form does not rewrite settings.json on every keystroke.
 *
 * Hydrating the store from disk suspends the subscription so restoring old tabs cannot bounce
 * straight back to the backend.
 */

import { toast } from 'sonner'
import { useTabStore } from '../stores/tabStore'
import { settingsApi } from '../services/settingsApi'
import { translate } from '../lib/i18n'
import type { OpenTabDto, Tab } from '../types'

export const TABS_SAVE_DELAY_MS = 5000

let started = false
let suspended = false
let timer: ReturnType<typeof setTimeout> | undefined
let unsubscribe: (() => void) | undefined
// Writes are serialised: a fast sequence of tab changes cannot interleave their IPC calls and
// leave an older snapshot as the last one written.
let writeChain: Promise<void> = Promise.resolve()
let errorNotified = false

function toOpenTabs(tabs: Tab[]): OpenTabDto[] {
  return tabs.map((tab) => ({
    id: tab.id,
    pluginId: tab.pluginId,
    name: tab.name,
    formData: tab.formData,
    interactive: tab.interactive,
    preview: tab.preview,
  }))
}

function sameStructure(a: Tab[], b: Tab[]): boolean {
  if (a.length !== b.length) return false
  for (let i = 0; i < a.length; i += 1) {
    if (
      a[i].id !== b[i].id ||
      a[i].pluginId !== b[i].pluginId ||
      a[i].name !== b[i].name ||
      a[i].interactive !== b[i].interactive ||
      a[i].preview !== b[i].preview
    ) {
      return false
    }
  }
  return true
}

function valuesChanged(a: Tab[], b: Tab[]): boolean {
  if (a.length !== b.length) return true
  for (let i = 0; i < a.length; i += 1) {
    if (a[i].formData !== b[i].formData) return true
  }
  return false
}

function cancelPendingWrite() {
  if (timer !== undefined) {
    clearTimeout(timer)
    timer = undefined
  }
}

function scheduleWrite() {
  if (suspended) return
  cancelPendingWrite()
  timer = setTimeout(() => {
    timer = undefined
    persist()
  }, TABS_SAVE_DELAY_MS)
}

/** Writes the current store snapshot now (serialised with the debounced writes). */
export function persistTabsNow() {
  persist()
}

/** Writes the current store snapshot; calls are serialised. */
function persist() {
  if (suspended) return
  writeChain = writeChain.then(async () => {
    if (suspended) return
    const { tabs, activeTabId } = useTabStore.getState()
    try {
      await settingsApi.saveOpenTabs(toOpenTabs(tabs), activeTabId ?? '')
      errorNotified = false
    } catch {
      if (!errorNotified) {
        errorNotified = true
        toast.error(translate('toast.tabs_save_failed'))
      }
    }
  })
}

/** Starts the store subscription. Call once during app startup. */
export function initTabPersistence() {
  if (started) return
  started = true

  unsubscribe = useTabStore.subscribe((state, prev) => {
    if (suspended) return
    if (state.tabs === prev.tabs && state.activeTabId === prev.activeTabId) return

    if (!sameStructure(state.tabs, prev.tabs)) {
      // Add/close/rename/reorder: write now and drop any pending value snapshot.
      cancelPendingWrite()
      persist()
      return
    }

    if (valuesChanged(prev.tabs, state.tabs) || state.activeTabId !== prev.activeTabId) {
      scheduleWrite()
    }
  })
}

/**
 * Suspends persistence so a programmatic restore does not overwrite settings.json. Call
 * `resumeTabPersistence` afterwards.
 */
export function suspendTabPersistence() {
  suspended = true
  cancelPendingWrite()
}

/** Test-only: detaches the subscription and clears pending state between test cases. */
export function resetTabPersistenceForTests() {
  unsubscribe?.()
  unsubscribe = undefined
  started = false
  suspended = false
  errorNotified = false
  cancelPendingWrite()
  writeChain = Promise.resolve()
}

/** Resumes persistence; the current tabs are treated as already persisted. */
export function resumeTabPersistence() {
  suspended = false
  cancelPendingWrite()
}
