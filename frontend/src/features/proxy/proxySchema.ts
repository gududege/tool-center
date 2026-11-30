import type { UiSchema } from '@rjsf/utils'
import type {
  ProxyMode,
  ProxyProtocol,
  ProxySettingsDto,
  RegistryProxyMode,
  RegistryProxySettingsDto,
  SettingsDto,
} from '../../types'

type TranslateFn = (key: string) => string
const _ = (t: TranslateFn | undefined, key: string, fallback: string) => t?.(key) ?? fallback

/** Built-in GitHub mirror prefixes. Keep in sync with settings.DefaultGitHubPrefixes on the Go side. */
export const DEFAULT_GITHUB_PREFIXES = [
  'https://gh-proxy.com/',
  'https://ghfast.top/',
  'https://fastgit.cc/',
]

export const DEFAULT_PROXY_PORT = 8080
export const PROXY_PROTOCOLS: ProxyProtocol[] = ['http', 'https', 'socks5']

export const DEFAULT_PROXY: ProxySettingsDto = {
  mode: 'none',
  protocol: 'http',
  host: '',
  port: DEFAULT_PROXY_PORT,
  username: '',
  password: '',
}

export const DEFAULT_REGISTRY_PROXY: RegistryProxySettingsDto = {
  mode: 'none',
  githubPrefixes: [...DEFAULT_GITHUB_PREFIXES],
  protocol: 'http',
  host: '',
  port: DEFAULT_PROXY_PORT,
  username: '',
  password: '',
}

function proxyFields(source: ProxySettingsDto | RegistryProxySettingsDto | undefined) {
  return {
    protocol: (source?.protocol ?? 'http') as ProxyProtocol,
    host: source?.host ?? '',
    port: Number(source?.port) || DEFAULT_PROXY_PORT,
    username: source?.username ?? '',
    password: source?.password ?? '',
  }
}

/**
 * Initial form data for the plugin-process proxy. Every field is filled explicitly: ShadowFormHost
 * uses emptyObjectFields: 'skipDefaults', so defaults from conditionally revealed branches are not
 * injected by RJSF.
 */
export function initProxyData(settings: SettingsDto | null | undefined): Record<string, unknown> {
  return {
    mode: (settings?.proxy?.mode ?? 'none') as ProxyMode,
    ...proxyFields(settings?.proxy),
  }
}

/** Initial form data for the registry proxy, including the ordered GitHub prefix list. */
export function initRegistryProxyData(
  settings: SettingsDto | null | undefined,
): Record<string, unknown> {
  const prefixes = settings?.registryProxy?.githubPrefixes
  return {
    mode: (settings?.registryProxy?.mode ?? 'none') as RegistryProxyMode,
    githubPrefixes:
      Array.isArray(prefixes) && prefixes.length > 0 ? [...prefixes] : [...DEFAULT_GITHUB_PREFIXES],
    ...proxyFields(settings?.registryProxy),
  }
}

interface ProxySchemaOptions {
  github: boolean
}

/**
 * RJSF schema for the proxy form. The mode is a single-select enum; `if/then` branches add the
 * GitHub prefix list or the custom proxy fields only when that mode is selected. ShadowFormHost's
 * Ajv2020 validator supports if/then natively.
 */
export function getProxySchema(
  t: TranslateFn | undefined,
  options: ProxySchemaOptions,
): Record<string, any> {
  const modes: string[] = options.github
    ? ['none', 'github', 'system', 'custom']
    : ['none', 'system', 'custom']

  // RJSF resolves a single if/then/else per schema node (an `if` nested directly inside `allOf` is
  // not resolved), so the two conditional groups are chained: GitHub first, custom in the else.
  const githubBranch = {
    properties: {
      githubPrefixes: {
        type: 'array',
        title: _(
          t,
          'settings.fields.github_prefixes',
          'GitHub proxy prefixes',
        ),
        description: _(
          t,
          'settings.desc.github_prefixes',
          'Tried from top to bottom; the first mirror that works is used. Only GitHub URLs are rewritten. Drag rows to change the order.',
        ),
        items: { type: 'string' },
        minItems: 1,
      },
    },
    required: ['githubPrefixes'],
  }

  const customBranch = {
    properties: {
      protocol: {
        type: 'string',
        title: _(t, 'settings.fields.proxy_protocol', 'Protocol'),
        enum: PROXY_PROTOCOLS,
        default: 'http',
      },
      host: {
        type: 'string',
        title: _(t, 'settings.fields.proxy_host', 'Host'),
        minLength: 1,
      },
      port: {
        type: 'integer',
        title: _(t, 'settings.fields.proxy_port', 'Port'),
        minimum: 1,
        maximum: 65535,
        default: DEFAULT_PROXY_PORT,
      },
      username: {
        type: 'string',
        title: _(t, 'settings.fields.proxy_username', 'Username (optional)'),
      },
      password: {
        type: 'string',
        title: _(t, 'settings.fields.proxy_password', 'password (optional)'),
      },
    },
    required: ['protocol', 'host', 'port'],
  }

  const modeProperty = {
    type: 'string',
    title: _(t, 'settings.fields.proxy_mode', 'Proxy mode'),
    description: options.github
      ? _(
          t,
          'settings.desc.registry_proxy_mode',
          'Applies to registry, manifest and plugin downloads. System proxy reads the OS settings; PAC scripts are not supported (direct connection).',
        )
      : _(
          t,
          'settings.desc.proxy_mode',
          'Injected into plugin processes as HTTP_PROXY/HTTPS_PROXY/ALL_PROXY. Only tools that read those variables use it. System proxy reads the OS settings; PAC scripts are not supported.',
        ),
    enum: modes,
    default: 'none',
  }

  const schema: Record<string, any> = {
    type: 'object',
    properties: { mode: modeProperty },
  }
  const customCondition = {
    properties: { mode: { const: 'custom' } },
    required: ['mode'],
  }

  if (options.github) {
    schema.if = { properties: { mode: { const: 'github' } }, required: ['mode'] }
    schema.then = githubBranch
    schema.else = { if: customCondition, then: customBranch }
  } else {
    schema.if = customCondition
    schema.then = customBranch
  }
  return schema
}

