import * as React from 'react'
import { Group, Panel, Separator } from 'react-resizable-panels'
import type { PanelImperativeHandle } from 'react-resizable-panels'
import { PanelLeft, Settings } from 'lucide-react'
import { ThemeToggle } from '../components/ui/ThemeToggle'
import { LanguageSwitcher } from '../components/ui/LanguageSwitcher'
import { Button } from '../components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '../components/ui/tabs'
import { SettingsPage } from '../features/settings/SettingsPage'
import { PluginsManagerDialog } from '../features/pluginsManager/PluginsManagerDialog'
import { usePluginsManagerStore } from '../stores/pluginsManagerStore'
import { useT } from '../contexts/TranslationContext'
import { cn } from '@/lib/utils'

interface MainLayoutProps {
  sidebar: React.ReactNode
  workspace: React.ReactNode
  sidebarCollapsed: boolean
  sidebarSize: number
  bottomPanelSize: number
  onToggleSidebar: () => void
  bottomContent: React.ReactNode
  onSidebarResize?: (size: { asPercentage: number; inPixels: number }) => void
  onBottomResize?: (size: { asPercentage: number; inPixels: number }) => void
}

function MainLayoutBase({
  sidebar,
  workspace,
  sidebarCollapsed,
  sidebarSize,
  bottomPanelSize,
  onToggleSidebar,
  bottomContent,
  onSidebarResize,
  onBottomResize,
}: MainLayoutProps) {
  const { t } = useT()
  const sidebarRef = React.useRef<PanelImperativeHandle>(null)
  const [settingsOpen, setSettingsOpen] = React.useState(false)
  const managerOpen = usePluginsManagerStore((state) => state.open)
  const setManagerOpen = usePluginsManagerStore((state) => state.setOpen)

  React.useEffect(() => {
    const api = sidebarRef.current
    if (!api) return
    if (sidebarCollapsed && !api.isCollapsed()) {
      api.collapse()
    } else if (!sidebarCollapsed && api.isCollapsed()) {
      api.expand()
    }
  }, [sidebarCollapsed])

  return (
    <div className="flex h-screen w-screen flex-col bg-background text-foreground">
      {/* ---- Header ---- */}
      <header className="flex h-11 shrink-0 items-center justify-between border-b border-border px-5">
        <div className="flex items-center gap-3">
          <Button
            variant="ghost"
            size="sm"
            className="text-muted-foreground"
            onClick={onToggleSidebar}
            title={t('sidebar.title')}
            aria-label={t('sidebar.title')}
          >
            <PanelLeft
              aria-hidden
              className="transition-transform"
              style={{ transform: sidebarCollapsed ? 'scaleX(-1)' : 'none' }}
            />
            <span className="hidden sm:inline">{t('sidebar.title')}</span>
          </Button>
          <h1 className="text-sm font-semibold">{t('app.title')}</h1>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="ghost"
            size="sm"
            className="text-muted-foreground"
            onClick={() => setSettingsOpen(true)}
            title={t('settings.open')}
            aria-label={t('settings.open')}
          >
            <Settings aria-hidden />
            <span className="hidden sm:inline">{t('settings.open')}</span>
          </Button>
          <LanguageSwitcher />
          <ThemeToggle />
        </div>
      </header>

      <SettingsPage open={settingsOpen} onClose={() => setSettingsOpen(false)} />
      <PluginsManagerDialog open={managerOpen} onClose={() => setManagerOpen(false)} />

      {/* ---- Main ---- */}
      <Group className="flex-1 overflow-hidden">
        {/* Sidebar — collapsible */}
        <Panel
          panelRef={sidebarRef}
          defaultSize={sidebarSize}
          minSize={5}
          collapsible
          collapsedSize={0}
          onResize={onSidebarResize}
        >
          <div className="h-full overflow-hidden border-r border-border">
            {sidebar}
          </div>
        </Panel>

        {/* Sidebar resize handle — hidden when collapsed */}
        {!sidebarCollapsed && (
          <Separator
            className={cn(
              'group relative flex w-1.5 shrink-0 cursor-col-resize items-center justify-center bg-transparent',
            )}
          >
            {/* Always-visible accent-colored vertical drag handle: thickens on hover/drag */}
            <div className="h-full w-0.5 rounded-full bg-primary/30 transition-all group-hover:w-[3px] group-hover:bg-primary group-data-[separator=active]:w-[3px] group-data-[separator=active]:bg-primary" />
          </Separator>
        )}

        {/* Workspace + Bottom panel */}
        <Panel defaultSize={82} minSize={20}>
          <Group orientation="vertical">
            {/* Parameters — always visible */}
            <Panel defaultSize={65} minSize={10}>
              <div className="h-full overflow-hidden">{workspace}</div>
            </Panel>

            {/* Bottom resize handle */}
            <Separator
              className={cn(
                'group relative flex h-1.5 shrink-0 cursor-row-resize items-center justify-center bg-transparent',
              )}
            >
              {/* Always-visible accent-colored horizontal drag handle: thickens on hover/drag */}
              <div className="h-0.5 w-full rounded-full bg-primary/30 transition-all group-hover:h-[3px] group-hover:bg-primary group-data-[separator=active]:h-[3px] group-data-[separator=active]:bg-primary" />
            </Separator>

            {/* Bottom panel: task list only; the tab strip stays so future tabs have a home. */}
            <Panel
              defaultSize={bottomPanelSize}
              minSize={5}
              onResize={onBottomResize}
            >
              <Tabs value="tasks" className="flex h-full flex-col gap-0 overflow-hidden">
                {/* Same underline tab bar as the settings dialog */}
                <div className="border-b border-border px-5">
                  <TabsList variant="line" className="h-9 w-full justify-start rounded-none border-0 p-0">
                    <TabsTrigger value="tasks" title={t('button.tasks_tab')} className="flex-none px-3 text-xs">
                      {t('panel.tasks')}
                    </TabsTrigger>
                  </TabsList>
                </div>
                <div className="flex-1 overflow-hidden">
                  {bottomContent}
                </div>
              </Tabs>
            </Panel>
          </Group>
        </Panel>
      </Group>
    </div>
  )
}

export const MainLayout = React.memo(MainLayoutBase)
