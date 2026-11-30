import { useCallback, useEffect, useState } from 'react'
import { toast } from 'sonner'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '../../components/ui/alert-dialog'
import { Badge } from '../../components/ui/badge'
import { Button } from '../../components/ui/button'
import { Input } from '../../components/ui/input'
import { useT } from '../../contexts/TranslationContext'
import { fillTemplate } from '../../lib/i18n'
import { registryApi } from '../../services/registryApi'
import { countActiveTasksForPlugin, useTaskStore } from '../../stores/taskStore'
import { usePluginStore } from '../../stores/pluginStore'
import type { InstalledPluginDto } from '../../types'
import { Pager } from './Pager'
import { usePagedFilter } from './usePagedFilter'

interface InstalledTabProps {
  refreshKey: number
  onChanged: () => void
}

interface UpdateChoice {
  item: InstalledPluginDto
  registryName: string
}

/**
 * Locally installed plugins with every registry that offers another version. Updating asks which
 * registry to use when more than one offers the plugin, and writes the choice into the install
 * record so the plugin becomes registry-managed.
 */
export function InstalledTab({ refreshKey, onChanged }: InstalledTabProps) {
  const { t } = useT()
  const [items, setItems] = useState<InstalledPluginDto[]>([])
  const [busyId, setBusyId] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [choice, setChoice] = useState<UpdateChoice | null>(null)
  const [pendingUninstall, setPendingUninstall] = useState<InstalledPluginDto | null>(null)

  const load = useCallback(async () => {
    try {
      setItems(await registryApi.listInstalled())
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load, refreshKey])

  const matches = useCallback((item: InstalledPluginDto, needle: string) => {
    return (
      item.name.toLowerCase().includes(needle) ||
      (item.description ?? '').toLowerCase().includes(needle) ||
      (item.group ?? []).join('/').toLowerCase().includes(needle) ||
      item.id.toLowerCase().includes(needle) ||
      (item.registry ?? '').toLowerCase().includes(needle)
    )
  }, [])

  const pager = usePagedFilter(items, matches)

  const pluginIsRunning = (pluginId: string) =>
    countActiveTasksForPlugin(useTaskStore.getState().tasks, pluginId) > 0

  const runUpdate = async (item: InstalledPluginDto, registryName: string) => {
    if (pluginIsRunning(item.id)) {
      toast.error(t('plugins_manager.plugin_busy', 'The plugin is running; stop its tasks first'))
      return
    }
    setBusyId(item.id)
    try {
      const result = await registryApi.install(item.id, registryName, true)
      if (result.status === 'busy') {
        toast.error(t('plugins_manager.plugin_busy', 'The plugin is running; stop its tasks first'))
        return
      }
      await usePluginStore.getState().reloadPlugins()
      await load()
      onChanged()
      toast.success(t('toast.plugin_installed', 'Plugin installed'))
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : t('toast.plugin_install_failed', 'Install failed'),
      )
    } finally {
      setBusyId(null)
    }
  }

  const requestUpdate = (item: InstalledPluginDto) => {
    if (item.updates.length === 0) return
    if (pluginIsRunning(item.id)) {
      toast.error(t('plugins_manager.plugin_busy', 'The plugin is running; stop its tasks first'))
      return
    }
    setChoice({ item, registryName: item.updates[0].registryName })
  }

  const uninstall = async (item: InstalledPluginDto) => {
    if (pluginIsRunning(item.id)) {
      toast.error(t('plugins_manager.plugin_busy', 'The plugin is running; stop its tasks first'))
      return
    }
    setBusyId(item.id)
    try {
      await registryApi.uninstall(item.id)
      await usePluginStore.getState().reloadPlugins()
      await load()
      onChanged()
      toast.success(t('toast.plugin_removed', 'Plugin removed'))
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : t('toast.plugin_remove_failed', 'Removal failed'),
      )
    } finally {
      setBusyId(null)
    }
  }

  const chosenUpdate = choice?.item.updates.find(
    (update) => update.registryName === choice.registryName,
  )

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="border-b border-border px-4 py-3">
        <Input
          value={pager.query}
          onChange={(event) => pager.setQuery(event.target.value)}
          placeholder={t('plugins_manager.search', 'Search by name or description')}
          className="text-sm"
          aria-label={t('plugins_manager.search', 'Search')}
        />
        {error && <div className="mt-2 text-xs text-destructive">{error}</div>}
      </div>

      <div className="min-h-0 flex-1 overflow-auto">
        {pager.total === 0 && (
          <div className="p-6 text-center text-xs text-muted-foreground">
            {t('plugins_manager.no_installed', 'No plugin installed yet.')}
          </div>
        )}

        {pager.visible.map((item) => (
          <div
            key={item.id}
            className="flex items-start justify-between gap-3 border-t border-border px-4 py-3 first:border-t-0"
          >
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm font-medium">{item.name}</span>
                {item.group?.length ? (
                  <Badge variant="outline">{item.group.join('/')}</Badge>
                ) : null}
                {item.version ? <Badge variant="outline">v{item.version}</Badge> : null}
                {item.updates.map((update) => (
                  <Badge key={`${update.registryName}@${update.version}`} variant="secondary">
                    → v{update.version} · {update.registryName}
                  </Badge>
                ))}
              </div>
              {item.description && (
                <div className="mt-1 text-xs text-muted-foreground">{item.description}</div>
              )}
              <div className="mt-1 text-[11px] text-muted-foreground">
                {item.registry
                  ? `${t('plugins_manager.registry', 'Registry')}: ${item.registry}`
                  : t('plugins_manager.local_plugin', 'Local plugin (no registry source)')}
                {item.installedAt ? ` · ${item.installedAt}` : ''}
              </div>
            </div>
            <div className="flex flex-none items-center gap-1">
              <Button
                size="sm"
                variant={item.updates.length > 0 ? 'default' : 'outline'}
                disabled={item.updates.length === 0 || busyId !== null}
                onClick={() => requestUpdate(item)}
              >
                {t('plugins_manager.update', 'Update')}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                disabled={busyId !== null}
                onClick={() => setPendingUninstall(item)}
              >
                {t('plugins_manager.uninstall', 'Uninstall')}
              </Button>
            </div>
          </div>
        ))}
      </div>

      <Pager
        total={pager.total}
        page={pager.page}
        pageCount={pager.pageCount}
        pageSize={pager.pageSize}
        onPage={pager.setPage}
        onPageSize={pager.setPageSize}
      />

      <AlertDialog open={choice !== null} onOpenChange={(open) => !open && setChoice(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {choice && choice.item.updates.length > 1
                ? t('plugins_manager.choose_update_source', 'Choose the registry to update from')
                : t('plugins_manager.update_title', 'Update the plugin?')}
            </AlertDialogTitle>
            <AlertDialogDescription asChild>
              <div className="text-sm text-muted-foreground">
                {choice && choice.item.updates.length > 1 ? (
                  <>
                    <div className="mb-2">
                      {fillTemplate(
                        t(
                          'plugins_manager.update_desc',
                          '{name}: v{from} to v{to} from {registry}. The plugin files will be replaced; plugin history is kept.',
                        ),
                        {
                          name: choice.item.name,
                          from: choice.item.version,
                          to: chosenUpdate?.version ?? '',
                          registry: choice.registryName,
                        },
                      )}
                    </div>
                    <div className="flex flex-col gap-2">
                      {choice.item.updates.map((update) => (
                        <label
                          key={update.registryName}
                          className="flex cursor-pointer items-center gap-2 rounded-md border border-border px-3 py-2"
                        >
                          <input
                            type="radio"
                            name="update-source"
                            value={update.registryName}
                            checked={choice.registryName === update.registryName}
                            onChange={() =>
                              setChoice({ item: choice.item, registryName: update.registryName })
                            }
                          />
                          <span className="text-sm text-foreground">{update.registryName}</span>
                          <span className="text-xs text-muted-foreground">v{update.version}</span>
                        </label>
                      ))}
                    </div>
                  </>
                ) : (
                  choice &&
                  fillTemplate(
                    t(
                      'plugins_manager.update_desc',
                      '{name}: v{from} to v{to} from {registry}. The plugin files will be replaced; plugin history is kept.',
                    ),
                    {
                      name: choice.item.name,
                      from: choice.item.version,
                      to: choice.item.updates[0]?.version ?? '',
                      registry: choice.item.updates[0]?.registryName ?? '',
                    },
                  )
                )}
              </div>
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('plugins_manager.cancel', 'Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                const target = choice
                setChoice(null)
                if (target) void runUpdate(target.item, target.registryName)
              }}
            >
              {t('plugins_manager.update', 'Update')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog
        open={pendingUninstall !== null}
        onOpenChange={(open) => !open && setPendingUninstall(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t('plugins_manager.uninstall_title', 'Uninstall this plugin?')}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {fillTemplate(
                t(
                  'plugins_manager.uninstall_desc',
                  '{name} and its plugin directory are removed, including the saved parameter history. The files cannot be restored from here.',
                ),
                { name: pendingUninstall?.name ?? '' },
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('plugins_manager.cancel', 'Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                const target = pendingUninstall
                setPendingUninstall(null)
                if (target) void uninstall(target)
              }}
            >
              {t('plugins_manager.uninstall', 'Uninstall')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
