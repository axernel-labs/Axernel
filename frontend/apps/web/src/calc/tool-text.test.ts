import { expect, it } from 'vitest'
import { readableToolInput, readableToolOutput, toolInputSummary } from './tool-text'

it.each([
  ['a command', '{"command":"ls -l","timeout":5}', 'ls -l'],
  ['a command without the folder it moves to first', '{"command":"cd /workspace && grep -c x a"}', 'grep -c x a'],
  ['a path', '{"content":"# Notes","path":"notes.md"}', 'notes.md'],
  ['its plain fields', '{"method":"get","labels":["bug"],"issue_number":1600}', 'issue_number: 1600, method: get'],
  ['nothing when it was cut short', '{"content":"# No', ''],
])('sums up a tool input as %s', (_, text, summary) => {
  expect(toolInputSummary(text)).toBe(summary)
})

it('lays an input out a field a line, with real line breaks', () => {
  expect(readableToolInput('{"path":"notes.md","content":"# Notes\\nDone"}')).toBe('path: notes.md\ncontent: # Notes\nDone')
})

it('shows a lone command as it was typed', () => {
  expect(readableToolInput('{"command":"cd /workspace\\nls"}')).toBe('cd /workspace\nls')
})

it('reads the text out of a result and lays out the JSON in it', () => {
  expect(readableToolOutput('[{"text":"exit 0\\nok"},{"text":"{\\"state\\":\\"open\\"}"}]')).toBe('exit 0\nok\n{\n  "state": "open"\n}')
})

it('leaves a result that was cut short as it came', () => {
  expect(readableToolOutput('[{"text":"exit')).toBe('[{"text":"exit')
})
