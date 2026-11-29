import '@testing-library/jest-dom'

// Global next-themes stub: components read theme state (resolvedTheme etc.) via useTheme,
// but ThemeProvider is only mounted in main.tsx and is not rendered in the test environment.
vi.mock('next-themes', () => ({
  ThemeProvider: ({ children }: { children: any }) => children,
  useTheme: () => ({
    theme: 'dark',
    resolvedTheme: 'dark',
    setTheme: vi.fn(),
  }),
}))

// Wails v3: backend calls go through the wails3-generated bindings module (@bindings/*),
// events go through @wailsio/runtime. Each test file stubs them on demand with vi.mock('@bindings/...'),
// and no longer relies on the window.go / window.runtime globals.
