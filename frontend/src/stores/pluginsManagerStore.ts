import { create } from 'zustand'

/** Open state of the Plugins Manager dialog (opened from the sidebar footer). */
interface PluginsManagerState {
  open: boolean
  setOpen: (open: boolean) => void
}

export const usePluginsManagerStore = create<PluginsManagerState>((set) => ({
  open: false,
  setOpen: (open) => set({ open }),
}))
