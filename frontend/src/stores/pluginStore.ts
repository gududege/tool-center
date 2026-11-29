import { create } from 'zustand'
import { toast } from 'sonner'
import type { PluginDto, PluginLoadIssueDto, PluginSummaryDto } from '../types'
import { pluginApi } from '../services/pluginApi'
import { translate } from '../lib/i18n'

interface PluginState {
  plugins: PluginSummaryDto[]
  pluginCache: Record<string, PluginDto>
  loading: boolean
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
  error: null,
  reloadCount: 0,

  fetchPlugins: async () => {
    set({ loading: true, error: null })
    try {
      const { plugins, issues } = await pluginApi.getPlugins()
      set({ plugins, loading: false })
      reportLoadIssues(issues ?? [])
    } catch (err: any) {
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
      return resp.count
    } catch (err: any) {
      set({ error: err?.message ?? 'Failed to reload plugins' })
      return 0
    }
  },
}))
