import { describe, expect, it } from 'vitest'
import { buildResetPatch } from './resetDefaults'
import { DEFAULT_APPEARANCE } from '../../lib/appearance'
import {
  DEFAULT_PLUGIN_DIRECTORY,
  DEFAULT_RUNNER_OPTIONS,
  DEFAULT_RUNNER_PATHS,
} from './settingsSchema'

describe('buildResetPatch', () => {
  it('General resets only appearance fields, leaving plugin directory and interpreter config untouched', () => {
    const patch = buildResetPatch('general')
    expect(patch).toEqual({
      accentColor: DEFAULT_APPEARANCE.accentColor,
      fontFamily: DEFAULT_APPEARANCE.fontFamily,
      monoFontFamily: DEFAULT_APPEARANCE.monoFontFamily,
      fontSize: DEFAULT_APPEARANCE.fontSize,
      fontWeight: DEFAULT_APPEARANCE.fontWeight,
    })
    expect(patch).not.toHaveProperty('pluginDirectory')
    expect(patch).not.toHaveProperty('runnerPaths')
    expect(patch).not.toHaveProperty('runnerOptions')
  })

  it('Plugins resets only the plugin directory', () => {
    expect(buildResetPatch('plugins')).toEqual({
      pluginDirectory: DEFAULT_PLUGIN_DIRECTORY,
    })
  })

  it('Interpreter resets the runner maps and uses independent copies', () => {
    const patch = buildResetPatch('interpreter')
    expect(patch?.runnerPaths).toEqual(DEFAULT_RUNNER_PATHS)
    expect(patch?.runnerOptions).toEqual(DEFAULT_RUNNER_OPTIONS)
    expect(patch?.runnerPaths).not.toBe(DEFAULT_RUNNER_PATHS)
    expect(patch?.runnerOptions).not.toBe(DEFAULT_RUNNER_OPTIONS)
    expect(patch).not.toHaveProperty('accentColor')
    expect(patch).not.toHaveProperty('pluginDirectory')
  })

  it('About has nothing to reset', () => {
    expect(buildResetPatch('about')).toBeNull()
  })
})
