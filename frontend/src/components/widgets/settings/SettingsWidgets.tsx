import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import type { CSSProperties, KeyboardEvent as ReactKeyboardEvent } from 'react'
import { ACCENT_COLORS, quoteFontFamily, type SystemFontInfo } from '../../../lib/appearance'

/**
 * Custom RJSF widgets for the settings page (rendered inside RJSF's Shadow DOM).
 *
 * Note: shadcn component styles from the main document cannot cross into the shadow root, so everything here uses native elements +
 * inline styles (colors reference the token variables already present in the shadow), with no reliance on class names.
 * Interaction convention: clicking an option selects it and previews live (no hover preview anymore); font size input
 * applies the preview only after 1s without typing, on blur, or on Enter.
 */

/** Preview debounce for the font size input: apply only after 1s without typing */
const FONT_SIZE_PREVIEW_DELAY_MS = 1000

// Whether the overlay in the settings dialog (the font dropdown) is open. Radix Dialog handles Escape on the document's
// capture phase, so stopPropagation inside the shadow cannot block it; SettingsPage queries this flag in
// onEscapeKeyDown to decide whether to allow closing the dialog.
let overlayOpenCount = 0

export function isSettingsOverlayOpen(): boolean {
  return overlayOpenCount > 0
}

interface WidgetOptions {
  labels?: Record<string, string>
  chipInfo?: Record<string, { fontFamily?: string; fontWeight?: number; label?: string }>
  onPreview?: (v: unknown) => void
  onPreviewEnd?: () => void
  /** Candidate fonts for FontSelectWidget (already filtered by UI font/monospace font) */
  fonts?: SystemFontInfo[]
  searchPlaceholder?: string
  emptyText?: string
}

interface WidgetProps {
  value?: unknown
  onChange: (v: unknown) => void
  options?: WidgetOptions
  schema?: { minimum?: number; maximum?: number }
}

/** Accent color swatches: click to select (selection previews live via formData changes) */
export function ColorSwatchesWidget(props: WidgetProps) {
  const { value, onChange, options } = props

  return (
    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }} role="radiogroup" aria-label="accent color">
      {ACCENT_COLORS.map((c) => {
        const selected = value === c.id
        const label = options?.labels?.[c.id] ?? c.id
        return (
          <button
            key={c.id}
            type="button"
            role="radio"
            aria-checked={selected}
            aria-label={label}
            title={label}
            onClick={() => onChange(c.id)}
            style={{
              width: 26,
              height: 26,
              borderRadius: 9999,
              border: 'none',
              cursor: 'pointer',
              background: c.swatch,
              outline: selected ? '2px solid var(--foreground)' : '2px solid transparent',
              outlineOffset: 2,
              boxShadow: 'inset 0 0 0 1px color-mix(in oklch, var(--foreground) 18%, transparent)',
              transition: 'outline-color 120ms, transform 120ms',
            }}
          />
        )
      })}
    </div>
  )
}

interface EnumOption {
  label?: string
  value: unknown
}

/** Generic option chips (currently used for font weight): click to select */
export function ChoiceChipsWidget(
  props: WidgetProps & { options?: WidgetOptions & { enumOptions?: EnumOption[] } },
) {
  const { value, onChange } = props
  const options = props.options
  const enumOptions = options?.enumOptions ?? []

  return (
    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }} role="radiogroup">
      {enumOptions.map((o) => {
        const selected = value === o.value
        const info = options?.chipInfo?.[String(o.value)]
        const label = info?.label ?? o.label ?? String(o.value)
        const style: CSSProperties = {
          padding: '5px 10px',
          borderRadius: 8,
          cursor: 'pointer',
          fontSize: 12,
          lineHeight: 1.4,
          border: `1px solid ${selected ? 'var(--primary)' : 'var(--border)'}`,
          background: selected ? 'var(--primary)' : 'transparent',
          color: selected ? 'var(--primary-foreground)' : 'var(--foreground)',
          transition: 'background-color 120ms, border-color 120ms',
        }
        if (info?.fontFamily) style.fontFamily = info.fontFamily
        if (info?.fontWeight) style.fontWeight = info.fontWeight

        return (
          <button
            key={String(o.value)}
            type="button"
            role="radio"
            aria-checked={selected}
            onClick={() => onChange(o.value)}
            style={style}
          >
            {label}
          </button>
        )
      })}
    </div>
  )
}

interface MenuState {
  top: number
  left: number
  width: number
  maxHeight: number
  ready: boolean
  openUp: boolean
  anchorTop: number
  anchorBottom: number
  anchorLeft: number
}

/**
 * Font dropdown: lists installed system fonts (options rendered in their own font), supports search.
 *
 * The menu uses position: fixed to escape clipping by the Tab content scroll container. Radix Dialog's
 * translate changes the containing block of fixed children, so render once at (0,0), measure
 * the actual origin, then convert viewport coordinates to CSS coordinates (to avoid a misplaced menu).
 */
