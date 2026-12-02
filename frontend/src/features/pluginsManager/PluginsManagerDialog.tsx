import { useState } from 'react'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '../../components/ui/dialog'
import { Tabs, TabsList, TabsTrigger } from '../../components/ui/tabs'
import { useT } from '../../contexts/TranslationContext'
import { ExploreTab } from './ExploreTab'
import { InstalledTab } from './InstalledTab'
import { ProxyTab } from './ProxyTab'
import { RegistryTab } from './RegistryTab'

interface PluginsManagerDialogProps {
  open: boolean
  onClose: () => void
}

/**
 * Plugins Manager: installed plugins, the registry browser and registry management.
 * Opened from the sidebar footer.
 */
export function PluginsManagerDialog({ open, onClose }: PluginsManagerDialogProps) {
  const { t } = useT()
  const [tab, setTab] = useState('plugins')
  const [version, setVersion] = useState(0)

  const changed = () => setVersion((value) => value + 1)

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) onClose()
      }}
    >
      {/* Same window-relative sizing as the settings dialog: a share of the main window with a
          hard maximum, so the manager stays usable at any window size. */}
      <DialogContent className="flex h-[80vh] max-h-[860px] min-h-[440px] w-[76vw] min-w-[560px] max-w-[960px] flex-col gap-0 overflow-hidden p-0 sm:max-w-[960px]">
        <DialogHeader className="border-b border-border px-5 py-3">
          <DialogTitle className="text-sm">
            {t('plugins_manager.title', 'Plugins Manager')}
          </DialogTitle>
        </DialogHeader>

        <Tabs value={tab} onValueChange={setTab} className="flex min-h-0 flex-1 flex-col gap-0">
          <div className="border-b border-border px-5">
            <TabsList variant="line" className="h-9 w-full justify-start rounded-none border-0 p-0">
              <TabsTrigger value="plugins" className="flex-none px-3 text-xs">
                {t('plugins_manager.tab_plugins', 'Plugins')}
              </TabsTrigger>
              <TabsTrigger value="explore" className="flex-none px-3 text-xs">
                {t('plugins_manager.tab_explore', 'Explore')}
              </TabsTrigger>
              <TabsTrigger value="registry" className="flex-none px-3 text-xs">
                {t('plugins_manager.tab_registry', 'Registry')}
              </TabsTrigger>
              <TabsTrigger value="proxy" className="flex-none px-3 text-xs">
                {t('plugins_manager.tab_proxy', 'Proxy')}
              </TabsTrigger>
            </TabsList>
          </div>

          <div className="min-h-0 flex-1 overflow-hidden">
            {tab === 'plugins' && <InstalledTab refreshKey={version} onChanged={changed} />}
            {tab === 'explore' && <ExploreTab refreshKey={version} onChanged={changed} />}
            {tab === 'registry' && <RegistryTab refreshKey={version} onChanged={changed} />}
            {tab === 'proxy' && <ProxyTab />}
          </div>
        </Tabs>
      </DialogContent>
    </Dialog>
  )
}
