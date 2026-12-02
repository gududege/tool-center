/**
 * Runtime API service layer: resolved data paths, log size and directory actions.
 */

import * as backend from '@bindings/runtimeapi'
import type { RuntimePathsDto, TerminalSupportDto } from '../types'

export const runtimeApi = {
  async getRuntimePaths(): Promise<RuntimePathsDto> {
    return (await backend.GetRuntimePaths()) as RuntimePathsDto
  },

  async getTerminalSupport(): Promise<TerminalSupportDto> {
    return (await backend.GetTerminalSupport()) as TerminalSupportDto
  },

  async getLogSize(): Promise<number> {
    const size = await backend.GetLogSize()
    return Number(size) || 0
  },

  /** kind: data | plugins | registry | log */
  async openDirectory(kind: 'data' | 'plugins' | 'registry' | 'log'): Promise<void> {
    await backend.OpenDirectory(kind)
  },

  async logFormEvent(kind: 'import' | 'export', pluginId: string, tabName: string): Promise<void> {
    await backend.LogFormEvent(kind, pluginId, tabName)
  },

  async quit(): Promise<void> {
    await backend.Quit()
  },
}
