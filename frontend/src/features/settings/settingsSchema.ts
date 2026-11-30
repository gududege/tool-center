import type { UiSchema } from '@rjsf/utils'
import {
  ACCENT_COLORS,
  FONT_WEIGHTS,
  MAX_FONT_SIZE,
  MIN_FONT_SIZE,
  type SystemFontInfo,
} from '../../lib/appearance'

type TranslateFn = (key: string) => string

const _ = (t: TranslateFn | undefined, key: string, fallback: string) => t?.(key) ?? fallback

/** Interpreters supported by the settings page (order matches the card order in the Interpreter tab) */
export const INTERPRETERS = [
  { id: 'cmd', label: 'CMD' },
  { id: 'bat', label: 'BAT' },
  { id: 'powershell', label: 'PowerShell' },
  { id: 'sh', label: 'Shell' },
  { id: 'python', label: 'Python' },
  { id: 'nodejs', label: 'Node.js' },
] as const

/** Keep in sync with settings.DefaultSettings on the Go side */
export const DEFAULT_RUNNER_PATHS: Record<string, string> = {
  cmd: 'cmd',
  bat: 'cmd',
  powershell: 'powershell',
  sh: 'bash',
  python: 'python',
  nodejs: 'node',
}

export const DEFAULT_RUNNER_OPTIONS: Record<string, string> = {
  cmd: '/C',
  bat: '/C',
  powershell: '-ExecutionPolicy Bypass -File',
}

export const DEFAULT_PLUGIN_DIRECTORY = './plugins'
export const DEFAULT_REGISTRY_DIRECTORY = './registry'

/** General tab schema: appearance (accent color / font / font size / font weight) */
export function getGeneralSchema(t?: TranslateFn) {
  return {
    type: 'object' as const,
    properties: {
      accentColor: {
        type: 'string' as const,
        title: _(t, 'settings.fields.accent_color', 'Accent color'),
        description: _(
          t,
          'settings.desc.accent_color',
          'Highlight color used by buttons, switches, sliders and focus rings.',
        ),
        enum: ACCENT_COLORS.map((c) => c.id),
      },
      fontFamily: {
        type: 'string' as const,
        title: _(t, 'settings.fields.font_family', 'Interface font'),
        description: _(
          t,
          'settings.desc.font_family',
          'Font used by the app interface and plugin forms.',
        ),
      },
      monoFontFamily: {
        type: 'string' as const,
        title: _(t, 'settings.fields.mono_font_family', 'Mono font'),
        description: _(
          t,
          'settings.desc.mono_font_family',
          'Monospace font used by logs, command previews and code. Only monospaced fonts are listed.',
        ),
      },
      fontSize: {
        type: 'integer' as const,
        title: _(t, 'settings.fields.font_size', 'Font size'),
        description: _(
          t,
          'settings.desc.font_size',
          'Base text size in px (10–24). The whole UI scales proportionally.',
        ),
        minimum: MIN_FONT_SIZE,
        maximum: MAX_FONT_SIZE,
        default: 14,
      },
      fontWeight: {
        type: 'integer' as const,
        title: _(t, 'settings.fields.font_weight', 'Font weight'),
        description: _(
          t,
          'settings.desc.font_weight',
          'Base weight of normal text (headings keep their own weight).',
        ),
        enum: FONT_WEIGHTS.map((w) => w.value),
        default: 400,
      },
    },
  }
}

/** Plugins tab schema: the plugin directory (where plugins are installed) and the registry directory */
export function getPluginsSchema(t?: TranslateFn) {
  return {
    type: 'object' as const,
    properties: {
      pluginDirectory: {
        type: 'string' as const,
        title: _(t, 'settings.fields.plugin_directory', 'Plugin directory'),
        description: _(
          t,
          'settings.desc.plugin_directory',
          'Directory scanned for plugins. Relative paths resolve against the app working directory.',
        ),
      },
      registryDirectory: {
        type: 'string' as const,
        title: _(t, 'settings.fields.registry_directory', 'Registry directory'),
        description: _(
          t,
          'settings.desc.registry_directory',
          'Directory scanned recursively for registry.json files. Relative paths resolve against the app working directory.',
        ),
      },
    },
  }
}

/**
 * Interpreter tab schema: one group per interpreter (path + arguments).
 * Fields are flattened and then grouped via ui:groups so BorderedObjectFieldTemplate renders them as cards.
 */
