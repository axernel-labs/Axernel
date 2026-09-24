import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'

import {
  Agent,
  Model,
  tool,
  type BaseModelConfig,
  type Message,
  type ModelStreamEvent,
} from '@strands-agents/sdk'
import { afterEach, describe, expect, it } from 'vitest'
import { z } from 'zod'

import { buildHarnessOptions } from '../src/agent-config.js'
import { prepareSession } from '../src/session.js'
import { freshRequest } from './fixtures.js'

const temporaryDirectories: string[] = []

afterEach(async () => {
  await Promise.all(
    temporaryDirectories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })),
  )
})

class RepeatedToolModel extends Model<BaseModelConfig> {
  readonly inputs: string[] = []
  private config: BaseModelConfig = { modelId: 'step-budget-test' }

  updateConfig(config: BaseModelConfig): void {
    this.config = { ...this.config, ...config }
  }

  getConfig(): BaseModelConfig {
    return this.config
  }

  async *stream(messages: Message[]): AsyncGenerator<ModelStreamEvent> {
    await Promise.resolve()
    this.inputs.push(JSON.stringify(messages))
    const call = this.inputs.length
    yield { type: 'modelMessageStartEvent', role: 'assistant' }
    yield {
      type: 'modelContentBlockStartEvent',
      ...(call < 5
        ? { start: { type: 'toolUseStart', name: 'continue_task', toolUseId: `call-${call}` } }
        : {}),
    }
    yield {
      type: 'modelContentBlockDeltaEvent',
      delta: call < 5 ? { type: 'toolUseInputDelta', input: '{}' } : { type: 'textDelta', text: 'Done.' },
    }
    yield { type: 'modelContentBlockStopEvent' }
    yield { type: 'modelMessageStopEvent', stopReason: call < 5 ? 'toolUse' : 'endTurn' }
    yield { type: 'modelMetadataEvent', usage: { inputTokens: 1, outputTokens: 1, totalTokens: 2 } }
  }
}

describe('step budget context', () => {
  it('warns on the last three model calls without saving the warning in conversation history', async () => {
    const root = await mkdtemp(path.join(tmpdir(), 'axernel-step-budget-'))
    temporaryDirectories.push(root)
    const request = {
      ...freshRequest,
      sessionDirectory: path.join(root, 'sessions'),
      workingDirectory: root,
      limits: { maxSteps: 5 },
    }
    const session = await prepareSession(request)
    const model = new RepeatedToolModel()
    const options = buildHarnessOptions(request, model, [], session)
    const agent = new Agent({
      id: session.agentId,
      model,
      plugins: options.plugins ?? [],
      tools: [
        tool({
          name: 'continue_task',
          description: 'Continue the task.',
          inputSchema: z.strictObject({}),
          callback: () => 'continued',
        }),
      ],
      contextManager: false,
      printer: false,
      retryStrategy: null,
    })

    const result = await agent.invoke('Do the task.', { limits: { turns: request.limits.maxSteps } })

    expect(result.stopReason).toBe('endTurn')
    expect(model.inputs).toHaveLength(5)
    expect(model.inputs.slice(0, 2).every((input) => !input.includes('turns remain'))).toBe(true)
    expect(model.inputs[2]).toContain('3 turns remain')
    expect(model.inputs[3]).toContain('2 turns remain')
    expect(model.inputs[4]).toContain('1 turn remains')
    expect(JSON.stringify(agent.messages)).not.toContain('turns remain')
  })
})
