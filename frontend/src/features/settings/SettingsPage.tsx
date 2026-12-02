import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useTheme } from 'next-themes'
import { toast } from 'sonner'
import { RotateCcw, Save } from 'lucide-react'
import { ShadowFormHost, BorderedObjectFieldTemplate } from '../../components/ui/ShadowFormHost'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '../../components/ui/dialog'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '../../components/ui/alert-dialog'
import { Button } from '../../components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '../../components/ui/tabs'
import { useSettingsStore } from '../../stores/settingsStore'
import { countActiveTasks, useTaskStore } from '../../stores/taskStore'
import { usePluginStore } from '../../stores/pluginStore'
import { useT } from '../../contexts/TranslationContext'
import { fillTemplate } from '../../lib/i18n'
import { settingsApi } from '../../services/settingsApi'
import { appInfoApi } from '../../services/appInfoApi'
import { systemApi } from '../../services/systemApi'
import {
  buildGeneralUiSchema,
  buildInterpreterUiSchema,
  DEFAULT_MAX_OUTPUT_LINES,
  DEFAULT_RUNNER_OPTIONS,
  DEFAULT_RUNNER_PATHS,
  getGeneralSchema,
  getInterpreterSchema,
  INTERPRETERS,
} from './settingsSchema'
import { buildResetPatch, type SettingsTab } from './resetDefaults'
import { DataTab, defaultDataForm, validateDataForm, type DataFormValue } from './DataTab'
import {
  DataMigrationDialog,
  type DataMigrationRequest,
} from './DataMigrationDialog'
import {
  getProxySchema,
  getProxyUiSchema,
  initProxyData,
  mergeProxyFormData,
  readProxyData,
} from '../proxy/proxySchema'
import { ProxyPrefixListField } from '../../components/widgets/ProxyPrefixListWidget'
import { FolderPickerWidget } from '../../components/widgets/FolderPickerWidget'
import {
  ChoiceChipsWidget,
  ColorSwatchesWidget,
  FontSelectWidget,
  FontSizeInputWidget,
  isSettingsOverlayOpen,
} from '../../components/widgets/settings/SettingsWidgets'
import {
  applyAppearance,
  buildFontChoices,
  DEFAULT_APPEARANCE,
  normalizeInterfaceFont,
  normalizeMonoFont,
  type AppearanceSettings,
} from '../../lib/appearance'
import { fontApi } from '../../services/fontApi'
import { dataApi } from '../../services/dataApi'
import type {
  AppInfoDto,
  DataMigrationMode,
  DataMigrationResultDto,
  FontInfoDto,
  SettingsDto,
} from '../../types'

type FormData = Record<string, unknown>

const settingsWidgets = {
  colorSwatches: ColorSwatchesWidget,
  choiceChips: ChoiceChipsWidget,
  fontSizeInput: FontSizeInputWidget,
  fontSelect: FontSelectWidget,
  folderPicker: FolderPickerWidget,
}

// Custom RJSF fields for the proxy form (arrays need a field override, a widget is ignored).
const proxyFields = {
  proxyPrefixList: ProxyPrefixListField,
}

const formTemplates = {
  ObjectFieldTemplate: BorderedObjectFieldTemplate,
  ButtonTemplates: { SubmitButton: () => null },
}

function initGeneralData(s: SettingsDto): FormData {
  return {
    accentColor: s.accentColor ?? DEFAULT_APPEARANCE.accentColor,
    fontFamily: normalizeInterfaceFont(s.fontFamily),
    monoFontFamily: normalizeMonoFont(s.monoFontFamily),
    fontSize: s.fontSize ?? DEFAULT_APPEARANCE.fontSize,
    fontWeight: s.fontWeight ?? DEFAULT_APPEARANCE.fontWeight,
    maxOutputLines: s.maxOutputLines ?? DEFAULT_MAX_OUTPUT_LINES,
  }
}

function initDataData(s: SettingsDto): DataFormValue {
  const fallback = defaultDataForm()
  return {
    dataDirectory: s.dataDirectory || fallback.dataDirectory,
    level: s.log?.level ?? fallback.level,
    retentionDays: s.log?.retentionDays ?? fallback.retentionDays,
    compressThresholdMiB: s.log?.compressThresholdMiB ?? fallback.compressThresholdMiB,
    maxInlineMiB: s.log?.maxInlineMiB ?? fallback.maxInlineMiB,
  }
}

