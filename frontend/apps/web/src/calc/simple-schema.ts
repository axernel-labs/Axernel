import { parseJsonText } from './json-tokens'

export type SimpleType = 'string' | 'number' | 'boolean' | 'list'

export const SIMPLE_TYPE_LABEL: Record<SimpleType, string> = {
  string: 'Text',
  number: 'Number',
  boolean: 'Yes / no',
  list: 'List of text',
}

/** One property of a flat schema, as a row anyone can fill in. */
export type SimpleField = { name: string; type: SimpleType; required: boolean; description: string }

export const NEW_SIMPLE_FIELD: SimpleField = { name: '', type: 'string', required: true, description: '' }

const SCHEMA_KEYS = ['type', 'properties', 'required', 'additionalProperties']
const PROPERTY_KEYS = ['type', 'description', 'items']

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

const onlyHas = (value: object, keys: string[]) => Object.keys(value).every((key) => keys.includes(key))

function simpleType({ type, items }: Record<string, unknown>): SimpleType | null {
  if (type === 'array') return isObject(items) && items.type === 'string' && onlyHas(items, ['type']) ? 'list' : null
  return items === undefined && (type === 'string' || type === 'number' || type === 'boolean') ? type : null
}

/** The schema as rows, or null when it says something rows cannot: nested
 *  objects, limits, choices. Blank text is a schema with no rows. */
export function simpleFields(text: string): SimpleField[] | null {
  if (text.trim() === '') return []
  const parsed = parseJsonText(text)
  if (!parsed.ok || !isObject(parsed.value)) return null
  const { type, properties = {}, required = [], additionalProperties } = parsed.value
  if (type !== 'object' || !onlyHas(parsed.value, SCHEMA_KEYS) || !isObject(properties) || !Array.isArray(required) || isObject(additionalProperties)) return null
  const fields = Object.entries(properties).map(([name, property]): SimpleField | null => {
    if (!isObject(property) || !onlyHas(property, PROPERTY_KEYS)) return null
    const kind = simpleType(property)
    return kind && { name, type: kind, required: required.includes(name), description: String(property.description ?? '') }
  })
  return fields.every((field) => field !== null) ? (fields as SimpleField[]) : null
}

/** The rows as a schema object. A row with no name yet is left out. */
export function simpleSchema(fields: SimpleField[], additionalProperties?: unknown): Record<string, unknown> {
  const named = fields.flatMap((field) => (field.name.trim() ? [{ ...field, name: field.name.trim() }] : []))
  const required = named.filter((field) => field.required).map(({ name }) => name)
  return {
    type: 'object',
    ...(required.length > 0 ? { required } : {}),
    properties: Object.fromEntries(
      named.map(({ name, type, description }) => [
        name,
        { ...(type === 'list' ? { type: 'array', items: { type: 'string' } } : { type }), ...(description.trim() ? { description: description.trim() } : {}) },
      ]),
    ),
    ...(additionalProperties === undefined ? {} : { additionalProperties }),
  }
}

/** `text` with its rows replaced, keeping whether it allows other properties. */
export function withSimpleFields(text: string, fields: SimpleField[]): string {
  const parsed = parseJsonText(text)
  const rest = parsed.ok && isObject(parsed.value) ? parsed.value.additionalProperties : undefined
  return JSON.stringify(simpleSchema(fields, rest), null, 2)
}
