import { describe, expect, it } from 'vitest'
import { checkRunInput, checkValue, skeleton } from './contract-schema'

const INPUT = {
  type: 'object',
  required: ['documentUrl'],
  additionalProperties: false,
  properties: {
    mode: { enum: ['strict', 'lenient'] },
    documentUrl: { type: 'string' },
    maxDifferences: { type: 'integer', minimum: 1, maximum: 500 },
    sections: { type: 'array', items: { type: 'string', maxLength: 5 }, maxItems: 2 },
    options: { type: 'object', properties: { ignoreWhitespace: { type: 'boolean' } } },
  },
}

describe('the body a person starts from', () => {
  it('holds every property, required ones first, as blanks of the right type', () => {
    expect(JSON.stringify(skeleton(INPUT))).toBe(
      JSON.stringify({ documentUrl: '', mode: '', maxDifferences: 0, sections: [], options: { ignoreWhitespace: false } }),
    )
  })

  it.each([
    ['a const', { const: 'v2' }, 'v2'],
    ['an enum of one', { enum: ['only'] }, 'only'],
  ])('writes a value only where the schema leaves one possibility: %s', (_, schema, value) => {
    expect(skeleton(schema)).toBe(value)
  })

  it('never guesses among several options, or at a number from its bounds', () => {
    expect([skeleton({ enum: ['a', 'b'] }), skeleton({ type: 'integer', minimum: 5 })]).toEqual(['', 0])
  })

  it('gives an array as many blank items as it must hold', () => {
    expect(skeleton({ type: 'array', minItems: 2, items: { type: 'string' } })).toEqual(['', ''])
  })
})

describe('where a value departs from its schema', () => {
  const valid = { documentUrl: 'https://x', mode: 'strict', maxDifferences: 10, sections: ['one'], options: { ignoreWhitespace: true } }

  it('finds nothing wrong with a value that fits', () => {
    expect(checkValue(INPUT, valid)).toEqual([])
  })

  it.each([
    ['a missing required property', { mode: 'strict' }, ['documentUrl'], '"documentUrl" is required'],
    ['a required string left blank', { documentUrl: '' }, ['documentUrl'], '"documentUrl" is not filled in yet'],
    ['a property the schema does not name', { ...valid, extra: 1 }, ['extra'], '"extra" is not in the input schema'],
    ['a value outside an enum', { ...valid, mode: 'fuzzy' }, ['mode'], '"mode" must be one of "strict", "lenient"'],
    ['the wrong type', { ...valid, maxDifferences: 'many' }, ['maxDifferences'], '"maxDifferences" must be an integer'],
    ['a number under its minimum', { ...valid, maxDifferences: 0 }, ['maxDifferences'], '"maxDifferences" must be at least 1'],
    ['a number over its maximum', { ...valid, maxDifferences: 501 }, ['maxDifferences'], '"maxDifferences" must be at most 500'],
    ['too many items', { ...valid, sections: ['a', 'b', 'c'] }, ['sections'], '"sections" must hold at most 2 items'],
    ['an item that is too long', { ...valid, sections: ['a', 'toolong'] }, ['sections', '1'], 'Item 2 of "sections" must be at most 5 characters long'],
    ['a nested property of the wrong type', { ...valid, options: { ignoreWhitespace: 'yes' } }, ['options', 'ignoreWhitespace'], '"ignoreWhitespace" must be a boolean'],
  ])('names %s', (_, value, path, reason) => {
    expect(checkValue(INPUT, value)).toEqual([{ path, reason }])
  })

  it.each([
    ['minLength', { type: 'string', minLength: 3 }, 'ab', 'The input must be at least 3 characters long'],
    ['minItems', { type: 'array', minItems: 1 }, [], 'The input must hold at least 1 item'],
    ['const', { const: 'v2' }, 'v1', 'The input must be "v2"'],
  ])('checks %s', (_, schema, value, reason) => {
    expect(checkValue(schema, value)).toEqual([{ path: [], reason }])
  })

  it('checks extra properties against a schema-valued additionalProperties', () => {
    expect(checkValue({ type: 'object', additionalProperties: { type: 'number' } }, { a: 'x' })).toEqual([{ path: ['a'], reason: '"a" must be a number' }])
  })
})

describe("a run's input as typed", () => {
  it('hands back the parsed value when it fits the schema', () => {
    expect(checkRunInput('{ "documentUrl": "https://x" }', INPUT)).toEqual({ ok: true, value: { documentUrl: 'https://x' } })
  })

  it('marks every problem line and counts the rest after the first', () => {
    const text = '{\n  "documentUrl": "",\n  "mode": "fuzzy"\n}'
    expect(checkRunInput(text, INPUT)).toEqual({ ok: false, error: '"documentUrl" is not filled in yet, and 1 more', lines: [2, 3] })
  })

  it('puts a missing property on the object it is missing from', () => {
    expect(checkRunInput('{\n  "mode": "strict"\n}', INPUT)).toEqual({ ok: false, error: '"documentUrl" is required', lines: [1] })
  })

  it('leaves a syntax error to name its own line', () => {
    expect(checkRunInput('{ "documentUrl": ', INPUT)).toMatchObject({ ok: false, lines: [] })
  })
})
