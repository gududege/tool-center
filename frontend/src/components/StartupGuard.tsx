import { useEffect, useState } from 'react'
import { Button } from './ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from './ui/dialog'
import { useT } from '../contexts/TranslationContext'
import { runtimeApi } from '../services/runtimeApi'

/**
 * Blocks the UI when the executable directory (or the data directory below it) is not writable.
 * The app cannot persist settings or logs there, so the only action is to quit after the user has
 * seen the reason.
 */
export function StartupGuard({ children }: { children: React.ReactNode }) {
  const { t } = useT()
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    runtimeApi
      .getRuntimePaths()
      .then((paths) => {
        if (!cancelled && paths.startupError) {
          setError(paths.startupError)
        }
      })
      .catch(() => {
        // A binding problem is reported elsewhere; do not block the app on it.
      })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <>
      {children}
      <Dialog open={error !== null}>
        <DialogContent
          className="sm:max-w-lg"
          showCloseButton={false}
          onInteractOutside={(e) => e.preventDefault()}
          onEscapeKeyDown={(e) => e.preventDefault()}
        >
          <DialogHeader>
            <DialogTitle>{t('startup.error_title', 'Cannot write application data')}</DialogTitle>
            <DialogDescription>
              {t(
                'startup.error_desc',
                'The directory next to the application is not writable. Settings and logs cannot be saved there.',
              )}
            </DialogDescription>
          </DialogHeader>
          {error && (
            <div className="rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 font-mono text-[11px] break-all text-destructive">
              {error}
            </div>
          )}
          <p className="text-xs text-muted-foreground">
            {t(
              'startup.error_hint',
              'Move the application to a writable folder (for example your user folder) and start it again.',
            )}
          </p>
          <DialogFooter>
            <Button size="sm" onClick={() => void runtimeApi.quit()}>
              {t('startup.quit', 'Quit')}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}
