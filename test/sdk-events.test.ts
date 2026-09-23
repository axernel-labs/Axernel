import {
  Agent,
  Message,
  ModelMessageEvent,
  ModelStreamUpdateEvent,
  TextBlock,
  ToolResultBlock,
  BeforeToolCallEvent,
  AfterToolCallEvent,
  type Tool,
} from '@strands-agents/sdk'
import { describe, expect, it, vi } from 'vitest'

import { createAgentEventObserver, redactAgentMessages } from '../src/events.js'

const agent = new Agent({ printer: false })
const invocationState = {}

describe('SDK event observation', () => {
  it('suppresses deltas and emits one redacted completed assistant message', async () => {
    const emit = vi.fn(() => Promise.resolve())
    const observer = createAgentEventObserver({
      invocationState,
      credentialValues: ['secret-token'],
      emit,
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
    const observer = createAgentEventObserver({ invocationState, credentialValues: [], emit })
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

  it('does not present a hook-cancelled tool as executed', async () => {
    const emit = vi.fn(() => Promise.resolve())
    const observer = createAgentEventObserver({ invocationState, credentialValues: [], emit })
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
  })

  it('rejects events from another invocation and duplicate completed messages', async () => {
    const observer = createAgentEventObserver({
      invocationState,
      credentialValues: [],
      emit: () => Promise.resolve(),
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
