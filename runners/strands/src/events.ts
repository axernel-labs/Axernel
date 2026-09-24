import {
  Message,
  TextBlock,
  type Agent,
  type AgentStreamEvent,
  type ContentBlock,
  type InvocationState,
  type ToolResultContent,
} from '@strands-agents/sdk'

import type { AuditRecordInput } from './audit.js'
import type { ProgressEventInput } from './io.js'
import { MAX_DETAIL_BYTES, type JsonValue } from './protocol/values.js'
import { createSecretRedactor } from './redaction.js'

export class EventObservationError extends Error {
  readonly code = 'OUTPUT_FAILED' as const

  constructor(message: string) {
    super(message)
    this.name = 'EventObservationError'
  }
}

function truncateUtf8(
  text: string,
  maxBytes: number,
): { readonly text: string; readonly truncated: boolean } {
  const encoded = Buffer.from(text, 'utf8')
  if (encoded.byteLength <= maxBytes) return { text, truncated: false }
  let end = maxBytes
  while (end > 0) {
    try {
      return {
        text: new TextDecoder('utf-8', { fatal: true }).decode(encoded.subarray(0, end)),
        truncated: true,
      }
    } catch {
      end -= 1
    }
  }
  return { text: '', truncated: true }
}

function assistantText(content: readonly ContentBlock[]): string {
  return content
    .filter((block): block is TextBlock => block.type === 'textBlock')
    .map((block) => block.text)
    .join('')
}

function resultContent(block: ToolResultContent): JsonValue {
  switch (block.type) {
    case 'textBlock':
      return { type: 'text', text: block.text }
    case 'jsonBlock':
      return { type: 'json', value: block.json }
    case 'imageBlock':
    case 'videoBlock':
      return {
        type: block.type === 'imageBlock' ? 'image' : 'video',
        format: block.format,
        source: block.source.type,
        ...('bytes' in block.source ? { byteLength: block.source.bytes.byteLength } : {}),
      }
    case 'documentBlock':
      return {
        type: 'document',
        name: block.name,
        format: block.format,
        source: block.source.type,
        ...('bytes' in block.source ? { byteLength: block.source.bytes.byteLength } : {}),
      }
  }
}

type ObserverOptions = {
  readonly invocationState: InvocationState
  readonly secretValues: readonly string[]
  readonly emit: (event: ProgressEventInput) => Promise<void>
  readonly audit: (record: AuditRecordInput) => Promise<void>
}

export function createAgentEventObserver(options: ObserverOptions) {
  const redact = createSecretRedactor(options.secretValues)
  const messageIds = new Set<string>()
  const activeTools = new Map<string, string>()
  const cancelledTools = new Map<string, string>()
  const auditPayload = (value: JsonValue) =>
    truncateUtf8(JSON.stringify(redact.json(value)), MAX_DETAIL_BYTES)

  async function observe(event: AgentStreamEvent): Promise<void> {
    if (event.invocationState !== options.invocationState)
      throw new EventObservationError('Observed an event from another invocation')

    switch (event.type) {
      case 'modelMessageEvent': {
        if (messageIds.has(event.message.trackingId))
          throw new EventObservationError('Observed a completed assistant message more than once')
        messageIds.add(event.message.trackingId)
        if (event.message.role !== 'assistant') return
        const complete = assistantText(event.message.content)
        if (complete.length === 0) return
        const bounded = truncateUtf8(redact.text(complete), MAX_DETAIL_BYTES)
        await options.emit({ type: 'assistant.message', ...bounded })
        return
      }
      case 'beforeToolCallEvent':
        if (event.cancel !== false) {
          cancelledTools.set(event.toolUse.toolUseId, event.toolUse.name)
          return
        }
        if (activeTools.has(event.toolUse.toolUseId))
          throw new EventObservationError('Observed a tool start more than once')
        activeTools.set(event.toolUse.toolUseId, event.toolUse.name)
        await options.emit({
          type: 'tool.started',
          toolCallId: event.toolUse.toolUseId,
          toolName: event.toolUse.name,
        })
        await options.audit({
          type: 'tool.input',
          toolCallId: event.toolUse.toolUseId,
          toolName: event.toolUse.name,
          payload: auditPayload(event.toolUse.input),
        })
        return
      case 'afterToolCallEvent': {
        const cancelledName = cancelledTools.get(event.toolUse.toolUseId)
        if (cancelledName !== undefined) {
          if (cancelledName !== event.toolUse.name)
            throw new EventObservationError('Observed a mismatched cancelled tool completion')
          cancelledTools.delete(event.toolUse.toolUseId)
          return
        }
        const name = activeTools.get(event.toolUse.toolUseId)
        if (name === undefined || name !== event.toolUse.name)
          throw new EventObservationError('Observed an unmatched tool completion')
        activeTools.delete(event.toolUse.toolUseId)
        await options.emit({
          type: 'tool.completed',
          toolCallId: event.toolUse.toolUseId,
          toolName: event.toolUse.name,
          status: event.result.status === 'success' ? 'succeeded' : 'failed',
        })
        await options.audit({
          type: 'tool.output',
          toolCallId: event.toolUse.toolUseId,
          toolName: event.toolUse.name,
          status: event.result.status === 'success' ? 'succeeded' : 'failed',
          payload: auditPayload({
            content: event.result.content.map(resultContent),
            ...(event.result.error === undefined ? {} : { error: event.result.error.message }),
          }),
        })
        return
      }
      case 'modelStreamUpdateEvent':
      case 'contentBlockEvent':
      case 'toolStreamUpdateEvent':
      case 'toolResultEvent':
      case 'beforeInvocationEvent':
      case 'afterInvocationEvent':
      case 'beforeModelCallEvent':
      case 'afterModelCallEvent':
      case 'beforeToolsEvent':
      case 'afterToolsEvent':
      case 'messageAddedEvent':
      case 'interruptEvent':
      case 'agentResultEvent':
        return
    }
  }

  function assertComplete(): void {
    if (activeTools.size > 0 || cancelledTools.size > 0)
      throw new EventObservationError('A tool completion observation is missing')
  }

  return { observe, assertComplete }
}

export function redactAgentMessages(agent: Pick<Agent, 'messages'>, secretValues: readonly string[]): void {
  const redact = createSecretRedactor(secretValues)
  agent.messages = agent.messages.map((message) => {
    if (message.role !== 'assistant') return message
    let changed = false
    const content = message.content.map((block) => {
      if (block.type !== 'textBlock') return block
      const safe = redact.text(block.text)
      if (safe === block.text) return block
      changed = true
      return new TextBlock(safe)
    })
    if (!changed) return message
    return new Message({
      role: message.role,
      content,
      trackingId: message.trackingId,
      ...(message.metadata === undefined ? {} : { metadata: message.metadata }),
    })
  })
}
