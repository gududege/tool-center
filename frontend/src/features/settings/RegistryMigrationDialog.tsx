import { cn } from 'cn'
import { Button } from '../../components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../../components/ui/dialog'
import { useT } from '../../contexts/TranslationContext'
import type { RegistryMigrationMode } from '../../types'

/** The pending directory change the prompt is about. */
export interface RegistryMigrationRequest {
  oldDir: string
  newDir: string
  /** Whether the target directory already holds registry data. */
  newHasData: boolean
}

interface MigrationOption {
  mode: RegistryMigrationMode
  labelKey: string
  labelFallback: string
  descriptionKey: string
  descriptionFallback: string
  /** Removing data is offered last and rendered in the destructive style. */
  destructive?: boolean
}

/**
 * The answers offered for a directory change. Copying to an empty target needs no overwrite
 * choice; an occupied target must decide whether existing files are kept, replaced or the old
 * data is removed afterwards.
 */
export function migrationOptions(newHasData: boolean): MigrationOption[] {
  const options: MigrationOption[] = []

  if (newHasData) {
    options.push(
      {
        mode: 'copy-skip',
        labelKey: 'settings.registry_migration.opt_copy_skip',
        labelFallback: 'Migrate without overwriting',
        descriptionKey: 'settings.registry_migration.opt_copy_skip_desc',
        descriptionFallback:
          'Copy only the files that are missing from the new directory; keep existing files.',
      },
      {
        mode: 'copy-overwrite',
        labelKey: 'settings.registry_migration.opt_copy_overwrite',
        labelFallback: 'Migrate and overwrite',
        descriptionKey: 'settings.registry_migration.opt_copy_overwrite_desc',
        descriptionFallback:
          'Copy everything, replacing files that already exist in the new directory.',
      },
      {
        mode: 'copy-overwrite-delete',
        labelKey: 'settings.registry_migration.opt_copy_overwrite_delete',
        labelFallback: 'Migrate, overwrite and delete',
        descriptionKey: 'settings.registry_migration.opt_copy_overwrite_delete_desc',
        descriptionFallback:
          'Copy everything replacing existing files, then delete the old directory.',
        destructive: true,
      },
    )
  } else {
    options.push(
      {
        mode: 'copy',
        labelKey: 'settings.registry_migration.opt_copy',
        labelFallback: 'Migrate',
        descriptionKey: 'settings.registry_migration.opt_copy_desc',
        descriptionFallback:
          'Copy the registry data to the new directory and keep the old files.',
      },
      {
        mode: 'copy-delete',
        labelKey: 'settings.registry_migration.opt_copy_delete',
        labelFallback: 'Migrate and delete',
        descriptionKey: 'settings.registry_migration.opt_copy_delete_desc',
        descriptionFallback:
          'Copy the registry data to the new directory, then delete the old directory.',
        destructive: true,
      },
    )
  }

  options.push({
    mode: 'delete',
    labelKey: 'settings.registry_migration.opt_delete',
    labelFallback: 'Delete only',
    descriptionKey: 'settings.registry_migration.opt_delete_desc',
    descriptionFallback:
      'Do not migrate: delete the old directory and start with an empty one.',
    destructive: true,
  })
  return options
}

interface RegistryMigrationDialogProps {
  request: RegistryMigrationRequest | null
  /** Called with the chosen mode, or null when the user cancels. */
  onSelect: (mode: RegistryMigrationMode | null) => void
}

/**
 * Asks how to handle the old registry data when the registry directory is changed. Saving is
 * aborted when the prompt is cancelled.
 */
export function RegistryMigrationDialog({ request, onSelect }: RegistryMigrationDialogProps) {
  const { t } = useT()
  const options = request ? migrationOptions(request.newHasData) : []

  return (
    <Dialog
      open={request !== null}
      onOpenChange={(open) => {
        if (!open) onSelect(null)
      }}
    >
      <DialogContent className="max-h-[85vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{t('settings.registry_migration.title', 'Registry directory changed')}</DialogTitle>
          <DialogDescription>
            {t(
              'settings.registry_migration.desc',
              'The old registry directory still holds registry data (registry.json or plugin.json). Choose how to handle it; the new directory is saved afterwards.',
            )}
          </DialogDescription>
        </DialogHeader>

        {request && (
          <div className="rounded-md border border-border bg-muted/40 px-3 py-2 font-mono text-[11px] leading-relaxed break-all">
            <div>
              <span className="text-muted-foreground">
                {t('settings.registry_migration.old_dir', 'Old')}:{' '}
              </span>
              {request.oldDir}
            </div>
            <div>
              <span className="text-muted-foreground">
                {t('settings.registry_migration.new_dir', 'New')}:{' '}
              </span>
              {request.newDir}
            </div>
          </div>
        )}

        <div className="text-[11px] text-muted-foreground">
          {t(
            'settings.registry_migration.scope',
            'Migration copies only registry data (registries.json and the folders that contain a registry.json or plugin.json). Options that delete remove the entire old directory.',
          )}
        </div>

        <div className="flex flex-col gap-2">
          {options.map((option) => (
            <Button
              key={option.mode}
              variant="outline"
              className={cn(
                'h-auto flex-col items-start gap-0.5 py-2 text-left whitespace-normal',
                option.destructive &&
                  'border-destructive/30 text-destructive hover:bg-destructive/10 hover:text-destructive',
              )}
              onClick={() => onSelect(option.mode)}
            >
              <span className="text-sm font-medium">{t(option.labelKey, option.labelFallback)}</span>
              <span
                className={cn(
                  'text-[11px] font-normal',
                  option.destructive ? 'text-destructive/80' : 'text-muted-foreground',
                )}
              >
                {t(option.descriptionKey, option.descriptionFallback)}
              </span>
            </Button>
          ))}
        </div>

        <DialogFooter className="sm:justify-between">
          <span className="self-center text-[11px] text-muted-foreground">
            {t(
              'settings.registry_migration.cancel_hint',
              'Cancel keeps the current directory and its data.',
            )}
          </span>
          <Button variant="ghost" onClick={() => onSelect(null)}>
            {t('common.cancel', 'Cancel')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