/** UI schema for the proxy form (shared by Settings and Plugins Manager). */
export function getProxyUiSchema(t: TranslateFn | undefined, options: ProxySchemaOptions): UiSchema {
  const modeLabels = options.github
    ? ['none', 'github', 'system', 'custom'].map((mode) => t?.(`proxy.mode.${mode}`) ?? mode)
    : ['none', 'system', 'custom'].map((mode) => t?.(`proxy.mode.${mode}`) ?? mode)

  return {
    'ui:groups': [
      { label: _(t, 'settings.groups.proxy', 'Proxy'), fields: ['mode'] },
      { label: '', fields: ['githubPrefixes'] },
      { label: '', fields: ['protocol', 'host', 'port', 'username', 'password'] },
    ],
    mode: {
      'ui:widget': 'choiceChips',
      'ui:enumNames': modeLabels,
    },
    githubPrefixes: {
      'ui:field': 'proxyPrefixList',
    },
    password: {
      'ui:inputType': 'password',
    },
  } as UiSchema
}

/** Normalizes a prefix list: trims, adds the trailing slash and removes duplicates in place. */
export function normalizePrefixes(prefixes: string[] | undefined): string[] {
  const out: string[] = []
  const seen = new Set<string>()
  for (const raw of prefixes ?? []) {
    const value = String(raw ?? '').trim()
    if (!value) continue
    const withSlash = value.endsWith('/') ? value : `${value}/`
    if (seen.has(withSlash)) continue
    seen.add(withSlash)
    out.push(withSlash)
  }
  return out
}

/** Reads the form data back into a ProxySettingsDto (trimmed, with defaults filled in). */
export function readProxyData(data: Record<string, unknown>): ProxySettingsDto {
  return {
    mode: (data.mode as ProxyMode) ?? 'none',
    protocol: (data.protocol as ProxyProtocol) || 'http',
    host: String(data.host ?? '').trim(),
    port: Number(data.port) || DEFAULT_PROXY_PORT,
    username: String(data.username ?? '').trim(),
    password: String(data.password ?? ''),
  }
}

/**
 * Merges a new RJSF form value into the previous one.
 *
 * RJSF prunes fields that disappear from the resolved schema when the mode switches (the `if/then`
 * branch changes), so a plain replacement would lose the custom connection fields and the prefix
 * list on every mode change. Fields missing from `next` therefore keep their previous value. When
 * GitHub mode is entered, an empty list is seeded from the previous list (or the defaults); deleting
 * the last prefix while already in GitHub mode keeps the empty list so validation can report it.
 */
export function mergeProxyFormData(
  previous: Record<string, unknown>,
  next: Record<string, unknown>,
): Record<string, unknown> {
  const merged = { ...previous, ...next }
  const enteringGitHub = merged.mode === 'github' && previous.mode !== 'github'
  const emptyList = !Array.isArray(merged.githubPrefixes) || merged.githubPrefixes.length === 0
  if (enteringGitHub && emptyList) {
    const kept = previous.githubPrefixes
    merged.githubPrefixes =
      Array.isArray(kept) && kept.length > 0 ? kept : [...DEFAULT_GITHUB_PREFIXES]
  }
  return merged
}

/** Reads the form data back into a RegistryProxySettingsDto. */
export function readRegistryProxyData(
  data: Record<string, unknown>,
): RegistryProxySettingsDto {
  return {
    ...readProxyData(data),
    mode: ((data.mode as RegistryProxyMode) ?? 'none') as RegistryProxyMode,
    githubPrefixes: normalizePrefixes(data.githubPrefixes as string[] | undefined),
  }
}
