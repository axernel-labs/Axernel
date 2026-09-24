import {
  Agent,
  Message,
  ModelMessageEvent,
  ModelStreamUpdateEvent,
  TextBlock,
  ToolResultBlock,
  BeforeToolCallEvent,
  AfterToolCallEvent,
  DocumentBlock,
  ImageBlock,
  JsonBlock,
  type Tool,
} from '@strands-agents/sdk'
import { describe, expect, it, vi } from 'vitest'

import { AuditOutputError, type AuditRecordInput } from '../src/audit.js'
import { createAgentEventObserver, redactAgentMessages } from '../src/events.js'
import { MAX_DETAIL_BYTES } from '../src/protocol/values.js'

const agent = new Agent({ printer: false })
const invocationState = {}

describe('SDK event observation', () => {
  it('suppresses deltas and emits one redacted completed assistant message', async () => {
    const emit = vi.fn(() => Promise.resolve())
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: ['secret-token'],
      emit,
      audit: () => Promise.resolve(),
    })
    await observer.observe(
      new ModelStreamUpdateEvent({
        agent,
        invocationState,
        event: { type: 'modelContentBlockDeltaEvent', delta: { type: 'textDelta', text: 'secret-' } },
      }),
    )
    await observer.observe(
      new ModelMessageEvent({
        agent,
        invocationState,
        message: new Message({
          role: 'assistant',
          trackingId: '00000000-0000-4000-8000-000000000001',
          content: [new TextBlock('the secret-token is present')],
        }),
        stopReason: 'endTurn',
      }),
    )

    expect(emit).toHaveBeenCalledOnce()
    expect(emit).toHaveBeenCalledWith({
      type: 'assistant.message',
      text: 'the [REDACTED] is present',
      truncated: false,
    })
  })

  it('emits correlated tool start and completion without arguments or results', async () => {
    const emit = vi.fn(() => Promise.resolve())
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: [],
      emit,
      audit: () => Promise.resolve(),
    })
    const tool = { name: 'read' } as Tool
    const toolUse = { name: 'read', toolUseId: 'call-1', input: { path: '/secret' } }
    await observer.observe(new BeforeToolCallEvent({ agent, invocationState, tool, toolUse }))
    await observer.observe(
      new AfterToolCallEvent({
        agent,
        invocationState,
        tool,
        toolUse,
        result: new ToolResultBlock({
          toolUseId: 'call-1',
          status: 'error',
          content: [new TextBlock('sensitive result')],
        }),
      }),
    )

    expect(emit.mock.calls).toEqual([
      [{ type: 'tool.started', toolCallId: 'call-1', toolName: 'read' }],
      [{ type: 'tool.completed', toolCallId: 'call-1', toolName: 'read', status: 'failed' }],
    ])
  })

  it('audits redacted input and result content for an executed MCP tool', async () => {
    const records: AuditRecordInput[] = []
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: ['secret-token'],
      emit: () => Promise.resolve(),
      audit: (record) => {
        records.push(record)
        return Promise.resolve()
      },
    })
    const tool = { name: 'submission_submit_response' } as Tool
    const toolUse = {
      name: 'submission_submit_response',
      toolUseId: 'call-submit',
      input: { value: { summary: 'used secret-token' } },
    }
    await observer.observe(new BeforeToolCallEvent({ agent, invocationState, tool, toolUse }))
    await observer.observe(
      new AfterToolCallEvent({
        agent,
        invocationState,
        tool,
        toolUse,
        result: new ToolResultBlock({
          toolUseId: 'call-submit',
          status: 'success',
          content: [new TextBlock('accepted secret-token'), new JsonBlock({ json: { key: 'secret-token' } })],
        }),
      }),
    )

    expect(records).toEqual([
      {
        type: 'tool.input',
        toolCallId: 'call-submit',
        toolName: 'submission_submit_response',
        payload: { text: '{"value":{"summary":"used [REDACTED]"}}', truncated: false },
      },
      {
        type: 'tool.output',
        toolCallId: 'call-submit',
        toolName: 'submission_submit_response',
        status: 'succeeded',
        payload: {
          text: '{"content":[{"type":"text","text":"accepted [REDACTED]"},{"type":"json","value":{"key":"[REDACTED]"}}]}',
          truncated: false,
        },
      },
    ])
    expect(JSON.stringify(records)).not.toContain('secret-token')
  })

  it('redacts secrets containing JSON escape characters before serialization', async () => {
    const secret = 'quoted"\nkey'
    const records: AuditRecordInput[] = []
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: [secret],
      emit: () => Promise.resolve(),
      audit: (record) => {
        records.push(record)
        return Promise.resolve()
      },
    })
    const tool = { name: 'shell' } as Tool
    const toolUse = { name: 'shell', toolUseId: 'call-escaped', input: { command: `echo ${secret}` } }
    await observer.observe(new BeforeToolCallEvent({ agent, invocationState, tool, toolUse }))
    await observer.observe(
      new AfterToolCallEvent({
        agent,
        invocationState,
        tool,
        toolUse,
        result: new ToolResultBlock({
          toolUseId: 'call-escaped',
          status: 'success',
          content: [new TextBlock(`returned ${secret}`)],
        }),
      }),
    )

    expect(records[0]?.payload.text).toBe('{"command":"echo [REDACTED]"}')
    expect(records[1]?.payload.text).toBe('{"content":[{"type":"text","text":"returned [REDACTED]"}]}')
  })

  it('audits media metadata without serializing binary content', async () => {
    const records: AuditRecordInput[] = []
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: [],
      emit: () => Promise.resolve(),
      audit: (record) => {
        records.push(record)
        return Promise.resolve()
      },
    })
    const tool = { name: 'read' } as Tool
    const toolUse = { name: 'read', toolUseId: 'call-media', input: {} }
    await observer.observe(new BeforeToolCallEvent({ agent, invocationState, tool, toolUse }))
    await observer.observe(
      new AfterToolCallEvent({
        agent,
        invocationState,
        tool,
        toolUse,
        result: new ToolResultBlock({
          toolUseId: 'call-media',
          status: 'success',
          content: [
            new ImageBlock({ format: 'png', source: { bytes: new Uint8Array([1, 2, 3]) } }),
            new DocumentBlock({
              name: 'report.pdf',
              format: 'pdf',
              source: { bytes: new Uint8Array([4, 5]) },
            }),
          ],
        }),
      }),
    )

    expect(records[1]).toEqual({
      type: 'tool.output',
      toolCallId: 'call-media',
      toolName: 'read',
      status: 'succeeded',
      payload: {
        text: '{"content":[{"type":"image","format":"png","source":"imageSourceBytes","byteLength":3},{"type":"document","name":"report.pdf","format":"pdf","source":"documentSourceBytes","byteLength":2}]}',
        truncated: false,
      },
    })
    expect(JSON.stringify(records)).not.toContain('AQID')
  })

  it('audits a failed tool error with known secrets removed', async () => {
    const records: AuditRecordInput[] = []
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: ['secret-token'],
      emit: () => Promise.resolve(),
      audit: (record) => {
        records.push(record)
        return Promise.resolve()
      },
    })
    const tool = { name: 'shell' } as Tool
    const toolUse = { name: 'shell', toolUseId: 'call-error', input: { command: 'false' } }
    await observer.observe(new BeforeToolCallEvent({ agent, invocationState, tool, toolUse }))
    await observer.observe(
      new AfterToolCallEvent({
        agent,
        invocationState,
        tool,
        toolUse,
        result: new ToolResultBlock({
          toolUseId: 'call-error',
          status: 'error',
          content: [],
          error: new Error('failed using secret-token'),
        }),
      }),
    )

    expect(records[1]).toEqual({
      type: 'tool.output',
      toolCallId: 'call-error',
      toolName: 'shell',
      status: 'failed',
      payload: { text: '{"content":[],"error":"failed using [REDACTED]"}', truncated: false },
    })
  })

  it('bounds large tool input and output after redaction', async () => {
    const records: AuditRecordInput[] = []
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: ['secret-token'],
      emit: () => Promise.resolve(),
      audit: (record) => {
        records.push(record)
        return Promise.resolve()
      },
    })
    const tool = { name: 'shell' } as Tool
    const toolUse = {
      name: 'shell',
      toolUseId: 'call-large',
      input: { command: `secret-token${'🙂'.repeat(20_000)}` },
    }
    await observer.observe(new BeforeToolCallEvent({ agent, invocationState, tool, toolUse }))
    await observer.observe(
      new AfterToolCallEvent({
        agent,
        invocationState,
        tool,
        toolUse,
        result: new ToolResultBlock({
          toolUseId: 'call-large',
          status: 'success',
          content: [new TextBlock(`secret-token${'🙂'.repeat(20_000)}`)],
        }),
      }),
    )

    expect(records).toHaveLength(2)
    for (const record of records) {
      expect(record.payload.truncated).toBe(true)
      expect(record.payload.text).toContain('[REDACTED]')
      expect(record.payload.text).not.toContain('secret-token')
      expect(Buffer.byteLength(record.payload.text, 'utf8')).toBeLessThanOrEqual(MAX_DETAIL_BYTES)
      expect(record.payload.text).not.toContain('\ufffd')
    }
  })

  it('propagates audit output failures from the tool event', async () => {
    const failure = new AuditOutputError(new Error('broken audit pipe'))
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: [],
      emit: () => Promise.resolve(),
      audit: () => Promise.reject(failure),
    })
    const tool = { name: 'read' } as Tool
    const toolUse = { name: 'read', toolUseId: 'call-1', input: {} }

    await expect(
      observer.observe(new BeforeToolCallEvent({ agent, invocationState, tool, toolUse })),
    ).rejects.toBe(failure)
  })

  it('does not present a hook-cancelled tool as executed', async () => {
    const emit = vi.fn(() => Promise.resolve())
    const records: AuditRecordInput[] = []
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: [],
      emit,
      audit: (record) => {
        records.push(record)
        return Promise.resolve()
      },
    })
    const tool = { name: 'write' } as Tool
    const toolUse = { name: 'write', toolUseId: 'cancelled-call', input: {} }
    const before = new BeforeToolCallEvent({ agent, invocationState, tool, toolUse })
    before.cancel = 'already accepted'
    await observer.observe(before)
    await observer.observe(
      new AfterToolCallEvent({
        agent,
        invocationState,
        tool,
        toolUse,
        result: new ToolResultBlock({
          toolUseId: toolUse.toolUseId,
          status: 'error',
          content: [new TextBlock('already accepted')],
        }),
      }),
    )
    observer.assertComplete()
    expect(emit).not.toHaveBeenCalled()
    expect(records).toEqual([])
  })

  it('rejects events from another invocation and duplicate completed messages', async () => {
    const observer = createAgentEventObserver({
      invocationState,
      secretValues: [],
      emit: () => Promise.resolve(),
      audit: () => Promise.resolve(),
    })
    const message = new Message({ role: 'assistant', content: [new TextBlock('done')] })
    await expect(
      observer.observe(new ModelMessageEvent({ agent, invocationState: {}, message, stopReason: 'endTurn' })),
    ).rejects.toMatchObject({ code: 'OUTPUT_FAILED' })
    await observer.observe(new ModelMessageEvent({ agent, invocationState, message, stopReason: 'endTurn' }))
    await expect(
      observer.observe(new ModelMessageEvent({ agent, invocationState, message, stopReason: 'endTurn' })),
    ).rejects.toMatchObject({ code: 'OUTPUT_FAILED' })
  })

  it('redacts assistant text before native session persistence', () => {
    const target = new Agent({
      messages: [
        new Message({ role: 'user', content: [new TextBlock('keep secret-token in user input')] }),
        new Message({ role: 'assistant', content: [new TextBlock('echo secret-token')] }),
      ],
      printer: false,
    })
    redactAgentMessages(target, ['secret-token'])
    expect(JSON.stringify(target.messages[0])).toContain('secret-token')
    expect(JSON.stringify(target.messages[1])).toContain('[REDACTED]')
    expect(JSON.stringify(target.messages[1])).not.toContain('secret-token')
  })
})