function initInterpreterData(s: SettingsDto): FormData {
  const data: FormData = {}
  for (const it of INTERPRETERS) {
    data[`${it.id}Path`] = s.runnerPaths?.[it.id] ?? DEFAULT_RUNNER_PATHS[it.id] ?? ''
    data[`${it.id}Options`] = s.runnerOptions?.[it.id] ?? DEFAULT_RUNNER_OPTIONS[it.id] ?? ''
  }
  return data
}

function buildRunnerMaps(data: FormData) {
  const runnerPaths: Record<string, string> = {}
  const runnerOptions: Record<string, string> = {}
  for (const it of INTERPRETERS) {
    runnerPaths[it.id] = String(data[`${it.id}Path`] ?? '')
    runnerOptions[it.id] = String(data[`${it.id}Options`] ?? '')
  }
  return { runnerPaths, runnerOptions }
}

/** Summary shown after the old data was moved to the new directory. */
function migrationToastMessage(
  t: (key: string, fallback?: string) => string,
  result: DataMigrationResultDto,
  targetDir: string,
): string {
  let message = fillTemplate(t('toast.data_migrated', 'Moved {count} file(s) to {path}'), {
    count: String(result.migrated),
    path: targetDir,
  })
  if (result.deleted > 0) {
    message +=
      ' · ' +
      fillTemplate(t('toast.data_migration_deleted', 'removed {count} old file(s)'), {
        count: String(result.deleted),
      })
  }
  return message
}

/**
 * Detects the backend's "directory locked while tasks are running" rejection and returns the
 * active task count from its message (null for any other error).
 */
function blockedTaskCount(error: unknown): number | null {
  const message = error instanceof Error ? error.message : String(error)
  if (!message.includes('still running')) return null
  const match = /(\d+)\s+task/.exec(message)
  return match ? Number(match[1]) : 1
}

/**
 * Detects the backend's "directory locked while an install or registry pull is in flight"
 * rejection. Those operations can run for minutes, so the save simply has to be retried later.
 */
function isRegistryBusyError(error: unknown): boolean {
  const message = error instanceof Error ? error.message : String(error)
  return message.includes('install or registry update is in progress')
}

interface SettingsPageProps {
  open: boolean
  onClose: () => void
}

