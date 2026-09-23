import {
  Message,
  TextBlock,
  type Agent,
  type AgentStreamEvent,
  type ContentBlock,
  type InvocationState,
} from '@strands-agents/sdk'

import type { ProgressEventInput } from './io.js'
import { MAX_DETAIL_BYTES } from './protocol/values.js'

export class EventObservationError extends Error {
  readonly code = 'OUTPUT_FAILED' as const

  constructor(message: string) {
    super(message)
    this.name = 'EventObservationError'
  }
}

function redact(text: string, credentialValues: readonly string[]): string {
  return credentialValues.reduce(
    (result, value) => (value.length === 0 ? result : result.split(value).join('[REDACTED]')),
    text,
  )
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

type ObserverOptions = {
  readonly invocationState: InvocationState
  readonly credentialValues: readonly string[]
  readonly emit: (event: ProgressEventInput) => Promise<void>
}

export function createAgentEventObserver(options: ObserverOptions) {
  const messageIds = new Set<string>()
  const activeTools = new Map<string, string>()
  const cancelledTools = new Map<string, string>()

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
        const bounded = truncateUtf8(redact(complete, options.credentialValues), MAX_DETAIL_BYTES)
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

export function redactAgentMessages(
  agent: Pick<Agent, 'messages'>,
  credentialValues: readonly string[],
): void {
  agent.messages = agent.messages.map((message) => {
    if (message.role !== 'assistant') return message
    let changed = false
    const content = message.content.map((block) => {
      if (block.type !== 'textBlock') return block
      const safe = redact(block.text, credentialValues)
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
