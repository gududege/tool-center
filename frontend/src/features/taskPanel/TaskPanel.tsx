import { useCallback, useEffect, useMemo, useState } from 'react'
import { toast } from 'sonner'
import { ChevronLeft, ChevronRight, Trash2 } from 'lucide-react'
import { useTaskStore } from '../../stores/taskStore'
import { useOutputStore } from '../../stores/outputStore'
import { useOutputDialogStore } from '../../stores/outputDialogStore'
import { usePluginStore } from '../../stores/pluginStore'
import { useTabStore } from '../../stores/tabStore'
import { taskApi } from '../../services/taskApi'
import { pickRerunFormData } from '../../lib/rerunParams'
import { fillTemplate } from '../../lib/i18n'
import { useWailsEvent } from '../../hooks/useWailsEvent'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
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
import type { TaskDto, TaskPageDto, TaskStatus } from '../../types'

const PAGE_SIZE = 50
const SEARCH_DELAY_MS = 250

const ACTIVE_STATUSES: TaskStatus[] = ['created', 'queued', 'running', 'cancelling', 'stopping']

function isActive(status: TaskStatus | 'interrupted'): boolean {
  return ACTIVE_STATUSES.includes(status as TaskStatus)
}

const STATUS_STYLES: Record<string, string> = {
  created: 'border-border text-muted-foreground',
  queued: 'border-amber-500/30 text-amber-600 dark:text-amber-400',
  running: 'border-blue-500/30 text-blue-600 dark:text-blue-400',
  cancelling: 'border-orange-500/30 text-orange-600 dark:text-orange-400',
  cancelled: 'border-orange-500/30 text-orange-600 dark:text-orange-400',
  stopping: 'border-red-500/30 text-red-600 dark:text-red-400',
  stopped: 'border-red-500/30 text-red-600 dark:text-red-400',
  completed: 'border-emerald-500/30 text-emerald-600 dark:text-emerald-400',
  failed: 'border-red-500/30 text-red-600 dark:text-red-400',
  interrupted: 'border-muted-foreground/40 text-muted-foreground',
}

function formatTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

interface TaskRowProps {
  task: TaskDto
  live: boolean
  onOpenOutput: (taskId: string) => void
  onChanged: () => void
}

