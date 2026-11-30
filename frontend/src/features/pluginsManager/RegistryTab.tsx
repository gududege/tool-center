import { useCallback, useEffect, useState } from 'react'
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
  AlertDialogTrigger,
} from '../../components/ui/alert-dialog'
import { Button } from '../../components/ui/button'
import { Input } from '../../components/ui/input'
import { useT } from '../../contexts/TranslationContext'
import { registryApi } from '../../services/registryApi'
import type { RegistryDto } from '../../types'

interface RegistryTabProps {
  /** Bumped by the dialog whenever another tab changed the registry; refetches the list. */
  refreshKey: number
  /** Called after a successful add/remove so the other tabs reload. */
  onChanged: () => void
}

/**
 * Registry management: add a named source, fetch it into the registry directory, remove it.
 * An address points at an aggregate registry.json (local path or URL).
 */
export function RegistryTab({ refreshKey, onChanged }: RegistryTabProps) {
  const { t } = useT()
  const [registries, setRegistries] = useState<RegistryDto[]>([])
  const [name, setName] = useState('')
  const [address, setAddress] = useState('')
  const [busy, setBusy] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    try {
      setRegistries(await registryApi.listRegistries())
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load, refreshKey])

  const add = async (registryName: string, registryAddress: string) => {
    if (!registryName.trim() || !registryAddress.trim()) {
      toast.error(t('plugins_manager.registry_required', 'Registry name and address are required'))
      return
    }
    setBusy(registryName)
    try {
      const result = await registryApi.addRegistry(registryName.trim(), registryAddress.trim())
      await load()
      onChanged()
      toast.success(
        `${t('plugins_manager.registry_added', 'Added')} ${result.name} (${result.plugins})`,
      )
      setName('')
      setAddress('')
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err))
    } finally {
      setBusy(null)
    }
  }

  const remove = async (registryName: string) => {
    setBusy(registryName)
    try {
      await registryApi.removeRegistry(registryName)
      await load()
      onChanged()
      toast.success(t('plugins_manager.registry_removed', 'Registry removed'))
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err))
    } finally {
      setBusy(null)
    }
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="border-b border-border px-4 py-3">
        <div className="text-xs font-medium">{t('plugins_manager.add_registry', 'Add registry')}</div>
        <div className="mt-2 flex flex-col gap-2 sm:flex-row">
          <Input
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder={t('plugins_manager.registry_name', 'Name')}
            className="sm:w-40"
            aria-label={t('plugins_manager.registry_name', 'Name')}
          />
          <Input
            value={address}
            onChange={(event) => setAddress(event.target.value)}
            placeholder={t(
              'plugins_manager.registry_address',
              'Address of registry.json (local path, GitHub URL, http(s))',
            )}
            className="flex-1 font-mono text-xs"
            aria-label={t('plugins_manager.registry_address', 'Address')}
            onKeyDown={(event) => {
              if (event.key === 'Enter') void add(name, address)
            }}
          />
          <Button size="sm" disabled={busy !== null} onClick={() => void add(name, address)}>
            {t('plugins_manager.add', 'Add')}
          </Button>
        </div>
        <div className="mt-1 text-[11px] text-muted-foreground">
          {t(
            'plugins_manager.registry_hint',
            'Adding validates the whole registry and stores it under <registry directory>/<name>/. A registry with duplicate plugin ids is rejected.',
          )}
        </div>
        {error && <div className="mt-2 text-xs text-destructive">{error}</div>}
      </div>

      <div className="min-h-0 flex-1 overflow-auto">
        {registries.length === 0 && (
          <div className="p-6 text-center text-xs text-muted-foreground">
            {t('plugins_manager.no_registries', 'No registry configured yet.')}
          </div>
        )}

        {registries.map((registry) => (
          <div
            key={registry.name}
            className="flex items-start justify-between gap-3 border-t border-border px-4 py-3 first:border-t-0"
          >
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm font-medium">{registry.name}</span>
                {registry.addedAt && (
                  <span className="text-[11px] text-muted-foreground">{registry.addedAt}</span>
                )}
              </div>
              <div
                className="mt-1 truncate font-mono text-[11px] text-muted-foreground"
                title={registry.address}
              >
                {registry.address}
              </div>
            </div>
            <div className="flex flex-none items-center gap-1">
              <Button
                size="sm"
                variant="outline"
                disabled={busy !== null}
                onClick={() => void add(registry.name, registry.address)}
              >
                {t('plugins_manager.update', 'Update')}
              </Button>
              <AlertDialog>
                <AlertDialogTrigger asChild>
                  <Button size="sm" variant="ghost" disabled={busy !== null}>
                    {t('plugins_manager.remove_registry', 'Remove')}
                  </Button>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>
                      {t('plugins_manager.remove_registry_title', 'Remove this registry?')}
                    </AlertDialogTitle>
                    <AlertDialogDescription>
                      {t(
                        'plugins_manager.remove_registry_desc',
                        'The fetched files are deleted. Plugins already installed from it stay installed but can no longer be updated.',
                      )}
                    </AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>{t('plugins_manager.cancel', 'Cancel')}</AlertDialogCancel>
                    <AlertDialogAction
                      variant="destructive"
                      onClick={() => void remove(registry.name)}
                    >
                      {t('plugins_manager.remove_registry', 'Remove')}
                    </AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
