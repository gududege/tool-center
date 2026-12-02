import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Copy, WrapText } from 'lucide-react'
import { useOutputStore } from '../../stores/outputStore'
import { useTaskStore } from '../../stores/taskStore'
import { useSettingsStore } from '../../stores/settingsStore'
import { taskApi } from '../../services/taskApi'
import { useWailsEvent } from '../../hooks/useWailsEvent'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useT } from '../../contexts/TranslationContext'
import { ansiToHtml } from '../../lib/ansiToHtml'
import { fillTemplate } from '../../lib/i18n'
import type { OutputLine, TaskOutputDetailDto } from '../../types'

const DEFAULT_LINE_LIMIT = 10000
// Lines are rendered in normal flow so wrapped heights (and therefore jumping to the tail) are
// exact. Keep a hard ceiling so an extreme configured limit cannot lock up the WebView.
const MAX_RENDERED_LINES = 20000

const ACTIVE_STATUSES: string[] = ['created', 'queued', 'running', 'cancelling', 'stopping']

// Stable empty value for the store selector: after a restart the store has no entry for the
// task, and returning a fresh [] from getSnapshot makes React re-render forever (blank UI).
const EMPTY_LINES: readonly OutputLine[] = []

interface PaneLine {
  text: string
  /** A synthetic "N lines omitted" row, rendered muted and without ANSI parsing. */
  marker?: boolean
}

function splitLines(text: string): string[] {
  if (!text) return []
  const normalized = text.replace(/\r\n/g, '\n')
  const lines = normalized.split('\n')
  if (lines.length > 0 && lines[lines.length - 1] === '') lines.pop()
  return lines
}

function capLines(lines: string[], limit: number): PaneLine[] {
  if (lines.length <= limit) return lines.map((text) => ({ text }))
  const head = Math.max(1, Math.floor(limit / 2))
  const tail = Math.max(1, limit - head)
  const omitted = lines.length - head - tail
  return [
    ...lines.slice(0, head).map((text) => ({ text })),
    { text: `… ${omitted} lines omitted (line limit ${limit}) …`, marker: true },
    ...lines.slice(lines.length - tail).map((text) => ({ text })),
  ]
}

function filterLines(lines: string[], search: string): string[] {
  if (!search) return lines
  const needle = search.toLowerCase()
  return lines.filter((line) => line.toLowerCase().includes(needle))
}

const OutputLineRow = React.memo(
  function OutputLineRow({
    line,
    wordWrap,
    stderr,
  }: {
    line: PaneLine
    wordWrap: boolean
    stderr: boolean
  }) {
    if (line.marker) {
      return <div className="whitespace-pre text-muted-foreground/60 italic">{line.text}</div>
    }
    return (
      <div
        className={`${
          wordWrap ? 'whitespace-pre-wrap [overflow-wrap:anywhere]' : 'whitespace-pre'
        } ${stderr ? 'text-destructive' : 'text-foreground'}`}
      >
        <span dangerouslySetInnerHTML={{ __html: ansiToHtml(line.text) }} />
      </div>
    )
  },
  // Live updates rebuild the line list on every chunk; keep unchanged rows from re-rendering.
  (prev, next) =>
    prev.line.text === next.line.text &&
    prev.line.marker === next.line.marker &&
    prev.wordWrap === next.wordWrap &&
    prev.stderr === next.stderr,
)

interface OutputPaneProps {
  lines: PaneLine[]
  truncated: boolean
  wordWrap: boolean
  stderr: boolean
}

