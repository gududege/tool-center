import { useEffect, useCallback } from 'react'
import { Events } from '@wailsio/runtime'

type WailsEventHandler = (data: any) => void

/**
 * Hook for listening to Wails events
 *
 * Wails v3 subscribes to events via Events.On from @wailsio/runtime.
 * The single-argument payload from the Go side app.Event.Emit(name, payload) arrives
 * on WailsEvent.data in the callback; this hook unwraps it and forwards it to the handler (matching
 * v2's EventsOn(name, data => ...) callback signature).
 */
export function useWailsEvent(
  eventName: string,
  handler: WailsEventHandler,
  deps: any[] = [],
) {
  const stableHandler = useCallback(handler, deps)

  useEffect(() => {
    const off = Events.On(eventName, (event: any) => {
      stableHandler(event?.data)
    })

    return () => {
      off?.()
    }
  }, [eventName, stableHandler])
}

/**
 * Emit a Wails event (normally not needed on the frontend; left for the backend to trigger)
 */
export function wailsEmit(eventName: string, data?: any) {
  Events.Emit(eventName, data)
}
