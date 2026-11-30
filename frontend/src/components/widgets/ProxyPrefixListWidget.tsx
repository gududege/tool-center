import { useState } from 'react'
import type { CSSProperties } from 'react'
import { Activity, ArrowDown, ArrowUp, GripVertical, Plus, RotateCcw, X, Zap } from 'lucide-react'
import { toast } from 'sonner'
import type { FieldProps } from '@rjsf/utils'
import { useT } from '../../contexts/TranslationContext'
import { DEFAULT_GITHUB_PREFIXES } from '../../features/proxy/proxySchema'
import type { GitHubProxyProbeDto } from '../../types'

/**
 * Ordered GitHub-prefix editor used inside RJSF's Shadow DOM.
 *
 * Rows can be dragged (native HTML5 drag and drop, the same approach as the workspace tab bar) or
 * moved with the arrow buttons, edited in place, removed, and new prefixes can be appended. The
 * order is the try order used when fetching: top to bottom.
 *
 * When the parent provides `onProbe`, every row can be tested (and the whole list at once): the
 * backend requests a tiny GitHub file through each prefix in order and reports the time to first
 * byte, so slow or broken mirrors are visible before saving.
 *
 * Only inline styles are used: the main document's Tailwind classes do not cross into the shadow
 * root, and cursor/gap utilities used here are not part of the vendored RJSF stylesheet.
 */

interface ProbeOutcome {
  ok: boolean
  latencyMs: number
  error?: string
}

interface ProxyPrefixListWidgetProps {
  value?: unknown
  onChange: (value: string[]) => void
  /** Tests the given prefixes sequentially; omitted when the surface has no GitHub mode. */
  onProbe?: (prefixes: string[]) => Promise<GitHubProxyProbeDto[]>
  disabled?: boolean
  readonly?: boolean
  id?: string
  /** Custom fields bypass the RJSF label/description, so the adapter forwards them here. */
  label?: string
  description?: string
  required?: boolean
}

interface DropTarget {
  index: number
  before: boolean
}

/** Mirrors the Go normalization (trim, trailing slash) so results map back to edited rows. */
function prefixKey(prefix: string): string {
  const trimmed = String(prefix ?? '').trim()
  if (trimmed === '') return ''
  return trimmed.endsWith('/') ? trimmed : `${trimmed}/`
}

const rowStyle: CSSProperties = {
  display: 'flex',
  alignItems: 'center',
  gap: 6,
  padding: '6px 8px',
  border: '1px solid var(--border)',
  borderRadius: 8,
  background: 'var(--background)',
}

const iconButtonStyle: CSSProperties = {
  display: 'inline-flex',
  alignItems: 'center',
  justifyContent: 'center',
  padding: 3,
  border: 'none',
  borderRadius: 6,
  background: 'transparent',
  color: 'var(--muted-foreground)',
  cursor: 'pointer',
}

const inputStyle: CSSProperties = {
  flex: 1,
  minWidth: 0,
  padding: '4px 6px',
  border: 'none',
  outline: 'none',
  background: 'transparent',
  color: 'var(--foreground)',
  fontSize: 12,
}

const successColor = '#16a34a'

