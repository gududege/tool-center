import type { SettingsDto } from '../../types'
import { DEFAULT_APPEARANCE } from '../../lib/appearance'
import { DEFAULT_PROXY } from '../proxy/proxySchema'
import {
  DEFAULT_COMPRESS_THRESHOLD_MIB,
  DEFAULT_LOG_LEVEL,
  DEFAULT_MAX_INLINE_MIB,
  DEFAULT_MAX_OUTPUT_LINES,
  DEFAULT_RETENTION_DAYS,
  DEFAULT_RUNNER_OPTIONS,
  DEFAULT_RUNNER_PATHS,
} from './settingsSchema'

export type SettingsTab = 'general' | 'data' | 'interpreter' | 'proxy' | 'about'

/**
 * Build the default-value patch for Reset per tab (pure function, easy to unit test).
 * Returns null when the tab has nothing to reset (About).
 *
 * The Data tab reset only resets the log policy; DataDirectory itself is never reset here (moving
 * data is a deliberate action that goes through the migration dialog).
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
        maxOutputLines: DEFAULT_MAX_OUTPUT_LINES,
      }
    case 'data':
      return {
        log: {
          level: DEFAULT_LOG_LEVEL,
          retentionDays: DEFAULT_RETENTION_DAYS,
          compressThresholdMiB: DEFAULT_COMPRESS_THRESHOLD_MIB,
          maxInlineMiB: DEFAULT_MAX_INLINE_MIB,
        },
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
