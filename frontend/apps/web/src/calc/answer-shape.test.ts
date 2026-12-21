import { describe, expect, it } from 'vitest'
import { answerSections, codeSpans, deriveAnswerPlan, inSchemaOrder, inputSummary, listEntry } from './answer-shape'

describe('deriveAnswerPlan', () => {
  it('a bare string becomes prose', () => {
    expect(deriveAnswerPlan('The changelog covers three areas.')).toEqual({ kind: 'prose', text: 'The changelog covers three areas.' })
  })

  it('a flat object with one string property becomes prose, dropping the key', () => {
    expect(deriveAnswerPlan({ summary: 'Reviewed the document.' })).toEqual({ kind: 'prose', text: 'Reviewed the document.' })
  })

  it('a flat object with several primitive properties becomes labelled rows, in schema order', () => {
    expect(deriveAnswerPlan({ title: 'Q3 notes', pages: 12, approved: true, owner: null })).toEqual({
      kind: 'rows',
      rows: [
        { key: 'title', value: 'Q3 notes' },
        { key: 'pages', value: '12' },
        { key: 'approved', value: 'true' },
        { key: 'owner', value: 'null' },
      ],
    })
  })

  it('a nested object falls back to the JSON viewer', () => {
    const plan = deriveAnswerPlan({ items: [{ id: 1 }] })
    expect(plan.kind).toBe('json')
    expect((plan as { text: string }).text).toBe(JSON.stringify({ items: [{ id: 1 }] }, null, 2))
  })

  it('an array falls back to the JSON viewer', () => {
    expect(deriveAnswerPlan([1, 2, 3]).kind).toBe('json')
  })

  it('a bare number or null falls back to the JSON viewer', () => {
    expect(deriveAnswerPlan(42)).toEqual({ kind: 'json', text: '42' })
    expect(deriveAnswerPlan(null)).toEqual({ kind: 'json', text: 'null' })
  })

  it('an empty object falls back to the JSON viewer rather than an empty row list', () => {
    expect(deriveAnswerPlan({})).toEqual({ kind: 'json', text: '{}' })
  })
})

describe('inSchemaOrder', () => {
  it('orders an object answer by the output schema, then whatever else it holds', () => {
    const schema = { type: 'object', properties: { answer: { type: 'string' }, confidence: { type: 'string' } } }
    expect(Object.keys(inSchemaOrder({ extra: 1, confidence: 'high', answer: 'Canberra' }, schema) as object)).toEqual(['answer', 'confidence', 'extra'])
  })

  it('orders the objects inside a list too', () => {
    const schema = { properties: { issues: { items: { properties: { number: {}, title: {} } } } } }
    const ordered = inSchemaOrder({ issues: [{ title: 'Crash', number: 7 }] }, schema) as { issues: object[] }
    expect(Object.keys(ordered.issues[0])).toEqual(['number', 'title'])
  })

  it('leaves a value that is not an object as it is', () => {
    expect(inSchemaOrder('Canberra', { properties: {} })).toBe('Canberra')
  })
})

describe('answerSections', () => {
  it('leads with the headline, then facts, then a section for each list or object', () => {
    expect(answerSections({ issues: [1], latestRelease: 'v1.9.1', headline: 'Eight fixes merged.' })).toEqual({
      lead: 'Eight fixes merged.',
      facts: [['latestRelease', 'v1.9.1']],
      sections: [['issues', [1]]],
    })
  })

  it('has no lead when nothing in the answer is a headline', () => {
    expect(answerSections({ count: 2 })).toEqual({ lead: undefined, facts: [['count', 2]], sections: [] })
  })
})

describe('listEntry', () => {
  it('stands an object under its title, with its number beside it', () => {
    expect(listEntry({ number: 1600, title: 'Client aborts', reason: 'A server can crash it.' })).toEqual({
      ref: '1600',
      title: 'Client aborts',
      rest: [['reason', 'A server can crash it.']],
    })
  })

  it('is null for an object with no title', () => {
    expect(listEntry({ number: 1 })).toBeNull()
  })
})

it('sums an input up in one line', () => {
  expect(inputSummary({ owner: 'modelcontextprotocol', repo: 'go-sdk' })).toBe('modelcontextprotocol, go-sdk')
})

it('finds code spans and leaves an unpaired backtick alone', () => {
  expect(codeSpans('Use `core` or a ` here')).toEqual([
    { text: 'Use ', code: false },
    { text: 'core', code: true },
    { text: ' or a ` here', code: false },
  ])
})
