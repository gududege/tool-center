import { beforeEach, describe, expect, it } from 'vitest'
import { useTabStore, TAB_NAME_MAX_LENGTH } from './tabStore'
import type { OpenTabDto } from '../types'

function resetStore() {
  useTabStore.setState({ tabs: [], activeTabId: null, _counter: 0 })
}

describe('tabStore', () => {
  beforeEach(resetStore)

  it('creates a new tab on every call instead of focusing an existing one', () => {
    const first = useTabStore.getState().addTab('tcping')
    const second = useTabStore.getState().addTab('tcping')

    const state = useTabStore.getState()
    expect(state.tabs).toHaveLength(2)
    expect(first).not.toBe(second)
    expect(state.activeTabId).toBe(second)
  })

  it('names tabs <pluginId>_<smallest unused number>', () => {
    const store = useTabStore.getState()
    store.addTab('tcping')
    store.addTab('tcping')
    store.addTab('tia-export')

    expect(useTabStore.getState().tabs.map((tab) => tab.name)).toEqual([
      'tcping_1',
      'tcping_2',
      'tia-export_1',
    ])
  })

  it('reuses the number after a tab is closed', () => {
    const store = useTabStore.getState()
    const first = store.addTab('tcping')
    store.addTab('tcping')
    store.closeTab(first)

    useTabStore.getState().addTab('tcping')
    expect(useTabStore.getState().tabs.map((tab) => tab.name)).toEqual([
      'tcping_2',
      'tcping_1',
    ])
  })

  it('renames a tab and rejects empty, duplicate and overlong names', () => {
    const store = useTabStore.getState()
    const first = store.addTab('p1')
    const second = store.addTab('p1')

    expect(store.renameTab(first, '  upgraded  ')).toEqual({ ok: true })
    expect(useTabStore.getState().tabs[0].name).toBe('upgraded')

    expect(store.renameTab(second, '   ')).toEqual({ ok: false, reason: 'empty' })
    expect(store.renameTab(second, 'UPGRADED')).toEqual({ ok: false, reason: 'duplicate' })
    expect(store.renameTab(second, 'x'.repeat(TAB_NAME_MAX_LENGTH + 1))).toEqual({
      ok: false,
      reason: 'too_long',
    })
    expect(useTabStore.getState().tabs[1].name).toBe('p1_2')
  })

  it('moves a tab to the requested index', () => {
    const store = useTabStore.getState()
    const a = store.addTab('a')
    const b = store.addTab('b')
    const c = store.addTab('c')

    store.moveTab(c, 0)
    expect(useTabStore.getState().tabs.map((tab) => tab.id)).toEqual([c, a, b])

    store.moveTab(c, 2)
    expect(useTabStore.getState().tabs.map((tab) => tab.id)).toEqual([a, b, c])
  })

  it('prunes tabs whose plugin no longer exists and repairs the active tab', () => {
    const store = useTabStore.getState()
    const a = store.addTab('a')
    store.addTab('b')

    const removed = store.pruneMissingPlugins(new Set(['b']))
    const state = useTabStore.getState()
    expect(removed).toBe(1)
    expect(state.tabs).toHaveLength(1)
    expect(state.tabs[0].pluginId).toBe('b')
    expect(state.activeTabId).not.toBe(a)
    expect(state.activeTabId).toBe(state.tabs[0].id)
  })

  it('hydrates in saved order and repairs duplicate ids and names', () => {
    const saved: OpenTabDto[] = [
      { id: 'tab-1', pluginId: 'p1', name: 'p1_1', formData: { host: 'a' } },
      { id: 'tab-1', pluginId: 'p1', name: 'P1_1', formData: { host: 'b' } },
      { id: '', pluginId: 'p2', name: '  ', formData: {} },
    ]

    useTabStore.getState().hydrate(saved, 'tab-1')
    const state = useTabStore.getState()

    expect(state.tabs).toHaveLength(3)
    expect(new Set(state.tabs.map((tab) => tab.id)).size).toBe(3)
    expect(new Set(state.tabs.map((tab) => tab.name.toLowerCase())).size).toBe(3)
    expect(state.tabs[0].formData).toEqual({ host: 'a' })
    expect(state.tabs[2].name).toBe('p2_1')
    expect(state.activeTabId).toBe('tab-1')
  })

  it('falls back to the last tab when the saved active tab is gone', () => {
    useTabStore.getState().hydrate(
      [{ id: 'tab-4', pluginId: 'p1', name: 'p1_1', formData: {} }],
      'tab-99',
    )
    expect(useTabStore.getState().activeTabId).toBe('tab-4')
  })
})

describe('tabStore interactive mode', () => {
  beforeEach(resetStore)

  it('defaults new tabs to interactive', () => {
    useTabStore.getState().addTab('p1')
    expect(useTabStore.getState().tabs[0].interactive).toBe(true)
  })

  it('defaults persisted tabs without the field to interactive and keeps an explicit false', () => {
    useTabStore.getState().hydrate([
      { id: 'tab-1', pluginId: 'p1', name: 'p1_1', formData: {} },
      { id: 'tab-2', pluginId: 'p2', name: 'p2_1', formData: {}, interactive: false },
    ])
    const [first, second] = useTabStore.getState().tabs
    expect(first.interactive).toBe(true)
    expect(second.interactive).toBe(false)
  })

  it('updates the interactive flag of one tab', () => {
    const id = useTabStore.getState().addTab('p1')
    useTabStore.getState().addTab('p1')
    useTabStore.getState().setTabInteractive(id, false)

    const state = useTabStore.getState()
    expect(state.tabs[0].interactive).toBe(false)
    expect(state.tabs[1].interactive).toBe(true)
  })
})

describe('tabStore preview', () => {
  beforeEach(resetStore)

  it('defaults new and restored tabs to preview on', () => {
    useTabStore.getState().addTab('p1')
    expect(useTabStore.getState().tabs[0].preview).toBe(true)

    useTabStore.getState().hydrate([
      { id: 'tab-1', pluginId: 'p1', name: 'p1_1', formData: {} },
      { id: 'tab-2', pluginId: 'p2', name: 'p2_1', formData: {}, preview: false },
    ])
    const [first, second] = useTabStore.getState().tabs
    expect(first.preview).toBe(true)
    expect(second.preview).toBe(false)
  })

  it('updates the preview flag of one tab', () => {
    const id = useTabStore.getState().addTab('p1')
    useTabStore.getState().addTab('p1')
    useTabStore.getState().setTabPreview(id, false)

    const state = useTabStore.getState()
    expect(state.tabs[0].preview).toBe(false)
    expect(state.tabs[1].preview).toBe(true)
  })
})
