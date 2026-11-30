/**
 * Dialog API service layer
 *
 * Calls the Go backend SystemApi's native file/directory picker dialogs (wails3 bindings).
 * The Go side invokes OS-native dialogs via application.Dialog.
 * Gracefully degrades to prompt outside the Wails environment (browser dev mode).
 */

import { OpenFileDialog, OpenFolderDialog, SaveFileDialog } from '@bindings/systemapi'

interface FileFilter {
  displayName: string
  patterns: string[]
}

interface DialogOptions {
  title?: string
  defaultDirectory?: string
  /** Save dialog only: prefilled file name */
  defaultName?: string
}

interface OpenFileOptions extends DialogOptions {
  filters?: FileFilter[]
}

// Wails environment detection: the v3 runtime injects window._wails (with flags),
// which does not exist in pure browser dev mode.
function isWails(): boolean {
  return typeof window !== 'undefined' && !!(window as any)._wails?.flags
}

/** Open a directory picker dialog */
export async function openDirectoryDialog(options: DialogOptions = {}): Promise<string | null> {
  if (isWails()) {
    const res = await OpenFolderDialog(options.title ?? 'Select Directory')
    return res?.path || null
  }
  // Fallback for dev/browser mode
  const path = prompt(options.title ?? 'Enter directory path:', options.defaultDirectory ?? '')
  return path || null
}

/** Open a file picker dialog */
export async function openFileDialog(options: OpenFileOptions = {}): Promise<string | null> {
  if (isWails()) {
    const filters = options.filters?.map((f) => ({
      displayName: f.displayName,
      patterns: f.patterns,
    })) ?? []
    const res = await OpenFileDialog(options.title ?? 'Select File', filters)
    return res?.path || null
  }
  // Fallback for dev/browser mode
  const path = prompt(options.title ?? 'Enter file path:', options.defaultDirectory ?? '')
  return path || null
}

/** Open a save file dialog */
export async function saveFileDialog(options: OpenFileOptions = {}): Promise<string | null> {
  if (isWails()) {
    const filters = options.filters?.map((f) => ({
      displayName: f.displayName,
      patterns: f.patterns,
    })) ?? []
    const res = await SaveFileDialog(
      options.title ?? 'Save File',
      filters,
      options.defaultName ?? '',
    )
    return res?.path || null
  }
  // Fallback for dev/browser mode
  const path = prompt(options.title ?? 'Enter file path:', options.defaultDirectory ?? '')
  return path || null
}
