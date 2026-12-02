import { describe, expect, it } from 'vitest'
import {
  logFormData,
  prepareImportedFormData,
  prepareLoadedFormData,
  sanitizedFormData,
  sensitiveFieldPaths,
} from './logPayloads'

const schema = {
  type: 'object',
  properties: {
    host: { type: 'string' },
    password: { type: 'string', format: 'password' },
    token: { type: 'string' },
    file: { type: 'string', format: 'data-url' },
    payload: { type: 'string' },
  },
}

describe('logPayloads', () => {
  const form = {
    host: 'example.com',
    password: 's3cret',
    token: 'abc',
    file: 'data:application/octet-stream;base64,' + 'A'.repeat(300),
    payload: 'data:small',
  }

  it('sanitized payload keeps structure but blanks passwords and drops binary values', () => {
    const sanitized = sanitizedFormData(form, schema)
    expect(sanitized.host).toBe('example.com')
    expect(sanitized.password).toBe('')
    expect(sanitized.token).toBe('')
    expect(sanitized).not.toHaveProperty('file')
    // A short data: string that is not recognised as binary stays as-is.
    expect(sanitized.payload).toBe('data:small')
  })

  it('sensitiveFieldPaths lists the password and binary fields that need re-entering', () => {
    expect(sensitiveFieldPaths(form, schema)).toEqual(['password', 'token', 'file'])
  })

  it('command preview masks passwords and binary values without dropping keys', () => {
    const view = logFormData(form, schema)
    expect(view.host).toBe('example.com')
    expect(view.password).toBe('***')
    expect(view.token).toBe('***')
    expect(view.file).toBe('<binary:omitted>')
    expect(view.payload).toBe('data:small')
  })

  it('import drops binary fields and keeps the current password when the imported one is blank', () => {
    const current = { host: 'old', password: 'current-secret' }
    const imported = { host: 'new', password: '', file: '[binary omitted]' }
    const prepared = prepareImportedFormData(imported, schema, current)
    expect(prepared.host).toBe('new')
    expect(prepared.password).toBe('current-secret')
    expect(prepared).not.toHaveProperty('file')
  })

  it('loading a preset replaces the form but keeps the current blank-password values', () => {
    const current = { host: 'current', password: 'current-secret', token: 'kept', extra: 'x' }
    const stored = { host: 'stored', password: '', token: '' }
    const prepared = prepareLoadedFormData(stored, schema, current)
    expect(prepared.host).toBe('stored')
    expect(prepared.password).toBe('current-secret')
    expect(prepared.token).toBe('kept')
    // Fields the preset does not contain fall back to the schema defaults, not the old values.
    expect(prepared).not.toHaveProperty('extra')
  })
})
