import { describe, expect, it } from 'vitest'
import { pickRerunFormData } from './rerunParams'

const schema = {
  type: 'object',
  properties: {
    host: { type: 'string' },
    port: { type: 'integer' },
    mode: { type: 'string', enum: ['fast', 'safe'] },
    nested: {
      type: 'object',
      properties: {
        keep: { type: 'string' },
        changed: { type: 'boolean' },
      },
    },
    tags: { type: 'array', items: { type: 'string' } },
  },
}

describe('pickRerunFormData', () => {
  it('keeps compatible values and drops fields the current schema no longer accepts', () => {
    const result = pickRerunFormData(schema, {
      host: 'example.com',
      port: '8080',
      mode: 'legacy',
      removed: 'gone',
      tags: ['a', 'b'],
    })

    expect(result.formData).toEqual({ host: 'example.com', tags: ['a', 'b'] })
    expect(result.droppedFields).toBe(3)
  })

  it('recurses into objects and counts only incompatible leaves', () => {
    const result = pickRerunFormData(schema, {
      nested: { keep: 'yes', changed: 'not-a-boolean', unknown: 1 },
    })

    expect(result.formData).toEqual({ nested: { keep: 'yes' } })
    expect(result.droppedFields).toBe(2)
  })

  it('drops an array when any item no longer fits the item schema', () => {
    const result = pickRerunFormData(schema, { tags: ['a', 2] })
    expect(result.formData).toEqual({})
    expect(result.droppedFields).toBe(1)
  })
})
