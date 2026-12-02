import { X } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogTitle,
} from '@/components/ui/dialog'
import { useOutputDialogStore } from '../../stores/outputDialogStore'
import { useT } from '../../contexts/TranslationContext'
import { OutputViewer } from './OutputViewer'

/**
 * One-at-a-time output popup. It shares the Settings/Plugins Manager Dialog style, keeps a fixed
 * large size and refuses outside clicks so a long output cannot be lost by accident; Esc and the
 * close button both close it.
 */
export function OutputDialog() {
  const { t } = useT()
  const taskId = useOutputDialogStore((state) => state.taskId)
  const close = useOutputDialogStore((state) => state.close)

  return (
    <Dialog open={taskId !== null} onOpenChange={(open) => { if (!open) close() }}>
      <DialogContent
        className="flex h-[80vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-5xl"
        showCloseButton={false}
        onInteractOutside={(event) => event.preventDefault()}
        aria-describedby={undefined}
      >
        <div className="flex h-9 shrink-0 items-center justify-between border-b border-border px-3.5">
          <DialogTitle className="text-xs font-semibold text-muted-foreground">
            {t('panel.output')}
          </DialogTitle>
          <DialogClose asChild>
            <Button
              variant="ghost"
              size="icon"
              title={t('common.close')}
              aria-label={t('common.close')}
            >
              <X aria-hidden />
            </Button>
          </DialogClose>
        </div>
        <div className="min-h-0 flex-1 overflow-hidden">
          {taskId && <OutputViewer key={taskId} taskId={taskId} />}
        </div>
      </DialogContent>
    </Dialog>
  )
}
