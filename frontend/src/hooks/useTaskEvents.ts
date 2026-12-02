import { useEffect } from 'react'
import { useWailsEvent } from './useWailsEvent'
import { useTaskStore } from '../stores/taskStore'
import { useOutputStore } from '../stores/outputStore'
import { useTabStore } from '../stores/tabStore'
import { usePluginStore } from '../stores/pluginStore'
import type {
  TaskCreatedEvent,
  TaskStartedEvent,
  TaskCompletedEvent,
  TaskFailedEvent,
  TaskCancelledEvent,
  TaskStoppedEvent,
  TaskStatusChangedEvent,
  OutputEventDto,
  PluginsReloadedEvent,
} from '../types'

/**
 * Global Wails event listener
 *
 * Mounted in the App root component; listens to all backend events and dispatches them to the corresponding stores.
 */
export function useTaskEvents() {
  const { addTask, updateTask, removeTask } = useTaskStore()
  const { appendOutput } = useOutputStore()
  const { fetchPlugins } = usePluginStore()

  // task:created
  useWailsEvent('task:created', (event: TaskCreatedEvent) => {
    addTask({
      id: event.taskId,
      pluginId: event.pluginId,
      status: 'created',
      taskType: event.taskType,
      createdAt: new Date().toISOString(),
    })
  })

  // task:started
  useWailsEvent('task:started', (event: TaskStartedEvent) => {
    updateTask(event.taskId, {
      status: 'running',
      startedAt: new Date().toISOString(),
    })
  })

  // task:completed
  useWailsEvent('task:completed', (event: TaskCompletedEvent) => {
    updateTask(event.taskId, {
      status: 'completed',
      endedAt: new Date().toISOString(),
    })
  })

  // task:failed
  useWailsEvent('task:failed', (event: TaskFailedEvent) => {
    updateTask(event.taskId, {
      status: 'failed',
      endedAt: new Date().toISOString(),
    })
  })

  // task:cancelled
  useWailsEvent('task:cancelled', (event: TaskCancelledEvent) => {
    updateTask(event.taskId, {
      status: 'cancelled',
      endedAt: new Date().toISOString(),
    })
  })

  // task:stopped
  useWailsEvent('task:stopped', (event: TaskStoppedEvent) => {
    updateTask(event.taskId, {
      status: 'stopped',
      endedAt: new Date().toISOString(),
    })
  })

  // task:status-changed
  useWailsEvent('task:status-changed', (event: TaskStatusChangedEvent) => {
    updateTask(event.taskId, {
      status: event.newStatus as any,
    })
  })

  // output:append
  useWailsEvent('output:append', (event: OutputEventDto) => {
    appendOutput(event.taskId, event)
  })

  // plugin:reloaded
  useWailsEvent('plugin:reloaded', (_event: PluginsReloadedEvent) => {
    fetchPlugins()
  })
}
