import { create } from 'zustand'
import { toast } from 'sonner'
import type { PluginDto, PluginLoadIssueDto, PluginSummaryDto } from '../types'
import { pluginApi } from '../services/pluginApi'
import { translate } from '../lib/i18n'
import { useTabStore } from './tabStore'

interface PluginState {
  plugins: PluginSummaryDto[]
  pluginCache: Record<string, PluginDto>
  loading: boolean
  /** True once the first scan has completed successfully (tab restore waits for it). */
  initialized: boolean
  /** Non-empty when the last scan itself failed; restore must not treat that as "no plugins". */
  scanError: string
  error: string | null
  reloadCount: number

  fetchPlugins: () => Promise<void>
  fetchPlugin: (id: string) => Promise<PluginDto>
  reloadPlugins: () => Promise<number>
}

/**
 * Surfaces what happened during the scan: skipped plugins as errors, overwritten ids as warnings.
 * Deliberately not deduplicated: each refresh reports the current state, and the user can dismiss
 * the toasts (or let them expire) on their own.
 */
function reportLoadIssues(issues: PluginLoadIssueDto[]) {
  for (const issue of issues) {
    const title =
      issue.severity === 'warning'
        ? translate('toast.plugin_overwritten', { name: issue.plugin })
        : translate('toast.plugin_load_failed', { name: issue.plugin })
    if (issue.severity === 'warning') {
      toast.warning(title, { description: issue.reason })
    } else {
      toast.error(title, { description: issue.reason })
    }
  }
}

export const usePluginStore = create<PluginState>((set, get) => ({
  plugins: [],
  pluginCache: {},
  loading: false,
  initialized: false,
  scanError: '',
  error: null,
  reloadCount: 0,

  fetchPlugins: async () => {
    set({ loading: true, error: null })
    try {
      const { plugins, issues, scanError } = await pluginApi.getPlugins()
      set({ plugins, loading: false, initialized: true, scanError: scanError ?? '' })
      reportLoadIssues(issues ?? [])
    } catch (err: any) {
      // Keep initialized false: a failed list call must not drive tab restore or pruning.
      set({ error: err?.message ?? 'Failed to load plugins', loading: false })
    }
  },

  fetchPlugin: async (id: string) => {
    const cached = get().pluginCache[id]
    if (cached) return cached

    const plugin = await pluginApi.getPlugin(id)
    set((state) => ({
      pluginCache: { ...state.pluginCache, [id]: plugin },
    }))
    return plugin
  },

  reloadPlugins: async () => {
    try {
      set({ pluginCache: {} })
      const resp = await pluginApi.reloadPlugins()
      set({ reloadCount: get().reloadCount + 1 })
      await get().fetchPlugins()
      // A reload can follow a plugin-directory change: close tabs whose plugin is gone. A failed
      // scan did not enumerate the directory, so it must never be read as "every plugin was removed".
      if (get().scanError === '') {
        const available = new Set(get().plugins.map((plugin) => plugin.id))
        const removed = useTabStore.getState().pruneMissingPlugins(available)
        if (removed > 0) {
          toast.warning(translate('toast.tabs_closed_missing', { count: String(removed) }))
        }
      }
      return resp.count
    } catch (err: any) {
      set({ error: err?.message ?? 'Failed to reload plugins' })
      return 0
    }
  },
}))
