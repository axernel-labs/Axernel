import { expect, it } from 'vitest'
import { simpleFields, withSimpleFields } from './simple-schema'

const FLAT = JSON.stringify(
  {
    type: 'object',
    required: ['topic'],
    properties: { topic: { type: 'string', description: 'What to look into' }, links: { type: 'array', items: { type: 'string' } } },
    additionalProperties: false,
  },
  null,
  2,
)

it('reads a flat schema as rows and writes the same schema back', () => {
  const fields = simpleFields(FLAT)!
  expect(fields).toEqual([
    { name: 'topic', type: 'string', required: true, description: 'What to look into' },
    { name: 'links', type: 'list', required: false, description: '' },
  ])
  expect(withSimpleFields(FLAT, fields)).toBe(FLAT)
})

it.each([
  ['a nested object', { type: 'object', properties: { a: { type: 'object' } } }],
  ['a limit on a value', { type: 'object', properties: { a: { type: 'string', maxLength: 3 } } }],
  ['a list of numbers', { type: 'object', properties: { a: { type: 'array', items: { type: 'number' } } } }],
  ['a keyword of its own', { type: 'object', title: 'Input' }],
])('leaves %s to the schema editor', (_, schema) => {
  expect(simpleFields(JSON.stringify(schema))).toBeNull()
})

it('leaves out a row that has no name yet', () => {
  expect(JSON.parse(withSimpleFields('', [{ name: ' ', type: 'string', required: true, description: '' }]))).toEqual({ type: 'object', properties: {} })
})
