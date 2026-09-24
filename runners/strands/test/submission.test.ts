import {
  Agent,
  Model,
  TextBlock,
  Tool,
  ToolResultBlock,
  ToolStreamEvent,
  type BaseModelConfig,
  type ModelStreamEvent,
  type ToolContext,
  type ToolSpec,
  type ToolStreamGenerator,
} from '@strands-agents/sdk'
import { describe, expect, it } from 'vitest'

import { installSubmissionHooks, parseSubmissionFeedback } from '../src/submission.js'

const acceptedFeedback = {
  accepted: true,
  attempt: 2,
  maxAttempts: 20,
  attemptsRemaining: 18,
  guidance: 'Response accepted.',
}

describe('submission feedback', () => {
  it('parses accepted and rejected feedback with their exact attempt accounting', () => {
    expect(parseSubmissionFeedback(JSON.stringify(acceptedFeedback), 'success')).toMatchObject({
      accepted: true,
      attempt: 2,
    })
    expect(
      parseSubmissionFeedback(
        JSON.stringify({
          accepted: false,
          attempt: 20,
          maxAttempts: 20,
          attemptsRemaining: 0,
          errors: ['artifact missing'],
          guidance: 'Do not retry.',
        }),
        'error',
      ),
    ).toMatchObject({ accepted: false, attemptsRemaining: 0 })
  })

  it('rejects malformed feedback and MCP status disagreement', () => {
    expect(() => parseSubmissionFeedback('{', 'error')).toThrow('invalid')
    expect(() => parseSubmissionFeedback(JSON.stringify(acceptedFeedback), 'error')).toThrow(
      'status disagrees',
    )
  })
})

type Reply =
  | { readonly kind: 'text'; readonly text: string }
  | {
      readonly kind: 'tools'
      readonly calls: readonly {
        readonly name: string
        readonly id: string
        readonly input: Readonly<Record<string, string>>
      }[]
    }

class ScriptedModel extends Model<BaseModelConfig> {
  private config: BaseModelConfig = { modelId: 'submission-test' }
  private call = 0

  constructor(private readonly replies: readonly Reply[]) {
    super()
  }

  updateConfig(config: BaseModelConfig): void {
    this.config = { ...this.config, ...config }
  }

  getConfig(): BaseModelConfig {
    return this.config
  }

  async *stream(): AsyncGenerator<ModelStreamEvent> {
    await Promise.resolve()
    const reply = this.replies[this.call]
    this.call += 1
    if (reply === undefined) throw new Error('Script exhausted')
    yield { type: 'modelMessageStartEvent', role: 'assistant' }
    if (reply.kind === 'text') {
      yield { type: 'modelContentBlockStartEvent' }
      yield { type: 'modelContentBlockDeltaEvent', delta: { type: 'textDelta', text: reply.text } }
      yield { type: 'modelContentBlockStopEvent' }
      yield { type: 'modelMessageStopEvent', stopReason: 'endTurn' }
    } else {
      for (const call of reply.calls) {
        yield {
          type: 'modelContentBlockStartEvent',
          start: { type: 'toolUseStart', name: call.name, toolUseId: call.id },
        }
        yield {
          type: 'modelContentBlockDeltaEvent',
          delta: { type: 'toolUseInputDelta', input: JSON.stringify(call.input) },
        }
        yield { type: 'modelContentBlockStopEvent' }
      }
      yield { type: 'modelMessageStopEvent', stopReason: 'toolUse' }
    }
    yield { type: 'modelMetadataEvent', usage: { inputTokens: 1, outputTokens: 1, totalTokens: 2 } }
  }
}

class FeedbackTool extends Tool {
  readonly name = 'submission_submit_response'
  readonly description = 'Submit response'
  readonly toolSpec: ToolSpec = {
    name: this.name,
    description: this.description,
    inputSchema: { type: 'object' },
  }
  calls = 0

  constructor(
    private readonly replies: readonly { readonly status: 'success' | 'error'; readonly body: string }[],
  ) {
    super()
  }

  async *stream(context: ToolContext): ToolStreamGenerator {
    await Promise.resolve()
    if (context.cancelSignal.aborted) yield new ToolStreamEvent({ data: 'cancelled' })
    const reply = this.replies[this.calls]
    this.calls += 1
    if (reply === undefined) throw new Error('Tool script exhausted')
    return new ToolResultBlock({
      toolUseId: context.toolUse.toolUseId,
      status: reply.status,
      content: [new TextBlock(reply.body)],
    })
  }
}

class CountingTool extends Tool {
  readonly name = 'side_effect'
  readonly description = 'Records execution'
  readonly toolSpec: ToolSpec = {
    name: this.name,
    description: this.description,
    inputSchema: { type: 'object' },
  }
  calls = 0

  async *stream(context: ToolContext): ToolStreamGenerator {
    await Promise.resolve()
    if (context.cancelSignal.aborted) yield new ToolStreamEvent({ data: 'cancelled' })
    this.calls += 1
    return new ToolResultBlock({
      toolUseId: context.toolUse.toolUseId,
      status: 'success',
      content: [new TextBlock('executed')],
    })
  }
}

describe('submission hooks with the real SDK loop', () => {
  it('keeps a rejected attempt in the same invocation and ends after acceptance', async () => {
    const submission = new FeedbackTool([
      {
        status: 'error',
        body: JSON.stringify({
          accepted: false,
          attempt: 1,
          maxAttempts: 20,
          attemptsRemaining: 19,
          errors: ['artifact missing'],
          guidance: 'Repair and retry.',
        }),
      },
      { status: 'success', body: JSON.stringify(acceptedFeedback) },
    ])
    const model = new ScriptedModel([
      { kind: 'tools', calls: [{ name: submission.name, id: 'submit-1', input: { kind: 'result' } }] },
      { kind: 'tools', calls: [{ name: submission.name, id: 'submit-2', input: { kind: 'result' } }] },
    ])
    const agent = new Agent({
      model,
      tools: [submission],
      toolExecutor: 'sequential',
      printer: false,
      retryStrategy: null,
    })
    const monitor = installSubmissionHooks(agent, submission)

    const result = await agent.invoke('do the work', { limits: { turns: 4 } })

    expect(result.stopReason).toBe('endTurn')
    expect(submission.calls).toBe(2)
    expect(monitor.result()).toEqual({ status: 'accepted', outcome: 'result', attempt: 2 })
  })

  it('blocks later task tools from the same sequential batch after acceptance', async () => {
    const submission = new FeedbackTool([
      { status: 'success', body: JSON.stringify({ ...acceptedFeedback, attempt: 1, attemptsRemaining: 19 }) },
    ])
    const sideEffect = new CountingTool()
    const model = new ScriptedModel([
      {
        kind: 'tools',
        calls: [
          { name: submission.name, id: 'submit', input: { kind: 'needs_input' } },
          { name: submission.name, id: 'submit-again', input: { kind: 'result' } },
          { name: sideEffect.name, id: 'side-effect', input: {} },
        ],
      },
    ])
    const agent = new Agent({
      model,
      tools: [submission, sideEffect],
      toolExecutor: 'sequential',
      printer: false,
      retryStrategy: null,
    })
    const monitor = installSubmissionHooks(agent, submission)

    await agent.invoke('do the work', { limits: { turns: 2 } })

    expect(submission.calls).toBe(1)
    expect(sideEffect.calls).toBe(0)
    expect(monitor.result()).toMatchObject({ status: 'accepted', outcome: 'needs_input' })
  })
})
