import { describe, expect, expectTypeOf, it } from 'vitest'

import {
  parseRunnerEvent,
  runnerEventSchema,
  type ExecutionFinishedEvent,
  type RunnerEvent,
} from '../src/protocol/events.js'
import { completedEvent, envelope } from './fixtures.js'

const events = [
  { type: 'session.ready', sessionId: 'session-123', mode: 'fresh' },
  { type: 'session.ready', sessionId: 'session-123', mode: 'resumed' },
  { type: 'execution.started' },
  {
    type: 'assistant.message',
    text: 'Report created.',
    truncated: false,
  },
  {
    type: 'tool.started',
    toolCallId: 'call-1',
    toolName: 'write',
  },
  {
    type: 'tool.completed',
    toolCallId: 'call-1',
    toolName: 'write',
    status: 'succeeded',
  },
  {
    type: 'tool.completed',
    toolCallId: 'call-1',
    toolName: 'write',
    status: 'failed',
  },
]

const failureFields = {
  status: 'failed',
  sessionId: null,
  error: { code: 'INVALID_REQUEST', message: 'Invalid request shape.' },
}

describe('runner events', () => {
  it('defines the public runner event as a complete emitted object, including execution.finished', () => {
    expect(runnerEventSchema.safeParse({ ...envelope, ...events[0] }).success).toBe(true)
    expect(runnerEventSchema.safeParse(completedEvent).success).toBe(true)
    expect(runnerEventSchema.safeParse(events[0]).success).toBe(false)
  })

  it.each(events)('accepts a typed $type event', (event) => {
    expect(parseRunnerEvent({ ...envelope, ...event }).success).toBe(true)
  })

  it('accepts every successful terminal outcome without duplicating submission data', () => {
    expect(parseRunnerEvent(completedEvent)).toMatchObject({ success: true, data: completedEvent })
    for (const status of ['needs_input', 'unable_to_complete'] as const)
      expect(parseRunnerEvent({ ...completedEvent, status }).success).toBe(true)
  })

  it('accepts an uncorrelated invalid-request failure before initialization', () => {
    expect(parseRunnerEvent({ ...completedEvent, ...failureFields, runId: null }).success).toBe(true)
  })

  it('reports session-save failure without duplicating the accepted submission', () => {
    const event = {
      ...completedEvent,
      status: 'failed',
      error: { code: 'SESSION_SAVE_FAILED', message: 'Native state could not be saved.' },
    }
    expect(parseRunnerEvent(event)).toMatchObject({ success: true, data: event })
  })

  it('distinguishes cooperative cancellation from failure', () => {
    expect(
      parseRunnerEvent({
        ...completedEvent,
        status: 'cancelled',
        reason: 'Supervisor requested cancellation.',
      }).success,
    ).toBe(true)
  })

  it('can report cancellation before a request or session has been resolved', () => {
    expect(
      parseRunnerEvent({
        ...completedEvent,
        runId: null,
        sessionId: null,
        status: 'cancelled',
        reason: 'Cancelled while reading stdin.',
      }).success,
    ).toBe(true)
  })

  it('exposes execution.finished as a distinct RunnerEvent type', () => {
    const result = runnerEventSchema.safeParse(completedEvent)
    if (!result.success || result.data.type !== 'execution.finished') {
      throw new Error('Expected execution.finished event')
    }
    expectTypeOf(result.data).toEqualTypeOf<ExecutionFinishedEvent>()
    expectTypeOf(result.data).toMatchTypeOf<RunnerEvent>()
    if (result.data.status === 'completed') {
      expectTypeOf(result.data.sessionId).toEqualTypeOf<string>()
    }
    expectTypeOf<Pick<ExecutionFinishedEvent, 'status'>>().toEqualTypeOf<{
      readonly status: 'completed' | 'needs_input' | 'unable_to_complete' | 'failed' | 'cancelled'
    }>()
  })
  it.each([
    { submission: undefined },
    { sessionId: null },
    { runId: null },
    { sequence: 0 },
    { sequence: 1.5 },
    { timestamp: 'yesterday' },
    { status: 'failed' },
    { status: 'cancelled' },
    { status: 'failed', error: { code: 'MADE_UP', message: 'Oops' } },
    { history: { status: 'complete' } },
    { sessionState: { status: 'unavailable', reason: 'Missing' } },
    { submission: { attempt: 1, outcome: 'result' } },
    { durationMs: 1200 },
    { steps: 4 },
    { usage: { status: 'unavailable', reason: 'Unknown' } },
    { nativeStopReason: 'stop' },
    { cleanupErrors: [] },
    { error: { code: 'INTERNAL_ERROR', message: 'Contradicts completion' } },
  ])('rejects an invalid terminal event %j', (patch) => {
    expect(parseRunnerEvent({ ...completedEvent, ...patch }).success).toBe(false)
  })

  it.each([
    { type: 'execution.started', sessionId: 'session-123' },
    { type: 'assistant.delta', text: 'partial' },
    { type: 'assistant.message', text: 'text' },
    { type: 'assistant.message', messageId: 'm', text: 'text', truncated: false },
    { type: 'assistant.message', text: 'text', truncated: false, blocks: [] },
    { type: 'tool.started', toolName: 'write' },
    { type: 'tool.started', toolCallId: 'c', toolName: 'write', arguments: {} },
    {
      type: 'tool.completed',
      toolName: 'write',
      status: 'succeeded',
    },
    {
      type: 'tool.completed',
      toolCallId: 'c',
      toolName: 'write',
      status: 'unknown',
    },
    {
      type: 'tool.completed',
      toolCallId: 'c',
      toolName: 'write',
      status: 'succeeded',
      result: {},
    },
    { type: 'submission.reviewed', accepted: true },
  ])('rejects unsupported or inconsistent event %j', (event) => {
    expect(parseRunnerEvent({ ...envelope, ...event }).success).toBe(false)
  })

  it('allows an assistant message to state that its text was truncated', () => {
    const event = {
      ...envelope,
      type: 'assistant.message',
      text: 'Bounded preview.',
      truncated: true,
    }
    expect(parseRunnerEvent(event).success).toBe(true)
  })

  it('bounds assistant text by UTF-8 bytes', () => {
    const event = {
      ...envelope,
      type: 'assistant.message',
      text: 'é'.repeat(32_768),
      truncated: false,
    }
    expect(parseRunnerEvent(event).success).toBe(true)
    expect(parseRunnerEvent({ ...event, text: `${event.text}é` }).success).toBe(false)
  })
})