export function ProxyPrefixListWidget({
  value,
  onChange,
  onProbe,
  disabled,
  readonly,
  id,
  label,
  description,
  required,
}: ProxyPrefixListWidgetProps) {
  const { t } = useT()
  const items = Array.isArray(value) ? (value as string[]) : []
  const [draft, setDraft] = useState('')
  const [dragIndex, setDragIndex] = useState<number | null>(null)
  const [dropTarget, setDropTarget] = useState<DropTarget | null>(null)
  const [probes, setProbes] = useState<Record<string, ProbeOutcome>>({})
  const [testing, setTesting] = useState(false)
  const [testingKey, setTestingKey] = useState<string | null>(null)
  const locked = Boolean(disabled || readonly)

  const emit = (next: string[]) => onChange(next)

  const updateAt = (index: number, text: string) => {
    const next = items.slice()
    // A result measured for the old text no longer describes this row.
    const previousKey = prefixKey(next[index] ?? '')
    if (previousKey && prefixKey(text) !== previousKey) {
      setProbes((current) => {
        if (!(previousKey in current)) return current
        const remaining = { ...current }
        delete remaining[previousKey]
        return remaining
      })
    }
    next[index] = text
    emit(next)
  }

  const removeAt = (index: number) => {
    const next = items.slice()
    next.splice(index, 1)
    emit(next)
  }

  const moveTo = (from: number, to: number) => {
    if (from === to || from < 0 || to < 0 || from >= items.length || to >= items.length) return
    const next = items.slice()
    const [moved] = next.splice(from, 1)
    next.splice(to, 0, moved)
    emit(next)
  }

  const add = () => {
    const text = draft.trim()
    if (!text) return
    emit([...items, text.endsWith('/') ? text : `${text}/`])
    setDraft('')
  }

  const dropOn = (index: number, before: boolean) => {
    if (dragIndex === null) return
    let insertAt = before ? index : index + 1
    if (dragIndex < insertAt) insertAt -= 1
    const next = items.slice()
    const [moved] = next.splice(dragIndex, 1)
    next.splice(insertAt, 0, moved)
    emit(next)
  }

  const resetDrag = () => {
    setDragIndex(null)
    setDropTarget(null)
  }

  const runProbe = async (prefixes: string[]) => {
    if (!onProbe || testing) return
    const targets = prefixes.map((prefix) => prefix.trim()).filter((prefix) => prefix !== '')
    if (targets.length === 0) return
    setTesting(true)
    try {
      // One request per prefix, sequential: every row shows its own "testing" state and results
      // appear as they arrive instead of after the whole (possibly 30s long) chain.
      for (const target of targets) {
        setTestingKey(prefixKey(target))
        try {
          const results = await onProbe([target])
          setProbes((current) => {
            const next = { ...current }
            for (const result of results) {
              next[prefixKey(result.prefix)] = {
                ok: result.ok,
                latencyMs: result.latencyMs,
                error: result.error,
              }
            }
            return next
          })
        } catch (error) {
          toast.error(
            `${t('proxy.prefix.probe_error', 'Connectivity test failed')}: ${
              error instanceof Error ? error.message : String(error)
            }`,
          )
          break
        }
      }
    } finally {
      setTesting(false)
      setTestingKey(null)
    }
  }

  const renderProbe = (item: string) => {
    const key = prefixKey(item)
    if (testingKey !== null && testingKey === key) {
      return (
        <span style={{ fontSize: 11, color: 'var(--muted-foreground)', minWidth: 44 }}>
          {t('proxy.prefix.testing', 'Testing…')}
        </span>
      )
    }
    const probe = probes[key]
    if (!probe) {
      return <span aria-hidden style={{ minWidth: 44 }} />
    }
    return (
      <span
        title={probe.ok ? `${probe.latencyMs} ms` : probe.error}
        style={{
          fontSize: 11,
          fontWeight: 600,
          minWidth: 44,
          color: probe.ok ? successColor : 'var(--destructive)',
        }}
      >
        {probe.ok
          ? `${probe.latencyMs} ms`
          : t('proxy.prefix.failed', 'Failed')}
      </span>
    )
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }} id={id}>
      {label && (
        <div style={{ fontSize: 12, fontWeight: 500, color: 'var(--foreground)' }}>
          {label}
          {required ? ' *' : ''}
        </div>
      )}
      {description && (
        <div style={{ fontSize: 11, lineHeight: 1.4, color: 'var(--muted-foreground)' }}>
          {description}
        </div>
      )}
      {items.length === 0 && (
        <div style={{ fontSize: 12, color: 'var(--muted-foreground)', padding: '2px 0' }}>
          {t('proxy.prefix.empty', 'No prefix configured. Add at least one to use GitHub proxy mode.')}
        </div>
      )}

      {items.map((item, index) => {
        const isDropTarget = dropTarget?.index === index
        return (
          <div
            key={index}
            draggable={!locked}
            onDragStart={(event) => {
              if (locked) return
              setDragIndex(index)
              event.dataTransfer.effectAllowed = 'move'
              event.dataTransfer.setData('text/plain', String(index))
            }}
            onDragEnd={resetDrag}
            onDragOver={(event) => {
              if (locked || dragIndex === null) return
              event.preventDefault()
              event.dataTransfer.dropEffect = 'move'
              const rect = event.currentTarget.getBoundingClientRect()
              const before = event.clientY < rect.top + rect.height / 2
              // dragover fires continuously; only update when the insert position actually changes,
              // otherwise the whole form re-renders on every mouse move and the drag feels broken.
              setDropTarget((previous) =>
                previous && previous.index === index && previous.before === before
                  ? previous
                  : { index, before },
              )
            }}
            onDrop={(event) => {
              if (locked) return
              event.preventDefault()
              const rect = event.currentTarget.getBoundingClientRect()
              dropOn(index, event.clientY < rect.top + rect.height / 2)
              resetDrag()
            }}
            style={{
              ...rowStyle,
              position: 'relative',
              opacity: dragIndex === index ? 0.5 : 1,
              borderColor: isDropTarget ? 'var(--primary)' : 'var(--border)',
            }}
          >
            {isDropTarget && (
              <span
                aria-hidden
                style={{
                  position: 'absolute',
                  left: 4,
                  right: 4,
                  height: 2,
                  borderRadius: 9999,
                  background: 'var(--primary)',
                  top: dropTarget?.before ? -4 : undefined,
                  bottom: dropTarget?.before ? undefined : -4,
                }}
              />
            )}

            <span
              draggable={!locked}
              title={t('proxy.prefix.drag', 'Drag to reorder')}
              style={{
                color: 'var(--muted-foreground)',
                display: 'inline-flex',
                cursor: locked ? 'default' : 'grab',
                userSelect: 'none',
              }}
            >
              <GripVertical size={14} />
            </span>

            <input
              value={item}
              disabled={locked}
              onChange={(event) => updateAt(index, event.target.value)}
              placeholder="https://gh-proxy.example/"
              style={inputStyle}
              aria-label={t('proxy.prefix.item', 'GitHub proxy prefix')}
            />

            {onProbe && renderProbe(item)}

            {onProbe && (
              <button
                type="button"
                style={iconButtonStyle}
                disabled={locked || testing || item.trim() === ''}
                onClick={() => void runProbe([item])}
                aria-label={t('proxy.prefix.test', 'Test')}
                title={t('proxy.prefix.test', 'Test')}
              >
                <Activity size={14} />
              </button>
            )}

            <button
              type="button"
              style={iconButtonStyle}
              disabled={locked || index === 0}
              onClick={() => moveTo(index, index - 1)}
              aria-label={t('proxy.prefix.move_up', 'Move up')}
              title={t('proxy.prefix.move_up', 'Move up')}
            >
              <ArrowUp size={14} />
            </button>
            <button
              type="button"
              style={iconButtonStyle}
              disabled={locked || index === items.length - 1}
              onClick={() => moveTo(index, index + 1)}
              aria-label={t('proxy.prefix.move_down', 'Move down')}
              title={t('proxy.prefix.move_down', 'Move down')}
            >
              <ArrowDown size={14} />
            </button>
            <button
              type="button"
              style={iconButtonStyle}
              disabled={locked}
              onClick={() => removeAt(index)}
              aria-label={t('proxy.prefix.remove', 'Remove')}
              title={t('proxy.prefix.remove', 'Remove')}
            >
              <X size={14} />
            </button>
          </div>
        )
      })}

      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
        <input
          value={draft}
          disabled={locked}
          onChange={(event) => setDraft(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') {
              event.preventDefault()
              add()
            }
          }}
          placeholder={t('proxy.prefix.placeholder', 'https://mirror.example/')}
          style={{
            ...inputStyle,
            border: '1px solid var(--border)',
            borderRadius: 8,
            padding: '5px 8px',
          }}
          aria-label={t('proxy.prefix.placeholder', 'https://mirror.example/')}
        />
        <button
          type="button"
          disabled={locked || draft.trim() === ''}
          onClick={add}
          style={{
            ...iconButtonStyle,
            color: 'var(--primary)',
            opacity: draft.trim() === '' ? 0.5 : 1,
          }}
          aria-label={t('proxy.prefix.add', 'Add prefix')}
          title={t('proxy.prefix.add', 'Add prefix')}
        >
          <Plus size={16} />
        </button>
        {onProbe && (
          <button
            type="button"
            disabled={locked || testing || items.length === 0}
            onClick={() => void runProbe(items)}
            style={{
              ...iconButtonStyle,
              gap: 4,
              fontSize: 12,
              color: 'var(--primary)',
              opacity: testing || items.length === 0 ? 0.5 : 1,
            }}
            aria-label={t('proxy.prefix.test_all', 'Test all')}
            title={t('proxy.prefix.test_all', 'Test all')}
          >
            <Zap size={13} />
            {testing ? t('proxy.prefix.testing', 'Testing…') : t('proxy.prefix.test_all', 'Test all')}
          </button>
        )}
        <button
          type="button"
          disabled={locked}
          onClick={() => emit([...DEFAULT_GITHUB_PREFIXES])}
          style={{ ...iconButtonStyle, gap: 4, fontSize: 12 }}
          title={t('proxy.prefix.restore', 'Restore defaults')}
        >
          <RotateCcw size={13} />
          {t('proxy.prefix.restore', 'Restore defaults')}
        </button>
      </div>
    </div>
  )
}

/**
 * RJSF field adapter: arrays are rendered by the ArrayField, so the list is registered as a
 * `ui:field` (a custom widget would be ignored for an array schema). FieldProps use `formData`
 * instead of `value`, and the field must pass its own `fieldPathId.path` to `onChange`: the
 * built-in StringField does that for widgets, but a custom field's onChange is the raw form-level
 * handler and would otherwise replace the whole form data with the array.
 */
export function ProxyPrefixListField(
  props: Pick<
    FieldProps,
    'formData' | 'onChange' | 'disabled' | 'readonly' | 'required' | 'fieldPathId' | 'schema'
  > & { onProbe?: (prefixes: string[]) => Promise<GitHubProxyProbeDto[]> },
) {
  const path = props.fieldPathId?.path
  const id = props.fieldPathId?.$id
  return (
    <ProxyPrefixListWidget
      value={props.formData}
      onChange={(value) => props.onChange(value, path, undefined, id)}
      onProbe={props.onProbe}
      disabled={props.disabled}
      readonly={props.readonly}
      required={props.required}
      id={id}
      label={props.schema?.title}
      description={props.schema?.description}
    />
  )
}
