export type AnswerPlan =
  | { kind: 'rows'; rows: { key: string; value: string }[] }
  | { kind: 'prose'; text: string }
  | { kind: 'json'; text: string }

type Primitive = string | number | boolean | null

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isPrimitive(value: unknown): value is Primitive {
  return value === null || typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean'
}

function cell(value: Primitive): string {
  return value === null ? 'null' : String(value)
}

/**
 * The answer's render plan: a flat object becomes labelled
 * rows, a single string property becomes prose, anything else a JSON
 * viewer. Derived from the VALUE's own shape rather than the agent's
 * output schema: a schema-conformant answer is flat exactly when its value
 * is.
 * ponytail: shape inference; prefer the session's pinned `outputSchema` if
 * the two ever disagree.
 */
export function deriveAnswerPlan(value: unknown): AnswerPlan {
  if (typeof value === 'string') return { kind: 'prose', text: value }

  if (isPlainObject(value)) {
    const entries = Object.entries(value)
    if (entries.length === 1 && typeof entries[0][1] === 'string') return { kind: 'prose', text: entries[0][1] }
    if (entries.length > 0 && entries.every(([, v]) => isPrimitive(v))) {
      return { kind: 'rows', rows: entries.map(([key, v]) => ({ key, value: cell(v as Primitive) })) }
    }
  }

  return { kind: 'json', text: JSON.stringify(value, null, 2) }
}

/** An answer with its properties in the order the output schema names them, at
 *  every depth, so it reads the way the agent's author wrote the contract.
 *  Properties the schema does not name follow in their own order. */
export function inSchemaOrder(value: unknown, schema: unknown): unknown {
  if (!isPlainObject(schema)) return value
  if (Array.isArray(value)) return value.map((item) => inSchemaOrder(item, schema.items))
  const { properties } = schema
  if (!isPlainObject(value) || !isPlainObject(properties)) return value
  const named = Object.keys(properties).filter((key) => key in value)
  const rest = Object.keys(value).filter((key) => !named.includes(key))
  return Object.fromEntries([...named, ...rest].map((key) => [key, inSchemaOrder(value[key], properties[key])]))
}

type Fields = [string, unknown][]

/** The string under the first of `names` the object has, and the other fields. */
function takeText(fields: Fields, names: string[]): { text?: string; rest: Fields } {
  const key = names.find((name) => fields.some(([field, value]) => field === name && typeof value === 'string' && value !== ''))
  return key === undefined ? { rest: fields } : { text: fields.find(([field]) => field === key)![1] as string, rest: fields.filter(([field]) => field !== key) }
}

/** An object answer as its headline, its plain facts, and a section for each
 *  list or object in it. Null for an answer that is not an object. */
export function answerSections(value: unknown): { lead?: string; facts: Fields; sections: Fields } | null {
  if (!isPlainObject(value)) return null
  const { text: lead, rest } = takeText(Object.entries(value), ['headline', 'summary'])
  return { lead, facts: rest.filter(([, field]) => isPrimitive(field)), sections: rest.filter(([, field]) => !isPrimitive(field)) }
}

/** One object of a list as an entry: its number or id, its title, and what is
 *  left. Null when it has no title to stand under. */
export function listEntry(value: unknown): { ref?: string; title: string; rest: Fields } | null {
  if (!isPlainObject(value)) return null
  const { text: title, rest } = takeText(Object.entries(value), ['title', 'name'])
  if (title === undefined) return null
  const ref = rest.find(([key, field]) => (key === 'number' || key === 'id') && (typeof field === 'number' || typeof field === 'string'))
  return { ref: ref && String(ref[1]), title, rest: rest.filter((field) => field !== ref) }
}

/** An input in one line, for where only a reminder of it fits. */
export function inputSummary(value: unknown): string {
  const plan = deriveAnswerPlan(value)
  return plan.kind === 'rows' ? plan.rows.map((row) => row.value).join(', ') : plan.kind === 'prose' ? plan.text : JSON.stringify(value)
}

/** Text cut at its `code` spans, in order. An unpaired backtick stays text. */
export function codeSpans(text: string): { text: string; code: boolean }[] {
  return text
    .split(/(`[^`\n]+`)/)
    .filter(Boolean)
    .map((part) => (/^`[^`\n]+`$/.test(part) ? { text: part.slice(1, -1), code: true } : { text: part, code: false }))
}
