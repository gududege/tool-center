import { useEffect } from 'react'
import { X } from 'lucide-react'
import { useTaskStore } from '../../stores/taskStore'
import { useOutputStore } from '../../stores/outputStore'
import { taskApi } from '../../services/taskApi'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Button } from '@/components/ui/button'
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
} from '@/components/ui/alert-dialog'
import { useT } from '../../contexts/TranslationContext'
import type { TaskDto } from '../../types'

// Task status indicator dot: status colors are semantically fixed hues (running=blue/success=green/failure=red...),
// independent of theme, so they keep fixed hues + dark-mode brightening instead of theme tokens.
const STATUS_COLORS: Record<string, string> = {
  created: 'bg-neutral-300 dark:bg-neutral-500',
  queued: 'bg-amber-500 dark:bg-amber-400',
  running: 'bg-blue-500 dark:bg-blue-400',
  cancelling: 'bg-orange-400 animate-pulse',
  cancelled: 'bg-orange-500 dark:bg-orange-400',
  stopping: 'bg-red-400 animate-pulse',
  stopped: 'bg-red-600',
  completed: 'bg-emerald-500 dark:bg-emerald-400',
  failed: 'bg-red-500 dark:bg-red-400',
}

interface TaskItemProps {
  task: TaskDto
  onTaskClick: (taskId: string) => void
}

function TaskItem({ task, onTaskClick }: TaskItemProps) {
  const { t } = useT()

  const handleOpenOutput = () => {
    onTaskClick(task.id)
  }

  const handleCancel = async () => {
    await taskApi.cancelTask(task.id)
  }

  const handleStop = async () => {
    await taskApi.stopTask(task.id)
  }

  const handleDelete = async () => {
    await taskApi.deleteTask(task.id)
    useTaskStore.getState().removeTask(task.id)
    useOutputStore.getState().clearOutput(task.id)
  }

  const duration = task.startedAt && task.endedAt
    ? Math.round(
        (new Date(task.endedAt).getTime() - new Date(task.startedAt).getTime()) / 1000,
      )
    : null

  const isActive = task.status === 'running' || task.status === 'cancelling' || task.status === 'stopping'

  return (
    <div className="flex items-center gap-3 px-4 py-2.5 text-xs">
      {/* Task info */}
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2">
          <span className="font-medium truncate">{task.pluginId}</span>
          <span className="text-muted-foreground">#{task.id.slice(0, 8)}</span>
          <span className={`inline-block h-2 w-2 shrink-0 rounded-full ${STATUS_COLORS[task.status] ?? ''} ${task.status === 'running' ? 'animate-pulse' : ''}`} />
        </div>
        <div className="text-muted-foreground">
          {t(`task.status.${task.status}`)}
          {duration !== null && ` · ${duration}s`}
        </div>
      </div>

      {/* Actions */}
      <div className="flex items-center gap-1 shrink-0">
        {isActive && (
          <>
            <Button variant="ghost" size="sm" onClick={handleCancel} title={t('button.cancel_task')}>
              {t('task.cancel')}
            </Button>
            <Button variant="ghost" size="sm" onClick={handleStop} title={t('button.stop_task')}>
              {t('task.stop')}
            </Button>
          </>
        )}
        <Button variant="ghost" size="sm" onClick={handleOpenOutput} title={t('button.view_output')}>
          {t('panel.output')}
        </Button>
        {!isActive && task.status !== 'created' && task.status !== 'queued' && (
          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button
                variant="ghost"
                size="icon-sm"
                className="text-muted-foreground hover:text-destructive"
                title={t('button.delete_task')}
                aria-label={t('button.delete_task')}
              >
                <X />
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>{t('task.delete_confirm_title')}</AlertDialogTitle>
                <AlertDialogDescription>
                  {t('task.delete_confirm_desc')}
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>{t('common.cancel')}</AlertDialogCancel>
                <AlertDialogAction onClick={handleDelete}>
                  {t('button.delete')}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        )}
      </div>
    </div>
  )
}

interface TaskPanelProps {
  onTaskClick?: (taskId: string) => void
}

export function TaskPanel({ onTaskClick }: TaskPanelProps) {
  const { t } = useT()
  const { tasks } = useTaskStore()

  useEffect(() => {
    useTaskStore.getState().fetchTasks()
  }, [])

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center justify-between border-b border-border px-3.5 py-2">
        <span className="text-xs font-semibold uppercase text-muted-foreground">
          {t('panel.tasks')} ({tasks.length})
        </span>
      </div>
      <div className="flex-1 overflow-y-auto">
        <div className="divide-y divide-border">
          {tasks.length === 0 ? (
            <div className="flex h-20 items-center justify-center text-xs text-muted-foreground">
              {t('task.no_tasks')}
            </div>
          ) : (
            tasks.map((task) => <TaskItem key={task.id} task={task} onTaskClick={onTaskClick ?? (() => {})} />)
          )}
        </div>
      </div>
    </div>
  )
}
