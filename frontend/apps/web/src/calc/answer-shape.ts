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

/** An object answer with its properties in the order the output schema names
 *  them, so the rows read the way the agent's author wrote the contract.
 *  Properties the schema does not name follow in their own order. */
export function inSchemaOrder(value: unknown, schema: unknown): unknown {
  if (!isPlainObject(value) || !isPlainObject(schema) || !isPlainObject(schema.properties)) return value
  const named = Object.keys(schema.properties).filter((key) => key in value)
  const rest = Object.keys(value).filter((key) => !named.includes(key))
  return Object.fromEntries([...named, ...rest].map((key) => [key, value[key]]))
}
