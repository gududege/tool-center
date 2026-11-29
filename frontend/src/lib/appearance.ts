/**
 * Single source of truth for appearance (accent color / font / font size / font weight) and its runtime application.
 *
 * How it is applied: write the values as CSS variables on <html>.
 * - --accent-primary / --accent-ring: light and dark sets; .dark rules select the dark version
 * - --app-font-sans / --app-font-mono: UI font and monospace font (RJSF forms are synced via
 *   ShadowFormHost's --app-* aliases)
 * - --app-font-weight: base body font weight
 * - html font-size: scales the whole site proportionally with "14 = current default body size" as the baseline
 *   (Tailwind uses rem, so font size changes also scale spacing to keep the layout aligned)
 */

export interface AccentColorPreset {
  id: string
  /** Representative color for the swatch dot (light mode primary) */
  swatch: string
  light: { primary: string; foreground: string; ring: string }
  dark: { primary: string; foreground: string; ring: string }
}

const WHITE = 'oklch(0.985 0 0)'
const INK = 'oklch(0.205 0 0)'

// Tailwind v4 oklch palette: 600 in light mode, 500 in dark mode.
// amber/yellow/lime and the green/cyan families in dark mode are brighter at 500, so use a dark foreground to keep contrast.
export const ACCENT_COLORS: AccentColorPreset[] = [
  {
    id: 'neutral',
    swatch: 'oklch(0.205 0 0)',
    light: { primary: 'oklch(0.205 0 0)', foreground: WHITE, ring: 'oklch(0.708 0 0)' },
    dark: { primary: 'oklch(0.922 0 0)', foreground: INK, ring: 'oklch(0.556 0 0)' },
  },
  {
    id: 'red',
    swatch: 'oklch(0.577 0.245 27.325)',
    light: { primary: 'oklch(0.577 0.245 27.325)', foreground: WHITE, ring: 'oklch(0.577 0.245 27.325)' },
    dark: { primary: 'oklch(0.637 0.237 25.331)', foreground: WHITE, ring: 'oklch(0.637 0.237 25.331)' },
  },
  {
    id: 'rose',
    swatch: 'oklch(0.586 0.253 17.585)',
    light: { primary: 'oklch(0.586 0.253 17.585)', foreground: WHITE, ring: 'oklch(0.586 0.253 17.585)' },
    dark: { primary: 'oklch(0.645 0.246 16.439)', foreground: WHITE, ring: 'oklch(0.645 0.246 16.439)' },
  },
  {
    id: 'orange',
    swatch: 'oklch(0.646 0.222 41.116)',
    light: { primary: 'oklch(0.646 0.222 41.116)', foreground: WHITE, ring: 'oklch(0.646 0.222 41.116)' },
    dark: { primary: 'oklch(0.705 0.213 47.604)', foreground: INK, ring: 'oklch(0.705 0.213 47.604)' },
  },
  {
    id: 'amber',
    swatch: 'oklch(0.666 0.179 58.318)',
    light: { primary: 'oklch(0.666 0.179 58.318)', foreground: INK, ring: 'oklch(0.666 0.179 58.318)' },
    dark: { primary: 'oklch(0.769 0.188 70.08)', foreground: INK, ring: 'oklch(0.769 0.188 70.08)' },
  },
  {
    id: 'yellow',
    swatch: 'oklch(0.681 0.162 75.834)',
    light: { primary: 'oklch(0.681 0.162 75.834)', foreground: INK, ring: 'oklch(0.681 0.162 75.834)' },
    dark: { primary: 'oklch(0.795 0.184 86.047)', foreground: INK, ring: 'oklch(0.795 0.184 86.047)' },
  },
  {
    id: 'lime',
    swatch: 'oklch(0.648 0.2 131.684)',
    light: { primary: 'oklch(0.648 0.2 131.684)', foreground: INK, ring: 'oklch(0.648 0.2 131.684)' },
    dark: { primary: 'oklch(0.768 0.233 130.85)', foreground: INK, ring: 'oklch(0.768 0.233 130.85)' },
  },
  {
    id: 'green',
    swatch: 'oklch(0.627 0.194 149.214)',
    light: { primary: 'oklch(0.627 0.194 149.214)', foreground: WHITE, ring: 'oklch(0.627 0.194 149.214)' },
    dark: { primary: 'oklch(0.723 0.219 149.579)', foreground: INK, ring: 'oklch(0.723 0.219 149.579)' },
  },
  {
    id: 'emerald',
    swatch: 'oklch(0.596 0.145 163.225)',
    light: { primary: 'oklch(0.596 0.145 163.225)', foreground: WHITE, ring: 'oklch(0.596 0.145 163.225)' },
    dark: { primary: 'oklch(0.696 0.17 162.48)', foreground: INK, ring: 'oklch(0.696 0.17 162.48)' },
  },
  {
    id: 'teal',
    swatch: 'oklch(0.6 0.118 184.704)',
    light: { primary: 'oklch(0.6 0.118 184.704)', foreground: WHITE, ring: 'oklch(0.6 0.118 184.704)' },
    dark: { primary: 'oklch(0.704 0.14 182.503)', foreground: INK, ring: 'oklch(0.704 0.14 182.503)' },
  },
  {
    id: 'cyan',
    swatch: 'oklch(0.609 0.126 221.723)',
    light: { primary: 'oklch(0.609 0.126 221.723)', foreground: WHITE, ring: 'oklch(0.609 0.126 221.723)' },
    dark: { primary: 'oklch(0.715 0.143 215.221)', foreground: INK, ring: 'oklch(0.715 0.143 215.221)' },
  },
  {
    id: 'sky',
    swatch: 'oklch(0.588 0.158 241.966)',
    light: { primary: 'oklch(0.588 0.158 241.966)', foreground: WHITE, ring: 'oklch(0.588 0.158 241.966)' },
    dark: { primary: 'oklch(0.685 0.169 237.323)', foreground: INK, ring: 'oklch(0.685 0.169 237.323)' },
  },
  {
    id: 'blue',
    swatch: 'oklch(0.546 0.245 262.881)',
    light: { primary: 'oklch(0.546 0.245 262.881)', foreground: WHITE, ring: 'oklch(0.546 0.245 262.881)' },
    dark: { primary: 'oklch(0.623 0.214 259.815)', foreground: WHITE, ring: 'oklch(0.623 0.214 259.815)' },
  },
  {
    id: 'indigo',
    swatch: 'oklch(0.511 0.262 276.966)',
    light: { primary: 'oklch(0.511 0.262 276.966)', foreground: WHITE, ring: 'oklch(0.511 0.262 276.966)' },
    dark: { primary: 'oklch(0.585 0.233 277.117)', foreground: WHITE, ring: 'oklch(0.585 0.233 277.117)' },
  },
  {
    id: 'violet',
    swatch: 'oklch(0.541 0.281 293.009)',
    light: { primary: 'oklch(0.541 0.281 293.009)', foreground: WHITE, ring: 'oklch(0.541 0.281 293.009)' },
    dark: { primary: 'oklch(0.606 0.25 292.717)', foreground: WHITE, ring: 'oklch(0.606 0.25 292.717)' },
  },
  {
    id: 'purple',
    swatch: 'oklch(0.558 0.288 302.321)',
    light: { primary: 'oklch(0.558 0.288 302.321)', foreground: WHITE, ring: 'oklch(0.558 0.288 302.321)' },
    dark: { primary: 'oklch(0.627 0.265 303.9)', foreground: WHITE, ring: 'oklch(0.627 0.265 303.9)' },
  },
  {
    id: 'fuchsia',
    swatch: 'oklch(0.591 0.293 322.896)',
    light: { primary: 'oklch(0.591 0.293 322.896)', foreground: WHITE, ring: 'oklch(0.591 0.293 322.896)' },
    dark: { primary: 'oklch(0.667 0.295 322.15)', foreground: WHITE, ring: 'oklch(0.667 0.295 322.15)' },
  },
  {
    id: 'pink',
    swatch: 'oklch(0.592 0.249 0.584)',
    light: { primary: 'oklch(0.592 0.249 0.584)', foreground: WHITE, ring: 'oklch(0.592 0.249 0.584)' },
    dark: { primary: 'oklch(0.656 0.241 354.308)', foreground: WHITE, ring: 'oklch(0.656 0.241 354.308)' },
  },
]

