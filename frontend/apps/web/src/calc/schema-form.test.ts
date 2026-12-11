import { describe, expect, it } from 'vitest'
import { formData, formDraft, formFields, initialValues } from './schema-form'

const RESEARCH = {
  type: 'object',
  required: ['question'],
  additionalProperties: false,
  properties: {
    depth: { enum: ['brief', 'detailed'] },
    question: { type: 'string', minLength: 1 },
    writeNotes: { type: 'boolean' },
    maxSources: { type: 'integer', minimum: 1, maximum: 5 },
  },
}

describe('formFields', () => {
  it('reads a flat object schema as one field a property, required ones first', () => {
    expect(formFields(RESEARCH)?.map((field) => [field.name, field.kind, field.label, field.required])).toEqual([
      ['question', 'text', 'Question', true],
      ['depth', 'choice', 'Depth', false],
      ['writeNotes', 'boolean', 'Write notes', false],
      ['maxSources', 'number', 'Max sources', false],
    ])
  })

  it.each([
    ['no schema', undefined],
    ['a nested object', { type: 'object', properties: { address: { type: 'object' } } }],
    ['an array property', { type: 'object', properties: { tags: { type: 'array', items: { type: 'string' } } } }],
    ['a schema with no properties', { type: 'object' }],
  ])('has no form for %s', (_, schema) => {
    expect(formFields(schema)).toBeNull()
  })
})

describe('initialValues', () => {
  it('carries an earlier run’s data into the fields it fits', () => {
    const fields = formFields(RESEARCH)!
    expect(initialValues(fields, { question: 'Why?', depth: 'detailed', writeNotes: true, maxSources: 3 })).toEqual({
      question: 'Why?',
      depth: '1',
      writeNotes: true,
      maxSources: '3',
    })
  })
})

describe('formData', () => {
  const fields = formFields(RESEARCH)!

  it('builds the input data and leaves blank optional fields out', () => {
    expect(formData(RESEARCH, fields, { question: 'Capital of Australia?', depth: '', writeNotes: false, maxSources: '' })).toEqual({
      ok: true,
      value: { question: 'Capital of Australia?', writeNotes: false },
    })
  })

  it('names a required field left blank', () => {
    expect(formData(RESEARCH, fields, { question: ' ', depth: '', writeNotes: false, maxSources: '' })).toEqual({ ok: false, errors: { question: 'Question is required' } })
  })

  it('names a value outside the schema’s limits under its field', () => {
    const check = formData(RESEARCH, fields, { question: 'Why?', depth: '', writeNotes: false, maxSources: '9' })
    expect(check).toEqual({ ok: false, errors: { maxSources: '"maxSources" must be at most 5' } })
  })
})

describe('formDraft', () => {
  it('carries every filled field into the JSON view without checking it', () => {
    const fields = formFields(RESEARCH)!
    expect(formDraft(fields, { question: '', depth: '0', writeNotes: true, maxSources: '9' })).toEqual({ depth: 'brief', writeNotes: true, maxSources: 9 })
  })
})
