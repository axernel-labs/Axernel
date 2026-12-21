const RESERVED = /^(true|false|yes|no|on|off|null|y|n)$/i
const PLAIN = /^[A-Za-z][A-Za-z0-9 _./()-]*$/

function scalar(value: string | number | boolean | null): string {
  if (typeof value !== 'string') return String(value)
  return PLAIN.test(value) && !RESERVED.test(value) && !value.endsWith(' ') ? value : JSON.stringify(value)
}

/** A block keeps its text readable, but only when every line survives it: no
 *  indented first line, no blank edges. Anything else is quoted. */
function fitsBlock(text: string): boolean {
  return text.includes('\n') && /^\S/.test(text) && /\S$/.test(text) && !/[\r\t]/.test(text)
}

function isEmpty(value: object): boolean {
  return Object.keys(value).length === 0
}

function entry(value: unknown, indent: string): string {
  if (typeof value === 'string' && fitsBlock(value)) {
    return ` |-\n${value.split('\n').map((line) => (line ? `${indent}  ${line}` : '')).join('\n')}`
  }
  if (typeof value !== 'object' || value === null) return ` ${scalar(value as string | number | boolean | null)}`
  if (isEmpty(value)) return Array.isArray(value) ? ' []' : ' {}'
  return `\n${toYaml(value, `${indent}  `)}`
}

/** Plain JSON data as YAML. Covers what an agent file holds: objects, lists,
 *  strings, numbers, booleans and null. */
export function toYaml(value: object, indent = ''): string {
  if (Array.isArray(value)) {
    return value
      .map((item: unknown) => {
        if (typeof item !== 'object' || item === null) return `${indent}-${entry(item, indent)}`
        if (isEmpty(item)) return `${indent}- ${Array.isArray(item) ? '[]' : '{}'}`
        // The first key shares the dash's line; the rest line up under it.
        return `${indent}- ${toYaml(item, `${indent}  `).trimStart()}`
      })
      .join('\n')
  }
  return Object.entries(value)
    .filter(([, child]) => child !== undefined)
    .map(([key, child]) => `${indent}${scalar(key)}:${entry(child, indent)}`)
    .join('\n')
}