export interface SystemFontInfo {
  family: string
  monospace?: boolean
}

/** Default font bundled with the app (fontsource variable font) */
export const BUNDLED_INTERFACE_FONT = 'Geist'
export const BUNDLED_MONO_FONT = 'Geist Mono'

const GENERIC_SANS = 'ui-sans-serif, system-ui, sans-serif'
const GENERIC_MONO =
  'ui-monospace, SFMono-Regular, Menlo, Consolas, "Liberation Mono", monospace'

/** Older settings stored preset ids; map them to font family names here (backward compatible) */
const LEGACY_INTERFACE_FONTS: Record<string, string> = {
  geist: BUNDLED_INTERFACE_FONT,
  system: BUNDLED_INTERFACE_FONT,
  yahei: 'Microsoft YaHei UI',
}

const LEGACY_MONO_FONTS: Record<string, string> = {
  'geist-mono': BUNDLED_MONO_FONT,
  consolas: 'Consolas',
  cascadia: 'Cascadia Code',
  'system-mono': BUNDLED_MONO_FONT,
}

export function normalizeInterfaceFont(value: string | undefined): string {
  if (!value) return BUNDLED_INTERFACE_FONT
  return LEGACY_INTERFACE_FONTS[value] ?? value
}

export function normalizeMonoFont(value: string | undefined): string {
  if (!value) return BUNDLED_MONO_FONT
  return LEGACY_MONO_FONTS[value] ?? value
}

