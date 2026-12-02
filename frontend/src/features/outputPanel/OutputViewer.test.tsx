import { describe, it, expect, vi, beforeEach } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { OutputViewer } from './OutputViewer'
import { taskApi } from '../../services/taskApi'
import type { TaskOutputDetailDto } from '../../types'

vi.mock('../../services/taskApi', () => ({
  taskApi: { getTaskOutputDetail: vi.fn() },
}))

vi.mock('../../hooks/useWailsEvent', () => ({
  useWailsEvent: vi.fn(),
}))

vi.mock('../../stores/settingsStore', () => ({
  useSettingsStore: (selector: any) => selector({ settings: { maxOutputLines: 10000 } }),
}))

vi.mock('../../contexts/TranslationContext', () => ({
  useT: () => ({ t: (key: string, fallback?: string) => fallback ?? key, lang: 'en', setLanguage: vi.fn() }),
}))

// jsdom does not perform layout; the viewer renders every line in normal flow, so rows are present
// without extra setup.

const RUNNING_ID = 'task-20260101-120000000-001'

function detail(overrides: Partial<TaskOutputDetailDto> = {}): TaskOutputDetailDto {
  return {
    runningId: RUNNING_ID,
    pluginId: 'demo',
    status: 'completed',
    startedAt: '2026-01-01T12:00:00Z',
    stdout: 'hello from stdout',
    stderr: 'hello from stderr',
    stdoutTruncated: false,
    stderrTruncated: false,
    hasOutput: true,
    ...overrides,
  }
}

describe('OutputViewer', () => {
  beforeEach(() => {
    vi.mocked(taskApi.getTaskOutputDetail).mockReset()
  })

  // Regression: after a restart the live output store has no entry for the task. The store
  // selector must return a stable reference for that case, otherwise React re-renders forever
  // and the whole UI goes blank when the output tab opens.
  it('renders persisted output in the stdout/stderr tabs without an entry in the live store', async () => {
    vi.mocked(taskApi.getTaskOutputDetail).mockResolvedValue(detail())

    render(<OutputViewer taskId={RUNNING_ID} />)

    await waitFor(() => {
      expect(screen.getByText('hello from stdout')).toBeInTheDocument()
    })
    const stdoutTab = screen.getByRole('tab', { name: /STDOUT/ })
    const stderrTab = screen.getByRole('tab', { name: /STDERR/ })
    expect(stdoutTab).toHaveTextContent('1')
    // Only the active stream page is rendered.
    expect(screen.queryByText('hello from stderr')).not.toBeInTheDocument()

    fireEvent.mouseDown(stderrTab)

    await waitFor(() => {
      expect(screen.getByText('hello from stderr')).toBeInTheDocument()
    })
    expect(screen.queryByText('hello from stdout')).not.toBeInTheDocument()
  })

  it('falls back to live lines when no persisted output exists yet', async () => {
    vi.mocked(taskApi.getTaskOutputDetail).mockRejectedValue(new Error('not found'))

    render(<OutputViewer taskId="task-live-only" />)

    await waitFor(() => {
      expect(screen.getByText('STDOUT')).toBeInTheDocument()
    })
  })
})