export function SettingsPage({ open, onClose }: SettingsPageProps) {
  const { saveSettings } = useSettingsStore()
  const plugins = usePluginStore((s) => s.plugins)
  const { t } = useT()
  // next-themes provides theme state centrally, so no MutationObserver on the html class is needed.
  const { resolvedTheme } = useTheme()
  const isDark = resolvedTheme === 'dark'

  const [tab, setTab] = useState<SettingsTab>('general')
  const [generalData, setGeneralData] = useState<FormData>({})
  const [dataData, setDataData] = useState<DataFormValue>(() => defaultDataForm())
  const [interpreterData, setInterpreterData] = useState<FormData>({})
  const [proxyData, setProxyData] = useState<FormData>(() => initProxyData(null))
  const [appInfo, setAppInfo] = useState<AppInfoDto | null>(null)
  const [systemFonts, setSystemFonts] = useState<FontInfoDto[]>([])
  const [resetOpen, setResetOpen] = useState(false)
  // Non-null while the "wait for the running tasks" dialog is shown (the save/reset was refused).
  const [blockedTasks, setBlockedTasks] = useState<number | null>(null)
  // Pending "what happens to the old data?" question; the save flow awaits its answer.
  const [migrationPrompt, setMigrationPrompt] = useState<DataMigrationRequest | null>(null)
  const migrationResolveRef = useRef<((mode: DataMigrationMode | null) => void) | null>(null)

  const generalFormRef = useRef<any>(null)
  const interpreterFormRef = useRef<any>(null)
  const proxyFormRef = useRef<any>(null)
  // Shared by Save/Reset: ignore re-entry while waiting for the IPC write, so stale snapshots of whole-object writes don't overwrite each other
  const busyRef = useRef(false)
  const latestGeneralRef = useRef<FormData>({})

  // Live appearance preview: composed from "persisted settings + current pending form values + temporary hover values",
  // written directly to the <html> CSS variables; not persisted (persistence only happens on Save / Reset).
  const applyPreview = useCallback((patch?: Partial<AppearanceSettings>) => {
    const persisted = useSettingsStore.getState().settings
    const form = latestGeneralRef.current
    applyAppearance({
      accentColor: (form.accentColor as string) ?? persisted?.accentColor,
      fontFamily: (form.fontFamily as string) ?? persisted?.fontFamily,
      monoFontFamily: (form.monoFontFamily as string) ?? persisted?.monoFontFamily,
      fontSize: Number(form.fontSize) || persisted?.fontSize,
      fontWeight: Number(form.fontWeight) || persisted?.fontWeight,
      ...patch,
    })
  }, [])

  const handlePreview = useCallback(
    (patch: Record<string, unknown>) => applyPreview(patch as Partial<AppearanceSettings>),
    [applyPreview],
  )
  const handlePreviewEnd = useCallback(() => applyPreview(), [applyPreview])

  // On open, reset to persisted values (discard the previous unsaved edits) and make sure appearance matches disk state.
  useEffect(() => {
    if (!open) return
    const current = useSettingsStore.getState().settings
    if (!current) return
    setTab('general')
    setGeneralData(initGeneralData(current))
    setDataData(initDataData(current))
    setInterpreterData(initInterpreterData(current))
    setProxyData(initProxyData(current))
    applyAppearance(current)
  }, [open])

  // Form values change while open (selecting a chip, etc.) → keep the preview consistent
  useEffect(() => {
    if (!open) return
    latestGeneralRef.current = generalData
    applyPreview()
  }, [open, generalData, applyPreview])

  // Load About data on demand
  useEffect(() => {
    if (!open || appInfo) return
    let cancelled = false
    appInfoApi
      .getAppInfo()
      .then((info) => {
        if (!cancelled) setAppInfo(info)
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [open, appInfo])

  // Load the system font list on demand (backend scan results are cached in-process)
  useEffect(() => {
    if (!open) return
    let cancelled = false
    fontApi
      .listFonts()
      .then((fonts) => {
        if (!cancelled) setSystemFonts(fonts)
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [open])

  const fontChoices = useMemo(
    () => ({
      interfaceFonts: buildFontChoices(systemFonts),
      monospaceFonts: buildFontChoices(systemFonts, { monospace: true }),
    }),
    [systemFonts],
  )

  // When a saved font has been uninstalled: after opening settings, fall back to the default font and notify.
  // Only the form/preview are corrected; persistence is still decided by Save (keeping the "Save writes to disk" convention).
  const fontCheckDone = useRef(false)
  useEffect(() => {
    if (!open) {
      fontCheckDone.current = false
      return
    }
    if (fontCheckDone.current || systemFonts.length === 0) return
    fontCheckDone.current = true

    const interfaceKeys = new Set(fontChoices.interfaceFonts.map((f) => f.family.toLowerCase()))
    const monoKeys = new Set(fontChoices.monospaceFonts.map((f) => f.family.toLowerCase()))
    const form = latestGeneralRef.current
    const fontFamily = String(form.fontFamily ?? '')
    const monoFontFamily = String(form.monoFontFamily ?? '')
    const missingInterface = fontFamily !== '' && !interfaceKeys.has(fontFamily.toLowerCase())
    const missingMono = monoFontFamily !== '' && !monoKeys.has(monoFontFamily.toLowerCase())
    if (!missingInterface && !missingMono) return

    setGeneralData((prev) => ({
      ...prev,
      ...(missingInterface ? { fontFamily: DEFAULT_APPEARANCE.fontFamily } : null),
      ...(missingMono ? { monoFontFamily: DEFAULT_APPEARANCE.monoFontFamily } : null),
    }))
    toast.warning(t('toast.font_missing_fallback'))
  }, [open, systemFonts, fontChoices, t])

  const handleClose = useCallback(() => {
    // A pending directory question is cancelled together with the dialog (the save is aborted)
    migrationResolveRef.current?.(null)
    migrationResolveRef.current = null
    setMigrationPrompt(null)

    // Closing rolls back all unsaved previews
    const current = useSettingsStore.getState().settings
    if (current) applyAppearance(current)
    onClose()
  }, [onClose])

  // The save flow pauses here while the user decides what happens to the old data.
  const askDataMigration = useCallback(
    (request: DataMigrationRequest) =>
      new Promise<DataMigrationMode | null>((resolve) => {
        migrationResolveRef.current = resolve
        setMigrationPrompt(request)
      }),
    [],
  )

  const handleMigrationSelect = useCallback((mode: DataMigrationMode | null) => {
    const resolve = migrationResolveRef.current
    migrationResolveRef.current = null
    setMigrationPrompt(null)
    resolve?.(mode)
  }, [])

  const generalSchema = useMemo(() => getGeneralSchema(t), [t])
  const interpreterSchema = useMemo(() => getInterpreterSchema(t), [t])
  const proxySchema = useMemo(() => getProxySchema(t, { github: false }), [t])
  const proxyUiSchema = useMemo(() => getProxyUiSchema(t, { github: false }), [t])
  const generalUiSchema = useMemo(
    () => buildGeneralUiSchema(t, fontChoices, { onPreview: handlePreview, onPreviewEnd: handlePreviewEnd }),
    [t, fontChoices, handlePreview, handlePreviewEnd],
  )
  const interpreterUiSchema = useMemo(() => buildInterpreterUiSchema(t), [t])

  const handleSave = useCallback(async () => {
    if (busyRef.current) return
    busyRef.current = true
    try {
      const generalValid = generalFormRef.current?.validateForm?.() ?? true
      if (!generalValid) {
        setTab('general')
        return
      }
      const dataError = validateDataForm(dataData)
      if (dataError) {
        setTab('data')
        toast.error(t(dataError))
        return
      }
      const interpreterValid = interpreterFormRef.current?.validateForm?.() ?? true
      if (!interpreterValid) {
        setTab('interpreter')
        return
      }
      const proxyValid = proxyFormRef.current?.validateForm?.() ?? true
      if (!proxyValid) {
        setTab('proxy')
        return
      }
      const current = useSettingsStore.getState().settings
      if (!current) return
      const { runnerPaths, runnerOptions } = buildRunnerMaps(interpreterData)
      const next: SettingsDto = {
        ...current,
        accentColor: String(generalData.accentColor ?? DEFAULT_APPEARANCE.accentColor),
        fontFamily: normalizeInterfaceFont(String(generalData.fontFamily ?? '')),
        monoFontFamily: normalizeMonoFont(String(generalData.monoFontFamily ?? '')),
        fontSize: Number(generalData.fontSize) || DEFAULT_APPEARANCE.fontSize,
        fontWeight: Number(generalData.fontWeight) || DEFAULT_APPEARANCE.fontWeight,
        maxOutputLines: Number(generalData.maxOutputLines) || DEFAULT_MAX_OUTPUT_LINES,
        dataDirectory: dataData.dataDirectory.trim() || current.dataDirectory,
        log: {
          level: dataData.level,
          retentionDays: dataData.retentionDays,
          compressThresholdMiB: dataData.compressThresholdMiB,
          maxInlineMiB: dataData.maxInlineMiB,
        },
        runnerPaths,
        runnerOptions,
        proxy: readProxyData(proxyData),
      }

      const dataDirectoryChanged = next.dataDirectory !== current.dataDirectory

      // A task started from the current directory is still running: swapping it now would leave
      // the process pointing at files the plugin scan no longer sees.
      if (dataDirectoryChanged) {
        const active = countActiveTasks(useTaskStore.getState().tasks)
        if (active > 0) {
          setBlockedTasks(active)
          return
        }
      }

      // The old data may be left behind: ask what to do before anything is written. The move runs
      // after the save succeeds, so a rejected save never destroys data for a setting that was not
      // applied. "skip" only switches and activates the new location.
      let migrationMode: DataMigrationMode = 'skip'
      if (dataDirectoryChanged) {
        try {
          const state = await dataApi.inspect(current.dataDirectory, next.dataDirectory)
          if (!state.same && state.oldHasData) {
            const mode = await askDataMigration({
              oldDir: current.dataDirectory,
              newDir: next.dataDirectory,
              newHasData: state.newHasData,
            })
            // Cancelled: keep the old directory setting and the old data untouched.
            if (!mode) return
            migrationMode = mode
          }
        } catch (error) {
          toast.error(
            `${t('toast.data_migration_failed', 'Data directory migration failed')}: ${
              error instanceof Error ? error.message : String(error)
            }`,
          )
          return
        }
      }

      try {
        await saveSettings(next)
      } catch (error) {
        // The backend applies the same rule and is authoritative (the local task list can be stale).
        const active = blockedTaskCount(error)
        if (active !== null) {
          setBlockedTasks(active)
          return
        }
        if (isRegistryBusyError(error)) {
          toast.error(t('toast.settings_directory_busy'))
          return
        }
        toast.error(t('toast.settings_save_failed'))
        return
      }
      applyAppearance(next)
      toast.success(t('toast.settings_saved'))

      if (dataDirectoryChanged) {
        try {
          const result = await dataApi.migrate(current.dataDirectory, next.dataDirectory, migrationMode)
          if (migrationMode !== 'skip') {
            toast.success(migrationToastMessage(t, result, next.dataDirectory))
          }
        } catch (error) {
          toast.error(
            `${t('toast.data_migration_failed', 'Data directory migration failed')}: ${
              error instanceof Error ? error.message : String(error)
            }`,
          )
        }
        // The directory takes effect immediately: rescan and refresh the sidebar. Reload also closes
        // tabs whose plugin vanished from the new directory.
        void usePluginStore.getState().reloadPlugins()
      }
      onClose()
    } finally {
      busyRef.current = false
    }
  }, [generalData, dataData, interpreterData, proxyData, saveSettings, askDataMigration, t, onClose])

  // Reset: resets only the visible options of the current tab and persists immediately after confirmation (Save still saves everything).
  const handleReset = useCallback(async () => {
    const current = useSettingsStore.getState().settings
    const patch = buildResetPatch(tab)
    if (busyRef.current || !current || !patch) return
    busyRef.current = true

    try {
      const next: SettingsDto = { ...current, ...patch }

      await saveSettings(next)
      if (tab === 'general') {
        setGeneralData(initGeneralData(next))
        applyAppearance(next)
      } else if (tab === 'data') {
        setDataData(initDataData(next))
      } else if (tab === 'interpreter') {
        setInterpreterData(initInterpreterData(next))
      } else if (tab === 'proxy') {
        setProxyData(initProxyData(next))
      }
      toast.success(t('toast.settings_reset'))
    } catch (error) {
      const active = blockedTaskCount(error)
      if (active !== null) {
        setBlockedTasks(active)
      } else if (isRegistryBusyError(error)) {
        toast.error(t('toast.settings_directory_busy'))
      } else {
        toast.error(t('toast.settings_save_failed'))
      }
    } finally {
      busyRef.current = false
    }
  }, [tab, saveSettings, t])

  const handleOpenRepository = useCallback(async () => {
    if (!appInfo?.repository) return
    try {
      await systemApi.openUrl(appInfo.repository)
    } catch {
      toast.error(t('toast.open_url_failed'))
    }
  }, [appInfo, t])

  const showFooter = tab !== 'about'

  return (
    <Dialog open={open} onOpenChange={(o) => { if (!o) handleClose() }}>
      <DialogContent
        className="flex h-[80vh] max-h-[860px] min-h-[440px] w-[76vw] min-w-[560px] max-w-[960px] flex-col gap-0 overflow-hidden p-0 sm:max-w-[960px]"
        // While the font dropdown is open, Esc closes only the dropdown, not the whole settings dialog
        onEscapeKeyDown={(e) => {
          if (isSettingsOverlayOpen()) e.preventDefault()
        }}
      >
        <DialogHeader className="border-b border-border px-5 py-4">
          <DialogTitle className="text-sm font-semibold">{t('settings.title')}</DialogTitle>
        </DialogHeader>

        <Tabs
          value={tab}
          onValueChange={(v) => setTab(v as SettingsTab)}
          className="flex min-h-0 flex-1 flex-col gap-0"
        >
          <div className="border-b border-border px-5">
            <TabsList variant="line" className="h-9 w-full justify-start rounded-none border-0 p-0">
              <TabsTrigger value="general" className="flex-none px-3 text-xs">
                {t('settings.tabs.general')}
              </TabsTrigger>
              <TabsTrigger value="data" className="flex-none px-3 text-xs">
                {t('settings.tabs.data')}
              </TabsTrigger>
              <TabsTrigger value="interpreter" className="flex-none px-3 text-xs">
                {t('settings.tabs.interpreter')}
              </TabsTrigger>
              <TabsTrigger value="proxy" className="flex-none px-3 text-xs">
                {t('settings.tabs.proxy')}
              </TabsTrigger>
              <TabsTrigger value="about" className="flex-none px-3 text-xs">
                {t('settings.tabs.about')}
              </TabsTrigger>
            </TabsList>
          </div>

          <div className="min-h-0 flex-1 overflow-auto px-5 py-4">
            {/* Both forms stay mounted (toggled via hidden) so both can be validated on Save */}
            <div className={tab === 'general' ? '' : 'hidden'}>
              <ShadowFormHost
                isDark={isDark}
                schema={generalSchema}
                uiSchema={generalUiSchema}
                formData={generalData}
                onChange={(data) => setGeneralData(data)}
                formRef={generalFormRef}
                widgets={settingsWidgets}
                templates={formTemplates}
                onSubmit={() => {}}
              />
            </div>
            <div className={tab === 'data' ? '' : 'hidden'}>
              <DataTab
                value={dataData}
                onChange={setDataData}
                pluginCount={plugins.length}
              />
            </div>
            <div className={tab === 'interpreter' ? '' : 'hidden'}>
              <ShadowFormHost
                isDark={isDark}
                schema={interpreterSchema}
                uiSchema={interpreterUiSchema}
                formData={interpreterData}
                onChange={(data) => setInterpreterData(data)}
                formRef={interpreterFormRef}
                widgets={settingsWidgets}
                templates={formTemplates}
                onSubmit={() => {}}
              />
            </div>
            <div className={tab === 'proxy' ? '' : 'hidden'}>
              <ShadowFormHost
                isDark={isDark}
                schema={proxySchema}
                uiSchema={proxyUiSchema}
                formData={proxyData}
                onChange={(data) => setProxyData((previous) => mergeProxyFormData(previous, data))}
                formRef={proxyFormRef}
                widgets={settingsWidgets}
                fields={proxyFields}
                templates={formTemplates}
                onSubmit={() => {}}
              />
            </div>
            {tab === 'about' && (
              <div className="flex flex-col gap-3">
                <div className="rounded-lg border border-border p-4">
                  <div className="text-xs text-muted-foreground">
                    {t('settings.about.version')}
                  </div>
                  <div className="mt-1 text-sm font-medium">{appInfo?.version ?? '—'}</div>
                </div>
                <div className="rounded-lg border border-border p-4">
                  <div className="text-xs text-muted-foreground">
                    {t('settings.about.repository')}
                  </div>
                  <Button
                    variant="link"
                    className="mt-1 h-auto justify-start px-0 text-left text-sm whitespace-normal break-all"
                    onClick={handleOpenRepository}
                  >
                    {appInfo?.repository ?? '—'}
                  </Button>
                </div>
              </div>
            )}
          </div>
        </Tabs>

        {showFooter && (
          <div className="flex items-center justify-between gap-2 border-t border-border px-5 py-4">
            <AlertDialog open={resetOpen} onOpenChange={setResetOpen}>
              <AlertDialogTrigger asChild>
                <Button variant="soft" size="sm" danger>
                  <RotateCcw aria-hidden />
                  {t('button.reset_settings')}
                </Button>
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>{t('settings.reset_confirm_title')}</AlertDialogTitle>
                  <AlertDialogDescription>
                    {t('settings.reset_confirm_desc')}
                  </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>{t('common.cancel')}</AlertDialogCancel>
                  <AlertDialogAction
                    onClick={() => {
                      setResetOpen(false)
                      void handleReset()
                    }}
                  >
                    {t('button.reset_settings')}
                  </AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
            <Button size="sm" onClick={handleSave}>
              <Save aria-hidden />
              {t('button.save_settings')}
            </Button>
          </div>
        )}
      </DialogContent>

      {/* Sits above the settings dialog while a save waits for the registry directory decision. */}
      <DataMigrationDialog request={migrationPrompt} onSelect={handleMigrationSelect} />

      {/* Directory settings are locked while tasks are running; this is informational only
          (no "save anyway" path, on purpose). */}
      <AlertDialog
        open={blockedTasks !== null}
        onOpenChange={(isOpen) => {
          if (!isOpen) setBlockedTasks(null)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('settings.blocked_title')}</AlertDialogTitle>
            <AlertDialogDescription>
              {fillTemplate(t('settings.blocked_tasks'), { count: String(blockedTasks ?? 0) })}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogAction onClick={() => setBlockedTasks(null)}>
              {t('common.ok')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  )
}
