import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { TaskPanel } from './TaskPanel'
import { useTaskStore } from '../../stores/taskStore'
import { taskApi } from '../../services/taskApi'
import type { TaskDto, TaskPageDto } from '../../types'

vi.mock('../../services/taskApi', () => ({
  taskApi: {
    getTaskPage: vi.fn(),
    cancelTask: vi.fn(),
    stopTask: vi.fn(),
    deleteTask: vi.fn(),
    deleteAllTasks: vi.fn(),
    getTaskParams: vi.fn(),
  },
}))

vi.mock('../../hooks/useWailsEvent', () => ({
  useWailsEvent: vi.fn(),
}))

vi.mock('../../contexts/TranslationContext', () => ({
  useT: () => ({ t: (key: string, fallback?: string) => fallback ?? key, lang: 'en', setLanguage: vi.fn() }),
}))

vi.mock('@/components/ui/alert-dialog', () => ({
  AlertDialog: ({ children }: any) => <div>{children}</div>,
  AlertDialogTrigger: ({ children }: any) => <div>{children}</div>,
  AlertDialogContent: ({ children }: any) => <div>{children}</div>,
  AlertDialogHeader: ({ children }: any) => <div>{children}</div>,
  AlertDialogTitle: ({ children }: any) => <div>{children}</div>,
  AlertDialogDescription: ({ children }: any) => <div>{children}</div>,
  AlertDialogFooter: ({ children }: any) => <div>{children}</div>,
  AlertDialogCancel: ({ children }: any) => <div>{children}</div>,
  AlertDialogAction: ({ children }: any) => <div>{children}</div>,
}))

function task(overrides: Partial<TaskDto>): TaskDto {
  return {
    id: 'task-20260101-120000000-001',
    pluginId: 'demo',
    status: 'running',
    createdAt: '2026-01-01T12:00:00Z',
    startedAt: '2026-01-01T12:00:00Z',
    ...overrides,
  }
}

function mockPage(tasks: TaskDto[]) {
  vi.mocked(taskApi.getTaskPage).mockResolvedValue({
    tasks,
    total: tasks.length,
    page: 1,
    pageSize: 200,
  } satisfies TaskPageDto)
}

describe('TaskPanel run modes', () => {
  beforeEach(() => {
    vi.mocked(taskApi.getTaskPage).mockReset()
    useTaskStore.setState({ tasks: [] })
  })

  it('offers live output and cancel/stop for a running silent task', async () => {
    const running = task({ id: 'task-silent', taskType: 'silent', hasOutput: false })
    useTaskStore.setState({ tasks: [running] })
    mockPage([running])

    render(<TaskPanel />)

    await waitFor(() => expect(screen.getByText('task-silent')).toBeInTheDocument())
    expect(screen.getAllByText('task.cancel')).toHaveLength(1)
    // Stop is a trigger plus the dialog's confirm action, and the AlertDialog mock renders both.
    expect(screen.getAllByText('task.stop').length).toBeGreaterThan(0)
    expect(screen.getAllByText('panel.output')).toHaveLength(1)
  })

  it('hides cancel/stop and live output for a running interactive task', async () => {
    const running = task({ id: 'task-interactive', taskType: 'interactive', hasOutput: false })
    useTaskStore.setState({ tasks: [running] })
    mockPage([running])

    render(<TaskPanel />)

    await waitFor(() => expect(screen.getByText('task-interactive')).toBeInTheDocument())
    expect(screen.queryByText('task.cancel')).not.toBeInTheDocument()
    expect(screen.queryByText('task.stop')).not.toBeInTheDocument()
    expect(screen.queryByText('panel.output')).not.toBeInTheDocument()
  })

  it('shows the output button for a finished interactive task', async () => {
    const finished = task({ id: 'task-done', taskType: 'interactive', status: 'completed', hasOutput: true })
    useTaskStore.setState({ tasks: [] })
    mockPage([finished])

    render(<TaskPanel />)

    await waitFor(() => expect(screen.getByText('task-done')).toBeInTheDocument())
    expect(screen.getAllByText('panel.output')).toHaveLength(1)
    expect(screen.queryByText('task.cancel')).not.toBeInTheDocument()
  })
})
