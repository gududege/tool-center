import { describe, expect, it } from 'vitest'
import { countActiveTasks } from './taskStore'
import type { TaskDto, TaskStatus } from '../types'

function task(status: TaskStatus): TaskDto {
  return { id: `t-${status}`, pluginId: 'p', status, createdAt: '2026-01-01T00:00:00Z' }
}

describe('countActiveTasks', () => {
  it('counts every non-terminal status', () => {
    const tasks = [
      task('created'),
      task('queued'),
      task('running'),
      task('cancelling'),
      task('stopping'),
    ]
    expect(countActiveTasks(tasks)).toBe(5)
  })

  it('ignores finished tasks', () => {
    const tasks = [
      task('completed'),
      task('failed'),
      task('cancelled'),
      task('stopped'),
      task('running'),
    ]
    expect(countActiveTasks(tasks)).toBe(1)
  })

  it('is zero for an empty list', () => {
    expect(countActiveTasks([])).toBe(0)
  })
})
