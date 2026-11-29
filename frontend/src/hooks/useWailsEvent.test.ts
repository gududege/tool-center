import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook } from '@testing-library/react'
import { useWailsEvent } from './useWailsEvent'

// Wails v3: events go through Events.On from @wailsio/runtime, so mock that module.
// On returns an unsubscribe function; the callback receives an object shaped like WailsEvent (data on .data).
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

describe('useWailsEvent', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    for (const key of Object.keys(onHandlers)) {
      delete onHandlers[key]
    }
  })

  it('calls handler with unwrapped event data when event is emitted', () => {
    const handler = vi.fn()

    renderHook(() => useWailsEvent('test:event', handler))

    emitEvent('test:event', { value: 42 })

    expect(handler).toHaveBeenCalledTimes(1)
    expect(handler).toHaveBeenCalledWith({ value: 42 })
  })

  it('subscribes via Events.On and passes event name', () => {
    const handler = vi.fn()

    renderHook(() => useWailsEvent('other:event', handler))

    expect(onMock).toHaveBeenCalledWith('other:event', expect.any(Function))
  })

  it('unsubscribes only the specific handler on unmount', () => {
    const handlerA = vi.fn()
    const handlerB = vi.fn()

    const { unmount: unmountA } = renderHook(() =>
      useWailsEvent('test:event', handlerA),
    )
    renderHook(() => useWailsEvent('test:event', handlerB))

    emitEvent('test:event', {})
    expect(handlerA).toHaveBeenCalledTimes(1)
    expect(handlerB).toHaveBeenCalledTimes(1)

    unmountA()

    emitEvent('test:event', {})
    expect(handlerA).toHaveBeenCalledTimes(1)
    expect(handlerB).toHaveBeenCalledTimes(2)
  })
})
