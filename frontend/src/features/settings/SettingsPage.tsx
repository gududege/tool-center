import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useTheme } from 'next-themes'
import { toast } from 'sonner'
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
  DEFAULT_PLUGIN_DIRECTORY,
  DEFAULT_REGISTRY_DIRECTORY,
  DEFAULT_RUNNER_OPTIONS,
  DEFAULT_RUNNER_PATHS,
  getGeneralSchema,
  getInterpreterSchema,
  getPluginsSchema,
  INTERPRETERS,
  PLUGINS_UI_SCHEMA,
} from './settingsSchema'
import { buildResetPatch, type SettingsTab } from './resetDefaults'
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
import { registryApi } from '../../services/registryApi'
import type {
  AppInfoDto,
  FontInfoDto,
  RegistryMigrationMode,
  RegistryMigrationResultDto,
  SettingsDto,
} from '../../types'
import { RegistryMigrationDialog, type RegistryMigrationRequest } from './RegistryMigrationDialog'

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
  }
}

function initPluginsData(s: SettingsDto): FormData {
  return {
    pluginDirectory: s.pluginDirectory ?? DEFAULT_PLUGIN_DIRECTORY,
    registryDirectory: s.registryDirectory ?? DEFAULT_REGISTRY_DIRECTORY,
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

/** Summary shown after the old registry data was moved to the new directory. */
function migrationToastMessage(
  t: (key: string, fallback?: string) => string,
  result: RegistryMigrationResultDto,
  targetDir: string,
): string {
  let message = fillTemplate(t('toast.registry_migrated', 'Migrated {count} file(s) to {path}'), {
    count: String(result.migrated),
    path: targetDir,
  })
  if (result.skipped > 0) {
    message +=
      ' · ' +
      fillTemplate(t('toast.registry_migration_skipped', 'kept {count} existing file(s)'), {
        count: String(result.skipped),
      })
  }
  if (result.deleted > 0) {
    message +=
      ' · ' +
      fillTemplate(t('toast.registry_migration_deleted', 'removed {count} old file(s)'), {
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
  const { t } = useT()
  // next-themes provides theme state centrally, so no MutationObserver on the html class is needed.
  const { resolvedTheme } = useTheme()
  const isDark = resolvedTheme === 'dark'

  const [tab, setTab] = useState<SettingsTab>('general')
  const [generalData, setGeneralData] = useState<FormData>({})
  const [pluginsData, setPluginsData] = useState<FormData>({})
  const [interpreterData, setInterpreterData] = useState<FormData>({})
  const [proxyData, setProxyData] = useState<FormData>(() => initProxyData(null))
  const [appInfo, setAppInfo] = useState<AppInfoDto | null>(null)
  const [systemFonts, setSystemFonts] = useState<FontInfoDto[]>([])
  const [resetOpen, setResetOpen] = useState(false)
  // Non-null while the "wait for the running tasks" dialog is shown (the save/reset was refused).
  const [blockedTasks, setBlockedTasks] = useState<number | null>(null)
  // Pending "what happens to the old registry data?" question; the save flow awaits its answer.
  const [migrationPrompt, setMigrationPrompt] = useState<RegistryMigrationRequest | null>(null)
  const migrationResolveRef = useRef<((mode: RegistryMigrationMode | null) => void) | null>(null)

  const generalFormRef = useRef<any>(null)
  const pluginsFormRef = useRef<any>(null)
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
    setPluginsData(initPluginsData(current))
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

  // The save flow pauses here while the user decides what happens to the old registry data.
  const askMigrationMode = useCallback(
    (request: RegistryMigrationRequest) =>
      new Promise<RegistryMigrationMode | null>((resolve) => {
        migrationResolveRef.current = resolve
        setMigrationPrompt(request)
      }),
    [],
  )

  const handleMigrationSelect = useCallback((mode: RegistryMigrationMode | null) => {
    const resolve = migrationResolveRef.current
    migrationResolveRef.current = null
    setMigrationPrompt(null)
    resolve?.(mode)
  }, [])

  const generalSchema = useMemo(() => getGeneralSchema(t), [t])
  const pluginsSchema = useMemo(() => getPluginsSchema(t), [t])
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
      const pluginsValid = pluginsFormRef.current?.validateForm?.() ?? true
      if (!pluginsValid) {
        setTab('plugins')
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
      // An empty directory field is ignored by SaveSettings (it keeps the stored value). Resolve it
      // here as well, so the copy kept in the Zustand store matches what ends up on disk.
      const nextPluginDirectory =
        String(pluginsData.pluginDirectory ?? '') || current.pluginDirectory || DEFAULT_PLUGIN_DIRECTORY
      const nextRegistryDirectory =
        String(pluginsData.registryDirectory ?? '') ||
        current.registryDirectory ||
        DEFAULT_REGISTRY_DIRECTORY
      const next: SettingsDto = {
        ...current,
        accentColor: String(generalData.accentColor ?? DEFAULT_APPEARANCE.accentColor),
        fontFamily: normalizeInterfaceFont(String(generalData.fontFamily ?? '')),
        monoFontFamily: normalizeMonoFont(String(generalData.monoFontFamily ?? '')),
        fontSize: Number(generalData.fontSize) || DEFAULT_APPEARANCE.fontSize,
        fontWeight: Number(generalData.fontWeight) || DEFAULT_APPEARANCE.fontWeight,
        pluginDirectory: nextPluginDirectory,
        registryDirectory: nextRegistryDirectory,
        runnerPaths,
        runnerOptions,
        proxy: readProxyData(proxyData),
      }

      const pluginDirectoryChanged = nextPluginDirectory !== current.pluginDirectory
      const registryDirectoryChanged = nextRegistryDirectory !== current.registryDirectory
      const directoryChanged = pluginDirectoryChanged || registryDirectoryChanged

      // A task started from the current directories is still running: swapping them now would
      // leave the process pointing at files the plugin scan no longer sees.
      if (directoryChanged) {
        const active = countActiveTasks(useTaskStore.getState().tasks)
        if (active > 0) {
          setBlockedTasks(active)
          return
        }
      }

      // A changed registry directory may leave the old registry data behind: ask what to do with it
      // before anything is written. The move itself runs after the save succeeds, so a rejected save
      // never destroys data for a setting that was not applied.
      const oldRegistryDirectory = current.registryDirectory ?? DEFAULT_REGISTRY_DIRECTORY
      let migrationMode: RegistryMigrationMode | null = null
      if (registryDirectoryChanged) {
        try {
          const state = await registryApi.inspectDirectory(oldRegistryDirectory, nextRegistryDirectory)
          if (!state.same && state.oldHasData) {
            const mode = await askMigrationMode({
              oldDir: oldRegistryDirectory,
              newDir: nextRegistryDirectory,
              newHasData: state.newHasData,
            })
            // Cancelled: keep the old directory setting and the old data untouched.
            if (!mode) return
            migrationMode = mode
          }
        } catch (error) {
          toast.error(
            `${t('toast.registry_migration_failed', 'Registry data migration failed')}: ${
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
      if (pluginDirectoryChanged) {
        // The plugin directory takes effect immediately: rescan and refresh the sidebar. Reload
        // also closes tabs whose plugin vanished from the new directory.
        void usePluginStore.getState().reloadPlugins()
      }
      if (migrationMode) {
        let result: RegistryMigrationResultDto
        try {
          result = await registryApi.migrateDirectory(
            oldRegistryDirectory,
            nextRegistryDirectory,
            migrationMode,
          )
        } catch (error) {
          toast.error(
            `${t('toast.registry_migration_failed', 'Registry data migration failed')}: ${
              error instanceof Error ? error.message : String(error)
            }`,
          )
          onClose()
          return
        }
        if (migrationMode === 'delete') {
          toast.success(t('toast.registry_data_deleted', 'Old registry directory deleted'))
        } else {
          toast.success(migrationToastMessage(t, result, nextRegistryDirectory))
        }
      }
      onClose()
    } finally {
      busyRef.current = false
    }
  }, [generalData, pluginsData, interpreterData, proxyData, saveSettings, askMigrationMode, t, onClose])

  // Reset: resets only the visible options of the current tab and persists immediately after confirmation (Save still saves everything).
  const handleReset = useCallback(async () => {
    const current = useSettingsStore.getState().settings
    const patch = buildResetPatch(tab)
    if (busyRef.current || !current || !patch) return
    busyRef.current = true

    try {
      const next: SettingsDto = { ...current, ...patch }
      // Reset can also restore the directory defaults: lock it while tasks are running.
      const nextPluginDirectory = next.pluginDirectory || current.pluginDirectory
      const nextRegistryDirectory = next.registryDirectory || current.registryDirectory
      const pluginDirectoryChanged = nextPluginDirectory !== current.pluginDirectory
      if (
        pluginDirectoryChanged ||
        nextRegistryDirectory !== current.registryDirectory
      ) {
        const active = countActiveTasks(useTaskStore.getState().tasks)
        if (active > 0) {
          setBlockedTasks(active)
          return
        }
      }

      await saveSettings(next)
      if (pluginDirectoryChanged) {
        void usePluginStore.getState().reloadPlugins()
      }
      if (tab === 'general') {
        setGeneralData(initGeneralData(next))
        applyAppearance(next)
      } else if (tab === 'plugins') {
        setPluginsData(initPluginsData(next))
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
              <TabsTrigger value="plugins" className="flex-none px-3 text-xs">
                {t('settings.tabs.plugins')}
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
            <div className={tab === 'plugins' ? '' : 'hidden'}>
              <ShadowFormHost
                isDark={isDark}
                schema={pluginsSchema}
                uiSchema={PLUGINS_UI_SCHEMA}
                formData={pluginsData}
                onChange={(data) => setPluginsData(data)}
                formRef={pluginsFormRef}
                widgets={settingsWidgets}
                templates={formTemplates}
                onSubmit={() => {}}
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
                  <button
                    type="button"
                    className="mt-1 break-all text-left text-sm text-primary underline-offset-4 hover:underline"
                    onClick={handleOpenRepository}
                  >
                    {appInfo?.repository ?? '—'}
                  </button>
                </div>
              </div>
            )}
          </div>
        </Tabs>

        {showFooter && (
          <div className="flex items-center justify-between gap-2 border-t border-border px-5 py-4">
            <AlertDialog open={resetOpen} onOpenChange={setResetOpen}>
              <AlertDialogTrigger asChild>
                <Button
                  variant="outline"
                  size="sm"
                  className="border-destructive/30 text-destructive hover:bg-destructive/10 hover:text-destructive"
                >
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
              {t('button.save_settings')}
            </Button>
          </div>
        )}
      </DialogContent>

      {/* Sits above the settings dialog while a save waits for the registry directory decision. */}
      <RegistryMigrationDialog request={migrationPrompt} onSelect={handleMigrationSelect} />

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
