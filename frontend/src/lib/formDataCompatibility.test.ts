import { describe, expect, it } from 'vitest'
import { formDataIssues } from './formDataCompatibility'

const schema = {
  type: 'object',
  additionalProperties: false,
  properties: {
    host: { type: 'string' },
    port: { type: 'integer' },
    verbose: { type: 'boolean' },
    tags: { type: 'array', items: { type: 'string' } },
    nested: {
      type: 'object',
      additionalProperties: false,
      properties: { retries: { type: 'number' } },
    },
  },
}

describe('formDataIssues', () => {
  it('accepts matching values', () => {
    expect(
      formDataIssues(schema, { host: 'example.com', port: 80, tags: ['a'], nested: { retries: 2 } }),
    ).toEqual([])
  })

  it('accepts partially filled values (required is not enforced here)', () => {
    expect(formDataIssues(schema, {})).toEqual([])
    expect(formDataIssues(schema, { host: 'only-host' })).toEqual([])
  })

  it('rejects properties the schema no longer knows about', () => {
    expect(formDataIssues(schema, { host: 'x', removedField: 1 })).toContain(
      '/removedField: unknown property',
    )
  })

  it('rejects values whose type changed', () => {
    expect(formDataIssues(schema, { host: 123 })).toContain('/host: expected string')
    expect(formDataIssues(schema, { port: 1.5 })).toContain('/port: expected integer')
    expect(formDataIssues(schema, { nested: { retries: 'many' } })).toContain(
      '/nested/retries: expected number',
    )
    expect(formDataIssues(schema, { tags: 'not-an-array' })).toContain('/tags: expected array')
  })

  it('treats null/undefined values as not filled in', () => {
    expect(formDataIssues(schema, { host: null })).toEqual([])
  })

  it('allows unknown properties when the schema does not forbid them', () => {
    expect(formDataIssues({ type: 'object', properties: {} }, { extra: 1 })).toEqual([])
  })

  it('rejects non-object data', () => {
    expect(formDataIssues(schema, [])).toEqual(['/: expected object'])
    expect(formDataIssues(schema, 'text')).toEqual(['/: expected object'])
  })
})
