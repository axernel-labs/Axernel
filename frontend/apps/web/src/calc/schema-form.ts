import { checkValue } from './contract-schema'

type Primitive = string | number | boolean | null

type Schema = {
  type?: string
  properties?: Record<string, Schema>
  required?: string[]
  enum?: Primitive[]
  const?: Primitive
  maxLength?: number
  description?: string
  title?: string
}

type FieldBase = { name: string; label: string; required: boolean; description?: string }

export type FormField =
  | (FieldBase & { kind: 'text'; multiline: boolean })
  | (FieldBase & { kind: 'number'; integer: boolean })
  | (FieldBase & { kind: 'boolean' })
  | (FieldBase & { kind: 'choice'; options: Primitive[] })

/** Text, a number typed as text, or a checkbox. A choice is held by the
 *  index of its option, so `1` and `"1"` stay two options. */
export type FormValues = Record<string, string | boolean>

/** A single-line input is enough for a string capped this short. */
const SINGLE_LINE_MAX = 200

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** "writeNotes" reads "Write notes"; a schema's own title wins. */
function labelFor(name: string, schema: Schema): string {
  if (schema.title) return schema.title
  const words = name.replace(/[_-]+/g, ' ').replace(/([a-z0-9])([A-Z])/g, '$1 $2').toLowerCase().trim()
  return words.charAt(0).toUpperCase() + words.slice(1)
}

function fieldFor(name: string, schema: Schema, required: boolean): FormField | null {
  const base = { name, label: labelFor(name, schema), required, description: schema.description }
  if ('const' in schema) return { ...base, kind: 'choice', options: [schema.const ?? null] }
  if (schema.enum) return { ...base, kind: 'choice', options: schema.enum }
  switch (schema.type) {
    case 'string':
      return { ...base, kind: 'text', multiline: schema.maxLength === undefined || schema.maxLength > SINGLE_LINE_MAX }
    case 'number':
    case 'integer':
      return { ...base, kind: 'number', integer: schema.type === 'integer' }
    case 'boolean':
      return { ...base, kind: 'boolean' }
    default:
      return null
  }
}

/**
 * The input schema as a form: one field per property of a flat object, in the
 * schema's order with the required ones first. A schema a form cannot say
 * (no schema, nested objects, arrays, untyped properties) has no form, and
 * the input is written as JSON instead.
 */
export function formFields(schema: unknown): FormField[] | null {
  if (!isObject(schema)) return null
  const { type, properties, required = [] } = schema as Schema
  if (type !== 'object' || !properties || Object.keys(properties).length === 0) return null
  const names = Object.keys(properties)
  const ordered = [...names.filter((name) => required.includes(name)), ...names.filter((name) => !required.includes(name))]
  const fields = ordered.map((name) => fieldFor(name, properties[name], required.includes(name)))
  return fields.every((field) => field !== null) ? (fields as FormField[]) : null
}

/** What the form opens with: blank, or `carried` (an earlier run's data) where
 *  it has a value that fits the field. */
export function initialValues(fields: FormField[], carried?: unknown): FormValues {
  const from = isObject(carried) ? carried : {}
  return Object.fromEntries(
    fields.map((field) => {
      const value = from[field.name]
      switch (field.kind) {
        case 'boolean':
          return [field.name, value === true]
        case 'choice': {
          const index = field.options.findIndex((option) => option === value)
          return [field.name, index === -1 ? (field.required && field.options.length === 1 ? '0' : '') : String(index)]
        }
        default:
          return [field.name, value === undefined || value === null ? '' : String(value)]
      }
    }),
  )
}

export type FormCheck = { ok: true; value: Record<string, unknown> } | { ok: false; errors: Record<string, string> }

function fieldValue(field: FormField, raw: string | boolean): { value?: unknown; error?: string } {
  if (field.kind === 'boolean') return { value: raw === true }
  const text = String(raw)
  if (text.trim() === '') return field.required ? { error: `${field.label} is required` } : {}
  if (field.kind === 'choice') return { value: field.options[Number(text)] }
  if (field.kind === 'number') {
    const number = Number(text)
    if (Number.isNaN(number)) return { error: `${field.label} must be a number` }
    if (field.integer && !Number.isInteger(number)) return { error: `${field.label} must be a whole number` }
    return { value: number }
  }
  return { value: text }
}

/**
 * The form's values as the run's input data. A blank optional field is left
 * out rather than sent empty. Each field's problem is named under it,
 * including what the schema's own limits say (`checkValue`); the platform
 * checks again when the run starts.
 */
export function formData(schema: unknown, fields: FormField[], values: FormValues): FormCheck {
  const errors: Record<string, string> = {}
  const value: Record<string, unknown> = {}
  for (const field of fields) {
    const read = fieldValue(field, values[field.name] ?? '')
    if (read.error) errors[field.name] = read.error
    else if ('value' in read) value[field.name] = read.value
  }
  for (const problem of checkValue(schema, value)) {
    const name = problem.path[0]
    if (name && !errors[name]) errors[name] = problem.reason
  }
  return Object.keys(errors).length > 0 ? { ok: false, errors } : { ok: true, value }
}

/** The form as it stands, for carrying into the JSON view: every field with a
 *  value, numbers read where they parse, nothing checked. */
export function formDraft(fields: FormField[], values: FormValues): Record<string, unknown> {
  return Object.fromEntries(
    fields.flatMap((field): [string, unknown][] => {
      const raw = values[field.name]
      if (field.kind === 'boolean') return [[field.name, raw === true]]
      const text = String(raw ?? '')
      if (text.trim() === '') return []
      if (field.kind === 'choice') return [[field.name, field.options[Number(text)]]]
      if (field.kind === 'number' && !Number.isNaN(Number(text))) return [[field.name, Number(text)]]
      return [[field.name, text]]
    }),
  )
}
