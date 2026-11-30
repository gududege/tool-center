/**
 * Restores the workspace tabs persisted in settings.json.
 *
 * Runs once, after the settings and a successful plugin scan are available. Tabs whose plugin no
 * longer exists and tabs whose saved values no longer fit the plugin's schema are dropped (each
 * group reported with one toast); the rest are hydrated in their saved order. The whole restore is
 * wrapped in suspend/resume so it does not write back to disk, except for one final cleanup write
 * when entries were dropped (otherwise the same warnings would repeat on every launch).
 */

import { useEffect, useRef } from 'react'
import { toast } from 'sonner'
import { useSettingsStore } from '../stores/settingsStore'
import { usePluginStore } from '../stores/pluginStore'
import { useTabStore } from '../stores/tabStore'
import { formDataIssues } from '../lib/formDataCompatibility'
import { translate } from '../lib/i18n'
import {
  persistTabsNow,
  resumeTabPersistence,
  suspendTabPersistence,
} from '../lib/tabPersistence'
import type { OpenTabDto } from '../types'

export function useRestoreTabs() {
  const settings = useSettingsStore((s) => s.settings)
  const initialized = usePluginStore((s) => s.initialized)
  const scanError = usePluginStore((s) => s.scanError)
  const started = useRef(false)

  // Depend on the persisted values, not the whole settings object: an unrelated settings save
  // during the async restore would otherwise clean up the effect and cancel the restore.
  const savedTabs = settings?.openTabs
  const savedActiveTabId = settings?.activeTabId
  const hasSettings = settings !== null

  useEffect(() => {
    if (started.current || !initialized || !hasSettings || scanError !== '') return

    const saved = savedTabs ?? []
    if (saved.length === 0) {
      started.current = true
      return
    }

    started.current = true

    // The user already opened something while the plugin scan was running: don't replace it.
    if (useTabStore.getState().tabs.length > 0) return

    let cancelled = false
    void (async () => {
      const { plugins, fetchPlugin } = usePluginStore.getState()
      const available = new Set(plugins.map((plugin) => plugin.id))

      const kept: OpenTabDto[] = []
      let missing = 0
      let incompatible = 0
      for (const item of saved) {
        if (cancelled) return
        if (!available.has(item.pluginId)) {
          missing += 1
          continue
        }
        try {
          const plugin = await fetchPlugin(item.pluginId)
          if (formDataIssues(plugin.form.schema, item.formData ?? {}).length > 0) {
            incompatible += 1
            continue
          }
          kept.push(item)
        } catch {
          missing += 1
        }
      }
      if (cancelled) return

      // A tab may have been opened while the plugins were fetched: never replace the user's work.
      if (useTabStore.getState().tabs.length > 0) return

      try {
        suspendTabPersistence()
        useTabStore.getState().hydrate(kept, savedActiveTabId)
      } finally {
        resumeTabPersistence()
      }

      const dropped = missing + incompatible
      if (dropped > 0) {
        persistTabsNow()
      }
      if (missing > 0) {
        toast.warning(translate('toast.tabs_closed_missing', { count: String(missing) }))
      }
      if (incompatible > 0) {
        toast.warning(translate('toast.tabs_dropped_invalid', { count: String(incompatible) }))
      }
    })()

    return () => {
      cancelled = true
    }
  }, [initialized, scanError, savedTabs, savedActiveTabId, hasSettings])
}
