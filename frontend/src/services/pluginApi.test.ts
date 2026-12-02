import { describe, it, expect, beforeEach, vi } from 'vitest'
import { pluginApi } from './pluginApi'

// Wails v3: the service layer calls the wails3-generated bindings module, so mock that module directly
vi.mock('@bindings/pluginapi', () => ({
  GetPlugins: vi.fn(),
  GetPlugin: vi.fn(),
  ReloadPlugins: vi.fn(),
  ValidateFormData: vi.fn(),
  ListPresets: vi.fn(),
  SavePreset: vi.fn(),
  DeletePreset: vi.fn(),
}))

import * as backend from '@bindings/pluginapi'

describe('pluginApi bindings delegation', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getPlugins delegates to bindings.GetPlugins', async () => {
    const mockData = {
      plugins: [{ id: 'test', name: 'Test', navigation: { group: [] } }],
      issues: [{ plugin: 'broken', severity: 'error', reason: "/schemaVersion: value must be '2.0'" }],
    }
    vi.mocked(backend.GetPlugins).mockResolvedValue(mockData as any)

    const result = await pluginApi.getPlugins()
    expect(backend.GetPlugins).toHaveBeenCalledOnce()
    expect(result).toEqual(mockData)
  })

  it('getPlugin delegates with correct ID', async () => {
    const mockData = { metadata: { id: 'tia-export' } }
    vi.mocked(backend.GetPlugin).mockResolvedValue(mockData as any)

    const result = await pluginApi.getPlugin('tia-export')
    expect(backend.GetPlugin).toHaveBeenCalledWith('tia-export')
    expect(result.metadata.id).toBe('tia-export')
  })

  it('reloadPlugins delegates to bindings.ReloadPlugins', async () => {
    vi.mocked(backend.ReloadPlugins).mockResolvedValue({ count: 3 } as any)

    const result = await pluginApi.reloadPlugins()
    expect(backend.ReloadPlugins).toHaveBeenCalledOnce()
    expect(result).toEqual({ count: 3 })
  })
})
