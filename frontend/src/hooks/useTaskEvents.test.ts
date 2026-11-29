import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook } from '@testing-library/react'
import { useTaskEvents } from './useTaskEvents'
import { useTaskStore } from '../stores/taskStore'
import { useOutputStore } from '../stores/outputStore'
import { usePluginStore } from '../stores/pluginStore'
import { useTabStore } from '../stores/tabStore'
import type {
  TaskCreatedEvent,
  TaskStartedEvent,
  TaskCompletedEvent,
  TaskFailedEvent,
  TaskCancelledEvent,
  TaskStatusChangedEvent,
  OutputEventDto,
  PluginsReloadedEvent,
} from '../types'

vi.mock('../stores/taskStore', () => ({
  useTaskStore: vi.fn(),
}))

vi.mock('../stores/outputStore', () => ({
  useOutputStore: vi.fn(),
}))

vi.mock('../stores/pluginStore', () => ({
  usePluginStore: vi.fn(),
}))

vi.mock('../stores/tabStore', () => ({
  useTabStore: vi.fn(() => ({ tabs: [], activeTabId: null })),
}))

// Wails v3: events go through Events.On from @wailsio/runtime, so mock that module.
const onHandlers: Record<string, Array<(event: { name: string; data: any }) => void>> = {}
const onMock = vi.fn((eventName: string, callback: (event: { name: string; data: any }) => void) => {
  if (!onHandlers[eventName]) onHandlers[eventName] = []
  onHandlers[eventName].push(callback)
  return () => {
    onHandlers[eventName] = onHandlers[eventName].filter((h) => h !== callback)
  }
})

vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: (...args: any[]) => onMock(...(args as [string, any])),
    Emit: vi.fn(),
  },
}))

// Simulate the Go side app.Event.Emit(name, payload) → JS receives {name, data: payload}
function emitEvent(name: string, data: any) {
  onHandlers[name]?.forEach((h) => h({ name, data }))
}

function setupStores() {
  const addTask = vi.fn()
  const updateTask = vi.fn()
  const removeTask = vi.fn()
  const appendOutput = vi.fn()
  const fetchPlugins = vi.fn()

  ;(useTaskStore as any).mockReturnValue({ addTask, updateTask, removeTask })
  ;(useOutputStore as any).mockReturnValue({ appendOutput })
  ;(usePluginStore as any).mockReturnValue({ fetchPlugins })

  return { addTask, updateTask, removeTask, appendOutput, fetchPlugins }
}

describe('useTaskEvents', () => {
  let stores: ReturnType<typeof setupStores>

  beforeEach(() => {
    vi.clearAllMocks()
    for (const key of Object.keys(onHandlers)) {
      delete onHandlers[key]
    }
    stores = setupStores()
  })

  it('dispatches task:created to addTask', () => {
    renderHook(() => useTaskEvents())

    const event: TaskCreatedEvent = { taskId: 'task-1', pluginId: 'p1' }
    emitEvent('task:created', event)

    expect(stores.addTask).toHaveBeenCalledTimes(1)
    const call = stores.addTask.mock.calls[0][0]
    expect(call.id).toBe('task-1')
    expect(call.pluginId).toBe('p1')
    expect(call.status).toBe('created')
  })

  it('dispatches task:failed to updateTask with failure status', () => {
    renderHook(() => useTaskEvents())

    const event: TaskFailedEvent = { taskId: 'task-1', error: 'something went wrong' }
    emitEvent('task:failed', event)

    expect(stores.updateTask).toHaveBeenCalledWith('task-1', {
      status: 'failed',
      endedAt: expect.any(String),
    })
  })

  it('dispatches output:append to appendOutput', () => {
    renderHook(() => useTaskEvents())

    const event: OutputEventDto = {
      taskId: 'task-1',
      timestamp: '2024-01-01T00:00:00Z',
      level: 'info',
      source: 'stdout',
      message: 'hello world',
    }
    emitEvent('output:append', event)

    expect(stores.appendOutput).toHaveBeenCalledWith('task-1', event)
  })

  it('dispatches plugin:reloaded to fetchPlugins', () => {
    renderHook(() => useTaskEvents())

    const event: PluginsReloadedEvent = { count: 3 }
    emitEvent('plugin:reloaded', event)

    expect(stores.fetchPlugins).toHaveBeenCalledTimes(1)
  })
})
