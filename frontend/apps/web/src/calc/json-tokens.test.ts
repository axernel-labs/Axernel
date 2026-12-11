import { describe, expect, it } from 'vitest'
import { parseJsonErrorLine, parseJsonText, pathLines, tokenizeJson } from './json-tokens'

function reconstruct(text: string): string {
  return tokenizeJson(text)
    .map((t) => t.text)
    .join('')
}

describe('tokenizeJson', () => {
  it('reconstructs the exact input for valid JSON', () => {
    const input = '{"name": "Ada", "version": 3, "active": true, "note": null}'
    expect(reconstruct(input)).toBe(input)
  })

  it('classifies a key, a string value, a number, and punctuation', () => {
    const tokens = tokenizeJson('{"name": "Ada", "n": 3}').filter((t) => t.kind !== 'text')
    expect(tokens.map((t) => [t.text, t.kind])).toEqual([
      ['{', 'punct'],
      ['"name":', 'key'],
      ['"Ada"', 'string'],
      [',', 'punct'],
      ['"n":', 'key'],
      ['3', 'number'],
      ['}', 'punct'],
    ])
  })

  it('classifies true/false/null as literals', () => {
    const tokens = tokenizeJson('[true, false, null]').filter((t) => t.kind !== 'text')
    expect(tokens.map((t) => t.kind)).toEqual(['punct', 'literal', 'punct', 'literal', 'punct', 'literal', 'punct'])
  })

  it('never throws and still reconstructs on invalid/unterminated JSON', () => {
    const inputs = ['{"name": "ab', '{"a": 1,,}', '{unquoted: 1}', '']
    for (const input of inputs) {
      expect(() => tokenizeJson(input)).not.toThrow()
      expect(reconstruct(input)).toBe(input)
    }
  })

  it('colors an unterminated trailing string rather than leaving it plain', () => {
    const tokens = tokenizeJson('{"name": "ab')
    const trailing = tokens[tokens.length - 1]
    expect(trailing).toEqual({ text: '"ab', kind: 'string' })
  })
})

describe('parseJsonErrorLine', () => {
  it('reads the line number out of a JSON.parse message', () => {
    expect(parseJsonErrorLine("Expected ',' or '}' after property value in JSON at position 85 (line 6 column 7)")).toBe(6)
  })

  it('returns null when the message has no location', () => {
    expect(parseJsonErrorLine('Enter a JSON object.')).toBeNull()
  })
})

describe('pathLines', () => {
  const text = JSON.stringify({ name: 'Ada', options: { depth: 2 }, tags: ['a', { b: 1 }] }, null, 2)

  it.each([
    ['the root', '', 1],
    ['a property', 'name', 2],
    ['a nested property', 'options/depth', 4],
    ['an array element', 'tags/0', 7],
    ['a property inside an array element', 'tags/1/b', 9],
  ])('finds the line of %s', (_, path, line) => {
    expect(pathLines(text).get(path)).toBe(line)
  })

  it('reads text as it was typed, not a reprint of it', () => {
    expect(pathLines('{"a": 1,\n\n\n  "b": 2}').get('b')).toBe(4)
  })

  it('still places what it recognizes in text that does not parse', () => {
    expect(pathLines('{\n  "a": 1,\n  "b": ').get('b')).toBe(3)
  })
})

describe('parseJsonText', () => {
  it('parses a valid JSON object', () => {
    expect(parseJsonText('{"a":1}')).toEqual({ ok: true, value: { a: 1 } })
  })

  it('answers with the parse error rather than throwing', () => {
    expect(parseJsonText('{a:1}').ok).toBe(false)
  })

  it('asks for something when the editor is blank', () => {
    expect(parseJsonText('   ')).toEqual({ ok: false, error: 'Enter a JSON object.' })
  })
})
