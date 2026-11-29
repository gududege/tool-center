import React, { useRef, useEffect, useState, useMemo } from 'react'
import { useVirtualizer } from '@tanstack/react-virtual'
import { useOutputStore } from '../../stores/outputStore'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useT } from '../../contexts/TranslationContext'
import { ansiToHtml } from '../../lib/ansiToHtml'
import type { OutputLine } from '../../types'

interface OutputViewerProps {
  taskId: string
}

// Single-line render component; React.memo avoids unnecessary re-renders
const OutputLineRow = React.memo(function OutputLineRow({
  line,
  wordWrap,
}: {
  line: OutputLine
  wordWrap: boolean
}) {
  return (
    <div
      className={`${wordWrap ? 'whitespace-pre-wrap' : 'whitespace-pre'} ${
        line.source === 'stderr'
          ? 'text-destructive'
          : line.source === 'system'
            ? 'text-primary'
            : 'text-foreground'
      }`}
    >
      <span className="text-muted-foreground/70">
        [{line.timestamp?.slice(11, 19) ?? '--:--:--'}]
      </span>{' '}
      <span dangerouslySetInnerHTML={{ __html: ansiToHtml(line.message) }} />
    </div>
  )
})

export function OutputViewer({ taskId }: OutputViewerProps) {
  const { t } = useT()
  // Narrow selector: subscribe only to the current task's output array
  const lines = useOutputStore((s) => s.outputs[taskId] ?? [])
  const [autoScroll, setAutoScroll] = useState(true)
  const [wordWrap, setWordWrap] = useState(true)
  const [search, setSearch] = useState('')
  const parentRef = useRef<HTMLDivElement>(null)
  // Track whether we were at the bottom before scrolling, used for auto-lock
  const isNearBottomRef = useRef(true)

  const filteredLines = useMemo(
    () =>
      search
        ? lines.filter((l) => l.message.toLowerCase().includes(search.toLowerCase()))
        : lines,
    [lines, search],
  )

  // Row height estimate (adjustable to the actual row height)
  const ROW_HEIGHT = 24

  const virtualizer = useVirtualizer({
    count: filteredLines.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => ROW_HEIGHT,
    measureElement: (el) => el.getBoundingClientRect().height,
    overscan: 10,
  })

  // Scroll detection: pause auto-scroll when the user scrolls up manually
  const handleScroll = () => {
    const el = parentRef.current
    if (!el) return
    const threshold = 50
    isNearBottomRef.current = el.scrollHeight - el.scrollTop - el.clientHeight < threshold
    if (isNearBottomRef.current && !autoScroll) {
      setAutoScroll(true)
    } else if (!isNearBottomRef.current && autoScroll) {
      setAutoScroll(false)
    }
  }

  // Auto-scroll to the end when new lines arrive
  const prevLengthRef = useRef(0)
  useEffect(() => {
    if (autoScroll && filteredLines.length > prevLengthRef.current) {
      const el = parentRef.current
      if (el) {
        el.scrollTop = el.scrollHeight
      }
    }
    prevLengthRef.current = filteredLines.length
  })

  const handleCopy = () => {
    const text = lines.map((l) => `[${l.timestamp}] [${l.source}] ${l.message}`).join('\n')
    navigator.clipboard.writeText(text).catch(() => {})
  }

  return (
    <div className="flex h-full flex-col">
      {/* Toolbar */}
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
          {wordWrap ? t('output.wrap') : t('output.no_wrap')}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setAutoScroll(!autoScroll)}
          title={t('button.auto_scroll')}
        >
          {autoScroll ? t('output.auto_scroll') : t('output.manual_scroll')}
        </Button>
        <Button variant="ghost" size="sm" onClick={handleCopy} title={t('button.copy_output')}>
          {t('output.copy')}
        </Button>
      </div>

      {/* Virtual scroll container */}
      <div
        ref={parentRef}
        onScroll={handleScroll}
        className="flex-1 overflow-auto"
        style={{ contain: 'strict' }}
      >
        {filteredLines.length === 0 ? (
          <div className="p-3 font-mono text-xs leading-5">
            <p className="text-muted-foreground">{t('output.no_output')}</p>
          </div>
        ) : (
          <div
            className="relative p-3 font-mono text-xs leading-5"
            style={{ height: `${virtualizer.getTotalSize()}px` }}
          >
            {virtualizer.getVirtualItems().map((virtualRow) => {
              const line = filteredLines[virtualRow.index]
              return (
                <div
                  key={virtualRow.key}
                  data-index={virtualRow.index}
                  ref={virtualizer.measureElement}
                  className="absolute left-0 w-full"
                  style={{
                    transform: `translateY(${virtualRow.start}px)`,
                  }}
                >
                  <OutputLineRow line={line} wordWrap={wordWrap} />
                </div>
              )
            })}
          </div>
        )}
      </div>
    </div>
  )
}
