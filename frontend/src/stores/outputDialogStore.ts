import { create } from 'zustand'

/**
 * The output popup shows exactly one task at a time. Opening another task replaces the content;
 * the task itself (and its streaming) is independent of the popup.
 */
interface OutputDialogState {
  taskId: string | null
  open: (taskId: string) => void
  close: () => void
}

export const useOutputDialogStore = create<OutputDialogState>((set) => ({
  taskId: null,
  open: (taskId) => set({ taskId }),
  close: () => set({ taskId: null }),
}))
