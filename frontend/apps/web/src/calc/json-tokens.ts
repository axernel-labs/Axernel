export type JsonTokenKind = 'text' | 'key' | 'string' | 'number' | 'literal' | 'punct'
export type JsonToken = { text: string; kind: JsonTokenKind }

/**
 * A tokenizer, not a parser: it never calls `JSON.parse`, so a fragment mid
 * keystroke (`{"name": "ab`, a trailing comma, an unclosed brace) still
 * colors everything it recognizes and leaves the rest as plain text instead
 * of throwing. That tolerance is the whole point: `JsonEditor` has to
 * render invalid JSON while the person is still typing it, which is exactly
 * what a real parser refuses to do.
 */
const TOKEN_RE =
  /"(?:\\.|[^"\\])*"(\s*:)?|"(?:\\.|[^"\\])*$|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|\btrue\b|\bfalse\b|\bnull\b|[{}[\]:,]/g

export function tokenizeJson(text: string): JsonToken[] {
  const tokens: JsonToken[] = []
  let lastIndex = 0

  for (const match of text.matchAll(TOKEN_RE)) {
    const [raw, keyColon] = match
    const index = match.index

    if (index > lastIndex) tokens.push({ text: text.slice(lastIndex, index), kind: 'text' })

    tokens.push({ text: raw, kind: classify(raw, keyColon) })
    lastIndex = index + raw.length
  }

  if (lastIndex < text.length) tokens.push({ text: text.slice(lastIndex), kind: 'text' })
  return tokens
}

/**
 * V8's `JSON.parse` message ends in `(line N column M)`; that's the only
 * part worth showing next to the editor since a squiggle marks the spot.
 */
export function parseJsonErrorLine(message: string): number | null {
  const match = message.match(/line (\d+) column \d+/)
  return match ? Number(match[1]) : null
}

export type JsonParseResult = { ok: true; value: unknown } | { ok: false; error: string }

/** `JSON.parse` that answers instead of throwing, so a form can show the
 *  message beside the text. */
export function parseJsonText(text: string): JsonParseResult {
  if (text.trim() === '') return { ok: false, error: 'Enter a JSON object.' }
  try {
    return { ok: true, value: JSON.parse(text) }
  } catch (error) {
    return { ok: false, error: error instanceof Error ? error.message : 'Invalid JSON.' }
  }
}

/**
 * The line each value starts on, keyed by its path joined with `/` (the root
 * is `''`, an array element is its index). Built on the tokenizer, so it reads
 * the text as typed rather than a reprint of it.
 */
// ponytail: a property name holding `/` collides with a nested path. Escape
// the segments if a contract ever needs such a name.
export function pathLines(text: string): Map<string, number> {
  const lines = new Map<string, number>([['', 1]])
  const open: { path: string[]; array: boolean; index: number }[] = []
  let key: string | undefined
  let line = 1

  for (const token of tokenizeJson(text)) {
    const parent = open.at(-1)
    if (token.kind === 'key') {
      key = keyName(token.text)
      if (parent && key !== undefined) lines.set([...parent.path, key].join('/'), line)
    } else if (token.text === '}' || token.text === ']') {
      open.pop()
    } else if (token.text === ',') {
      if (parent?.array) parent.index += 1
    } else if (token.kind !== 'text' && token.text !== ':') {
      const path = parent ? [...parent.path, parent.array ? String(parent.index) : (key ?? '')] : []
      if (parent?.array) lines.set(path.join('/'), line)
      if (token.text === '{' || token.text === '[') open.push({ path, array: token.text === '[', index: 0 })
    }
    line += token.text.split('\n').length - 1
  }
  return lines
}

// A key token is the quoted name with its colon, `"name" :`.
function keyName(token: string): string | undefined {
  try {
    return JSON.parse(token.slice(0, token.lastIndexOf('"') + 1)) as string
  } catch {
    return undefined
  }
}

function classify(raw: string, keyColon: string | undefined): JsonTokenKind {
  if (raw.startsWith('"')) return keyColon ? 'key' : 'string'
  if (raw === 'true' || raw === 'false' || raw === 'null') return 'literal'
  if (/^[{}[\]:,]$/.test(raw)) return 'punct'
  return 'number'
}