export function getInterpreterSchema(t?: TranslateFn) {
  const pathTitle = _(t, 'settings.fields.interpreter_path', 'Executable path')
  const optionsTitle = _(t, 'settings.fields.interpreter_options', 'Arguments')
  const pathDesc = _(
    t,
    'settings.desc.interpreter_path',
    'Path or command name of the interpreter used to run this script type.',
  )
  const optionsDesc = _(
    t,
    'settings.desc.interpreter_options',
    'Arguments inserted between the interpreter and the target script.',
  )

  const properties: Record<string, object> = {}
  for (const it of INTERPRETERS) {
    properties[`${it.id}Path`] = {
      type: 'string' as const,
      title: pathTitle,
      description: pathDesc,
    }
    properties[`${it.id}Options`] = {
      type: 'string' as const,
      title: optionsTitle,
      description: optionsDesc,
    }
  }

  return { type: 'object' as const, properties }
}

export interface PreviewCallbacks {
  onPreview: (patch: Record<string, unknown>) => void
  onPreviewEnd: () => void
}

export interface FontChoices {
  /** Interface font choices (built-in Geist + all system fonts) */
  interfaceFonts: SystemFontInfo[]
  /** Monospace font choices (built-in Geist Mono + system monospace fonts) */
  monospaceFonts: SystemFontInfo[]
}

/**
 * General tab uiSchema: custom widgets (color palette / font dropdown / weight chips / font size input).
 * Clicking an option triggers a live preview via formData changes; font size input previews after a 1s debounce or on blur.
 */
export function buildGeneralUiSchema(
  t: TranslateFn | undefined,
  fonts: FontChoices,
  cb: PreviewCallbacks,
): UiSchema {
  const accentLabels = Object.fromEntries(
    ACCENT_COLORS.map((c) => [c.id, _(t, `settings.accent.${c.id}`, c.id)]),
  )
  const weightStyles = Object.fromEntries(
    FONT_WEIGHTS.map((w) => [
      String(w.value),
      { fontWeight: w.value, label: _(t, `settings.weight.${w.id}`, w.id) },
    ]),
  )
  const searchPlaceholder = _(t, 'settings.font.search', 'Search fonts…')
  const emptyText = _(t, 'settings.font.no_results', 'No matching fonts')

  return {
    'ui:groups': [
      {
        label: _(t, 'settings.groups.appearance', 'Appearance'),
        fields: ['accentColor', 'fontFamily', 'monoFontFamily', 'fontSize', 'fontWeight'],
      },
    ],
    accentColor: {
      'ui:widget': 'colorSwatches',
      'ui:options': {
        labels: accentLabels,
      },
    },
    fontFamily: {
      'ui:widget': 'fontSelect',
      'ui:options': {
        fonts: fonts.interfaceFonts,
        searchPlaceholder,
        emptyText,
      },
    },
    monoFontFamily: {
      'ui:widget': 'fontSelect',
      'ui:options': {
        fonts: fonts.monospaceFonts,
        searchPlaceholder,
        emptyText,
      },
    },
    fontSize: {
      'ui:widget': 'fontSizeInput',
      'ui:options': {
        onPreview: (v: unknown) => cb.onPreview({ fontSize: v }),
        onPreviewEnd: cb.onPreviewEnd,
      },
    },
    fontWeight: {
      'ui:widget': 'choiceChips',
      'ui:options': {
        chipInfo: weightStyles,
      },
    },
  }
}

/**
 * Plugins tab uiSchema: a single card with no group heading.
 * For empty-label groups, BorderedObjectFieldTemplate renders only the card, without an h3.
 */
export const PLUGINS_UI_SCHEMA: UiSchema = {
  'ui:groups': [{ label: '', fields: ['pluginDirectory', 'registryDirectory'] }],
  pluginDirectory: {
    'ui:widget': 'folderPicker',
  },
  registryDirectory: {
    'ui:widget': 'folderPicker',
  },
}

export function buildInterpreterUiSchema(t: TranslateFn | undefined): UiSchema {
  void t
  return {
    'ui:groups': INTERPRETERS.map((it) => ({
      label: it.label,
      fields: [`${it.id}Path`, `${it.id}Options`],
    })),
  }
}
