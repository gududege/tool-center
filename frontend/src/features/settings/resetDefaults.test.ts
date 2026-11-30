import { describe, expect, it } from 'vitest'
import { buildResetPatch } from './resetDefaults'
import { DEFAULT_APPEARANCE } from '../../lib/appearance'
import { DEFAULT_PROXY } from '../proxy/proxySchema'
import {
  DEFAULT_PLUGIN_DIRECTORY,
  DEFAULT_REGISTRY_DIRECTORY,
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
    expect(patch).not.toHaveProperty('registryDirectory')
    expect(patch).not.toHaveProperty('runnerPaths')
    expect(patch).not.toHaveProperty('runnerOptions')
  })

  it('Plugins resets the plugin and registry directories', () => {
    expect(buildResetPatch('plugins')).toEqual({
      pluginDirectory: DEFAULT_PLUGIN_DIRECTORY,
      registryDirectory: DEFAULT_REGISTRY_DIRECTORY,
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

  it('Proxy resets the plugin-process proxy only', () => {
    const patch = buildResetPatch('proxy')
    expect(patch).toEqual({ proxy: { ...DEFAULT_PROXY } })
    expect(patch?.proxy).not.toBe(DEFAULT_PROXY)
    expect(patch).not.toHaveProperty('registryProxy')
    expect(patch).not.toHaveProperty('pluginDirectory')
  })

  it('About has nothing to reset', () => {
    expect(buildResetPatch('about')).toBeNull()
  })
})
