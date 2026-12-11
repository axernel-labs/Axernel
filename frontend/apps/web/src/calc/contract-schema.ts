import { parseJsonText, pathLines } from './json-tokens'
import { countOf } from './count-of'

export type ContractProblem = { path: string[]; reason: string }

type Schema = {
  type?: string
  properties?: Record<string, Schema>
  required?: string[]
  additionalProperties?: boolean | Schema
  items?: Schema
  enum?: unknown[]
  const?: unknown
  minimum?: number
  maximum?: number
  minLength?: number
  maxLength?: number
  minItems?: number
  maxItems?: number
}

const BLANKS: Record<string, unknown> = { string: '', number: 0, integer: 0, boolean: false, null: null }

/**
 * The body a person starts from: every property, required ones first. A value
 * is written only where the schema leaves one possibility. Everything else is
 * a blank of the right type, because a guess in a required property is how a
 * wrong value ships without anyone reading it.
 */
export function skeleton(schema: unknown): unknown {
  const { type, properties, required = [], items, enum: options, minItems = 0, ...rest } = (isObject(schema) ? schema : {}) as Schema
  if ('const' in rest) return rest.const
  if (options?.length === 1) return options[0]
  if (options?.length) return BLANKS[typeof options[0]] ?? null
  if (type === 'object' || (!type && properties)) {
    const names = Object.keys(properties ?? {})
    const ordered = [...required.filter((name) => names.includes(name)), ...names.filter((name) => !required.includes(name))]
    return Object.fromEntries(ordered.map((name) => [name, skeleton(properties?.[name])]))
  }
  if (type === 'array') return Array.from({ length: minItems }, () => skeleton(items))
  return type ? (BLANKS[type] ?? null) : null
}

/** The text a JSON well opens with. `carried` is a run's input from
 *  elsewhere, an earlier run's, and wins over the blank body. */
export function prefillText(schema: unknown, carried?: unknown): string {
  return JSON.stringify(carried ?? skeleton(schema) ?? {}, null, 2)
}

/** Where a value departs from its schema. Covers the platform's whole keyword
 *  set; the platform stays the authority and checks again when a run starts. */
export function checkValue(schema: unknown, value: unknown, path: string[] = []): ContractProblem[] {
  if (!isObject(schema)) return []
  const rule = schema as Schema
  const name = subject(path)
  const problem = (reason: string): ContractProblem[] => [{ path, reason: `${name} ${reason}` }]

  if ('const' in rule && !same(rule.const, value)) return problem(`must be ${JSON.stringify(rule.const)}`)
  if (rule.enum && !rule.enum.some((option) => same(option, value))) return problem(`must be one of ${rule.enum.map((option) => JSON.stringify(option)).join(', ')}`)
  if (rule.type && !hasType(value, rule.type)) return problem(`must be ${/^[aeio]/.test(rule.type) ? 'an' : 'a'} ${rule.type}`)

  if (typeof value === 'number') {
    if (rule.minimum !== undefined && value < rule.minimum) return problem(`must be at least ${rule.minimum}`)
    if (rule.maximum !== undefined && value > rule.maximum) return problem(`must be at most ${rule.maximum}`)
  }
  if (typeof value === 'string') {
    if (rule.minLength !== undefined && value.length < rule.minLength) return problem(`must be at least ${countOf(rule.minLength, 'character')} long`)
    if (rule.maxLength !== undefined && value.length > rule.maxLength) return problem(`must be at most ${countOf(rule.maxLength, 'character')} long`)
  }
  if (Array.isArray(value)) {
    if (rule.minItems !== undefined && value.length < rule.minItems) return problem(`must hold at least ${countOf(rule.minItems, 'item')}`)
    if (rule.maxItems !== undefined && value.length > rule.maxItems) return problem(`must hold at most ${countOf(rule.maxItems, 'item')}`)
    return value.flatMap((item, index) => checkValue(rule.items, item, [...path, String(index)]))
  }
  if (isObject(value)) {
    const missing = (rule.required ?? []).filter((key) => !(key in value)).map((key) => ({ path: [...path, key], reason: `"${key}" is required` }))
    const present = Object.entries(value).flatMap(([key, child]): ContractProblem[] => {
      const at = [...path, key]
      const property = rule.properties?.[key]
      // A blank the prefill wrote satisfies a plain string schema, and is
      // still not an answer to a required property.
      if (child === '' && rule.required?.includes(key)) return [{ path: at, reason: `"${key}" is not filled in yet` }]
      if (property) return checkValue(property, child, at)
      if (rule.additionalProperties === false) return [{ path: at, reason: `"${key}" is not in the input schema` }]
      return checkValue(rule.additionalProperties, child, at)
    })
    return [...missing, ...present]
  }
  return []
}

/** What a JSON well shows: one sentence for its strip, and the lines to mark. */
export type TextProblems = { error: string; lines: number[] }

export type RunInputCheck = { ok: true; value: unknown } | ({ ok: false } & TextProblems)

/** A run's input as typed, against the input schema. A parse error carries
 *  no lines: its own message names the line. */
export function checkRunInput(text: string, schema: unknown): RunInputCheck {
  const parsed = parseJsonText(text)
  if (!parsed.ok) return { ...parsed, lines: [] }
  const problems = placeProblems(text, checkValue(schema, parsed.value))
  return problems ? { ok: false, ...problems } : parsed
}

/** Problems named by path, put on the lines of the text. One whose own path is
 *  not in the text, a missing property for one, sits on the nearest ancestor
 *  that is. */
function placeProblems(text: string, problems: ContractProblem[]): TextProblems | undefined {
  const [first, ...rest] = problems
  if (!first) return undefined
  const lines = pathLines(text)
  const lineOf = ({ path }: ContractProblem): number => {
    for (let depth = path.length; depth > 0; depth -= 1) {
      const line = lines.get(path.slice(0, depth).join('/'))
      if (line !== undefined) return line
    }
    return 1
  }
  return { error: rest.length === 0 ? first.reason : `${first.reason}, and ${rest.length} more`, lines: problems.map(lineOf) }
}

function subject(path: string[]): string {
  const last = path.at(-1)
  if (last === undefined) return 'The input'
  return /^\d+$/.test(last) ? `Item ${Number(last) + 1} of "${path.at(-2) ?? 'the input'}"` : `"${last}"`
}

function hasType(value: unknown, type: string): boolean {
  switch (type) {
    case 'object':
      return isObject(value)
    case 'array':
      return Array.isArray(value)
    case 'integer':
      return Number.isInteger(value)
    case 'null':
      return value === null
    default:
      return typeof value === type
  }
}

function same(a: unknown, b: unknown): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** The smallest useful contract, for an author to start from: one required
 *  string in, one required string out. */
export const EXAMPLE_INPUT_SCHEMA = {
  type: 'object',
  required: ['request'],
  properties: { request: { type: 'string' } },
}

export const EXAMPLE_OUTPUT_SCHEMA = {
  type: 'object',
  required: ['outcome'],
  properties: { outcome: { type: 'string' } },
}
