import { useState, useEffect, useCallback, useMemo, useRef } from 'react'
import { useTheme } from 'next-themes'
import { toast } from 'sonner'
import { Bookmark, Eye, EyeOff, FileInput, FileOutput, Play, RotateCcw, Save, Trash2 } from 'lucide-react'
import { getDefaultFormState } from '@rjsf/utils'
import validator from '../../lib/rjsfValidator'
import { useT } from '../../contexts/TranslationContext'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Switch } from '@/components/ui/switch'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  Popover,
  PopoverContent,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
} from '@/components/ui/popover'
import type { PluginDto, Tab, OutputEventDto, PresetDto, TerminalSupportDto } from '../../types'
import { usePluginStore } from '../../stores/pluginStore'
import { useTabStore } from '../../stores/tabStore'
import { useOutputStore } from '../../stores/outputStore'
import { useSettingsStore } from '../../stores/settingsStore'
import { taskApi } from '../../services/taskApi'
import { pluginApi } from '../../services/pluginApi'
import { systemApi } from '../../services/systemApi'
import { openFileDialog, saveFileDialog } from '../../services/dialogApi'
import { ShadowFormHost, BorderedObjectFieldTemplate } from '../../components/ui/ShadowFormHost'
import { FolderPickerWidget } from '../../components/widgets/FolderPickerWidget'
import { FilePickerWidget } from '../../components/widgets/FilePickerWidget'
import { SaveFilePickerWidget } from '../../components/widgets/SaveFilePickerWidget'
import { buildCommand } from '../../lib/buildCommand'
import {
  logFormData,
  prepareImportedFormData,
  prepareLoadedFormData,
  sanitizedFormData,
  sensitiveFieldPaths,
} from '../../lib/logPayloads'
import { runtimeApi } from '../../services/runtimeApi'
import { localizeSchema, localizeUiSchema } from '../../lib/pluginLocalization'
import { formDataIssues } from '../../lib/formDataCompatibility'
import { fillTemplate } from '../../lib/i18n'

const customWidgets = {
  folderPicker: FolderPickerWidget,
  filePicker: FilePickerWidget,
  saveFilePicker: SaveFilePickerWidget,
}

const EMPTY_FORM_DATA: Record<string, unknown> = {}

const IMPORT_FILTERS = [{ displayName: 'JSON', patterns: ['*.json'] }]

const PRESET_NAME_MAX_LENGTH = 64