function TaskRow({ task, live, onOpenOutput, onChanged }: TaskRowProps) {
  const { t } = useT()
  const status: TaskStatus | 'interrupted' =
    !live && isActive(task.status) ? 'interrupted' : task.status
  // Interactive runs are ended from their terminal window: the app offers no cancel/stop.
  const interactive = task.taskType === 'interactive'
  // A running silent task streams into the in-memory store; the persisted output row only exists
  // after it finishes.
  const canLiveOutput = !interactive && live && isActive(status)

  const handleCancel = async () => {
    await taskApi.cancelTask(task.id)
    onChanged()
  }
  const handleStop = async () => {
    await taskApi.stopTask(task.id)
    onChanged()
  }
  const handleDelete = async () => {
    await taskApi.deleteTask(task.id)
    useTaskStore.getState().removeTask(task.id)
    useOutputStore.getState().clearOutput(task.id)
    // The popup must not keep showing a task that no longer exists.
    if (useOutputDialogStore.getState().taskId === task.id) {
      useOutputDialogStore.getState().close()
    }
    onChanged()
  }

  const handleRerun = async () => {
    try {
      const params = await taskApi.getTaskParams(task.id)
      const plugin = await usePluginStore.getState().fetchPlugin(params.pluginId)
      const { formData, droppedFields } = pickRerunFormData(plugin.form?.schema, params.formData)
      const tabId = useTabStore.getState().addTab(params.pluginId)
      useTabStore.getState().setTabData(tabId, formData)
      useTabStore.getState().setTabInteractive(tabId, params.taskType !== 'silent')

      const sensitive = params.sensitiveFields?.length ?? 0
      if (droppedFields > 0 || sensitive > 0) {
        toast.warning(t('toast.rerun_partial'), {
          description: fillTemplate(t('toast.rerun_partial_desc'), {
            changed: String(droppedFields),
            sensitive: String(sensitive),
          }),
        })
      } else {
        toast.success(t('toast.rerun_created'))
      }
    } catch (err: any) {
      toast.error(t('toast.rerun_failed'), { description: err?.message ?? String(err) })
    }
  }

  return (
    <div className="flex items-center gap-3 px-4 py-2.5 text-xs">
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-medium">{task.pluginId}</span>
          <span
            className="max-w-[280px] truncate rounded-full border border-border px-2 py-0.5 font-mono text-[10px] text-muted-foreground"
            title={task.id}
          >
            {task.id}
          </span>
          <span className="rounded-full border border-border px-2 py-0.5 text-[10px] text-muted-foreground">
            {formatTime(task.startedAt ?? task.createdAt)}
          </span>
          <span
            className={`rounded-full border px-2 py-0.5 text-[10px] ${STATUS_STYLES[status] ?? 'border-border'}`}
          >
            {t(`task.status.${status}`)}
          </span>
        </div>
        {task.cmd && (
          <div className="mt-1 truncate font-mono text-[10px] text-muted-foreground/80" title={task.cmd}>
            {task.cmd}
          </div>
        )}
      </div>

      <div className="flex shrink-0 items-center gap-1">
        {isActive(status) && live && !interactive && (
          <>
            <Button variant="ghost" size="sm" onClick={handleCancel} title={t('button.cancel_task')}>
              {t('task.cancel')}
            </Button>
            <AlertDialog>
              <AlertDialogTrigger asChild>
                <Button variant="ghost" size="sm" danger title={t('button.stop_task')}>
                  {t('task.stop')}
                </Button>
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>{t('task.stop_confirm_title')}</AlertDialogTitle>
                  <AlertDialogDescription>{t('task.stop_confirm_desc')}</AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>{t('common.cancel')}</AlertDialogCancel>
                  <AlertDialogAction onClick={() => void handleStop()}>
                    {t('task.stop')}
                  </AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
          </>
        )}
        {!isActive(status) && (
          <Button
            variant="ghost"
            size="sm"
            onClick={handleRerun}
            disabled={!task.hasParams}
            title={task.hasParams ? t('task.rerun') : t('button.rerun_no_params')}
          >
            {t('task.rerun')}
          </Button>
        )}
        {(task.hasOutput || canLiveOutput) && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => onOpenOutput(task.id)}
            title={t('button.view_output')}
          >
            {t('panel.output')}
          </Button>
        )}
        {!isActive(status) && (
          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                className="text-muted-foreground"
                danger
                title={t('button.delete_task')}
                aria-label={t('button.delete_task')}
              >
                <Trash2 aria-hidden />
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>{t('task.delete_confirm_title')}</AlertDialogTitle>
                <AlertDialogDescription>{t('task.delete_confirm_desc')}</AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>{t('common.cancel')}</AlertDialogCancel>
                <AlertDialogAction onClick={handleDelete}>{t('button.delete')}</AlertDialogAction>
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
  const liveTasks = useTaskStore((s) => s.tasks)
  const [page, setPage] = useState(1)
  const [data, setData] = useState<TaskPageDto | null>(null)
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [query, setQuery] = useState('')
  const [deleteAllOpen, setDeleteAllOpen] = useState(false)
  const [deletingAll, setDeletingAll] = useState(false)

  // The filter is sent to the backend, which folds the whole task.log before paginating.
  useEffect(() => {
    const timer = setTimeout(() => {
      setQuery(search.trim())
      setPage(1)
    }, SEARCH_DELAY_MS)
    return () => clearTimeout(timer)
  }, [search])

  const load = useCallback(async (target: number, filter: string) => {
    setLoading(true)
    try {
      const next = await taskApi.getTaskPage(target, PAGE_SIZE, filter)
      setData(next)
    } catch {
      setData({ tasks: [], total: 0, page: target, pageSize: PAGE_SIZE })
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load(page, query)
  }, [load, page, query])

  // A finished task may surface its output button and move to the persisted list: refresh the page.
  const refresh = useCallback(() => {
    void load(page, query)
  }, [load, page, query])
  useWailsEvent('task:completed', refresh, [refresh])
  useWailsEvent('task:failed', refresh, [refresh])
  useWailsEvent('task:cancelled', refresh, [refresh])
  useWailsEvent('task:stopped', refresh, [refresh])
  useWailsEvent('task:status-changed', refresh, [refresh])

  const liveIds = useMemo(() => new Set(liveTasks.map((task) => task.id)), [liveTasks])
  const activeLive = useMemo(
    () => liveTasks.filter((task) => isActive(task.status)),
    [liveTasks],
  )
  const pageTasks = data?.tasks ?? []
  const pageIds = useMemo(() => new Set(pageTasks.map((task) => task.id)), [pageTasks])
  const pinned = activeLive.filter((task) => {
    if (pageIds.has(task.id)) return false
    if (!query) return true
    const needle = query.toLowerCase()
    return (
      task.pluginId.toLowerCase().includes(needle) ||
      (task.cmd ?? '').toLowerCase().includes(needle)
    )
  })
  const rows = [...pinned, ...pageTasks]

  const total = data?.total ?? rows.length
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  const goTo = (target: number) => {
    if (target < 1 || target > totalPages || target === page) return
    setPage(target)
  }

  const handleDeleteAll = async () => {
    setDeletingAll(true)
    try {
      const result = await taskApi.deleteAllTasks()
      // Running tasks are kept by the backend; drop everything else from the live store.
      useTaskStore.setState((state) => ({
        tasks: state.tasks.filter((task) => isActive(task.status)),
      }))
      if (useOutputDialogStore.getState().taskId) {
        useOutputDialogStore.getState().close()
      }
      toast.success(fillTemplate(t('toast.tasks_deleted'), { count: String(result.deleted) }))
      setDeleteAllOpen(false)
      setPage(1)
      void load(1, query)
    } catch (err: any) {
      toast.error(t('toast.tasks_delete_failed'), { description: err?.message ?? String(err) })
    } finally {
      setDeletingAll(false)
    }
  }

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center gap-2 border-b border-border px-3.5 py-2">
        <span className="shrink-0 text-xs font-semibold uppercase text-muted-foreground">
          {t('panel.tasks')} ({total})
        </span>
        <Input
          className="h-7 max-w-xs text-xs"
          value={search}
          placeholder={t('task.filter_placeholder')}
          onChange={(event) => setSearch(event.target.value)}
        />
        <div className="ml-auto flex items-center gap-1 text-[11px] text-muted-foreground">
          <AlertDialog open={deleteAllOpen} onOpenChange={setDeleteAllOpen}>
            <AlertDialogTrigger asChild>
              <Button
                variant="ghost"
                size="sm"
                className="text-muted-foreground"
                danger
                disabled={loading || deletingAll}
              >
                <Trash2 aria-hidden />
                {t('task.delete_all')}
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>{t('task.delete_all_confirm_title')}</AlertDialogTitle>
                <AlertDialogDescription>{t('task.delete_all_confirm_desc')}</AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>{t('common.cancel')}</AlertDialogCancel>
                <AlertDialogAction onClick={() => void handleDeleteAll()} disabled={deletingAll}>
                  {t('button.delete')}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
          <Button variant="ghost" size="sm" disabled={page <= 1 || loading} onClick={() => goTo(page - 1)}>
            <ChevronLeft aria-hidden />
            {t('task.prev_page')}
          </Button>
          <span>
            {page} / {totalPages}
          </span>
          <Button
            variant="ghost"
            size="sm"
            disabled={page >= totalPages || loading}
            onClick={() => goTo(page + 1)}
          >
            {t('task.next_page')}
            <ChevronRight aria-hidden />
          </Button>
        </div>
      </div>
      <div className="flex-1 overflow-y-auto">
        {rows.length === 0 ? (
          <div className="flex h-20 items-center justify-center text-xs text-muted-foreground">
            {t('task.no_tasks')}
          </div>
        ) : (
          <div className="divide-y divide-border">
            {rows.map((task) => (
              <TaskRow
                key={task.id}
                task={task}
                live={liveIds.has(task.id)}
                onOpenOutput={onTaskClick ?? (() => {})}
                onChanged={refresh}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