export function FontSelectWidget(props: WidgetProps) {
  const { value, onChange, options } = props
  const family = typeof value === 'string' ? value : ''
  const fonts = options?.fonts ?? []

  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [hovered, setHovered] = useState(-1)
  const [menu, setMenu] = useState<MenuState | null>(null)

  const rootRef = useRef<HTMLDivElement | null>(null)
  const buttonRef = useRef<HTMLButtonElement | null>(null)
  const inputRef = useRef<HTMLInputElement | null>(null)
  const menuRef = useRef<HTMLDivElement | null>(null)

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return fonts
    return fonts.filter((f) => f.family.toLowerCase().includes(q))
  }, [fonts, query])

  const close = () => {
    setOpen(false)
    setMenu(null)
    setQuery('')
    setHovered(-1)
  }

  const openMenu = () => {
    const btn = buttonRef.current
    if (!btn) return
    const rect = btn.getBoundingClientRect()
    const spaceBelow = window.innerHeight - rect.bottom - 10
    const spaceAbove = rect.top - 10
    const openUp = spaceBelow < 240 && spaceAbove > spaceBelow
    const maxHeight = Math.min(320, Math.max(160, openUp ? spaceAbove : spaceBelow))
    setMenu({
      top: 0,
      left: 0,
      width: Math.max(rect.width, 280),
      maxHeight,
      ready: false,
      openUp,
      anchorTop: rect.top,
      anchorBottom: rect.bottom,
      anchorLeft: rect.left,
    })
    setQuery('')
    setHovered(-1)
    setOpen(true)
  }

  useLayoutEffect(() => {
    if (!menu || menu.ready) return
    const origin = menuRef.current?.getBoundingClientRect()
    if (!origin) return
    const left = Math.min(
      Math.max(8, menu.anchorLeft),
      Math.max(8, window.innerWidth - menu.width - 8),
    )
    const top = menu.openUp ? menu.anchorTop - menu.maxHeight - 4 : menu.anchorBottom + 4
    setMenu({ ...menu, left: left - origin.left, top: top - origin.top, ready: true })
  }, [menu])

  // While open: close on outside click / window resize so the menu never detaches from the button.
  // Note: e.target seen by document-level listeners is retargeted to the shadow host,
  // so composedPath() is required to tell whether the click landed on this control inside the shadow.
  useEffect(() => {
    if (!open) return
    const onPointerDown = (e: MouseEvent) => {
      const path = e.composedPath()
      if (
        (rootRef.current && path.includes(rootRef.current)) ||
        (menuRef.current && path.includes(menuRef.current))
      ) {
        return
      }
      close()
    }
    const onResize = () => close()
    document.addEventListener('mousedown', onPointerDown, true)
    window.addEventListener('resize', onResize)
    return () => {
      document.removeEventListener('mousedown', onPointerDown, true)
      window.removeEventListener('resize', onResize)
    }
  }, [open])

  useEffect(() => {
    if (!open) return
    overlayOpenCount++
    return () => {
      overlayOpenCount--
    }
  }, [open])

  useEffect(() => {
    if (!open) return
    // Delay one tick: Radix Dialog's FocusScope grabs focus once after mount
    const id = window.setTimeout(() => inputRef.current?.focus(), 0)
    return () => window.clearTimeout(id)
  }, [open])

  const select = (next: string) => {
    onChange(next)
    close()
  }

  const handleKeyDown = (e: ReactKeyboardEvent) => {
    if (!open) return
    if (e.key === 'Escape') {
      e.preventDefault()
      close()
      buttonRef.current?.focus()
      return
    }
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setHovered((i) => Math.min(filtered.length - 1, i + 1))
      return
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      setHovered((i) => Math.max(0, i - 1))
      return
    }
    if (e.key === 'Enter') {
      e.preventDefault()
      const picked = filtered[hovered] ?? filtered[0]
      if (picked) select(picked.family)
    }
  }

  return (
    <div ref={rootRef} style={{ width: '100%' }} onKeyDown={handleKeyDown}>
      <button
        ref={buttonRef}
        type="button"
        aria-haspopup="listbox"
        aria-expanded={open}
        onClick={() => (open ? close() : openMenu())}
        style={{
          display: 'flex',
          width: '100%',
          height: 30,
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 8,
          padding: '0 8px',
          borderRadius: 6,
          border: '1px solid var(--input)',
          background: 'var(--background)',
          color: 'var(--foreground)',
          cursor: 'pointer',
          fontSize: 13,
          fontFamily: 'inherit',
        }}
      >
        <span
          style={{
            overflow: 'hidden',
            textOverflow: 'ellipsis',
            whiteSpace: 'nowrap',
            fontFamily: family ? quoteFontFamily(family) : undefined,
          }}
        >
          {family || options?.searchPlaceholder || '—'}
        </span>
        <span aria-hidden style={{ opacity: 0.6, fontSize: 10 }}>
          ▾
        </span>
      </button>

      {open && menu && (
        <div
          ref={menuRef}
          role="listbox"
          tabIndex={-1}
          style={{
            position: 'fixed',
            top: menu.top,
            left: menu.left,
            width: menu.width,
            maxHeight: menu.maxHeight,
            visibility: menu.ready ? 'visible' : 'hidden',
            zIndex: 2147483000,
            display: 'flex',
            flexDirection: 'column',
            padding: 4,
            overflow: 'hidden',
            background: 'var(--popover)',
            color: 'var(--popover-foreground)',
            border: '1px solid var(--border)',
            borderRadius: 8,
            boxShadow: '0 8px 24px rgba(0, 0, 0, 0.18)',
          }}
        >
          <input
            ref={inputRef}
            type="text"
            value={query}
            placeholder={options?.searchPlaceholder}
            onChange={(e) => {
              setQuery(e.target.value)
              setHovered(-1)
            }}
            style={{
              height: 28,
              marginBottom: 4,
              padding: '0 8px',
              borderRadius: 6,
              border: '1px solid var(--input)',
              background: 'var(--background)',
              color: 'var(--foreground)',
              fontFamily: 'inherit',
              fontSize: 12,
              outline: 'none',
              flex: 'none',
            }}
          />
          <div style={{ overflowY: 'auto', minHeight: 0, flex: 1 }}>
            {filtered.length === 0 && (
              <div style={{ padding: '8px 10px', fontSize: 12, color: 'var(--muted-foreground)' }}>
                {options?.emptyText}
              </div>
            )}
            {filtered.map((f, idx) => {
              const isSelected = f.family === family
              const isHovered = idx === hovered
              return (
                <button
                  key={f.family}
                  type="button"
                  role="option"
                  aria-selected={isSelected}
                  onMouseEnter={() => setHovered(idx)}
                  // Keep focus in the search box so typing is not interrupted
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => select(f.family)}
                  style={{
                    display: 'flex',
                    width: '100%',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    gap: 8,
                    padding: '6px 8px',
                    borderRadius: 6,
                    border: 'none',
                    cursor: 'pointer',
                    textAlign: 'left',
                    fontSize: 12.5,
                    lineHeight: 1.3,
                    color: isSelected ? 'var(--primary-foreground)' : 'var(--foreground)',
                    background: isSelected
                      ? 'var(--primary)'
                      : isHovered
                        ? 'var(--accent)'
                        : 'transparent',
                    fontFamily: quoteFontFamily(f.family),
                  }}
                >
                  <span
                    style={{
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                    }}
                  >
                    {f.family}
                  </span>
                  {isSelected && (
                    <span aria-hidden style={{ fontFamily: 'inherit' }}>
                      ✓
                    </span>
                  )}
                </button>
              )
            })}
          </div>
        </div>
      )}
    </div>
  )
}

