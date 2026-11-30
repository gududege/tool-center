import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useTabStore } from '../stores/tabStore'

vi.mock('../services/settingsApi', () => ({
  settingsApi: { saveOpenTabs: vi.fn().mockResolvedValue(undefined) },
}))
vi.mock('sonner', () => ({
  toast: { error: vi.fn(), success: vi.fn(), warning: vi.fn() },
}))

import { settingsApi } from '../services/settingsApi'
import {
  initTabPersistence,
  resetTabPersistenceForTests,
  resumeTabPersistence,
  suspendTabPersistence,
  TABS_SAVE_DELAY_MS,
} from './tabPersistence'

const saveOpenTabs = vi.mocked(settingsApi.saveOpenTabs)

describe('tabPersistence', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    useTabStore.setState({ tabs: [], activeTabId: null, _counter: 0 })
    resetTabPersistenceForTests()
    saveOpenTabs.mockClear()
    initTabPersistence()
  })

  afterEach(() => {
    resetTabPersistenceForTests()
    vi.useRealTimers()
  })

  it('writes a structural change immediately', async () => {
    useTabStore.getState().addTab('tcping')
    await vi.advanceTimersByTimeAsync(0)

    expect(saveOpenTabs).toHaveBeenCalledTimes(1)
    const [tabs, activeTabId] = saveOpenTabs.mock.calls[0]
    expect(tabs).toHaveLength(1)
    expect(tabs[0].name).toBe('tcping_1')
    expect(activeTabId).toBe(tabs[0].id)
  })

  it('debounces parameter edits and restarts the timer on every change', async () => {
    const id = useTabStore.getState().addTab('tcping')
    await vi.advanceTimersByTimeAsync(0)
    saveOpenTabs.mockClear()

    useTabStore.getState().setTabData(id, { host: 'a' })
    await vi.advanceTimersByTimeAsync(TABS_SAVE_DELAY_MS - 1000)
    expect(saveOpenTabs).not.toHaveBeenCalled()

    useTabStore.getState().setTabData(id, { host: 'b' })
    await vi.advanceTimersByTimeAsync(TABS_SAVE_DELAY_MS - 1)
    expect(saveOpenTabs).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(1)
    expect(saveOpenTabs).toHaveBeenCalledTimes(1)
    expect(saveOpenTabs.mock.calls[0][0][0].formData).toEqual({ host: 'b' })
  })

  it('writes closing a tab immediately and drops the pending value snapshot', async () => {
    const id = useTabStore.getState().addTab('tcping')
    await vi.advanceTimersByTimeAsync(0)
    saveOpenTabs.mockClear()

    useTabStore.getState().setTabData(id, { host: 'a' })
    useTabStore.getState().closeTab(id)
    await vi.advanceTimersByTimeAsync(0)

    expect(saveOpenTabs).toHaveBeenCalledTimes(1)
    expect(saveOpenTabs.mock.calls[0][0]).toEqual([])

    // Nothing else is written when the cancelled debounce would have fired.
    await vi.advanceTimersByTimeAsync(TABS_SAVE_DELAY_MS * 2)
    expect(saveOpenTabs).toHaveBeenCalledTimes(1)
  })

  it('debounces the active tab switch', async () => {
    const first = useTabStore.getState().addTab('p1')
    useTabStore.getState().addTab('p2')
    await vi.advanceTimersByTimeAsync(0)
    saveOpenTabs.mockClear()

    useTabStore.getState().activateTab(first)
    await vi.advanceTimersByTimeAsync(TABS_SAVE_DELAY_MS - 1)
    expect(saveOpenTabs).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(1)
    expect(saveOpenTabs).toHaveBeenCalledTimes(1)
    expect(saveOpenTabs.mock.calls[0][1]).toBe(first)
  })

  it('does not write while suspended', async () => {
    suspendTabPersistence()
    useTabStore.getState().addTab('tcping')
    await vi.advanceTimersByTimeAsync(TABS_SAVE_DELAY_MS * 2)
    expect(saveOpenTabs).not.toHaveBeenCalled()

    resumeTabPersistence()
    useTabStore.getState().addTab('tcping')
    await vi.advanceTimersByTimeAsync(0)
    expect(saveOpenTabs).toHaveBeenCalledTimes(1)
  })
})
