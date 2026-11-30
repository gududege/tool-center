import { describe, expect, it } from 'vitest'
import {
  DEFAULT_GITHUB_PREFIXES,
  DEFAULT_PROXY,
  DEFAULT_PROXY_PORT,
  getProxySchema,
  initProxyData,
  initRegistryProxyData,
  mergeProxyFormData,
  normalizePrefixes,
  readProxyData,
  readRegistryProxyData,
} from './proxySchema'

describe('normalizePrefixes', () => {
  it('trims, adds the trailing slash and removes duplicates keeping the order', () => {
    expect(
      normalizePrefixes([
        ' https://a.example ',
        'https://b.example/',
        'https://a.example',
        '',
      ]),
    ).toEqual(['https://a.example/', 'https://b.example/'])
  })

  it('returns an empty list for undefined input', () => {
    expect(normalizePrefixes(undefined)).toEqual([])
  })
})

describe('readProxyData', () => {
  it('trims text fields and falls back to the default protocol and port', () => {
    expect(
      readProxyData({
        mode: 'custom',
        protocol: '',
        host: ' 10.0.0.1 ',
        port: 0,
        username: ' user ',
      }),
    ).toEqual({
      mode: 'custom',
      protocol: 'http',
      host: '10.0.0.1',
      port: DEFAULT_PROXY_PORT,
      username: 'user',
      password: '',
    })
  })

  it('keeps a numeric port and the password value', () => {
    const data = readProxyData({ mode: 'custom', protocol: 'socks5', host: '127.0.0.1', port: 1080, password: 'secret' })
    expect(data.port).toBe(1080)
    expect(data.password).toBe('secret')
  })
})

describe('readRegistryProxyData', () => {
  it('normalizes the prefix list and keeps the GitHub mode', () => {
    const data = readRegistryProxyData({
      mode: 'github',
      githubPrefixes: ['https://gh-proxy.com', 'https://gh-proxy.com/'],
    })
    expect(data.mode).toBe('github')
    expect(data.githubPrefixes).toEqual(['https://gh-proxy.com/'])
  })
})

describe('initial form data', () => {
  it('fills every proxy field explicitly', () => {
    expect(initProxyData(null)).toEqual({
      mode: 'none',
      protocol: 'http',
      host: '',
      port: DEFAULT_PROXY_PORT,
      username: '',
      password: '',
    })
  })

  it('seeds the registry proxy with the default GitHub prefixes', () => {
    const data = initRegistryProxyData(null)
    expect(data.mode).toBe('none')
    expect(data.githubPrefixes).toEqual([...DEFAULT_GITHUB_PREFIXES])
    expect(data.port).toBe(DEFAULT_PROXY_PORT)
  })

  it('uses the stored values when present', () => {
    const data = initRegistryProxyData({
      pluginDirectory: '',
      registryDirectory: '',
      sidebarCollapsed: false,
      sidebarSize: 0,
      bottomPanelSize: 0,
      bottomTab: '',
      registryProxy: {
        mode: 'custom',
        githubPrefixes: ['https://mirror.example/'],
        protocol: 'socks5',
        host: '127.0.0.1',
        port: 1080,
      },
    })
    expect(data.mode).toBe('custom')
    expect(data.githubPrefixes).toEqual(['https://mirror.example/'])
    expect(data.protocol).toBe('socks5')
    expect(data.port).toBe(1080)
  })
})

describe('getProxySchema', () => {
  it('offers four modes with GitHub support and three without', () => {
    const withGithub = getProxySchema(undefined, { github: true })
    expect(withGithub.properties.mode.enum).toEqual(['none', 'github', 'system', 'custom'])
    expect(withGithub.then.properties.githubPrefixes).toBeTruthy()
    expect(withGithub.else.then.properties.protocol).toBeTruthy()

    const withoutGithub = getProxySchema(undefined, { github: false })
    expect(withoutGithub.properties.mode.enum).toEqual(['none', 'system', 'custom'])
    expect(withoutGithub.if.properties.mode.const).toBe('custom')
    expect(withoutGithub.then.properties.githubPrefixes).toBeUndefined()
  })

  it('requires a non-empty prefix list and custom connection fields', () => {
    const schema = getProxySchema(undefined, { github: true })
    expect(schema.then.required).toContain('githubPrefixes')
    expect(schema.then.properties.githubPrefixes.minItems).toBe(1)

    const customBranch = schema.else.then
    expect(customBranch.required).toEqual(['protocol', 'host', 'port'])
    expect(customBranch.properties.port.minimum).toBe(1)
    expect(customBranch.properties.port.maximum).toBe(65535)
  })
})

describe('mergeProxyFormData', () => {
  it('keeps the prefix list when RJSF prunes it on a mode switch', () => {
    const previous = {
      mode: 'none',
      githubPrefixes: ['https://mirror.example/'],
      host: '10.0.0.1',
    }
    const merged = mergeProxyFormData(previous, { mode: 'github' })
    expect(merged.mode).toBe('github')
    expect(merged.githubPrefixes).toEqual(['https://mirror.example/'])
    expect(merged.host).toBe('10.0.0.1')
  })

  it('seeds the default prefixes when GitHub mode is entered without a previous list', () => {
    const merged = mergeProxyFormData({ mode: 'none' }, { mode: 'github' })
    expect(merged.githubPrefixes).toEqual([...DEFAULT_GITHUB_PREFIXES])
  })

  it('keeps an explicitly emptied list so validation can report it', () => {
    const merged = mergeProxyFormData(
      { mode: 'github', githubPrefixes: ['https://mirror.example/'] },
      { mode: 'github', githubPrefixes: [] },
    )
    expect(merged.githubPrefixes).toEqual([])
  })
})

describe('DEFAULT_PROXY', () => {
  it('starts in no-proxy mode', () => {
    expect(DEFAULT_PROXY.mode).toBe('none')
    expect(DEFAULT_PROXY.port).toBe(DEFAULT_PROXY_PORT)
  })
})
