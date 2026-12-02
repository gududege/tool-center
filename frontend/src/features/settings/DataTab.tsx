import { useCallback, useEffect, useState } from 'react'
import { toast } from 'sonner'
import { ExternalLink, FolderOpen, RefreshCw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useT } from '../../contexts/TranslationContext'
import { openDirectoryDialog } from '../../services/dialogApi'
import { registryApi } from '../../services/registryApi'
import { runtimeApi } from '../../services/runtimeApi'
import type { RuntimePathsDto } from '../../types'
import {
  DEFAULT_COMPRESS_THRESHOLD_MIB,
  DEFAULT_DATA_DIRECTORY,
  DEFAULT_LOG_LEVEL,
  DEFAULT_MAX_INLINE_MIB,
  DEFAULT_RETENTION_DAYS,
  LOG_LEVELS,
  MAX_INLINE_MIB,
  MAX_RETENTION_DAYS,
  MIN_INLINE_MIB,
  MIN_RETENTION_DAYS,
  type LogLevelOption,
} from './settingsSchema'

export interface DataFormValue {
  dataDirectory: string
  level: LogLevelOption
  retentionDays: number
  compressThresholdMiB: number
  maxInlineMiB: number
}

export function defaultDataForm(): DataFormValue {
  return {
    dataDirectory: DEFAULT_DATA_DIRECTORY,
    level: DEFAULT_LOG_LEVEL as LogLevelOption,
    retentionDays: DEFAULT_RETENTION_DAYS,
    compressThresholdMiB: DEFAULT_COMPRESS_THRESHOLD_MIB,
    maxInlineMiB: DEFAULT_MAX_INLINE_MIB,
  }
}

/** Returns an i18n key for the first validation error, or null. */
export function validateDataForm(value: DataFormValue): string | null {
  if (!value.dataDirectory.trim()) return 'settings.data.error_path'
  if (!LOG_LEVELS.includes(value.level)) return 'settings.data.error_level'
  if (
    !Number.isInteger(value.retentionDays) ||
    value.retentionDays < MIN_RETENTION_DAYS ||
    value.retentionDays > MAX_RETENTION_DAYS
  ) {
    return 'settings.data.error_retention'
  }
  if (
    !Number.isInteger(value.compressThresholdMiB) ||
    value.compressThresholdMiB < MIN_INLINE_MIB ||
    value.compressThresholdMiB > MAX_INLINE_MIB
  ) {
    return 'settings.data.error_threshold'
  }
  if (
    !Number.isInteger(value.maxInlineMiB) ||
    value.maxInlineMiB < MIN_INLINE_MIB ||
    value.maxInlineMiB > MAX_INLINE_MIB
  ) {
    return 'settings.data.error_cap'
  }
  if (value.maxInlineMiB < value.compressThresholdMiB) return 'settings.data.error_cap_order'
  return null
}

