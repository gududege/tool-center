import { Ellipsis } from 'lucide-react'
import { useT } from '../../contexts/TranslationContext'
import { openDirectoryDialog } from '../../services/dialogApi'

// Note: this component renders inside RJSF's Shadow DOM (see ShadowFormHost);
// main-document stylesheets cannot cross in, so styling relies on the vendored RJSF shadcn CSS inside the shadow.
// Icons use lucide's size prop (an HTML attribute for sizing), not utility classes inside the shadow.
export function FolderPickerWidget(props: any) {
  const { t } = useT()
  const { value, onChange } = props
  return (
    <div className="flex gap-2">
      <input
        type="text"
        className="flex-1 rounded-md border px-3 py-1.5 text-sm border-input bg-background text-foreground focus:outline-hidden focus:ring-2 focus:ring-ring"
        value={value ?? ''}
        placeholder={t('form.select_directory')}
        onChange={(e) => onChange(e.target.value)}
      />
      <button
        type="button"
        className="app-secondary-btn"
        onClick={async () => {
          const dir = await openDirectoryDialog({ title: t('form.select_directory') })
          if (dir) onChange(dir)
        }}
        title={t('form.select_directory')}
        aria-label={t('form.select_directory')}
      >
        <Ellipsis size={16} aria-hidden />
      </button>
    </div>
  )
}
