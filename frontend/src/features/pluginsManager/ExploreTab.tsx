import { useCallback, useEffect, useMemo, useState } from 'react'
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
import type { InstalledPluginDto, RegistryIssueDto, RegistryPluginDto } from '../../types'
import { Pager } from './Pager'
import { usePagedFilter } from './usePagedFilter'

interface ExploreTabProps {
  refreshKey: number
  onChanged: () => void
}

/** What the confirmation dialog is for: an update/rollback, or replacing an installed plugin. */
interface PendingAction {
  plugin: RegistryPluginDto
  /** update: same id at another version; conflict: the backend found the id already installed. */
  kind: 'update' | 'conflict'
}

/** Numeric-dotted comparison, good enough to tell an update from a downgrade. */
function compareVersions(a: string, b: string): number {
  const left = a.split(/[.+-]/)
  const right = b.split(/[.+-]/)
  for (let i = 0; i < Math.max(left.length, right.length); i += 1) {
    const l = Number.parseInt(left[i] ?? '0', 10)
    const r = Number.parseInt(right[i] ?? '0', 10)
    if (Number.isNaN(l) || Number.isNaN(r)) break
    if (l !== r) return l < r ? -1 : 1
  }
  return 0
}

function issueMessage(t: (key: string, fallback?: string) => string, issue: RegistryIssueDto): string {
  switch (issue.code) {
    case 'outdated':
      return t('plugins_manager.registry_outdated', 'Registry data is outdated; add the registry again')
    case 'duplicate_id':
      return t('plugins_manager.registry_duplicate', 'The registry lists the same plugin twice')
    case 'invalid_registry':
    case 'invalid_entry':
      return t('plugins_manager.registry_invalid', 'The registry data has an invalid format')
    default:
      return issue.reason
  }
}

/**
 * Browse every plugin offered by the configured registries. The same id may exist in several
 * registries: each entry is shown with its registry name, and the local version is shown on every
 * entry with that id. A plugin that is not installed yet is installed directly; an installed id at
 * another version asks before replacing its files.
 */
