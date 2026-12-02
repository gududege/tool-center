import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { FieldProps } from '@rjsf/utils'
import { useTheme } from 'next-themes'
import { toast } from 'sonner'
import { RotateCcw, Save } from 'lucide-react'
import { Button } from '../../components/ui/button'
import { ShadowFormHost, BorderedObjectFieldTemplate } from '../../components/ui/ShadowFormHost'
import { ChoiceChipsWidget } from '../../components/widgets/settings/SettingsWidgets'
import { ProxyPrefixListField } from '../../components/widgets/ProxyPrefixListWidget'
import { useT } from '../../contexts/TranslationContext'
import { registryApi } from '../../services/registryApi'
import { useSettingsStore } from '../../stores/settingsStore'
import {
  getProxySchema,
  getProxyUiSchema,
  initRegistryProxyData,
  mergeProxyFormData,
  readRegistryProxyData,
} from '../proxy/proxySchema'

const widgets = { choiceChips: ChoiceChipsWidget }

const templates = {
  ObjectFieldTemplate: BorderedObjectFieldTemplate,
  ButtonTemplates: { SubmitButton: () => null },
}

/**
 * Registry proxy settings: controls how registry.json, plugin manifests and plugin binaries are
 * downloaded. The tab has its own Save/Reset because the Plugins Manager has no footer (the other
 * tabs act immediately). The ordered GitHub prefixes are tried top to bottom.
 */
export function ProxyTab() {
  const { t } = useT()
  const { resolvedTheme } = useTheme()
  const saveSettings = useSettingsStore((state) => state.saveSettings)
  const [data, setData] = useState<Record<string, unknown>>(() =>
    initRegistryProxyData(useSettingsStore.getState().settings),
  )
  const [saved, setSaved] = useState(false)
  const formRef = useRef<any>(null)

  const schema = useMemo(() => getProxySchema(t, { github: true }), [t])
  const uiSchema = useMemo(() => getProxyUiSchema(t, { github: true }), [t])

  // The prefix list can be tested from the form: the backend requests a tiny GitHub file through
  // every prefix in order and reports the latency, so a mirror can be checked before saving.
  const probe = useCallback(
    (prefixes: string[]) => registryApi.testGitHubProxies(prefixes),
    [],
  )
  const fields = useMemo(
    () => ({
      proxyPrefixList: (props: FieldProps) => (
        <ProxyPrefixListField {...props} onProbe={probe} />
      ),
    }),
    [probe],
  )

  useEffect(() => {
    if (!saved) return
    const timer = window.setTimeout(() => setSaved(false), 2000)
    return () => window.clearTimeout(timer)
  }, [saved])

  const handleChange = (next: Record<string, unknown>) => {
    setData((previous) => mergeProxyFormData(previous, next))
    setSaved(false)
  }

  const handleReset = () => {
    setData(initRegistryProxyData(null))
    setSaved(false)
  }

  const handleSave = async () => {
    const valid = formRef.current?.validateForm?.() ?? true
    if (!valid) {
      toast.error(t('plugins_manager.proxy.invalid', 'Check the proxy settings'))
      return
    }
    const current = useSettingsStore.getState().settings
    if (!current) {
      toast.error(t('toast.settings_save_failed'))
      return
    }
    try {
      await saveSettings({ ...current, registryProxy: readRegistryProxyData(data) })
      setSaved(true)
      toast.success(t('toast.settings_saved'))
    } catch (error) {
      toast.error(error instanceof Error ? error.message : String(error))
    }
  }

  return (
    <div className="flex h-full flex-col">
      <div className="min-h-0 flex-1 overflow-auto px-5 py-4">
        <ShadowFormHost
          isDark={resolvedTheme === 'dark'}
          schema={schema}
          uiSchema={uiSchema}
          formData={data}
          onChange={handleChange}
          formRef={formRef}
          widgets={widgets}
          fields={fields}
          templates={templates}
          onSubmit={() => {}}
        />
      </div>
      <div className="flex items-center justify-between gap-2 border-t border-border px-5 py-3">
        <span className="text-xs text-muted-foreground">
          {saved ? t('plugins_manager.proxy.saved', 'Saved') : ''}
        </span>
        <div className="flex items-center gap-2">
          <Button variant="soft" size="sm" onClick={handleReset}>
            <RotateCcw aria-hidden />
            {t('plugins_manager.proxy.reset', 'Restore defaults')}
          </Button>
          <Button size="sm" onClick={handleSave}>
            <Save aria-hidden />
            {t('plugins_manager.proxy.save', 'Save')}
          </Button>
        </div>
      </div>
    </div>
  )
}
