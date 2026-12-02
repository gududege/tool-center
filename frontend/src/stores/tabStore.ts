import { create } from 'zustand'
import type { OpenTabDto, Tab } from '../types'

/** Longest accepted tab name (characters after trimming). */
export const TAB_NAME_MAX_LENGTH = 64

export type RenameTabResult =
  | { ok: true }
  | { ok: false; reason: 'empty' | 'too_long' | 'duplicate' }

interface TabState {
  _counter: number
  tabs: Tab[]
  activeTabId: string | null

  addTab: (pluginId: string) => string
  closeTab: (tabId: string) => void
  activateTab: (tabId: string) => void
  renameTab: (tabId: string, name: string) => RenameTabResult
  setTabData: (tabId: string, formData: Record<string, unknown>) => void
  setTabInteractive: (tabId: string, interactive: boolean) => void
  setTabPreview: (tabId: string, preview: boolean) => void
  setTabTaskId: (tabId: string, taskId: string) => void
  moveTab: (tabId: string, toIndex: number) => void
  /** Removes tabs whose plugin no longer exists; returns how many were removed. */
  pruneMissingPlugins: (availablePluginIds: Set<string>) => number
  /** Restores the persisted layout; duplicate ids/names are repaired. */
  hydrate: (saved: OpenTabDto[], activeTabId?: string) => void
}

// Fallback for selectors when a tab is missing; frozen so an accidental in-place edit cannot leak
// into every empty form.
const EMPTY_FORM_DATA: Record<string, unknown> = Object.freeze({})

function nameKey(name: string): string {
  return name.trim().toLowerCase()
}

function isNameTaken(tabs: Tab[], name: string, exceptTabId?: string): boolean {
  const key = nameKey(name)
  return tabs.some((tab) => tab.id !== exceptTabId && nameKey(tab.name) === key)
}

/** `<pluginId>_<smallest unused positive integer>` — numbers of closed/renamed tabs come back. */
function nextDefaultName(pluginId: string, tabs: Tab[]): string {
  for (let n = 1; ; n += 1) {
    const candidate = `${pluginId}_${n}`
    if (!isNameTaken(tabs, candidate)) return candidate
  }
}

export const useTabStore = create<TabState>((set, get) => ({
  _counter: 0,
  tabs: [],
  activeTabId: null,

  addTab: (pluginId: string) => {
    const state = get()
    let counter = state._counter
    let id: string
    do {
      counter += 1
      id = `tab-${counter}`
    } while (state.tabs.some((tab) => tab.id === id))

    const tab: Tab = {
      id,
      pluginId,
      name: nextDefaultName(pluginId, state.tabs),
      formData: {},
      interactive: true,
      preview: true,
    }
    set({
      _counter: counter,
      tabs: [...state.tabs, tab],
      activeTabId: id,
    })
    return id
  },

  closeTab: (tabId: string) => {
    set((state) => {
      const index = state.tabs.findIndex((tab) => tab.id === tabId)
      if (index === -1) return state
      const tabs = state.tabs.filter((tab) => tab.id !== tabId)
      let activeTabId = state.activeTabId
      if (activeTabId === tabId) {
        activeTabId = tabs[Math.min(index, tabs.length - 1)]?.id ?? null
      }
      return { tabs, activeTabId }
    })
  },

  activateTab: (tabId: string) => {
    if (get().activeTabId === tabId) return
    set({ activeTabId: tabId })
  },

  renameTab: (tabId: string, rawName: string) => {
    const name = rawName.trim()
    if (name === '') return { ok: false, reason: 'empty' }
    if (name.length > TAB_NAME_MAX_LENGTH) return { ok: false, reason: 'too_long' }

    const state = get()
    if (!state.tabs.some((tab) => tab.id === tabId)) return { ok: false, reason: 'empty' }
    if (isNameTaken(state.tabs, name, tabId)) return { ok: false, reason: 'duplicate' }

    set({
      tabs: state.tabs.map((tab) => (tab.id === tabId ? { ...tab, name } : tab)),
    })
    return { ok: true }
  },

  setTabData: (tabId: string, formData: Record<string, unknown>) => {
    set((state) => {
      const index = state.tabs.findIndex((tab) => tab.id === tabId)
      if (index === -1 || state.tabs[index].formData === formData) return state
      const tabs = state.tabs.slice()
      tabs[index] = { ...tabs[index], formData }
      return { tabs }
    })
  },

  setTabInteractive: (tabId: string, interactive: boolean) => {
    set((state) => ({
      tabs: state.tabs.map((tab) => (tab.id === tabId ? { ...tab, interactive } : tab)),
    }))
  },

  setTabPreview: (tabId: string, preview: boolean) => {
    set((state) => ({
      tabs: state.tabs.map((tab) => (tab.id === tabId ? { ...tab, preview } : tab)),
    }))
  },

  setTabTaskId: (tabId: string, taskId: string) => {
    set((state) => ({
      tabs: state.tabs.map((tab) => (tab.id === tabId ? { ...tab, taskId } : tab)),
    }))
  },

  moveTab: (tabId: string, toIndex: number) => {
    set((state) => {
      const from = state.tabs.findIndex((tab) => tab.id === tabId)
      if (from === -1) return state
      const target = Math.max(0, Math.min(toIndex, state.tabs.length - 1))
      if (from === target) return state
      const tabs = state.tabs.slice()
      const [moved] = tabs.splice(from, 1)
      tabs.splice(target, 0, moved)
      return { tabs }
    })
  },

  pruneMissingPlugins: (availablePluginIds: Set<string>) => {
    const state = get()
    const kept = state.tabs.filter((tab) => availablePluginIds.has(tab.pluginId))
    const removed = state.tabs.length - kept.length
    if (removed === 0) return 0

    let activeTabId = state.activeTabId
    if (activeTabId && !kept.some((tab) => tab.id === activeTabId)) {
      activeTabId = kept[kept.length - 1]?.id ?? null
    }
    set({ tabs: kept, activeTabId })
    return removed
  },

  hydrate: (saved: OpenTabDto[], activeTabId?: string) => {
    const tabs: Tab[] = []
    const usedIds = new Set<string>()
    let counter = 0

    const allocateId = (preferred?: string): string => {
      const wanted = (preferred ?? '').trim()
      if (wanted !== '' && !usedIds.has(wanted)) {
        usedIds.add(wanted)
        const match = /^tab-(\d+)$/.exec(wanted)
        if (match) counter = Math.max(counter, Number(match[1]))
        return wanted
      }
      let id: string
      do {
        counter += 1
        id = `tab-${counter}`
      } while (usedIds.has(id))
      usedIds.add(id)
      return id
    }

    for (const item of saved ?? []) {
      if (!item || typeof item.pluginId !== 'string' || item.pluginId === '') continue
      const id = allocateId(item.id)
      let name = (item.name ?? '').trim()
      if (name === '' || isNameTaken(tabs, name)) {
        name = nextDefaultName(item.pluginId, tabs)
      }
      tabs.push({
        id,
        pluginId: item.pluginId,
        name,
        formData: item.formData ?? {},
        interactive: item.interactive ?? true,
        preview: item.preview ?? true,
      })
    }

    const restoredActive =
      (activeTabId && tabs.some((tab) => tab.id === activeTabId) ? activeTabId : null) ??
      tabs[tabs.length - 1]?.id ??
      null

    set({ tabs, activeTabId: restoredActive, _counter: counter })
  },
}))
