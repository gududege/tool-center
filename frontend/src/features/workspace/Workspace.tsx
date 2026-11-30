import { useRef, useState } from 'react'
import { Wrench, X } from 'lucide-react'
import { toast } from 'sonner'
import { useTabStore } from '../../stores/tabStore'
import { usePluginStore } from '../../stores/pluginStore'
import { DynamicForm } from './DynamicForm'
import { cn } from '@/lib/utils'
import { useT } from '../../contexts/TranslationContext'
import type { Tab } from '../../types'

interface RenameState {
  id: string
  value: string
}

export function Workspace() {
  const { t } = useT()
  const { tabs, activeTabId, activateTab, closeTab, renameTab, moveTab } = useTabStore()
  const reloadCount = usePluginStore((s) => s.reloadCount)

  const [rename, setRename] = useState<RenameState | null>(null)
  const cancelRenameRef = useRef(false)

  // Drag & drop reorder (native HTML5 DnD: no extra dependency for a desktop-only tab bar)
  const [dragId, setDragId] = useState<string | null>(null)
  const [dropTargetId, setDropTargetId] = useState<string | null>(null)
  const [dropBefore, setDropBefore] = useState(true)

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

  const startRename = (tab: Tab) => {
    cancelRenameRef.current = false
    setRename({ id: tab.id, value: tab.name })
  }

  const commitRename = () => {
    if (!rename) return
    if (cancelRenameRef.current) {
      cancelRenameRef.current = false
      setRename(null)
      return
    }
    const result = renameTab(rename.id, rename.value)
    if (!result.ok) {
      if (result.reason === 'empty') toast.error(t('tab.rename_empty'))
      else if (result.reason === 'duplicate') toast.error(t('tab.rename_duplicate'))
      else toast.error(t('tab.rename_too_long'))
    }
    setRename(null)
  }

  const dropOn = (targetId: string, before: boolean) => {
    if (!dragId || dragId === targetId) return
    const from = tabs.findIndex((tab) => tab.id === dragId)
    const target = tabs.findIndex((tab) => tab.id === targetId)
    if (from === -1 || target === -1) return
    let insertAt = before ? target : target + 1
    if (from < insertAt) insertAt -= 1
    moveTab(dragId, insertAt)
  }

  const resetDrag = () => {
    setDragId(null)
    setDropTargetId(null)
  }

  return (
    <div className="flex h-full flex-col">
      {/* Browser-style closable tabs: double-click a name to rename, drag to reorder */}
      <div className="flex items-center border-b border-border p-1">
        {/* The scroller keeps 4px of padding so the drop indicator on the first/last tab is not
            clipped by the overflow container; the outer padding adds the rest of the gap. */}
        <div className="flex gap-1.5 overflow-x-auto px-1">
          {tabs.map((tab) => (
            <div
              key={tab.id}
              draggable={rename?.id !== tab.id}
              className={cn(
                'group relative flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs cursor-pointer select-none transition-colors',
                activeTabId === tab.id
                  ? 'border-primary bg-background text-foreground shadow-sm'
                  : 'border-transparent text-muted-foreground hover:bg-accent hover:text-foreground',
                dragId === tab.id && 'opacity-50',
              )}
              onClick={() => activateTab(tab.id)}
              onDoubleClick={(e) => {
                e.stopPropagation()
                startRename(tab)
              }}
              onDragStart={(e) => {
                setDragId(tab.id)
                e.dataTransfer.effectAllowed = 'move'
                e.dataTransfer.setData('text/plain', tab.id)
              }}
              onDragEnd={resetDrag}
              onDragOver={(e) => {
                if (!dragId || dragId === tab.id) return
                e.preventDefault()
                e.dataTransfer.dropEffect = 'move'
                const rect = e.currentTarget.getBoundingClientRect()
                setDropTargetId(tab.id)
                setDropBefore(e.clientX < rect.left + rect.width / 2)
              }}
              onDrop={(e) => {
                e.preventDefault()
                const rect = e.currentTarget.getBoundingClientRect()
                dropOn(tab.id, e.clientX < rect.left + rect.width / 2)
                resetDrag()
              }}
            >
              {dropTargetId === tab.id && (
                <span
                  aria-hidden
                  className={cn(
                    'pointer-events-none absolute inset-y-1 w-0.5 rounded-full bg-primary',
                    dropBefore ? '-left-[3px]' : '-right-[3px]',
                  )}
                />
              )}
              {rename?.id === tab.id ? (
                <input
                  value={rename.value}
                  autoFocus
                  onFocus={(e) => e.currentTarget.select()}
                  onChange={(e) => setRename({ id: tab.id, value: e.target.value })}
                  onClick={(e) => e.stopPropagation()}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault()
                      commitRename()
                    } else if (e.key === 'Escape') {
                      e.preventDefault()
                      cancelRenameRef.current = true
                      setRename(null)
                    }
                  }}
                  onBlur={commitRename}
                  aria-label={t('tab.rename')}
                  className="w-32 rounded-sm border border-input bg-background px-1 py-0.5 text-xs text-foreground outline-none focus:ring-2 focus:ring-ring/50"
                />
              ) : (
                <span title={tab.name}>{tab.name}</span>
              )}
              <button
                className="ml-1 rounded-sm opacity-0 transition-opacity group-hover:opacity-100 hover:text-destructive focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                onClick={(e) => {
                  e.stopPropagation()
                  closeTab(tab.id)
                }}
                aria-label={`${t('common.close')} ${tab.name}`}
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
          ))}
        </div>
      </div>

      {/* Tab content: every tab stays mounted (hidden when inactive) so switching is instant */}
      <div className="flex-1 overflow-hidden">
        {tabs.map((tab) => (
          <div
            key={tab.id}
            className={`h-full ${activeTabId === tab.id ? 'block' : 'hidden'}`}
          >
            <DynamicForm key={`${tab.id}-${reloadCount}`} tab={tab} />
          </div>
        ))}
      </div>
    </div>
  )
}
