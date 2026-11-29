/// <reference types="vite/client" />

// Global object injected by the Wails v3 runtime (absent in pure browser dev mode)
interface Window {
  _wails?: {
    flags?: Record<string, any>
    invoke?: (...args: any[]) => any
    clientId?: number
    [key: string]: any
  }
}
