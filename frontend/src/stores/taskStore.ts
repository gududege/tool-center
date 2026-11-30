import { create } from 'zustand'
import type { TaskDto, TaskStatus } from '../types'
import { taskApi } from '../services/taskApi'

/** Task statuses that still occupy a running process (or are about to). */
const ACTIVE_TASK_STATUSES: TaskStatus[] = [
  'created',
  'queued',
  'running',
  'cancelling',
  'stopping',
]

/** How many tasks have not reached a terminal state; directory settings are locked while > 0. */
export function countActiveTasks(tasks: TaskDto[]): number {
  return tasks.filter((task) => ACTIVE_TASK_STATUSES.includes(task.status)).length
}

/** Active tasks of one plugin; installing, updating or removing it is refused while > 0. */
export function countActiveTasksForPlugin(tasks: TaskDto[], pluginId: string): number {
  return tasks.filter(
    (task) => task.pluginId === pluginId && ACTIVE_TASK_STATUSES.includes(task.status),
  ).length
}

interface TaskState {
  tasks: TaskDto[]
  loading: boolean

  fetchTasks: () => Promise<void>
  addTask: (task: TaskDto) => void
  updateTask: (taskId: string, updates: Partial<TaskDto>) => void
  removeTask: (taskId: string) => void
  refreshTask: (taskId: string) => Promise<void>
}

export const useTaskStore = create<TaskState>((set, get) => ({
  tasks: [],
  loading: false,

  fetchTasks: async () => {
    set({ loading: true })
    try {
      const tasks = await taskApi.getTasks()
      set({ tasks, loading: false })
    } catch {
      set({ loading: false })
    }
  },

  addTask: (task: TaskDto) => {
    set((state) => ({
      tasks: [task, ...state.tasks],
    }))
  },

  updateTask: (taskId: string, updates: Partial<TaskDto>) => {
    set((state) => ({
      tasks: state.tasks.map((t) =>
        t.id === taskId ? { ...t, ...updates } : t,
      ),
    }))
  },

  removeTask: (taskId: string) => {
    set((state) => ({
      tasks: state.tasks.filter((t) => t.id !== taskId),
    }))
  },

  refreshTask: async (taskId: string) => {
    try {
      const task = await taskApi.getTask(taskId)
      if (!task) {
        get().removeTask(taskId)
        return
      }
      get().updateTask(taskId, task)
    } catch (err: any) {
      // only remove on 404; transient errors keep the task
      if (err?.message?.includes('not found')) {
        get().removeTask(taskId)
      }
    }
  },
}))
