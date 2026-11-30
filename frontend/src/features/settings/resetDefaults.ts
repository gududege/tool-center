import type { SettingsDto } from '../../types'
import { DEFAULT_APPEARANCE } from '../../lib/appearance'
import { DEFAULT_PROXY } from '../proxy/proxySchema'
import {
  DEFAULT_PLUGIN_DIRECTORY,
  DEFAULT_REGISTRY_DIRECTORY,
  DEFAULT_RUNNER_OPTIONS,
  DEFAULT_RUNNER_PATHS,
} from './settingsSchema'

export type SettingsTab = 'general' | 'plugins' | 'interpreter' | 'proxy' | 'about'

/**
 * Build the default-value patch for Reset per tab (pure function, easy to unit test).
 * Returns null when the tab has nothing to reset (About).
 */
export function buildResetPatch(tab: SettingsTab): Partial<SettingsDto> | null {
  switch (tab) {
    case 'general':
      return {
        accentColor: DEFAULT_APPEARANCE.accentColor,
        fontFamily: DEFAULT_APPEARANCE.fontFamily,
        monoFontFamily: DEFAULT_APPEARANCE.monoFontFamily,
        fontSize: DEFAULT_APPEARANCE.fontSize,
        fontWeight: DEFAULT_APPEARANCE.fontWeight,
      }
    case 'plugins':
      return {
        pluginDirectory: DEFAULT_PLUGIN_DIRECTORY,
        registryDirectory: DEFAULT_REGISTRY_DIRECTORY,
      }
    case 'interpreter':
      return {
        runnerPaths: { ...DEFAULT_RUNNER_PATHS },
        runnerOptions: { ...DEFAULT_RUNNER_OPTIONS },
      }
    case 'proxy':
      return {
        proxy: { ...DEFAULT_PROXY },
      }
    default:
      return null
  }
}
