import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { ThemeToggle } from './ThemeToggle'
import * as settingsStoreModule from '../../stores/settingsStore'
import * as TranslationContextModule from '../../contexts/TranslationContext'
import type { SettingsDto } from '../../types'

vi.mock('../../stores/settingsStore', () => ({
  useSettingsStore: vi.fn(),
}))

vi.mock('../../contexts/TranslationContext', () => ({
  useT: vi.fn(),
}))

// Radix DropdownMenu open/close and focus management is handled by the library (and depends
// on a PointerEvent polyfill in jsdom), so it is stubbed here as pass-through components to test only ThemeToggle's own logic.
vi.mock('./dropdown-menu', () => ({
  DropdownMenu: ({ children }: any) => <div>{children}</div>,
  DropdownMenuTrigger: ({ children }: any) => <div>{children}</div>,
  DropdownMenuContent: ({ children }: any) => <div>{children}</div>,
  DropdownMenuItem: ({ children, onClick }: any) => (
    <button type="button" onClick={onClick}>
      {children}
    </button>
  ),
}))

function mockT(key: string) {
  const map: Record<string, string> = {
    'theme.light': 'Light',
    'theme.dark': 'Dark',
    'theme.system': 'System',
    'button.theme_switch': 'Switch theme',
    'button.theme_light': 'Switch to Light theme',
    'button.theme_dark': 'Switch to Dark theme',
    'button.theme_system': 'Switch to System theme',
  }
  return map[key] ?? key
}

function createMockSettings(overrides: Partial<SettingsDto> = {}): SettingsDto {
  return {
    theme: 'dark',
    pluginDirectory: './plugins',
    registryDirectory: './registry',
    maxOutputLines: 10000,
    maxTaskHistory: 100,
    autoReloadPlugins: false,
    language: 'en',
    windowWidth: 1200,
    windowHeight: 800,
    sidebarCollapsed: false,
    sidebarWidth: 280,
    panelPosition: 'bottom',
    panelHeight: 200,
    panelWidth: 400,
    ...overrides,
  }
}

describe('ThemeToggle', () => {
  const saveSettings = vi.fn()

  beforeEach(() => {
    vi.clearAllMocks()
    ;(TranslationContextModule.useT as any).mockReturnValue({ t: mockT })
    ;(settingsStoreModule.useSettingsStore as any).mockReturnValue({
      settings: null,
      saveSettings,
    })
  })

  it('renders current theme label', () => {
    const settings = createMockSettings({ theme: 'dark' })
    ;(settingsStoreModule.useSettingsStore as any).mockReturnValue({
      settings,
      saveSettings,
    })

    render(<ThemeToggle />)
    // Both the trigger and the menu item contain "Dark" (persistent after stubbing); just assert it exists
    expect(screen.getAllByText('Dark').length).toBeGreaterThan(0)
  })

  it('selects a new theme and saves', () => {
    const settings = createMockSettings({ theme: 'dark', language: 'en' })
    ;(settingsStoreModule.useSettingsStore as any).mockReturnValue({
      settings,
      saveSettings,
    })

    render(<ThemeToggle />)

    fireEvent.click(screen.getByText('Light'))

    expect(saveSettings).toHaveBeenCalledWith({
      ...settings,
      theme: 'light',
    })
  })

  it('does not crash when settings is null', () => {
    ;(settingsStoreModule.useSettingsStore as any).mockReturnValue({
      settings: null,
      saveSettings,
    })

    render(<ThemeToggle />)

    fireEvent.click(screen.getByText('Light'))

    expect(saveSettings).not.toHaveBeenCalled()
  })
})
