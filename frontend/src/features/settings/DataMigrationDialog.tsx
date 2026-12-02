import { useEffect, useState } from 'react'
import { cn } from 'cn'
import { TriangleAlert } from 'lucide-react'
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
import type { DataMigrationMode } from '../../types'

/** The pending DataDirectory change the prompt is about. */
export interface DataMigrationRequest {
  oldDir: string
  newDir: string
  /** Whether the target already holds plugins, registry or log data. */
  newHasData: boolean
}

interface MigrationOption {
  mode: DataMigrationMode
  labelKey: string
  labelFallback: string
  descriptionKey: string
  descriptionFallback: string
  destructive?: boolean
}

/** Options offered for the change; skip is always available and is the default. */
export function dataMigrationOptions(newHasData: boolean): MigrationOption[] {
  const options: MigrationOption[] = []
  if (newHasData) {
    options.push(
      {
        mode: 'overwrite',
        labelKey: 'settings.data_migration.opt_overwrite',
        labelFallback: 'Overwrite',
        descriptionKey: 'settings.data_migration.opt_overwrite_desc',
        descriptionFallback:
          'Clear the target plugins/registry/log folders, then copy everything from the old directory.',
        destructive: true,
      },
      {
        mode: 'overwrite-delete',
        labelKey: 'settings.data_migration.opt_overwrite_delete',
        labelFallback: 'Overwrite and delete old data',
        descriptionKey: 'settings.data_migration.opt_overwrite_delete_desc',
        descriptionFallback:
          'Clear the target, copy everything, then delete the old plugins/registry/log folders.',
        destructive: true,
      },
    )
  } else {
    options.push(
      {
        mode: 'copy',
        labelKey: 'settings.data_migration.opt_copy',
        labelFallback: 'Copy',
        descriptionKey: 'settings.data_migration.opt_copy_desc',
        descriptionFallback:
          'Copy plugins, registry and log data to the new directory and keep the old files.',
      },
      {
        mode: 'copy-delete',
        labelKey: 'settings.data_migration.opt_copy_delete',
        labelFallback: 'Copy and delete old data',
        descriptionKey: 'settings.data_migration.opt_copy_delete_desc',
        descriptionFallback:
          'Copy the data to the new directory, then delete the old plugins/registry/log folders.',
        destructive: true,
      },
    )
  }
  options.push({
    mode: 'skip',
    labelKey: 'settings.data_migration.opt_skip',
    labelFallback: 'Skip',
    descriptionKey: 'settings.data_migration.opt_skip_desc',
    descriptionFallback:
      'Only switch the directory. The old data stays where it is and nothing is copied.',
  })
  return options
}

interface DataMigrationDialogProps {
  request: DataMigrationRequest | null
  /** Called with the chosen mode, or null when the user cancels. */
  onSelect: (mode: DataMigrationMode | null) => void
}

/**
 * Asks how to handle the old data when DataDirectory changes. Skip is preselected. Options that
 * remove data need a second confirmation click.
 */
export function DataMigrationDialog({ request, onSelect }: DataMigrationDialogProps) {
  const { t } = useT()
  const [selected, setSelected] = useState<DataMigrationMode>('skip')
  const [armed, setArmed] = useState(false)

  useEffect(() => {
    if (request) {
      setSelected('skip')
      setArmed(false)
    }
  }, [request])

  const options = request ? dataMigrationOptions(request.newHasData) : []
  const selectedOption = options.find((option) => option.mode === selected)

  const confirm = () => {
    if (selectedOption?.destructive && !armed) {
      setArmed(true)
      return
    }
    onSelect(selected)
  }

  return (
    <Dialog
      open={request !== null}
      onOpenChange={(open) => {
        if (!open) onSelect(null)
      }}
    >
      <DialogContent className="max-h-[85vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{t('settings.data_migration.title', 'Data directory changed')}</DialogTitle>
          <DialogDescription>
            {t(
              'settings.data_migration.desc',
              'The old data directory still holds data. Choose what happens to plugins/, registry/ and log/; the new directory is saved afterwards.',
            )}
          </DialogDescription>
        </DialogHeader>

        {request && (
          <div className="rounded-md border border-border bg-muted/40 px-3 py-2 font-mono text-[11px] leading-relaxed break-all">
            <div>
              <span className="text-muted-foreground">
                {t('settings.data_migration.old_dir', 'Old')}:{' '}
              </span>
              {request.oldDir}
            </div>
            <div>
              <span className="text-muted-foreground">
                {t('settings.data_migration.new_dir', 'New')}:{' '}
              </span>
              {request.newDir}
            </div>
          </div>
        )}

        <div className="flex flex-col gap-2">
          {options.map((option) => (
            <button
              key={option.mode}
              type="button"
              className={cn(
                'flex flex-col items-start gap-0.5 rounded-md border px-3 py-2 text-left whitespace-normal transition-colors',
                selected === option.mode
                  ? 'border-primary bg-primary/5'
                  : 'border-border hover:bg-primary/5',
              )}
              onClick={() => {
                setSelected(option.mode)
                setArmed(false)
              }}
            >
              <span className="flex items-center gap-1.5 text-sm font-medium">
                {option.destructive && (
                  <TriangleAlert aria-hidden className="h-3.5 w-3.5 text-primary" />
                )}
                {t(option.labelKey, option.labelFallback)}
              </span>
              <span className="text-[11px] text-muted-foreground">
                {t(option.descriptionKey, option.descriptionFallback)}
              </span>
            </button>
          ))}
        </div>

        {selectedOption?.destructive && armed && (
          <div className="flex items-center gap-1.5 rounded-md border border-primary/40 bg-primary/10 px-3 py-2 text-[11px] text-foreground">
            <TriangleAlert aria-hidden className="h-3.5 w-3.5 shrink-0 text-primary" />
            {t(
              'settings.data_migration.confirm_destructive',
              'This option deletes data. Click confirm again to continue.',
            )}
          </div>
        )}

        <DialogFooter className="sm:justify-between">
          <span className="self-center text-[11px] text-muted-foreground">
            {t(
              'settings.data_migration.cancel_hint',
              'Cancel keeps the current directory and its data.',
            )}
          </span>
          <div className="flex gap-2">
            <Button variant="soft" size="sm" type="button" onClick={() => onSelect(null)}>
              {t('common.cancel', 'Cancel')}
            </Button>
            <Button size="sm" type="button" onClick={confirm}>
              {selectedOption?.destructive && armed
                ? t('settings.data_migration.confirm_again', 'Confirm again')
                : t('settings.data_migration.confirm', 'Continue')}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
