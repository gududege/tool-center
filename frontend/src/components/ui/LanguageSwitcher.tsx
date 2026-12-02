import { Button } from './button'
import { useT } from '../../contexts/TranslationContext'

export function LanguageSwitcher() {
  const { t, lang, setLanguage } = useT()

  return (
    <div className="inline-flex h-7 items-center overflow-hidden rounded-lg bg-primary/10">
      <Button
        variant={lang === 'en' ? 'default' : 'ghost'}
        size="sm"
        className="rounded-none px-2.5"
        onClick={() => setLanguage('en')}
        title={t('common.lang.en')}
        aria-pressed={lang === 'en'}
      >
        EN
      </Button>
      <Button
        variant={lang === 'zh' ? 'default' : 'ghost'}
        size="sm"
        className="rounded-none px-2.5"
        onClick={() => setLanguage('zh')}
        title={t('common.lang.zh')}
        aria-pressed={lang === 'zh'}
      >
        中
      </Button>
    </div>
  )
}
