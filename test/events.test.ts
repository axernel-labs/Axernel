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
  { type: 'execution.started', sessionId: 'session-123' },
  {
    type: 'assistant.message',
    messageId: 'message-1',
    blocks: [{ type: 'text', text: 'Report created.', truncated: false }],
  },
  {
    type: 'tool.started',
    toolCallId: 'call-1',
    toolName: 'write',
    arguments: { status: 'complete', value: { path: 'report.md' } },
  },
  {
    type: 'tool.completed',
    toolCallId: 'call-1',
    toolName: 'write',
    status: 'succeeded',
    result: { status: 'complete', value: 'Written.' },
  },
  {
    type: 'tool.completed',
    toolCallId: 'call-1',
    toolName: 'write',
    status: 'failed',
    result: { status: 'omitted', reason: 'Sensitive tool output.' },
  },
  {
    type: 'submission.reviewed',
    accepted: false,
    attempt: 1,
    maxAttempts: 20,
    attemptsRemaining: 19,
    errors: ['Required artifact is missing.'],
  },
  {
    type: 'submission.reviewed',
    accepted: true,
    attempt: 2,
    maxAttempts: 20,
    attemptsRemaining: 18,
    outcome: 'result',
  },
]

const failureFields = {
  status: 'failed',
  sessionId: null,
  submission: undefined,
  steps: null,
  error: { code: 'INVALID_REQUEST', message: 'Invalid request shape.' },
  history: { status: 'incomplete', reasons: ['Execution did not start.'] },
  sessionState: { status: 'unavailable', reason: 'No session was prepared.' },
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

  it('accepts completed result and needs_input receipts', () => {
    expect(parseRunnerEvent(completedEvent)).toMatchObject({ success: true, data: completedEvent })
    expect(
      parseRunnerEvent({ ...completedEvent, submission: { attempt: 1, outcome: 'needs_input' } }).success,
    ).toBe(true)
  })

  it('accepts an uncorrelated invalid-request failure before initialization', () => {
    expect(parseRunnerEvent({ ...completedEvent, ...failureFields, runId: null }).success).toBe(true)
  })

  it('preserves an accepted receipt if session saving later fails', () => {
    const event = {
      ...completedEvent,
      status: 'failed',
      error: { code: 'SESSION_SAVE_FAILED', message: 'Native state could not be saved.' },
      sessionState: { status: 'unavailable', reason: 'Save failed.' },
    }
    expect(parseRunnerEvent(event)).toMatchObject({
      success: true,
      data: { submission: completedEvent.submission, status: 'failed' },
    })
  })

  it('distinguishes cooperative cancellation from failure', () => {
    expect(
      parseRunnerEvent({
        ...completedEvent,
        status: 'cancelled',
        reason: 'Supervisor requested cancellation.',
        sessionState: { status: 'unavailable', reason: 'Invocation cancelled.' },
      }).success,
    ).toBe(true)
  })

  it('can report cancellation before a request or session has been resolved', () => {
    expect(
      parseRunnerEvent({
        ...completedEvent,
        runId: null,
        sessionId: null,
        submission: undefined,
        status: 'cancelled',
        reason: 'Cancelled while reading stdin.',
        sessionState: { status: 'unavailable', reason: 'No session was prepared.' },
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
      expectTypeOf(result.data.submission.attempt).toEqualTypeOf<number>()
      expectTypeOf(result.data.sessionId).toEqualTypeOf<string>()
    }
    expectTypeOf<Pick<ExecutionFinishedEvent, 'status'>>().toEqualTypeOf<{
      readonly status: 'completed' | 'failed' | 'cancelled'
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
    { usage: { status: 'unavailable', reason: 'Unknown', totalTokens: 0 } },
    { usage: { status: 'observed', inputTokens: -1, outputTokens: 0, totalTokens: -1 } },
    { usage: { status: 'observed', inputTokens: 2, outputTokens: 3, totalTokens: 100 } },
    { history: { status: 'incomplete', reasons: [] } },
    { sessionState: { status: 'unavailable', reason: 'Missing' } },
    { error: { code: 'INTERNAL_ERROR', message: 'Contradicts completion' } },
  ])('rejects an invalid terminal event %j', (patch) => {
    expect(parseRunnerEvent({ ...completedEvent, ...patch }).success).toBe(false)
  })

  it('accepts observed and partial diagnostic usage without implying a price', () => {
    for (const usage of [
      { status: 'observed', inputTokens: 2, outputTokens: 3, totalTokens: 5 },
      { status: 'partial', reason: 'One provider response lacked usage.', inputTokens: 2 },
    ])
      expect(parseRunnerEvent({ ...completedEvent, usage }).success).toBe(true)
  })

  it.each([
    { type: 'assistant.delta', messageId: 'm', text: 'partial' },
    { type: 'assistant.message', messageId: 'm', blocks: [{ type: 'text', text: 'text' }] },
    { type: 'assistant.message', messageId: 'm', blocks: [], runId: null },
    {
      type: 'tool.completed',
      toolName: 'write',
      status: 'succeeded',
      result: { status: 'complete', value: {} },
    },
    {
      type: 'tool.completed',
      toolCallId: 'c',
      toolName: 'write',
      status: 'unknown',
      result: { status: 'complete', value: {} },
    },
    {
      type: 'submission.reviewed',
      accepted: true,
      attempt: 1,
      maxAttempts: 20,
      attemptsRemaining: 20,
      outcome: 'result',
    },
    {
      type: 'submission.reviewed',
      accepted: true,
      attempt: 1,
      maxAttempts: 20,
      attemptsRemaining: 19,
      outcome: 'result',
      errors: ['Rejected'],
    },
  ])('rejects unsupported or inconsistent event %j', (event) => {
    expect(parseRunnerEvent({ ...envelope, ...event }).success).toBe(false)
  })

  it('allows marked truncation without accepting inconsistent original sizes', () => {
    const event = {
      ...envelope,
      type: 'tool.completed',
      toolCallId: 'c',
      toolName: 'shell',
      status: 'succeeded',
      result: { status: 'truncated', preview: 'é', originalBytes: 100 },
    }
    expect(parseRunnerEvent(event).success).toBe(true)
    expect(parseRunnerEvent({ ...event, result: { ...event.result, originalBytes: 1 } }).success).toBe(false)
  })

  it('checks UTF-8 content bytes, total serialized size and collection bounds', () => {
    const event = {
      ...envelope,
      type: 'assistant.message',
      messageId: 'm',
      blocks: [{ type: 'text', text: 'é'.repeat(32_769), truncated: false }],
    }
    expect(parseRunnerEvent(event).success).toBe(false)
    const block = { type: 'text', text: '\u0000'.repeat(60_000), truncated: true }
    expect(parseRunnerEvent({ ...event, blocks: [block, block, block] }).success).toBe(false)
    expect(
      parseRunnerEvent({
        ...event,
        blocks: Array.from({ length: 65 }, () => ({ type: 'text', text: 'ok', truncated: false })),
      }).success,
    ).toBe(false)
  })
})