function OutputPane({ lines, truncated, wordWrap, stderr }: OutputPaneProps) {
  const { t } = useT()
  const parentRef = useRef<HTMLDivElement>(null)
  const isNearBottomRef = useRef(true)
  const prevCountRef = useRef(0)

  const handleScroll = () => {
    const el = parentRef.current
    if (!el) return
    isNearBottomRef.current = el.scrollHeight - el.scrollTop - el.clientHeight < 50
  }

  // Terminal-style follow: new lines pin the view to the bottom while the user is parked there;
  // once the user scrolls up the position is left alone until they return to the bottom. Wrapped
  // rows are laid out by the browser, so the real scrollHeight is available here.
  useEffect(() => {
    const grew = lines.length > prevCountRef.current
    prevCountRef.current = lines.length
    if (!grew || !isNearBottomRef.current) return
    const el = parentRef.current
    if (el) el.scrollTop = el.scrollHeight
  })

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      {truncated && (
        <div className="border-b border-border bg-amber-500/10 px-3 py-1 text-[10px] text-amber-600 dark:text-amber-400">
          {t('output.truncated', 'This stream was truncated at the configured inline limit.')}
        </div>
      )}
      <div
        ref={parentRef}
        onScroll={handleScroll}
        className={`min-h-0 flex-1 px-4 py-3 ${
          wordWrap ? 'overflow-y-auto overflow-x-hidden' : 'overflow-auto'
        }`}
      >
        {lines.length === 0 ? (
          <div className="font-mono text-xs leading-5">
            <p className="text-muted-foreground">{t('output.no_output')}</p>
          </div>
        ) : (
          <div className="font-mono text-xs leading-5">
            {lines.map((line, index) => (
              <div key={index} className="flex items-start gap-3">
                {/* Display-only gutter: not part of the copied text. */}
                <span
                  aria-hidden
                  className="w-10 shrink-0 select-none pr-1 text-right tabular-nums text-muted-foreground/40"
                >
                  {line.marker ? '' : index + 1}
                </span>
                <div className="min-w-0 flex-1">
                  <OutputLineRow line={line} wordWrap={wordWrap} stderr={stderr} />
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

interface OutputViewerProps {
  taskId: string
}

export function OutputViewer({ taskId }: OutputViewerProps) {
  const { t } = useT()
  const settings = useSettingsStore((s) => s.settings)
  const lineLimit = Math.min(settings?.maxOutputLines ?? DEFAULT_LINE_LIMIT, MAX_RENDERED_LINES)
  const liveLines = useOutputStore((s) => s.outputs[taskId]) ?? EMPTY_LINES
  const liveTask = useTaskStore((s) => s.tasks.find((task) => task.id === taskId))

  const [detail, setDetail] = useState<TaskOutputDetailDto | null>(null)
  const [stream, setStream] = useState<'stdout' | 'stderr'>('stdout')
  const [wordWrap, setWordWrap] = useState(true)
  const [search, setSearch] = useState('')
  const [cmdOpen, setCmdOpen] = useState(false)

  const loadDetail = useCallback(async () => {
    try {
      const next = await taskApi.getTaskOutputDetail(taskId)
      setDetail(next)
    } catch {
      // Still running (no output row yet) or removed: keep the live lines.
    }
  }, [taskId])

  useEffect(() => {
    setDetail(null)
    void loadDetail()
  }, [loadDetail])

  useWailsEvent('task:completed', (event: { taskId: string }) => {
    if (event.taskId === taskId) void loadDetail()
  }, [taskId, loadDetail])
  useWailsEvent('task:failed', (event: { taskId: string }) => {
    if (event.taskId === taskId) void loadDetail()
  }, [taskId, loadDetail])
  useWailsEvent('task:cancelled', (event: { taskId: string }) => {
    if (event.taskId === taskId) void loadDetail()
  }, [taskId, loadDetail])
  useWailsEvent('task:stopped', (event: { taskId: string }) => {
    if (event.taskId === taskId) void loadDetail()
  }, [taskId, loadDetail])

  const stdoutLines = useMemo(() => {
    if (detail) return splitLines(detail.stdout)
    return liveLines.filter((line) => line.source === 'stdout').map((line) => line.message)
  }, [detail, liveLines])

  const stderrLines = useMemo(() => {
    if (detail) return splitLines(detail.stderr)
    return liveLines.filter((line) => line.source === 'stderr').map((line) => line.message)
  }, [detail, liveLines])

  const leftLines = useMemo(
    () => capLines(filterLines(stdoutLines, search), lineLimit),
    [stdoutLines, search, lineLimit],
  )
  const rightLines = useMemo(
    () => capLines(filterLines(stderrLines, search), lineLimit),
    [stderrLines, search, lineLimit],
  )

  const copyAll = () => {
    const parts: string[] = []
    if (stdoutLines.length > 0) parts.push(`--- stdout ---\n${stdoutLines.join('\n')}`)
    if (stderrLines.length > 0) parts.push(`--- stderr ---\n${stderrLines.join('\n')}`)
    navigator.clipboard.writeText(parts.join('\n\n')).catch(() => {})
  }

  // While a silent task is running there is no persisted output row yet; the pane shows the live
  // stream and the header marks the view as live instead of showing final metrics.
  const isLive = detail === null && liveTask !== undefined && ACTIVE_STATUSES.includes(liveTask.status)
  const cmd = detail?.cmd ?? liveTask?.cmd ?? ''
  const status = detail?.status ?? liveTask?.status ?? ''
  const exitCode = detail?.exitCode ?? liveTask?.exitCode
  const duration = detail?.durationMs
  const stdoutCount = leftLines.filter((line) => !line.marker).length
  const stderrCount = rightLines.filter((line) => !line.marker).length
  const startedAt = detail?.startedAt ?? liveTask?.startedAt

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center gap-2 border-b border-border px-3.5 py-2">
        <span className="text-xs font-semibold text-muted-foreground">{t('panel.output')}</span>
        <Input
          className="ml-2 h-7 flex-1 text-xs"
          placeholder={t('common.search')}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setWordWrap(!wordWrap)}
          title={wordWrap ? t('output.disable_wrap') : t('output.enable_wrap')}
        >
          <WrapText aria-hidden />
          {wordWrap ? t('output.wrap') : t('output.no_wrap')}
        </Button>
        <Button variant="ghost" size="sm" onClick={copyAll} title={t('button.copy_output')}>
          <Copy aria-hidden />
          {t('output.copy')}
        </Button>
      </div>

      <div className="flex flex-wrap items-center gap-2 border-b border-border px-3.5 py-1.5 text-[10px] text-muted-foreground">
        <span className="rounded-full border border-border px-2 py-0.5 font-mono" title={taskId}>
          {taskId}
        </span>
        {status && (
          <span className="rounded-full border border-border px-2 py-0.5">
            {t(`task.status.${status}`)}
          </span>
        )}
        {isLive && (
          <span className="rounded-full border border-blue-500/40 px-2 py-0.5 text-blue-600 dark:text-blue-400">
            {t('output.live')}
          </span>
        )}
        {exitCode !== undefined && (
          <span className="rounded-full border border-border px-2 py-0.5">
            {fillTemplate(t('output.exit_code', 'exit {code}'), { code: String(exitCode) })}
          </span>
        )}
        {duration !== undefined && (
          <span className="rounded-full border border-border px-2 py-0.5">
            {fillTemplate(t('output.duration', '{ms} ms'), { ms: String(duration) })}
          </span>
        )}
        {startedAt && (
          <span className="rounded-full border border-border px-2 py-0.5">{startedAt}</span>
        )}
        {cmd && (
          <button
            type="button"
            className="rounded-full border border-border px-2 py-0.5 transition-colors hover:bg-primary/10 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
            onClick={() => setCmdOpen((open) => !open)}
          >
            {cmdOpen ? t('output.hide_cmd', 'Hide command') : t('output.show_cmd', 'Show command')}
          </button>
        )}
      </div>
      {cmd && cmdOpen && (
        <pre className="max-h-24 overflow-auto border-b border-border bg-muted/30 px-3 py-1.5 font-mono text-[11px] whitespace-pre-wrap break-all">
          {cmd}
        </pre>
      )}

      <Tabs
        value={stream}
        onValueChange={(value) => setStream(value as 'stdout' | 'stderr')}
        className="flex min-h-0 flex-1 flex-col gap-0"
      >
        <div className="border-b border-border px-3.5">
          <TabsList variant="line" className="h-9 w-full justify-start rounded-none border-0 p-0">
            <TabsTrigger value="stdout" className="flex-none px-3 text-xs">
              <span>STDOUT</span>
              <span className="text-muted-foreground/70">({stdoutCount})</span>
            </TabsTrigger>
            <TabsTrigger value="stderr" className="flex-none px-3 text-xs">
              <span>STDERR</span>
              <span className="text-muted-foreground/70">({stderrCount})</span>
            </TabsTrigger>
          </TabsList>
        </div>
        <TabsContent value="stdout" className="flex min-h-0 flex-1 overflow-hidden">
          <OutputPane
            lines={leftLines}
            truncated={detail?.stdoutTruncated ?? false}
            wordWrap={wordWrap}
            stderr={false}
          />
        </TabsContent>
        <TabsContent value="stderr" className="flex min-h-0 flex-1 overflow-hidden">
          <OutputPane
            lines={rightLines}
            truncated={detail?.stderrTruncated ?? false}
            wordWrap={wordWrap}
            stderr
          />
        </TabsContent>
      </Tabs>
    </div>
  )
}
