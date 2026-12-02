/**
 * Payload helpers for plugin forms.
 *
 * Exported JSON, presets and the parameter snapshot stored for rerun must never contain binary
 * values (base64/data URLs) and must not store password values in plain text. The command preview
 * sent to application.log/task.log keeps the field structure but replaces passwords with `***` and
 * binary values with `<binary:omitted>`.
 */

type SchemaNode = any

const PASSWORD_NAME = /password|secret|token/i
const BINARY_PREFIX = 'data:'
const BINARY_MIN_LENGTH = 256

export function isPasswordField(name: string, property: SchemaNode): boolean {
  if (property && typeof property === 'object') {
    if (property.format === 'password') return true
    if (property['x-password'] === true) return true
  }
  return PASSWORD_NAME.test(name)
}

export function isBinaryProperty(property: SchemaNode, value: unknown): boolean {
  if (property && typeof property === 'object') {
    if (property.format === 'data-url') return true
    if (property.contentEncoding === 'base64') return true
    if (property.contentMediaType) return true
  }
  return typeof value === 'string' && value.startsWith(BINARY_PREFIX) && value.length > BINARY_MIN_LENGTH
}

function propertiesOf(schema: SchemaNode): Record<string, SchemaNode> {
  if (schema && typeof schema === 'object' && schema.properties && typeof schema.properties === 'object') {
    return schema.properties as Record<string, SchemaNode>
  }
  return {}
}

function logValue(value: unknown, property: SchemaNode, name: string): unknown {
  if (isBinaryProperty(property, value)) return '<binary:omitted>'
  if (isPasswordField(name, property)) return '***'
  if (Array.isArray(value)) {
    const itemSchema = property && typeof property === 'object' ? property.items : undefined
    return value.map((item, index) => logValue(item, itemSchema, `${name}[${index}]`))
  }
  if (value && typeof value === 'object') {
    const result: Record<string, unknown> = {}
    for (const [key, child] of Object.entries(value as Record<string, unknown>)) {
      result[key] = logValue(child, propertiesOf(property)[key], key)
    }
    return result
  }
  return value
}

function sanitizedValue(
  value: unknown,
  property: SchemaNode,
  name: string,
): { keep: boolean; value?: unknown } {
  if (isBinaryProperty(property, value)) return { keep: false }
  if (isPasswordField(name, property)) return { keep: true, value: '' }
  if (Array.isArray(value)) {
    const itemSchema = property && typeof property === 'object' ? property.items : undefined
    return {
      keep: true,
      value: value.map((item, index) => {
        const converted = sanitizedValue(item, itemSchema, `${name}[${index}]`)
        return converted.keep ? converted.value : '<binary:omitted>'
      }),
    }
  }
  if (value && typeof value === 'object') {
    const result: Record<string, unknown> = {}
    for (const [key, child] of Object.entries(value as Record<string, unknown>)) {
      const converted = sanitizedValue(child, propertiesOf(property)[key], key)
      if (converted.keep) result[key] = converted.value
    }
    return { keep: true, value: result }
  }
  return { keep: true, value }
}

/** Export/preset/rerun payload: binary fields removed, password fields blank. */
export function sanitizedFormData(
  formData: Record<string, unknown>,
  schema: SchemaNode,
): Record<string, unknown> {
  const props = propertiesOf(schema)
  const result: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(formData)) {
    const converted = sanitizedValue(value, props[key], key)
    if (converted.keep) result[key] = converted.value
  }
  return result
}

/** Form data for the command preview log: passwords masked, binary values omitted. */
export function logFormData(
  formData: Record<string, unknown>,
  schema: SchemaNode,
): Record<string, unknown> {
  const props = propertiesOf(schema)
  const result: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(formData)) {
    result[key] = logValue(value, props[key], key)
  }
  return result
}

function passwordFields(schema: SchemaNode): string[] {
  return Object.entries(propertiesOf(schema))
    .filter(([name, property]) => isPasswordField(name, property))
    .map(([name]) => name)
}

function binaryFields(schema: SchemaNode): string[] {
  return Object.entries(propertiesOf(schema))
    .filter(([name, property]) => isBinaryProperty(property, undefined))
    .map(([name]) => name)
}

/**
 * Import replaces the parameter set, except that binary fields are dropped and an empty password
 * in the imported file keeps the value already in the form.
 */
export function prepareImportedFormData(
  imported: Record<string, unknown>,
  schema: SchemaNode,
  current: Record<string, unknown>,
): Record<string, unknown> {
  const result: Record<string, unknown> = { ...imported }
  for (const field of binaryFields(schema)) {
    delete result[field]
  }
  for (const field of passwordFields(schema)) {
    const incoming = result[field]
    if (incoming === undefined || incoming === null || incoming === '') {
      if (current[field] !== undefined) {
        result[field] = current[field]
      } else {
        delete result[field]
      }
    }
  }
  return result
}

/**
 * Loading a preset replaces the form with the stored snapshot (fields the preset does not contain
 * fall back to the form defaults), except that a blank stored password keeps the current value.
 */
export function prepareLoadedFormData(
  stored: Record<string, unknown>,
  schema: SchemaNode,
  current: Record<string, unknown>,
): Record<string, unknown> {
  const result: Record<string, unknown> = { ...stored }
  for (const field of passwordFields(schema)) {
    const incoming = stored[field]
    if (incoming === undefined || incoming === '' || incoming === null) {
      if (current[field] !== undefined) {
        result[field] = current[field]
      } else {
        delete result[field]
      }
    }
  }
  return result
}

/**
 * Paths of password/binary fields that carry a value in this form and therefore cannot be stored
 * in the rerun snapshot. The task row shows them so the user knows what to re-enter.
 */
export function sensitiveFieldPaths(
  formData: Record<string, unknown>,
  schema: SchemaNode,
): string[] {
  const out: string[] = []
  const walk = (value: unknown, property: SchemaNode, name: string, path: string) => {
    if (value === undefined) return
    if (isPasswordField(name, property)) {
      if (value !== '' && value !== null) out.push(path)
      return
    }
    if (isBinaryProperty(property, value)) {
      out.push(path)
      return
    }
    if (Array.isArray(value)) {
      const itemSchema = property && typeof property === 'object' ? property.items : undefined
      value.forEach((item, index) =>
        walk(item, itemSchema, `${name}[${index}]`, `${path}[${index}]`),
      )
      return
    }
    if (value && typeof value === 'object') {
      for (const [key, child] of Object.entries(value as Record<string, unknown>)) {
        walk(child, propertiesOf(property)[key], key, path ? `${path}.${key}` : key)
      }
    }
  }
  for (const [key, value] of Object.entries(formData)) {
    walk(value, propertiesOf(schema)[key], key, key)
  }
  return out
}
