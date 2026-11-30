import { describe, it, expect, beforeEach, vi } from 'vitest'
import { usePluginStore } from './pluginStore'
import { pluginApi } from '../services/pluginApi'
import { toast } from 'sonner'

vi.mock('../services/pluginApi', () => ({
  pluginApi: {
    getPlugins: vi.fn(),
    getPlugin: vi.fn(),
    reloadPlugins: vi.fn(),
    validateFormData: vi.fn(),
  },
}))

vi.mock('sonner', () => ({
  toast: { error: vi.fn(), success: vi.fn(), warning: vi.fn() },
}))

const mockPlugins = [
  {
    id: 'tia-export',
    name: 'TIA Portal Export',
    navigation: { group: ['Industrial Automation', 'TIA Portal'] },
  },
  {
    id: 'other-plugin',
    name: 'Other Tool',
    navigation: { group: ['Utilities'] },
  },
]

describe('pluginStore', () => {
  beforeEach(() => {
    // Reset store state between tests
    usePluginStore.setState({
      plugins: [],
      pluginCache: {},
      loading: false,
      initialized: false,
      scanError: '',
      error: null,
      reloadCount: 0,
    })
    vi.clearAllMocks()
  })

  it('initial state has empty plugins and no error', () => {
    const state = usePluginStore.getState()
    expect(state.plugins).toEqual([])
    expect(state.loading).toBe(false)
    expect(state.error).toBeNull()
    expect(state.reloadCount).toBe(0)
  })

  it('fetchPlugins loads plugins into state', async () => {
    vi.mocked(pluginApi.getPlugins).mockResolvedValue({ plugins: mockPlugins, issues: [] })

    await usePluginStore.getState().fetchPlugins()

    const state = usePluginStore.getState()
    expect(state.plugins).toHaveLength(2)
    expect(state.plugins[0].id).toBe('tia-export')
    expect(state.plugins[1].id).toBe('other-plugin')
    expect(state.loading).toBe(false)
    expect(state.error).toBeNull()
  })

  it('fetchPlugins reports every skipped plugin as an error toast', async () => {
    vi.mocked(pluginApi.getPlugins).mockResolvedValue({
      plugins: [],
      issues: [
        { plugin: 'tcping', severity: 'error', reason: "/schemaVersion: value must be '2.0'" },
        { plugin: 'broken', severity: 'error', reason: '/form/schema: got string, want object' },
      ],
    })

    await usePluginStore.getState().fetchPlugins()

    expect(toast.error).toHaveBeenCalledTimes(2)
    expect(toast.warning).not.toHaveBeenCalled()
    expect(vi.mocked(toast.error).mock.calls[0][0]).toContain('tcping')
    expect(vi.mocked(toast.error).mock.calls[0][1]).toMatchObject({
      description: "/schemaVersion: value must be '2.0'",
    })
    expect(vi.mocked(toast.error).mock.calls[1][0]).toContain('broken')
  })

  it('fetchPlugins reports an overwritten id as a warning toast', async () => {
    vi.mocked(pluginApi.getPlugins).mockResolvedValue({
      plugins: mockPlugins,
      issues: [
        {
          plugin: 'tcping',
          severity: 'warning',
          reason: 'windows-amd64/tcping/plugin.json replaced linux-amd64/tcping/plugin.json',
        },
      ],
    })

    await usePluginStore.getState().fetchPlugins()

    expect(toast.error).not.toHaveBeenCalled()
    expect(toast.warning).toHaveBeenCalledTimes(1)
    expect(vi.mocked(toast.warning).mock.calls[0][0]).toContain('tcping')
    expect(vi.mocked(toast.warning).mock.calls[0][1]).toMatchObject({
      description: 'windows-amd64/tcping/plugin.json replaced linux-amd64/tcping/plugin.json',
    })
  })

  it('fetchPlugins sets loading state correctly', async () => {
    vi.mocked(pluginApi.getPlugins).mockImplementation(
      () =>
        new Promise((resolve) =>
          setTimeout(() => resolve({ plugins: mockPlugins, issues: [] }), 50),
        ),
    )

    const fetchPromise = usePluginStore.getState().fetchPlugins()

    // During fetch, loading should be true
    expect(usePluginStore.getState().loading).toBe(true)

    await fetchPromise

    // After fetch, loading should be false
    expect(usePluginStore.getState().loading).toBe(false)
  })

  it('fetchPlugins handles errors gracefully', async () => {
    vi.mocked(pluginApi.getPlugins).mockRejectedValue(new Error('API timeout'))

    await usePluginStore.getState().fetchPlugins()

    const state = usePluginStore.getState()
    expect(state.plugins).toEqual([])
    expect(state.loading).toBe(false)
    expect(state.error).toBe('API timeout')
  })

  it('fetchPlugins handles empty API response', async () => {
    vi.mocked(pluginApi.getPlugins).mockResolvedValue({ plugins: [], issues: [] })

    await usePluginStore.getState().fetchPlugins()

    const state = usePluginStore.getState()
    expect(state.plugins).toEqual([])
    expect(state.error).toBeNull()
  })

  it('fetchPlugin caches results', async () => {
    const pluginDetail = { metadata: { id: 'tia-export', name: 'TIA Portal Export' } }
    vi.mocked(pluginApi.getPlugin).mockResolvedValue(pluginDetail as any)

    // First call should hit the API
    const result1 = await usePluginStore.getState().fetchPlugin('tia-export')
    expect(result1).toEqual(pluginDetail)
    expect(pluginApi.getPlugin).toHaveBeenCalledTimes(1)

    // Second call should use cache, not hit API
    const result2 = await usePluginStore.getState().fetchPlugin('tia-export')
    expect(result2).toEqual(pluginDetail)
    expect(pluginApi.getPlugin).toHaveBeenCalledTimes(1) // Still 1
  })

  it('reloadPlugins reloads and returns count', async () => {
    vi.mocked(pluginApi.reloadPlugins).mockResolvedValue({ count: 2 })
    vi.mocked(pluginApi.getPlugins).mockResolvedValue({ plugins: mockPlugins, issues: [] })

    expect(usePluginStore.getState().reloadCount).toBe(0)

    const count = await usePluginStore.getState().reloadPlugins()
    expect(pluginApi.reloadPlugins).toHaveBeenCalledOnce()
    expect(count).toBe(2)
    expect(usePluginStore.getState().reloadCount).toBe(1)
  })

  it('reloadPlugins handles failures gracefully', async () => {
    vi.mocked(pluginApi.reloadPlugins).mockRejectedValue(new Error('Backend offline'))

    const count = await usePluginStore.getState().reloadPlugins()
    expect(count).toBe(0)
    const state = usePluginStore.getState()
    expect(state.error).toBe('Backend offline')
  })
  it('keeps initialized false when the plugin list call fails', async () => {
    vi.mocked(pluginApi.getPlugins).mockRejectedValue(new Error('backend offline'))

    await usePluginStore.getState().fetchPlugins()

    const state = usePluginStore.getState()
    expect(state.initialized).toBe(false)
    expect(state.error).toBe('backend offline')
  })

  it('passes the scan error through for tab restore', async () => {
    vi.mocked(pluginApi.getPlugins).mockResolvedValue({
      plugins: [],
      issues: [],
      scanError: 'load plugins from ./plugins: permission denied',
    })

    await usePluginStore.getState().fetchPlugins()

    const state = usePluginStore.getState()
    expect(state.initialized).toBe(true)
    expect(state.scanError).toContain('permission denied')
  })

})
