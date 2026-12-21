import { expect, it } from 'vitest'
import type { ActivityItem } from './run-activity'
import { runSteps } from './run-steps'

const at = (second: number) => `2026-12-01T09:00:${String(second).padStart(2, '0')}Z`

it('times a tool by its own start and end, and other steps by the one before', () => {
  const items: ActivityItem[] = [
    { kind: 'marker', id: 'm', text: 'The agent started', tone: 'muted', at: at(0) },
    { kind: 'text', id: 't', voice: 'message', text: 'Reading.', truncated: false, at: at(4) },
    { kind: 'tool', id: 'c', callId: 'c', name: 'search', state: 'succeeded', at: at(5), endedAt: at(9) },
    { kind: 'text', id: 'u', voice: 'reasoning', text: 'Done.', truncated: false, at: at(12) },
    { kind: 'tool', id: 'd', callId: 'd', name: 'write', state: 'running', at: at(13) },
  ]
  expect(runSteps(items).map(({ title, seconds }) => [title, seconds])).toEqual([
    ['The agent started', null],
    ['Message', 4],
    ['search', 4],
    ['Thinking', 3],
    ['write', null],
  ])
})

it.each([
  ['mcp__axernel__axernel_mcp_f21b3114dacd141efe0620fd_issue_read', 'issue_read'],
  ['mcp__axernel__get_latest_release', 'get_latest_release'],
  ['axernel_axernel_oauth_0a1b2c-list_issues', 'list_issues'],
  ['submission_submit_response', 'submit_response'],
  ['shell', 'shell'],
])('titles the tool %s as %s', (name, title) => {
  expect(runSteps([{ kind: 'tool', id: 'c', callId: 'c', name, state: 'running', at: at(0) }])[0].title).toBe(title)
})

it('says what a tool was called with once its input is known', () => {
  const tool: ActivityItem = { kind: 'tool', id: 'c', callId: 'c', name: 'shell', state: 'running', at: at(0) }
  expect(runSteps([tool], new Map([['c', '{"command":"ls"}']]))[0].about).toBe('ls')
})

it('calls a tool with no end stopped once the run is over', () => {
  const items: ActivityItem[] = [{ kind: 'tool', id: 'c', callId: 'c', name: 'shell', state: 'running', at: at(1) }]
  expect(runSteps(items)[0].detail).toBe('Running')
  expect(runSteps(items, new Map(), false)[0].detail).toBe('Stopped')
})