export function ExploreTab({ refreshKey, onChanged }: ExploreTabProps) {
  const { t } = useT()
  const [plugins, setPlugins] = useState<RegistryPluginDto[]>([])
  const [issues, setIssues] = useState<RegistryIssueDto[]>([])
  const [installed, setInstalled] = useState<InstalledPluginDto[]>([])
  const [error, setError] = useState<string | null>(null)
  const [busyId, setBusyId] = useState<string | null>(null)
  const [pending, setPending] = useState<PendingAction | null>(null)

  const load = useCallback(async () => {
    try {
      const [list, local] = await Promise.all([registryApi.list(), registryApi.listInstalled()])
      setPlugins(list.plugins)
      setIssues(list.issues ?? [])
      setInstalled(local)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load, refreshKey])

  const installedById = useMemo(() => {
    const map = new Map<string, InstalledPluginDto>()
    for (const item of installed) map.set(item.id, item)
    return map
  }, [installed])

  const matches = useCallback((plugin: RegistryPluginDto, needle: string) => {
    return (
      plugin.name.toLowerCase().includes(needle) ||
      (plugin.description ?? '').toLowerCase().includes(needle) ||
      (plugin.group ?? []).join('/').toLowerCase().includes(needle) ||
      plugin.id.toLowerCase().includes(needle) ||
      plugin.registryName.toLowerCase().includes(needle)
    )
  }, [])

  const pager = usePagedFilter(plugins, matches)

  const runInstall = async (plugin: RegistryPluginDto, overwrite: boolean) => {
    if (countActiveTasksForPlugin(useTaskStore.getState().tasks, plugin.id) > 0) {
      toast.error(t('plugins_manager.plugin_busy', 'The plugin is running; stop its tasks first'))
      return
    }
    setBusyId(plugin.id)
    try {
      const result = await registryApi.install(plugin.id, plugin.registryName, overwrite)
      if (result.status === 'busy') {
        toast.error(t('plugins_manager.plugin_busy', 'The plugin is running; stop its tasks first'))
        return
      }
      if (result.status === 'conflict') {
        setPending({ plugin, kind: 'conflict' })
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

  const requestInstall = (plugin: RegistryPluginDto) => {
    const local = installedById.get(plugin.id)
    if (local && local.version !== plugin.version) {
      setPending({ plugin, kind: 'update' })
      return
    }
    if (local) return
    void runInstall(plugin, false)
  }

  const pendingLocalVersion = pending ? installedById.get(pending.plugin.id)?.version ?? '' : ''
  const pendingIsDowngrade =
    pending !== null && pendingLocalVersion !== '' && compareVersions(pendingLocalVersion, pending.plugin.version) > 0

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

      {issues.length > 0 && (
        <div className="max-h-32 overflow-auto border-b border-destructive/40 bg-destructive/5 px-4 py-2 text-[11px] text-destructive">
          {issues.map((issue, index) => (
            <div key={`${issue.registry ?? ''}-${issue.plugin ?? ''}-${index}`}>
              <span className="font-medium">{issueMessage(t, issue)}</span>
              {issue.plugin ? ` · ${issue.plugin}` : ''}
              <span className="text-muted-foreground"> · {issue.reason}</span>
            </div>
          ))}
        </div>
      )}

      <div className="min-h-0 flex-1 overflow-auto">
        {pager.total === 0 && (
          <div className="p-6 text-center text-xs text-muted-foreground">
            {t('plugins_manager.no_explore', 'No plugin found in the registry directory.')}
          </div>
        )}

        {pager.visible.map((plugin) => {
          const local = installedById.get(plugin.id)
          const sameVersion = Boolean(local) && local?.version === plugin.version
          const isDowngrade =
            Boolean(local) &&
            !sameVersion &&
            local !== undefined &&
            compareVersions(local.version, plugin.version) > 0
          return (
            <div
              key={`${plugin.registryName}/${plugin.id}`}
              className="flex items-start justify-between gap-3 border-t border-border px-4 py-3 first:border-t-0"
            >
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant="secondary">{plugin.registryName}</Badge>
                  <span className="text-sm font-medium">{plugin.name}</span>
                  {plugin.group?.length ? (
                    <Badge variant="outline">{plugin.group.join('/')}</Badge>
                  ) : null}
                  <Badge variant="outline">v{plugin.version}</Badge>
                  {local && (
                    <Badge variant="secondary">
                      {t('plugins_manager.local_version', 'Local')} v{local.version}
                    </Badge>
                  )}
                </div>
                {plugin.description && (
                  <div className="mt-1 text-xs text-muted-foreground">{plugin.description}</div>
                )}
                <div className="mt-1 text-[11px] text-muted-foreground">{plugin.id}</div>
              </div>
              <div className="flex flex-none items-center">
                <Button
                  size="sm"
                  variant={local && !sameVersion ? 'default' : 'outline'}
                  disabled={sameVersion || busyId !== null}
                  onClick={() => requestInstall(plugin)}
                >
                  {sameVersion
                    ? t('plugins_manager.installed', 'Installed')
                    : local
                      ? isDowngrade
                        ? t('plugins_manager.downgrade', 'Downgrade')
                        : t('plugins_manager.update', 'Update')
                      : t('plugins_manager.install', 'Install')}
                </Button>
              </div>
            </div>
          )
        })}
      </div>

      <Pager
        total={pager.total}
        page={pager.page}
        pageCount={pager.pageCount}
        pageSize={pager.pageSize}
        onPage={pager.setPage}
        onPageSize={pager.setPageSize}
      />

      <AlertDialog open={pending !== null} onOpenChange={(open) => !open && setPending(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {pending?.kind === 'conflict'
                ? t('plugins_manager.overwrite_title', 'Overwrite the local plugin?')
                : pendingIsDowngrade
                  ? t('plugins_manager.downgrade_title', 'Downgrade the plugin?')
                  : t('plugins_manager.update_title', 'Update the plugin?')}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {pending?.kind === 'conflict'
                ? t(
                    'plugins_manager.overwrite_desc',
                    'A plugin with this id is already installed. Installing replaces its files; plugin history is kept.',
                  )
                : fillTemplate(
                    t(
                      'plugins_manager.update_desc',
                      '{name}: v{from} to v{to} from {registry}. The plugin files will be replaced; plugin history is kept.',
                    ),
                    {
                      name: pending?.plugin.name ?? '',
                      from: pendingLocalVersion,
                      to: pending?.plugin.version ?? '',
                      registry: pending?.plugin.registryName ?? '',
                    },
                  )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('plugins_manager.cancel', 'Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                const target = pending
                setPending(null)
                if (target) void runInstall(target.plugin, true)
              }}
            >
              {pending?.kind === 'conflict'
                ? t('plugins_manager.overwrite', 'Overwrite')
                : pendingIsDowngrade
                  ? t('plugins_manager.downgrade', 'Downgrade')
                  : t('plugins_manager.update', 'Update')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
