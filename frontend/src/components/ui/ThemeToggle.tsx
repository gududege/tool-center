import { Sun, Moon, Monitor, Check } from 'lucide-react'
import { Button } from './button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from './dropdown-menu'
import { useSettingsStore } from '../../stores/settingsStore'
import { useT } from '../../contexts/TranslationContext'

const themes = [
  { value: 'light', Icon: Sun },
  { value: 'dark', Icon: Moon },
  { value: 'system', Icon: Monitor },
] as const

export function ThemeToggle() {
  const { t } = useT()
  const { settings, saveSettings } = useSettingsStore()
  const currentTheme = settings?.theme ?? 'system'

  const handleSelect = async (theme: string) => {
    if (!settings) return
    await saveSettings({ ...settings, theme })
  }

  const activeTheme = themes.find((th) => th.value === currentTheme) ?? themes[1]
  const Icon = activeTheme.Icon

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className="gap-1.5 px-2 text-muted-foreground"
          title={t('button.theme_switch')}
        >
          <Icon aria-hidden className="h-3.5 w-3.5" />
          <span className="hidden sm:inline">{t(`theme.${activeTheme.value}`)}</span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="min-w-[120px]">
        {themes.map(({ value, Icon: ItemIcon }) => (
          <DropdownMenuItem
            key={value}
            onClick={() => handleSelect(value)}
            title={t(`button.theme_${value}`)}
          >
            <ItemIcon className="h-3.5 w-3.5" />
            {t(`theme.${value}`)}
            {value === currentTheme && <Check className="ml-auto h-3.5 w-3.5" />}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
