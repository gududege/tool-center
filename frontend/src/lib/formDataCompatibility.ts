/**
 * Checks whether persisted form values still fit the plugin's current JSON Schema.
 *
 * This is intentionally narrower than full schema validation: a half-filled tab is perfectly
 * normal (the user may not have finished), so `required` is ignored. What makes saved values
 * incompatible is a *shape* change — a property the schema no longer knows about when the object
 * forbids extra properties, or a value whose JSON type no longer matches (for example a string
 * field that became an object in a plugin update).
 *
 * Used when restoring tabs (incompatible tabs are dropped) and when importing parameter JSON
 * (incompatible files are rejected without touching the form).
 */

type Schema = Record<string, any>

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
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
    case 'array':
      return Array.isArray(value)
    case 'object':
      return isPlainObject(value)
    default:
      return true
  }
}

function collectIssues(schema: Schema | undefined, value: unknown, path: string, issues: string[]): void {
  if (!schema || !isPlainObject(schema)) return
  // Combinators and indirections are left to RJSF at run time.
  if (schema.anyOf || schema.oneOf || schema.allOf || schema.$ref) return
  // An empty value is a legitimate "not filled in yet" state.
  if (value === null || value === undefined) return

  const type = schema.type
  if (typeof type === 'string' && !matchesType(type, value)) {
    issues.push(`${path || '/'}: expected ${type}`)
    return
  }
  if (Array.isArray(type) && !type.some((t: string) => matchesType(t, value))) {
    issues.push(`${path || '/'}: expected ${type.join(' or ')}`)
    return
  }

  if (Array.isArray(value)) {
    const items = schema.items
    if (isPlainObject(items)) {
      value.forEach((entry, index) => collectIssues(items, entry, `${path}/${index}`, issues))
    }
    return
  }

  if (isPlainObject(value)) {
    const properties = isPlainObject(schema.properties) ? (schema.properties as Schema) : {}
    for (const [key, entry] of Object.entries(value)) {
      const childSchema = properties[key]
      const childPath = `${path}/${key}`
      if (childSchema !== undefined) {
        collectIssues(childSchema as Schema, entry, childPath, issues)
        continue
      }
      if (schema.additionalProperties === false) {
        issues.push(`${childPath}: unknown property`)
      } else if (isPlainObject(schema.additionalProperties)) {
        collectIssues(schema.additionalProperties as Schema, entry, childPath, issues)
      }
    }
  }
}

/** Returns the incompatibilities found; an empty array means the values still fit the schema. */
export function formDataIssues(schema: Schema | undefined, data: unknown): string[] {
  if (!isPlainObject(data)) return ['/: expected object']
  const issues: string[] = []
  collectIssues(schema, data, '', issues)
  return issues
}
