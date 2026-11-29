import React, { useMemo } from 'react'
import { Wrench, X } from 'lucide-react'
import { useTabStore } from '../../stores/tabStore'
import { useOutputStore } from '../../stores/outputStore'
import { usePluginStore } from '../../stores/pluginStore'
import { DynamicForm } from './DynamicForm'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { useT } from '../../contexts/TranslationContext'
import { ansiToHtml } from '../../lib/ansiToHtml'
import type { Tab } from '../../types'

export function Workspace() {
  const { t } = useT()
  const { tabs, activeTabId, activateTab, closeTab } = useTabStore()
  const reloadCount = usePluginStore((s) => s.reloadCount)

  if (tabs.length === 0) {
    return (
      <div className="flex h-full items-center justify-center">
        <div className="text-center">
          <Wrench className="mx-auto mb-3 h-8 w-8 text-muted-foreground/60" />
          <p className="text-sm text-muted-foreground">
            {t('workspace.empty_hint')}
          </p>
        </div>
      </div>
    )
  }

  return (
    <div className="flex h-full flex-col">
      {/* Tab bar (browser-style closable tabs: custom-drawn but using theme tokens) */}
      <div className="flex items-center border-b border-border">
          <div className="flex overflow-x-auto">
            {tabs.map((tab) => (
              <div
                key={tab.id}
                className={cn(
                  'group flex items-center gap-1.5 px-3.5 py-2.5 text-xs cursor-pointer select-none',
                  'border-r border-border transition-colors',
                  activeTabId === tab.id
                    ? 'bg-background text-foreground'
                    : 'text-muted-foreground hover:bg-accent hover:text-foreground',
                )}
                onClick={() => activateTab(tab.id)}
              >
                <span>{tab.title}</span>
                {tab.dirty && <span className="h-1.5 w-1.5 rounded-full bg-primary" aria-hidden="true" />}
                <button
                  className="ml-1 rounded-sm opacity-0 transition-opacity group-hover:opacity-100 hover:text-destructive focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                  onClick={(e) => {
                    e.stopPropagation()
                    closeTab(tab.id)
                  }}
                  aria-label={`${t('common.close')} ${tab.title}`}
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              </div>
            ))}
          </div>
        </div>

      {/* Tab content */}
      <div className="flex-1 overflow-hidden">
        {tabs.map((tab) => (
          <div
            key={tab.id}
            className={`h-full ${activeTabId === tab.id ? 'block' : 'hidden'}`}
          >
            {tab.taskId && tab.pluginId.startsWith('output-') ? (
              <OutputTab tab={tab} />
            ) : (
              <DynamicForm key={`${tab.id}-${reloadCount}`} tab={tab} />
            )}
          </div>
        ))}
      </div>
    </div>
  )
}

/**
 * Output tab — read-only log viewer
 */
const OutputTab = React.memo(function OutputTab({ tab }: { tab: Tab }) {
  const { t } = useT()
  const outputLines = useOutputStore((s) => tab.taskId ? s.outputs[tab.taskId] ?? [] : [])
  const htmlLines = useMemo(
    () => outputLines.map((l) => ({ ...l, _html: ansiToHtml(l.message) })),
    [outputLines],
  )

  return (
    <div className="flex h-full flex-col p-5">
      <h3 className="mb-3 text-sm font-medium">{t('panel.output')}: {tab.title}</h3>
      <ScrollArea className="min-h-0 flex-1 rounded-md border border-border bg-card p-4 font-mono text-xs">
        {htmlLines.length === 0 ? (
          <p className="text-muted-foreground">{t('output.no_output')}</p>
        ) : (
          htmlLines.map((line, i) => (
            <div key={`${line.timestamp}-${i}`} className="whitespace-pre-wrap">
              <span className="text-muted-foreground">[{line.timestamp?.slice(11, 19) ?? '--:--:--'}]</span>{' '}
              <span
                className={line.level === 'error' || line.level === 'warn' ? 'text-destructive' : ''}
                dangerouslySetInnerHTML={{ __html: line._html }}
              />
            </div>
          ))
        )}
      </ScrollArea>
    </div>
  )
})
