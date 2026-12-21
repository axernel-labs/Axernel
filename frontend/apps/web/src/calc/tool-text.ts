import { parseJsonText } from './json-tokens'

function parsed(text: string): unknown {
  const result = parseJsonText(text)
  return result.ok ? result.value : undefined
}

function fieldsOf(text: string): [string, unknown][] {
  const input = parsed(text)
  return typeof input === 'object' && input !== null && !Array.isArray(input) ? Object.entries(input) : []
}

function shown(value: unknown): string {
  return typeof value === 'string' ? value : JSON.stringify(value, null, 2)
}

/** A tool's input in one line: its command or path, else its plain fields.
 *  The folder a command moves to first is left out and numbers come first, so
 *  a line cut short still tells one call from the next. */
export function toolInputSummary(text: string): string {
  const fields = fieldsOf(text)
  const main = fields.find(([key, value]) => (key === 'command' || key === 'path') && typeof value === 'string')
  if (main) return shown(main[1]).replace(/^cd \S+ && /, '')
  const plain = fields.filter(([, value]) => typeof value !== 'object')
  const isNumber = ([, value]: [string, unknown]) => typeof value === 'number'
  return [...plain.filter(isNumber), ...plain.filter((field) => !isNumber(field))].map(([key, value]) => `${key}: ${value}`).join(', ')
}

/** A tool's input in full. Text that is not a JSON object, such as one cut
 *  short, stays as it came. */
export function readableToolInput(text: string): string {
  const fields = fieldsOf(text)
  if (fields.length === 0) return text
  if (fields.length === 1 && fields[0][0] === 'command') return shown(fields[0][1])
  return fields.map(([key, value]) => `${key}: ${shown(value)}`).join('\n')
}

/** A tool's result: the text of its content blocks, with any JSON laid out. */
export function readableToolOutput(text: string): string {
  const output = parsed(text)
  if (output === undefined) return text
  if (!Array.isArray(output)) return shown(output)
  return output
    .map((block: unknown) => {
      const said = (block as { text?: unknown } | null)?.text
      if (typeof said !== 'string') return shown(block)
      const inner = parsed(said)
      return typeof inner === 'object' && inner !== null ? shown(inner) : said
    })
    .join('\n')
}
