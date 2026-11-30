import { useState, useEffect, useCallback, useMemo, useRef } from 'react'
import { useTheme } from 'next-themes'
import { toast } from 'sonner'
import { getDefaultFormState } from '@rjsf/utils'
import validator from '../../lib/rjsfValidator'
import { useT } from '../../contexts/TranslationContext'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { PluginDto, Tab, OutputEventDto, PluginHistoryEntryDto } from '../../types'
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
  const formData = useTabStore((s) => s.tabs.find((item) => item.id === tab.id)?.formData) ?? EMPTY_FORM_DATA
  const { appendOutput } = useOutputStore()
  const settings = useSettingsStore((s) => s.settings)

  const [plugin, setPlugin] = useState<PluginDto | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [running, setRunning] = useState(false)
  const [previewEnabled, setPreviewEnabled] = useState(false)
  const [history, setHistory] = useState<PluginHistoryEntryDto[]>([])

  // RJSF Form instance ref — used to programmatically trigger validation when Run is clicked.
  // Because the form is rendered inside a Shadow DOM, the outer Run button cannot rely on RJSF's
  // default SubmitButton to trigger validation, so we hold the instance and call validateForm() manually.
  const formRef = useRef<any>(null)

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
      })
    }
    return () => { cancelled = true }
  }, [tab.taskId])

  // ── Load plugin history ──
  useEffect(() => {
    if (!plugin) return
    let cancelled = false
    pluginApi.getHistory(plugin.metadata.id).then(
      (entries) => {
        if (!cancelled) setHistory(entries)
      },
      () => {
        // A corrupt/unreadable history.json must not become an unhandled rejection.
        if (!cancelled) setHistory([])
      },
    )
    return () => { cancelled = true }
  }, [plugin])

  // ── Run plugin ──
  const handleRun = useCallback(async () => {
    if (!plugin) return
    // Validate the form programmatically before submitting. When validateForm() returns false,
    // RJSF writes errors into internal state and renders them via showErrorList (focusOnFirstError focuses the first invalid field).
    // If validation fails, no history is saved and no backend run is started.
    if (formRef.current && typeof formRef.current.validateForm === 'function') {
      const ok = formRef.current.validateForm()
      if (!ok) return
    }

    // After validation passes, save the current parameters to history.json in the plugin directory
    // (rolling, max 20 entries). The tab name is recorded with the entry.
    try {
      await pluginApi.saveHistory(plugin.metadata.id, tab.name, resolvedFormData)
      // Refresh the local history list after a successful save
      const updated = await pluginApi.getHistory(plugin.metadata.id)
      setHistory(updated)
    } catch (err: any) {
      // A failed history save does not block the run; a toast notification is enough.
      toast.error(t('toast.history_save_failed'))
    }

    setRunning(true)
    try {
      const resp = await taskApi.runPlugin({
        pluginId: plugin.metadata.id,
        formData: resolvedFormData,
      })
      setTabTaskId(tab.id, resp.taskId)
      toast.success(t('toast.run_started'))
    } catch (err: any) {
      // Run failed: the form stays usable; the error is shown via toast instead of replacing the whole page.
      toast.error(err?.message ?? t('form.error_run'))
    } finally {
      setRunning(false)
    }
  }, [plugin, resolvedFormData, tab.id, tab.name, setTabTaskId, t])

  const handleReset = useCallback(() => {
    setTabData(tab.id, {})
    setPreviewEnabled(false)
  }, [setTabData, tab.id])

  // ── Command preview toggle ──
  const handleTogglePreview = useCallback(() => {
    setPreviewEnabled((prev) => !prev)
  }, [])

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
      await systemApi.writeTextFile(finalPath, JSON.stringify(resolvedFormData, null, 2))
      toast.success(fillTemplate(t('toast.export_success'), { path: finalPath }))
    } catch (err: any) {
      toast.error(t('toast.export_failed'), { description: err?.message ?? String(err) })
    }
  }, [plugin, resolvedFormData, t])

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

      // Import replaces the whole parameter set instead of merging into the current values.
      setTabData(tab.id, data as Record<string, unknown>)
      toast.success(fillTemplate(t('toast.import_success'), { name: baseName(path) }))
    } catch (err: any) {
      toast.error(t('toast.import_failed'), { description: err?.message ?? String(err) })
    }
  }, [plugin, setTabData, tab.id, t])

  const handleHistoryLoad = useCallback((entry: PluginHistoryEntryDto) => {
    setTabData(tab.id, entry.formData)
    toast.success(fillTemplate(t('toast.history_loaded'), { label: entry.label }))
  }, [setTabData, tab.id, t])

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
        <Button onClick={handleRun} disabled={running} className="min-w-24">
          {t('form.run')}
        </Button>
        <Button variant="secondary" onClick={handleReset}>
          {t('form.reset')}
        </Button>
        <Button
          variant={previewEnabled ? 'secondary' : 'ghost'}
          onClick={handleTogglePreview}
          title={previewEnabled ? t('form.preview_on') : t('form.preview')}
        >
          {previewEnabled ? t('form.preview_on') : t('form.preview')}
        </Button>
        <div className="mx-1 h-5 w-px bg-border" />
        <Button variant="outline" onClick={handleImport} title={t('form.import')}>
          {t('form.import')}
        </Button>
        <Button variant="outline" onClick={handleExport} title={t('form.export')}>
          {t('form.export')}
        </Button>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="outline" title={t('form.history')}>
              {t('form.history')}
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent side="top" align="end" className="w-56">
            {history.length === 0 ? (
              <div className="px-3 py-2 text-xs text-muted-foreground">
                {t('form.no_history')}
              </div>
            ) : (
              history.map((entry, index) => (
                <DropdownMenuItem
                  key={`${entry.timestamp}-${index}`}
                  onClick={() => handleHistoryLoad(entry)}
                  title={entry.label}
                  className="text-xs"
                >
                  <span className="truncate">{entry.label}</span>
                </DropdownMenuItem>
              ))
            )}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </div>
  )
}

// ── Localization helpers ── imported from '../../lib/pluginLocalization'
