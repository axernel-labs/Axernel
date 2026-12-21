import { describe, expect, it } from 'vitest'
import { toYaml } from './yaml'

describe('toYaml', () => {
  it('nests objects and lines list items up under their dash', () => {
    expect(toYaml({ name: 'triage', limits: { maxSteps: 50 }, mcpConnections: [{ connectionName: 'github', allowedTools: ['get_issue'] }] })).toBe(
      'name: triage\nlimits:\n  maxSteps: 50\nmcpConnections:\n  - connectionName: github\n    allowedTools:\n      - get_issue',
    )
  })

  it('writes several lines of text as a block', () => {
    expect(toYaml({ instructions: 'Read the issue.\n\nThen answer.' })).toBe('instructions: |-\n  Read the issue.\n\n  Then answer.')
  })

  it.each([
    ['yes', '"yes"'],
    ['*', '"*"'],
    ['3.13', '"3.13"'],
    ['a: b', '"a: b"'],
    ['  indented\nfirst line', '"  indented\\nfirst line"'],
    ['ends with a newline\n', '"ends with a newline\\n"'],
  ])('quotes %j, which YAML would read as something else', (text, written) => {
    expect(toYaml({ value: text })).toBe(`value: ${written}`)
  })

  it('leaves out what is undefined and keeps empty collections', () => {
    expect(toYaml({ a: undefined, b: [], c: {}, d: null })).toBe('b: []\nc: {}\nd: null')
  })
})
