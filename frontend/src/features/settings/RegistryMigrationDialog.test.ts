import { describe, expect, it } from 'vitest'
import { migrationOptions } from './RegistryMigrationDialog'

describe('migrationOptions', () => {
  it('offers plain migration when the target directory is empty', () => {
    expect(migrationOptions(false).map((option) => option.mode)).toEqual([
      'copy',
      'copy-delete',
      'delete',
    ])
  })

  it('offers overwrite choices when the target directory already holds data', () => {
    expect(migrationOptions(true).map((option) => option.mode)).toEqual([
      'copy-skip',
      'copy-overwrite',
      'copy-overwrite-delete',
      'delete',
    ])
  })

  it('keeps delete-only as the last, destructive choice', () => {
    for (const newHasData of [false, true]) {
      const options = migrationOptions(newHasData)
      const last = options[options.length - 1]
      expect(last.mode).toBe('delete')
      expect(last.destructive).toBe(true)
    }
  })
})