/** Font size input: type directly; previews after 1s without typing, clamps and commits on blur/Enter */
export function FontSizeInputWidget(props: WidgetProps) {
  const { value, onChange, options, schema } = props
  const min = schema?.minimum ?? 10
  const max = schema?.maximum ?? 24
  const [text, setText] = useState(String(value ?? 14))
  const timer = useRef<number | null>(null)

  useEffect(() => {
    setText(String(value ?? 14))
  }, [value])

  useEffect(
    () => () => {
      if (timer.current !== null) window.clearTimeout(timer.current)
    },
    [],
  )

  const commit = () => {
    if (timer.current !== null) {
      window.clearTimeout(timer.current)
      timer.current = null
    }
    const n = parseInt(text, 10)
    const v = Number.isNaN(n) ? 14 : Math.min(max, Math.max(min, n))
    setText(String(v))
    if (v !== value) onChange(v)
    options?.onPreviewEnd?.()
  }

  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
      <input
        type="number"
        min={min}
        max={max}
        value={text}
        onChange={(e) => {
          const raw = e.target.value
          setText(raw)
          const n = parseInt(raw, 10)
          if (Number.isNaN(n)) return
          if (timer.current !== null) window.clearTimeout(timer.current)
          timer.current = window.setTimeout(() => {
            timer.current = null
            options?.onPreview?.(Math.min(max, Math.max(min, n)))
          }, FONT_SIZE_PREVIEW_DELAY_MS)
        }}
        onBlur={commit}
        onKeyDown={(e) => {
          if (e.key === 'Enter') commit()
        }}
        aria-label="font size"
        style={{
          width: 88,
          height: 30,
          padding: '0 8px',
          borderRadius: 6,
          border: '1px solid var(--input)',
          background: 'var(--background)',
          color: 'var(--foreground)',
          fontFamily: 'inherit',
          fontSize: 13,
        }}
      />
      <span style={{ fontSize: 12, color: 'var(--muted-foreground)' }}>
        {min}–{max} px
      </span>
    </div>
  )
}