/** Family names may contain spaces/non-ASCII, so always wrap them in CSS quotes */
export function quoteFontFamily(family: string): string {
  const cleaned = family.trim().replace(/["\\]/g, '')
  if (!cleaned) return ''
  return `"${cleaned}"`
}

/** Build the CSS font-family stack: bundled fonts use their fontsource family name; system fonts get a generic fallback */
export function fontFamilyStack(family: string | undefined, kind: 'sans' | 'mono'): string {
  const mono = kind === 'mono'
  const normalized = mono ? normalizeMonoFont(family) : normalizeInterfaceFont(family)
  const generic = mono ? GENERIC_MONO : GENERIC_SANS

  if (mono && normalized === BUNDLED_MONO_FONT) {
    return `"Geist Mono Variable", ${generic}`
  }
  if (!mono && normalized === BUNDLED_INTERFACE_FONT) {
    return `"Geist Variable", ${generic}`
  }
  const quoted = quoteFontFamily(normalized)
  return quoted ? `${quoted}, ${generic}` : generic
}

export interface FontChoicesOptions {
  /** Keep only monospace fonts (Mono font dropdown) */
  monospace?: boolean
}

/**
 * Font dropdown options: bundled font first, then merge in system fonts.
 * The monospace list filters out proportional fonts; duplicate family names are removed (case-insensitive).
 */
export function buildFontChoices(
  fonts: SystemFontInfo[],
  options: FontChoicesOptions = {},
): SystemFontInfo[] {
  const bundled: SystemFontInfo = options.monospace
    ? { family: BUNDLED_MONO_FONT, monospace: true }
    : { family: BUNDLED_INTERFACE_FONT, monospace: false }

  const seen = new Set([bundled.family.toLowerCase()])
  const out: SystemFontInfo[] = [bundled]
  for (const font of fonts) {
    const family = font?.family?.trim()
    if (!family) continue
    if (options.monospace && !font.monospace) continue
    const key = family.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    out.push({ family, monospace: font.monospace })
  }
  return out
}

export const FONT_WEIGHTS = [
  { id: 'light', value: 300 },
  { id: 'normal', value: 400 },
  { id: 'semibold', value: 600 },
  { id: 'bold', value: 700 },
] as const

export const MIN_FONT_SIZE = 10
export const MAX_FONT_SIZE = 24
export const DEFAULT_FONT_SIZE = 14

export const DEFAULT_APPEARANCE = {
  accentColor: 'neutral',
  fontFamily: BUNDLED_INTERFACE_FONT,
  monoFontFamily: BUNDLED_MONO_FONT,
  fontSize: DEFAULT_FONT_SIZE,
  fontWeight: 400,
} as const

export interface AppearanceSettings {
  accentColor?: string
  fontFamily?: string
  monoFontFamily?: string
  fontSize?: number
  fontWeight?: number
}

export function clampFontSize(size: number | undefined): number {
  if (!size || Number.isNaN(size)) return DEFAULT_FONT_SIZE
  return Math.min(MAX_FONT_SIZE, Math.max(MIN_FONT_SIZE, Math.round(size)))
}

export function resolveAccent(id: string | undefined): AccentColorPreset {
  return ACCENT_COLORS.find((c) => c.id === id) ?? ACCENT_COLORS[0]
}

export function resolveFontStack(id: string | undefined): string {
  return fontFamilyStack(id, 'sans')
}

export function resolveMonoStack(id: string | undefined): string {
  return fontFamilyStack(id, 'mono')
}

export function resolveFontWeight(value: number | undefined): number {
  return FONT_WEIGHTS.some((w) => w.value === value) ? (value as number) : 400
}

/**
 * Write the appearance settings into CSS variables on <html>.
 * Preview and persistence share this function: preview passes merged temporary values; rollback just passes the persisted values back.
 *
 * On font permissions: the system font list is enumerated by the Go backend, and the frontend only writes family names into
 * font-family. Rendering CSS with "installed fonts" in Chromium/WebView2 does not require the
 * Local Font Access permission (this app does not call queryLocalFonts), so no permission prompt is
 * needed; when a family name does not exist the browser automatically falls back to the generic font stack.
 */
export function applyAppearance(settings: AppearanceSettings | null | undefined): void {
  const root = document.documentElement
  const accent = resolveAccent(settings?.accentColor)

  root.style.setProperty('--accent-primary', accent.light.primary)
  root.style.setProperty('--accent-primary-foreground', accent.light.foreground)
  root.style.setProperty('--accent-ring', accent.light.ring)
  root.style.setProperty('--accent-primary-dark', accent.dark.primary)
  root.style.setProperty('--accent-primary-foreground-dark', accent.dark.foreground)
  root.style.setProperty('--accent-ring-dark', accent.dark.ring)

  root.style.setProperty('--app-font-sans', resolveFontStack(settings?.fontFamily))
  root.style.setProperty('--app-font-mono', resolveMonoStack(settings?.monoFontFamily))
  root.style.setProperty('--app-font-weight', String(resolveFontWeight(settings?.fontWeight)))

  // Font size is based on "14 = current default body size": root defaults to 16px, so 14 → 16px.
  const size = clampFontSize(settings?.fontSize)
  root.style.fontSize = `${(16 * size) / DEFAULT_FONT_SIZE}px`
}
