import { useState, useEffect, useRef, useCallback } from 'react'
import { MainLayout } from './layouts/MainLayout'
import { Sidebar } from './features/sidebar'
import { Workspace } from './features/workspace'
import { TaskPanel } from './features/taskPanel'
import { OutputViewer } from './features/outputPanel'
import { useTaskEvents } from './hooks/useTaskEvents'
import { useTheme } from './hooks/useTheme'
import { useWailsEvent } from './hooks/useWailsEvent'
import { useRestoreTabs } from './hooks/useRestoreTabs'
import { useSettingsStore } from './stores/settingsStore'
import { useT } from './contexts/TranslationContext'
import { applyAppearance } from './lib/appearance'
import { initTabPersistence } from './lib/tabPersistence'

export default function App() {
  useTheme()
  useRestoreTabs()
  const settings = useSettingsStore((s) => s.settings)
  const fetchSettings = useSettingsStore((s) => s.fetchSettings)
  const updateLayout = useSettingsStore((s) => s.updateLayout)
  const setLanguage = useSettingsStore((s) => s.setLanguage)
  const { t, lang, setLanguage: setUILanguage } = useT()

  const [sidebarCollapsed, setSidebarCollapsed] = useState(false)
  const [bottomTab, setBottomTab] = useState<'tasks' | 'output'>('tasks')
  const [outputTaskId, setOutputTaskId] = useState<string | null>(null)

  // Ensure settings are read to initialize the layout only once; later theme changes don't reset user focus
  const layoutInit = useRef(false)

  // Init: load settings
  useEffect(() => {
    fetchSettings()
    // Subscribe to tab changes once; every add/close/rename/reorder/value edit is persisted
    // through SaveOpenTabs (structural changes immediately, value edits with a 5s debounce).
    initTabPersistence()
  }, [])

  // Appearance (accent color/font/font size/font weight) follows the saved settings;
  // the live preview in the settings dialog calls applyAppearance directly and bypasses this effect.
  useEffect(() => {
    if (!settings) return
    applyAppearance(settings)
  }, [settings?.accentColor, settings?.fontFamily, settings?.monoFontFamily, settings?.fontSize, settings?.fontWeight])

  // Initialize layout state after settings load (only on first load)
  useEffect(() => {
    if (!settings || layoutInit.current) return
    layoutInit.current = true
    setSidebarCollapsed(settings.sidebarCollapsed)
    setBottomTab(settings.bottomTab as 'tasks' | 'output')
    if (settings.language && settings.language !== lang) {
      setUILanguage(settings.language)
    }
  }, [settings])

  // Sync language changes to backend settings
  useEffect(() => {
    if (!settings || lang === settings.language) return
    setLanguage(lang)
  }, [lang])

  // Register global event listeners
  useTaskEvents()

  // Auto switch to the task tab when a new task arrives
  useWailsEvent('task:created', () => {
    setBottomTab('tasks')
  })

  // Sidebar toggle → save
  const handleToggleSidebar = () => {
    const next = !sidebarCollapsed
    setSidebarCollapsed(next)
    updateLayout({ sidebarCollapsed: next })
  }

  // Tab change → save
  const handleBottomTabChange = (tab: 'tasks' | 'output') => {
    setBottomTab(tab)
    updateLayout({ bottomTab: tab })
  }

  // Panel resize → save with 300ms debounce (no re-render during drag that could affect panel internal state)
  const sidebarTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)
  const bottomTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)

  const handleSidebarResize = useCallback((size: { asPercentage: number }) => {
    if (size.asPercentage <= 0) return
    if (sidebarTimer.current) clearTimeout(sidebarTimer.current)
    sidebarTimer.current = setTimeout(() => {
      updateLayout({ sidebarSize: Math.round(size.asPercentage) })
    }, 300)
  }, [updateLayout])

  const handleBottomResize = useCallback((size: { asPercentage: number }) => {
    if (bottomTimer.current) clearTimeout(bottomTimer.current)
    bottomTimer.current = setTimeout(() => {
      updateLayout({ bottomPanelSize: Math.round(size.asPercentage) })
    }, 300)
  }, [updateLayout])

  // Switch to the output tab and show its output when a task is clicked
  const handleTaskClick = (taskId: string) => {
    setOutputTaskId(taskId)
    setBottomTab('output')
  }

  // Bottom panel content
  const bottomContent =
    bottomTab === 'tasks' ? (
      <TaskPanel onTaskClick={handleTaskClick} />
    ) : outputTaskId ? (
      <OutputViewer key={outputTaskId} taskId={outputTaskId} />
    ) : (
      <div className="flex h-full items-center justify-center text-xs text-muted-foreground">
        {t('panel.select_task')}
      </div>
    )

  const sidebarSize = settings?.sidebarSize ?? 18
  const bottomPanelSize = settings?.bottomPanelSize ?? 35

  // Wait for settings to load before rendering the layout so panel sizes restore correctly
  if (!settings) {
    return (
      <div className="flex h-screen w-screen items-center justify-center bg-background text-sm text-muted-foreground">
        {t('app.loading')}
      </div>
    )
  }

  return (
    <MainLayout
      sidebar={<Sidebar />}
      workspace={<Workspace />}
      sidebarCollapsed={sidebarCollapsed}
      sidebarSize={sidebarSize}
      bottomPanelSize={bottomPanelSize}
      onToggleSidebar={handleToggleSidebar}
      bottomTab={bottomTab}
      onBottomTabChange={handleBottomTabChange}
      bottomContent={bottomContent}
      onSidebarResize={handleSidebarResize}
      onBottomResize={handleBottomResize}
    />
  )
}
