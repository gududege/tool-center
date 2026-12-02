import { describe, expect, it } from 'vitest'
import { buildResetPatch } from './resetDefaults'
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

describe('buildResetPatch', () => {
  it('General resets appearance and the output line limit, leaving directories and interpreter config untouched', () => {
    const patch = buildResetPatch('general')
    expect(patch).toEqual({
      accentColor: DEFAULT_APPEARANCE.accentColor,
      fontFamily: DEFAULT_APPEARANCE.fontFamily,
      monoFontFamily: DEFAULT_APPEARANCE.monoFontFamily,
      fontSize: DEFAULT_APPEARANCE.fontSize,
      fontWeight: DEFAULT_APPEARANCE.fontWeight,
      maxOutputLines: DEFAULT_MAX_OUTPUT_LINES,
    })
    expect(patch).not.toHaveProperty('dataDirectory')
    expect(patch).not.toHaveProperty('log')
    expect(patch).not.toHaveProperty('runnerPaths')
    expect(patch).not.toHaveProperty('runnerOptions')
  })

  it('Data resets only the log policy, never the data directory', () => {
    const patch = buildResetPatch('data')
    expect(patch).toEqual({
      log: {
        level: DEFAULT_LOG_LEVEL,
        retentionDays: DEFAULT_RETENTION_DAYS,
        compressThresholdMiB: DEFAULT_COMPRESS_THRESHOLD_MIB,
        maxInlineMiB: DEFAULT_MAX_INLINE_MIB,
      },
    })
    expect(patch).not.toHaveProperty('dataDirectory')
  })

  it('Interpreter resets the runner maps and uses independent copies', () => {
    const patch = buildResetPatch('interpreter')
    expect(patch?.runnerPaths).toEqual(DEFAULT_RUNNER_PATHS)
    expect(patch?.runnerOptions).toEqual(DEFAULT_RUNNER_OPTIONS)
    expect(patch?.runnerPaths).not.toBe(DEFAULT_RUNNER_PATHS)
    expect(patch?.runnerOptions).not.toBe(DEFAULT_RUNNER_OPTIONS)
    expect(patch).not.toHaveProperty('accentColor')
    expect(patch).not.toHaveProperty('dataDirectory')
  })

  it('Proxy resets the plugin-process proxy only', () => {
    const patch = buildResetPatch('proxy')
    expect(patch).toEqual({ proxy: { ...DEFAULT_PROXY } })
    expect(patch?.proxy).not.toBe(DEFAULT_PROXY)
    expect(patch).not.toHaveProperty('registryProxy')
    expect(patch).not.toHaveProperty('dataDirectory')
  })

  it('About has nothing to reset', () => {
    expect(buildResetPatch('about')).toBeNull()
  })
})
