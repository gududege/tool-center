/**
 * Rerun compatibility filter.
 *
 * A task stores a sanitized parameter snapshot. Between the run and the rerun the plugin may have
 * been updated, so the snapshot is matched against the current schema: a value is only restored
 * when its path still exists and its type (and enum membership) still fits. Everything else is
 * dropped and counted, so the UI can tell the user that some fields could not be filled.
 */

type SchemaNode = any

export interface RerunFillResult {
  formData: Record<string, unknown>
  /** Leaf values that the current schema no longer accepts. */
  droppedFields: number
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function deepEqual(a: unknown, b: unknown): boolean {
  if (a === b) return true
  try {
    return JSON.stringify(a) === JSON.stringify(b)
  } catch {
    return false
  }
}

function matchesType(type: string, value: unknown): boolean {
  switch (type) {
    case 'string':
      return typeof value === 'string'
    case 'number':
      return typeof value === 'number' && Number.isFinite(value)
    case 'integer':
      return typeof value === 'number' && Number.isInteger(value)
    case 'boolean':
      return typeof value === 'boolean'
    case 'object':
      return isPlainObject(value)
    case 'array':
      return Array.isArray(value)
    case 'null':
      return value === null
    default:
      return true
  }
}

interface PickResult {
  ok: boolean
  value?: unknown
  dropped: number
}

function pickValue(property: SchemaNode, value: unknown): PickResult {
  if (!property || typeof property !== 'object') return { ok: true, value, dropped: 0 }

  // A union accepts the value when any branch accepts it; prefer the branch that drops the least.
  const union = Array.isArray(property.anyOf)
    ? property.anyOf
    : Array.isArray(property.oneOf)
      ? property.oneOf
      : null
  if (union) {
    let best: PickResult | null = null
    for (const branch of union) {
      const result = pickValue(branch, value)
      if (!result.ok) continue
      if (!best || result.dropped < best.dropped) best = result
    }
    return best ?? { ok: false, dropped: 1 }
  }

  if (Array.isArray(property.enum) && !property.enum.some((item: unknown) => deepEqual(item, value))) {
    return { ok: false, dropped: 1 }
  }
  if ('const' in property && !deepEqual(property.const, value)) {
    return { ok: false, dropped: 1 }
  }

  const declaredTypes: string[] = Array.isArray(property.type)
    ? property.type
    : typeof property.type === 'string'
      ? [property.type]
      : []
  if (declaredTypes.length > 0 && !declaredTypes.some((type) => matchesType(type, value))) {
    return { ok: false, dropped: 1 }
  }

  if (isPlainObject(value)) {
    const properties: Record<string, SchemaNode> = isPlainObject(property.properties)
      ? property.properties
      : {}
    const result: Record<string, unknown> = {}
    let dropped = 0
    let kept = 0
    for (const [key, child] of Object.entries(value)) {
      const childSchema = properties[key]
      if (!childSchema) {
        dropped += 1
        continue
      }
      const picked = pickValue(childSchema, child)
      if (!picked.ok) {
        dropped += 1
        continue
      }
      result[key] = picked.value
      kept += 1
      dropped += picked.dropped
    }
    // An object with no restorable key is "a field that could not be filled", not an empty value.
    if (kept === 0 && Object.keys(value).length > 0) {
      return { ok: false, dropped: Object.keys(value).length }
    }
    return { ok: true, value: result, dropped }
  }

  if (Array.isArray(value)) {
    const itemSchema = property.items
    if (!itemSchema) return { ok: true, value, dropped: 0 }
    const result: unknown[] = []
    for (const item of value) {
      const picked = pickValue(itemSchema, item)
      if (!picked.ok) {
        // Arrays are restored as one field: a single incompatible item drops the whole array.
        return { ok: false, dropped: 1 }
      }
      result.push(picked.value)
    }
    return { ok: true, value: result, dropped: 0 }
  }

  return { ok: true, value, dropped: 0 }
}

/**
 * Filters a stored snapshot down to the values the current schema still accepts. Unknown top-level
 * keys are counted as dropped: the current form has no place to put them.
 */
export function pickRerunFormData(
  schema: SchemaNode,
  stored: Record<string, unknown>,
): RerunFillResult {
  const properties: Record<string, SchemaNode> = isPlainObject(schema?.properties)
    ? schema.properties
    : {}
  const formData: Record<string, unknown> = {}
  let droppedFields = 0

  for (const [key, value] of Object.entries(stored)) {
    const property = properties[key]
    if (!property) {
      droppedFields += 1
      continue
    }
    const picked = pickValue(property, value)
    if (!picked.ok) {
      droppedFields += 1
      continue
    }
    formData[key] = picked.value
    droppedFields += picked.dropped
  }

  return { formData, droppedFields }
}