function formatBytes(size: number): string {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KiB`
  if (size < 1024 * 1024 * 1024) return `${(size / (1024 * 1024)).toFixed(1)} MiB`
  return `${(size / (1024 * 1024 * 1024)).toFixed(2)} GiB`
}

interface DataTabProps {
  value: DataFormValue
  onChange: (value: DataFormValue) => void
  pluginCount: number
}

export function DataTab({ value, onChange, pluginCount }: DataTabProps) {
  const { t } = useT()
  const [paths, setPaths] = useState<RuntimePathsDto | null>(null)
  const [logSize, setLogSize] = useState<number | null>(null)
  const [registryCount, setRegistryCount] = useState<number | null>(null)
  const [refreshing, setRefreshing] = useState(false)

  const refresh = useCallback(async () => {
    setRefreshing(true)
    try {
      const [nextPaths, nextSize, registries] = await Promise.all([
        runtimeApi.getRuntimePaths(),
        runtimeApi.getLogSize().catch(() => null),
        registryApi.listRegistries().catch(() => []),
      ])
      setPaths(nextPaths)
      setLogSize(nextSize)
      setRegistryCount(registries.length)
    } finally {
      setRefreshing(false)
    }
  }, [])

  useEffect(() => {
    void refresh()
  }, [refresh])

  const patch = (fields: Partial<DataFormValue>) => onChange({ ...value, ...fields })

  const openDataDirectory = async () => {
    try {
      await runtimeApi.openDirectory('data')
    } catch (error) {
      toast.error(t('settings.data.open_failed'), {
        description: error instanceof Error ? error.message : String(error),
      })
    }
  }

  const browseDataDirectory = async () => {
    const dir = await openDirectoryDialog({ title: t('settings.data.select_directory') })
    if (dir) patch({ dataDirectory: dir })
  }

  return (
    <div className="flex flex-col gap-3">
      <div className="rounded-lg border border-border p-4">
        <div className="text-xs font-semibold">{t('settings.data.data_directory')}</div>
        <p className="mt-1 text-xs text-muted-foreground">
          {t('settings.data.data_directory_desc')}
        </p>
        <div className="mt-2 flex gap-2">
          <Input
            className="h-8 flex-1 text-xs"
            value={value.dataDirectory}
            onChange={(e) => patch({ dataDirectory: e.target.value })}
            placeholder={DEFAULT_DATA_DIRECTORY}
          />
          <Button variant="soft" size="sm" type="button" onClick={browseDataDirectory}>
            <FolderOpen aria-hidden />
            {t('settings.data.browse')}
          </Button>
          <Button variant="soft" size="sm" type="button" onClick={() => void openDataDirectory()}>
            <ExternalLink aria-hidden />
            {t('settings.data.open')}
          </Button>
        </div>
      </div>

      <div className="flex items-center justify-between">
        <div className="text-xs text-muted-foreground">{t('settings.data.summary')}</div>
        <Button variant="ghost" size="sm" type="button" disabled={refreshing} onClick={() => void refresh()}>
          <RefreshCw aria-hidden className={refreshing ? 'animate-spin' : undefined} />
          {refreshing ? t('settings.data.refreshing') : t('settings.data.refresh')}
        </Button>
      </div>

      {/* Plugins group */}
      <div className="rounded-lg border border-border p-4">
        <div className="text-xs font-semibold">{t('settings.data.group_plugins')}</div>
        <InfoRow label={t('settings.data.installed')} value={String(pluginCount)} />
        <InfoRow label={t('settings.data.path')} value={paths?.pluginsDirectory ?? '—'} />
      </div>

      {/* Registry group */}
      <div className="rounded-lg border border-border p-4">
        <div className="text-xs font-semibold">{t('settings.data.group_registry')}</div>
        <InfoRow
          label={t('settings.data.registry_count')}
          value={registryCount === null ? '—' : String(registryCount)}
        />
        <InfoRow label={t('settings.data.path')} value={paths?.registryDirectory ?? '—'} />
      </div>

      {/* Log group */}
      <div className="rounded-lg border border-border p-4">
        <div className="text-xs font-semibold">{t('settings.data.group_log')}</div>

        <label className="mt-2 flex items-center justify-between gap-3 text-xs">
          <span className="text-muted-foreground">{t('settings.data.log_level')}</span>
          <select
            className="h-8 w-40 rounded-md border border-input bg-background px-2 text-xs"
            value={value.level}
            onChange={(e) => patch({ level: e.target.value as LogLevelOption })}
          >
            {LOG_LEVELS.map((level) => (
              <option key={level} value={level}>
                {t(`settings.data.level_${level}`)}
              </option>
            ))}
          </select>
        </label>

        <NumberRow
          label={t('settings.data.retention_days')}
          hint={t('settings.data.retention_hint')}
          value={value.retentionDays}
          min={MIN_RETENTION_DAYS}
          max={MAX_RETENTION_DAYS}
          onChange={(n) => patch({ retentionDays: n })}
        />
        <NumberRow
          label={t('settings.data.compress_threshold')}
          hint={t('settings.data.compress_threshold_hint')}
          value={value.compressThresholdMiB}
          min={MIN_INLINE_MIB}
          max={MAX_INLINE_MIB}
          onChange={(n) => patch({ compressThresholdMiB: n })}
        />
        <NumberRow
          label={t('settings.data.max_inline')}
          hint={t('settings.data.max_inline_hint')}
          value={value.maxInlineMiB}
          min={MIN_INLINE_MIB}
          max={MAX_INLINE_MIB}
          onChange={(n) => patch({ maxInlineMiB: n })}
        />

        <InfoRow
          label={t('settings.data.log_size')}
          value={logSize === null ? t('settings.data.computing') : formatBytes(logSize)}
        />
        <InfoRow label={t('settings.data.path')} value={paths?.logDirectory ?? '—'} />
      </div>
    </div>
  )
}

function InfoRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="mt-2 flex items-start justify-between gap-3 text-xs">
      <span className="shrink-0 text-muted-foreground">{label}</span>
      <span className="min-w-0 break-all text-right">{value}</span>
    </div>
  )
}

function NumberRow({
  label,
  hint,
  value,
  min,
  max,
  onChange,
}: {
  label: string
  hint: string
  value: number
  min: number
  max: number
  onChange: (value: number) => void
}) {
  return (
    <label className="mt-3 flex items-center justify-between gap-3 text-xs">
      <span>
        <span className="text-muted-foreground">{label}</span>
        <span className="ml-2 text-[11px] text-muted-foreground/70">{hint}</span>
      </span>
      <Input
        className="h-8 w-24 text-right text-xs"
        type="number"
        min={min}
        max={max}
        value={Number.isFinite(value) ? value : ''}
        onChange={(e) => onChange(Number(e.target.value))}
      />
    </label>
  )
}