/** Default export file name: the tab name with characters that are illegal in file names replaced. */
function exportFileName(tabName: string): string {
  const base = tabName.replace(/[\\/:*?"<>|]+/g, '_').trim() || 'params'
  return base.toLowerCase().endsWith('.json') ? base : `${base}.json`
}

function baseName(path: string): string {
  const parts = path.split(/[\\/]/)
  return parts[parts.length - 1] || path
}

interface DynamicFormProps {
  tab: Tab
}

export function DynamicForm({ tab }: DynamicFormProps) {
  const { t, lang } = useT()
  const { fetchPlugin } = usePluginStore()
  const setTabData = useTabStore((s) => s.setTabData)
  const setTabTaskId = useTabStore((s) => s.setTabTaskId)
  const setTabInteractive = useTabStore((s) => s.setTabInteractive)
  const setTabPreview = useTabStore((s) => s.setTabPreview)
  const formData = useTabStore((s) => s.tabs.find((item) => item.id === tab.id)?.formData) ?? EMPTY_FORM_DATA
  const interactive = useTabStore((s) => s.tabs.find((item) => item.id === tab.id)?.interactive ?? true)
  const previewEnabled = useTabStore((s) => s.tabs.find((item) => item.id === tab.id)?.preview ?? true)
  const { appendOutput } = useOutputStore()
  const settings = useSettingsStore((s) => s.settings)

  const [plugin, setPlugin] = useState<PluginDto | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [running, setRunning] = useState(false)
  const [terminalSupport, setTerminalSupport] = useState<TerminalSupportDto | null>(null)

  // Presets are stored per plugin in its directory and shared by every tab of that plugin.
  const [presets, setPresets] = useState<PresetDto[]>([])
  const [presetOpen, setPresetOpen] = useState(false)
  const [presetName, setPresetName] = useState('')
  const [presetBusy, setPresetBusy] = useState(false)
  const [pendingOverwrite, setPendingOverwrite] = useState<string | null>(null)
  const [pendingDelete, setPendingDelete] = useState<string | null>(null)

  // RJSF Form instance ref — used to programmatically trigger validation when Run is clicked.
  // Because the form is rendered inside a Shadow DOM, the outer Run button cannot rely on RJSF's
  // default SubmitButton to trigger validation, so we hold the instance and call validateForm() manually.
  const formRef = useRef<any>(null)

  // Terminal availability is a build/platform property; query it once per form.
  useEffect(() => {
    let cancelled = false
    runtimeApi.getTerminalSupport().then(
      (support) => {
        if (!cancelled) setTerminalSupport(support)
      },
      () => {
        if (!cancelled) setTerminalSupport({ available: false })
      },
    )
    return () => { cancelled = true }
  }, [])

  // Track which tab already had its schema defaults applied so we only fill defaults once per tab
  // instance. After this, skipDefaults prevents RJSF from re-injecting defaults when the user clears a field.
  const defaultsAppliedFor = useRef<string | null>(null)

  // Track the app's dark mode so the shadow form can mirror it.
  // next-themes provides theme state centrally, so no MutationObserver on the html class is needed.
  const { resolvedTheme } = useTheme()
  const isDark = resolvedTheme === 'dark'

  // ── Localize schema / uiSchema ──
  const localizedSchema = useMemo(() => {
    if (!plugin) return {}
    const schema = plugin.form.schema ?? {}
    return localizeSchema(schema, lang)
  }, [plugin, lang])

  const localizedUiSchema = useMemo(() => {
    if (!plugin) return undefined
    return localizeUiSchema(plugin.form?.uiSchema, lang)
  }, [plugin, lang])

  // ── Load plugin ──
  useEffect(() => {
    let cancelled = false
    setLoading(true)
    fetchPlugin(tab.pluginId)
      .then((p) => {
        if (!cancelled) {
          setPlugin(p)
          setLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err?.message ?? t('form.error_load'))
          setLoading(false)
        }
      })
    return () => { cancelled = true }
  }, [tab.pluginId])

  // ── Apply schema defaults once per tab instance ──
  const resolvedFormData = useMemo(() => {
    if (!plugin || !localizedSchema) return formData
    if (defaultsAppliedFor.current === tab.id) return formData
    const defaults = getDefaultFormState(validator, localizedSchema, {}, localizedSchema)
    defaultsAppliedFor.current = tab.id
    return { ...(defaults as Record<string, unknown> || {}), ...formData }
  }, [plugin, localizedSchema, formData, tab.id])

  const runnerPaths = settings?.runnerPaths
  const runnerOptions = settings?.runnerOptions
  const previewCommand = useMemo(
    () => buildCommand(plugin, resolvedFormData, runnerPaths, runnerOptions),
    [plugin, resolvedFormData, runnerPaths, runnerOptions],
  )

  // ── Load historical output ──
  useEffect(() => {
    let cancelled = false
    if (tab.taskId) {
      taskApi.getTaskOutput(tab.taskId).then((lines: OutputEventDto[]) => {
        if (cancelled) return
        for (const line of lines) {
          appendOutput(tab.taskId!, line)
        }
      }).catch(() => {
        // A task whose output is not on disk yet (still running) has nothing to restore.
      })
    }
    return () => { cancelled = true }
  }, [tab.taskId])

  // ── Run plugin ──
  const handleRun = useCallback(async () => {
    if (!plugin) return
    // Validate the form programmatically before submitting. When validateForm() returns false,
    // RJSF writes errors into internal state and renders them via showErrorList (focusOnFirstError focuses the first invalid field).
    // If validation fails, no parameter snapshot is stored and no backend run is started.
    if (formRef.current && typeof formRef.current.validateForm === 'function') {
      const ok = formRef.current.validateForm()
      if (!ok) return
    }

    // The backend refuses interactive runs it cannot host (missing relay/terminal); check here so
    // the user gets an immediate explanation instead of a failed task.
    if (interactive && terminalSupport && !terminalSupport.available) {
      toast.error(t('form.terminal_unavailable'), { description: terminalSupport.reason })
      return
    }

    // After validation passes the backend stores the sanitized snapshot on the task itself, so
    // rerun can restore it later without a separate history file.
    setRunning(true)
    try {
      const schema = plugin.form?.schema
      const cmd = buildCommand(
        plugin,
        logFormData(resolvedFormData, schema),
        runnerPaths,
        runnerOptions,
      )
      const params = sanitizedFormData(resolvedFormData, schema)
      const sensitiveFields = sensitiveFieldPaths(resolvedFormData, schema)
      const taskId = await taskApi.runPluginRaw(plugin.metadata.id, resolvedFormData, {
        cmd,
        tabName: tab.name,
        params,
        sensitiveFields,
        interactive,
      })
      setTabTaskId(tab.id, taskId)
      toast.success(t('toast.run_started'))
    } catch (err: any) {
      // Run failed: the form stays usable; the error is shown via toast instead of replacing the whole page.
      toast.error(err?.message ?? t('form.error_run'))
    } finally {
      setRunning(false)
    }
  }, [
    plugin,
    resolvedFormData,
    runnerPaths,
    runnerOptions,
    tab.id,
    tab.name,
    interactive,
    terminalSupport,
    setTabTaskId,
    t,
  ])

  const handleReset = useCallback(() => {
    // Reset only clears the parameters; the preview switch is a per-tab preference that stays.
    setTabData(tab.id, {})
  }, [setTabData, tab.id])

  // ── Command preview toggle ──
  const handleTogglePreview = useCallback(() => {
    setTabPreview(tab.id, !previewEnabled)
  }, [previewEnabled, setTabPreview, tab.id])

  // ── Import / Export ──
  // Both use the native dialogs and a small backend file API: a browser download has no UI inside
  // WebView2, and the native path is what lets us report the exact success/failure.
  const handleExport = useCallback(async () => {
    if (!plugin) return
    try {
      const path = await saveFileDialog({
        title: t('form.export'),
        filters: IMPORT_FILTERS,
        defaultName: exportFileName(tab.name),
      })
      if (!path) return
      const finalPath = path.toLowerCase().endsWith('.json') ? path : `${path}.json`
      // Password values are blank in the exported file; binary fields are omitted entirely.
      const payload = sanitizedFormData(resolvedFormData, plugin.form?.schema)
      await systemApi.writeTextFile(finalPath, JSON.stringify(payload, null, 2))
      void runtimeApi.logFormEvent('export', plugin.metadata.id, tab.name).catch(() => {})
      toast.success(fillTemplate(t('toast.export_success'), { path: finalPath }))
    } catch (err: any) {
      toast.error(t('toast.export_failed'), { description: err?.message ?? String(err) })
    }
  }, [plugin, resolvedFormData, tab.name, t])

  const handleImport = useCallback(async () => {
    if (!plugin) return
    try {
      const path = await openFileDialog({
        title: t('form.import'),
        filters: IMPORT_FILTERS,
      })
      if (!path) return

      const text = await systemApi.readTextFile(path)
      let data: unknown
      try {
        data = JSON.parse(text)
      } catch {
        toast.error(t('toast.import_invalid'))
        return
      }
      if (typeof data !== 'object' || data === null || Array.isArray(data)) {
        toast.error(t('toast.import_invalid'))
        return
      }
      const issues = formDataIssues(plugin.form.schema, data)
      if (issues.length > 0) {
        toast.error(t('toast.import_schema_invalid'), { description: issues[0] })
        return
      }

      // Import replaces the parameter set. Binary fields are dropped; an empty password keeps the
      // value already in the form instead of clearing it.
      const prepared = prepareImportedFormData(
        data as Record<string, unknown>,
        plugin.form?.schema,
        resolvedFormData,
      )
      setTabData(tab.id, prepared)
      void runtimeApi.logFormEvent('import', plugin.metadata.id, tab.name).catch(() => {})
      toast.success(fillTemplate(t('toast.import_success'), { name: baseName(path) }))
    } catch (err: any) {
      toast.error(t('toast.import_failed'), { description: err?.message ?? String(err) })
    }
  }, [plugin, resolvedFormData, setTabData, tab.id, tab.name, t])

  // ── Presets ──
  const refreshPresets = useCallback(async () => {
    if (!plugin) return
    try {
      setPresets(await pluginApi.listPresets(plugin.metadata.id))
    } catch (err: any) {
      toast.error(t('toast.preset_list_failed'), { description: err?.message ?? String(err) })
    }
  }, [plugin, t])

  const savePreset = useCallback(async (name: string, overwrite: boolean) => {
    if (!plugin) return
    setPresetBusy(true)
    try {
      // Same masking as export: passwords blank, binary fields omitted.
      const payload = sanitizedFormData(resolvedFormData, plugin.form?.schema)
      await pluginApi.savePreset(plugin.metadata.id, name, payload, overwrite)
      await refreshPresets()
      setPresetName('')
      toast.success(fillTemplate(t('toast.preset_saved'), { name }))
    } catch (err: any) {
      toast.error(t('toast.preset_save_failed'), { description: err?.message ?? String(err) })
    } finally {
      setPresetBusy(false)
    }
  }, [plugin, resolvedFormData, refreshPresets, t])

  const handlePresetSave = useCallback(() => {
    const name = presetName.trim()
    if (!name) {
      toast.error(t('toast.preset_name_required'))
      return
    }
    if ([...name].length > PRESET_NAME_MAX_LENGTH) {
      toast.error(t('toast.preset_name_too_long'))
      return
    }
    // Aliases are unique per plugin, case-insensitively.
    const exists = presets.some((preset) => preset.name.trim().toLowerCase() === name.toLowerCase())
    if (exists) {
      setPendingOverwrite(name)
      return
    }
    void savePreset(name, false)
  }, [presetName, presets, savePreset, t])

  const handlePresetLoad = useCallback((preset: PresetDto) => {
    // A preset replaces the whole parameter set: keys it does not contain fall back to the schema
    // defaults instead of keeping values from the current form (password fields stay as they are
    // because the stored value is blank).
    const defaults = (getDefaultFormState(validator, localizedSchema, {}, localizedSchema) ??
      {}) as Record<string, unknown>
    const stored = prepareLoadedFormData(preset.formData, plugin?.form?.schema, resolvedFormData)
    setTabData(tab.id, { ...defaults, ...stored })
    setPresetOpen(false)
    toast.success(fillTemplate(t('toast.preset_loaded'), { name: preset.name }))
  }, [localizedSchema, plugin, resolvedFormData, setTabData, tab.id, t])

  const handlePresetDelete = useCallback(async () => {
    if (!plugin || !pendingDelete) return
    try {
      await pluginApi.deletePreset(plugin.metadata.id, pendingDelete)
      await refreshPresets()
      toast.success(fillTemplate(t('toast.preset_deleted'), { name: pendingDelete }))
    } catch (err: any) {
      toast.error(t('toast.preset_delete_failed'), { description: err?.message ?? String(err) })
    } finally {
      setPendingDelete(null)
    }
  }, [plugin, pendingDelete, refreshPresets, t])

  if (loading) {
    return (
      <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
        {t('form.loading')}
      </div>
    )
  }

  if (error) {
    return (
      <div className="flex h-full items-center justify-center text-sm text-destructive">
        {error}
      </div>
    )
  }

  if (!plugin) {
    return (
      <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
        {t('form.not_found')}
      </div>
    )
  }

  const localizedDescription = lang === 'zh' && plugin.metadata.description_cn
    ? plugin.metadata.description_cn
    : plugin.metadata.description

  return (
    <div className="flex h-full flex-col">
      {/* Form title */}
      <div className="border-b border-border px-5 py-4">
        <h2 className="text-base font-semibold">
          {lang === 'zh' && plugin.metadata.name_cn ? plugin.metadata.name_cn : plugin.metadata.name}
        </h2>
        {localizedDescription && (
          <p className="mt-1 text-xs text-muted-foreground">{localizedDescription}</p>
        )}
      </div>

      {/* Form area — RJSF shadcn form rendered in a Shadow DOM so its Tailwind v4
          CSS stays contained and never recolors the rest of the app. */}
      <ScrollArea className="min-h-0 flex-1 px-5 py-4">
        <div className="mx-auto max-w-2xl">
          <ShadowFormHost
            isDark={isDark}
            schema={localizedSchema}
            uiSchema={localizedUiSchema}
            formData={resolvedFormData}
            onChange={(data) => setTabData(tab.id, data)}
            formRef={formRef}
            widgets={customWidgets}
            templates={{
              ObjectFieldTemplate: BorderedObjectFieldTemplate,
              ButtonTemplates: { SubmitButton: () => null },
            }}
          />

          {/* Command preview */}
          {previewEnabled && (
            <div className="mt-4 rounded-md bg-muted p-4 font-mono text-xs">
              <div className="mb-1 text-muted-foreground">{t('form.preview_label')}</div>
              <code>{previewCommand}</code>
            </div>
          )}
        </div>
      </ScrollArea>

      {/* Action buttons */}
      <div className="flex items-center gap-2 border-t border-border px-5 py-3.5">
        <label
          className="flex items-center gap-1.5 text-xs text-muted-foreground"
          title={
            interactive
              ? terminalSupport && !terminalSupport.available
                ? terminalSupport.reason || t('form.terminal_unavailable')
                : t('form.interactive_hint')
              : t('form.silent_hint')
          }
        >
          <Switch
            checked={interactive}
            onCheckedChange={(value) => setTabInteractive(tab.id, value)}
            disabled={running}
            aria-label={t('form.interactive')}
          />
          {t('form.interactive')}
        </label>
        <Button
          onClick={handleRun}
          disabled={running || (interactive && terminalSupport !== null && !terminalSupport.available)}
          className="min-w-24"
        >
          <Play aria-hidden />
          {t('form.run')}
        </Button>
        <Button variant="ghost" onClick={handleReset}>
          <RotateCcw aria-hidden />
          {t('form.reset')}
        </Button>
        <Button
          variant={previewEnabled ? 'soft' : 'ghost'}
          onClick={handleTogglePreview}
          title={previewEnabled ? t('form.preview_on') : t('form.preview')}
        >
          {previewEnabled ? <Eye aria-hidden /> : <EyeOff aria-hidden />}
          {previewEnabled ? t('form.preview_on') : t('form.preview')}
        </Button>
        <div className="mx-1 h-5 w-px bg-border" />
        <Button variant="soft" onClick={handleImport} title={t('form.import')}>
          <FileInput aria-hidden />
          {t('form.import')}
        </Button>
        <Button variant="soft" onClick={handleExport} title={t('form.export')}>
          <FileOutput aria-hidden />
          {t('form.export')}
        </Button>
        <Popover
          open={presetOpen}
          onOpenChange={(open) => {
            setPresetOpen(open)
            if (open) void refreshPresets()
          }}
        >
          <PopoverTrigger asChild>
            <Button variant="soft" title={t('form.preset')}>
              <Bookmark aria-hidden />
              {t('form.preset')}
            </Button>
          </PopoverTrigger>
          <PopoverContent side="top" align="end" className="w-72">
            <PopoverHeader>
              <PopoverTitle className="text-xs">{t('form.preset_save_title')}</PopoverTitle>
            </PopoverHeader>
            <div className="flex items-center gap-2">
              <Input
                className="h-8 flex-1 text-xs"
                value={presetName}
                maxLength={PRESET_NAME_MAX_LENGTH}
                placeholder={t('form.preset_name_placeholder')}
                onChange={(event) => setPresetName(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === 'Enter') {
                    event.preventDefault()
                    handlePresetSave()
                  }
                }}
              />
              <Button
                size="sm"
                onClick={handlePresetSave}
                disabled={presetBusy || presetName.trim() === ''}
              >
                <Save aria-hidden />
                {t('common.save')}
              </Button>
            </div>
            <div className="my-1 h-px bg-border" />
            {presets.length === 0 ? (
              <div className="px-1 py-2 text-xs text-muted-foreground">
                {t('form.no_presets')}
              </div>
            ) : (
              <div className="flex max-h-56 flex-col gap-0.5 overflow-y-auto">
                {presets.map((preset) => (
                  <div
                    key={preset.name}
                    className="flex items-center gap-1 rounded-sm px-1.5 py-1"
                  >
                    <Button
                      variant="ghost"
                      size="sm"
                      className="min-w-0 flex-1 justify-start truncate px-1.5"
                      title={preset.name}
                      onClick={() => handlePresetLoad(preset)}
                    >
                      {preset.name}
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="text-muted-foreground"
                      danger
                      title={t('button.delete')}
                      aria-label={t('button.delete')}
                      onClick={() => setPendingDelete(preset.name)}
                    >
                      <Trash2 aria-hidden />
                    </Button>
                  </div>
                ))}
              </div>
            )}
          </PopoverContent>
        </Popover>
      </div>

      <AlertDialog
        open={pendingOverwrite !== null}
        onOpenChange={(open) => { if (!open) setPendingOverwrite(null) }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('form.preset_overwrite_title')}</AlertDialogTitle>
            <AlertDialogDescription>
              {fillTemplate(t('form.preset_overwrite_desc'), { name: pendingOverwrite ?? '' })}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('common.cancel')}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                const name = pendingOverwrite
                setPendingOverwrite(null)
                if (name) void savePreset(name, true)
              }}
            >
              {t('form.preset_overwrite')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog
        open={pendingDelete !== null}
        onOpenChange={(open) => { if (!open) setPendingDelete(null) }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('form.preset_delete_title')}</AlertDialogTitle>
            <AlertDialogDescription>
              {fillTemplate(t('form.preset_delete_desc'), { name: pendingDelete ?? '' })}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('common.cancel')}</AlertDialogCancel>
            <AlertDialogAction onClick={() => void handlePresetDelete()}>
              {t('button.delete')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

// ── Localization helpers ── imported from '../../lib/pluginLocalization'
