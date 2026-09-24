import { mkdtemp, readFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'

import { Agent, Model, type BaseModelConfig, type ModelStreamEvent } from '@strands-agents/sdk'
import { describe, expect, it, vi } from 'vitest'

import type { RunOutcome } from '../src/io.js'
import type { RunRequest } from '../src/protocol/request.js'
import { executeRun } from '../src/runner.js'
import type { SubmissionResult } from '../src/submission.js'
import { freshRequest } from './fixtures.js'

class TextModel extends Model<BaseModelConfig> {
  private config: BaseModelConfig = { modelId: 'runner-test' }

  updateConfig(config: BaseModelConfig): void {
    this.config = { ...this.config, ...config }
  }

  getConfig(): BaseModelConfig {
    return this.config
  }

  async *stream(): AsyncGenerator<ModelStreamEvent> {
    await Promise.resolve()
    yield { type: 'modelMessageStartEvent', role: 'assistant' }
    yield { type: 'modelContentBlockStartEvent' }
    yield { type: 'modelContentBlockDeltaEvent', delta: { type: 'textDelta', text: 'Finished.' } }
    yield { type: 'modelContentBlockStopEvent' }
    yield { type: 'modelMessageStopEvent', stopReason: 'endTurn' }
    yield { type: 'modelMetadataEvent', usage: { inputTokens: 1, outputTokens: 1, totalTokens: 2 } }
  }
}

async function runWithSubmission(submission: SubmissionResult) {
  const root = await mkdtemp(path.join(tmpdir(), 'axernel-runner-'))
  const request: RunRequest = {
    ...freshRequest,
    sessionDirectory: path.join(root, 'sessions'),
    workingDirectory: root,
    artifacts: { directory: path.join(root, 'artifacts'), requirements: [] },
  }
  const events: object[] = []
  const close = vi.fn(() => Promise.resolve([]))
  const outcome = await executeRun(
    request,
    {
      signal: new AbortController().signal,
      emit: (event) => {
        events.push(event)
        return Promise.resolve()
      },
      audit: () => Promise.resolve(),
    },
    {
      changeDirectory: () => undefined,
      createAgent: (_request, session) => {
        const agent = new Agent({
          id: session.agentId,
          model: new TextModel(),
          sessionManager: session.sessionManager,
          storage: session.storage,
          printer: false,
          retryStrategy: null,
        })
        return Promise.resolve({
          agent,
          submissionTool: { name: 'submission_submit_response' } as never,
          submissionResult: () => submission,
          close,
        })
      },
    },
  )
  return { root, request, events, outcome, close }
}

describe('integrated runner lifecycle', () => {
  it('fails initialization when a declared tool secret is unavailable', async () => {
    const outcome = await executeRun(
      { ...freshRequest, secretEnvironmentVariables: ['GH_TOKEN'] },
      {
        signal: new AbortController().signal,
        emit: () => Promise.resolve(),
        audit: () => Promise.resolve(),
      },
      { environment: {} },
    )

    expect(outcome).toEqual({
      status: 'failed',
      sessionId: null,
      error: { code: 'INITIALIZATION_FAILED', message: 'The runner could not initialize the agent.' },
    })
  })

  it('emits lifecycle and completed message events, saves, then reports accepted outcome', async () => {
    const result = await runWithSubmission({ status: 'accepted', outcome: 'result', attempt: 1 })
    const ready = result.events[0] as { sessionId: string }
    expect(result.events.map((event) => (event as { type: string }).type)).toEqual([
      'session.ready',
      'execution.started',
      'assistant.message',
    ])
    expect(result.outcome).toEqual({ status: 'completed', sessionId: ready.sessionId })
    expect(result.close).toHaveBeenCalledOnce()
    const manifest = JSON.parse(
      await readFile(path.join(result.request.sessionDirectory, ready.sessionId, 'manifest.json'), 'utf8'),
    ) as { state: string }
    expect(manifest.state).toBe('completed')
  })

  it.each([
    [{ status: 'accepted', outcome: 'needs_input', attempt: 1 }, 'needs_input'],
    [{ status: 'accepted', outcome: 'unable_to_complete', attempt: 1 }, 'unable_to_complete'],
  ] as const)('maps accepted %s submission to its terminal status', async (submission, status) => {
    const result = await runWithSubmission(submission)
    expect(result.outcome.status).toBe(status)
  })

  it.each([
    [{ status: 'missing' }, 'SUBMISSION_MISSING'],
    [{ status: 'rejected', attempt: 20, attemptsRemaining: 0 }, 'SUBMISSION_REJECTED'],
    [{ status: 'unavailable' }, 'SUBMISSION_UNAVAILABLE'],
  ] as const)('fails safely for submission state %s', async (submission, code) => {
    const result = await runWithSubmission(submission)
    expect(result.outcome).toMatchObject({ status: 'failed', error: { code } })
  })

  it('gives cancellation precedence before session finalization', async () => {
    const root = await mkdtemp(path.join(tmpdir(), 'axernel-runner-cancel-'))
    const request: RunRequest = {
      ...freshRequest,
      sessionDirectory: path.join(root, 'sessions'),
      workingDirectory: root,
      artifacts: { directory: path.join(root, 'artifacts'), requirements: [] },
    }
    const controller = new AbortController()
    const outcome: RunOutcome = await executeRun(
      request,
      {
        signal: controller.signal,
        emit: (event) => {
          if (event.type === 'execution.started') controller.abort()
          return Promise.resolve()
        },
        audit: () => Promise.resolve(),
      },
      {
        changeDirectory: () => undefined,
        createAgent: (_request, session) =>
          Promise.resolve({
            agent: new Agent({
              id: session.agentId,
              model: new TextModel(),
              sessionManager: session.sessionManager,
              storage: session.storage,
              printer: false,
            }),
            submissionTool: { name: 'submission_submit_response' } as never,
            submissionResult: () => ({ status: 'accepted', outcome: 'result', attempt: 1 }),
            close: () => Promise.resolve([]),
          }),
      },
    )
    expect(outcome).toMatchObject({ status: 'cancelled' })
  })
})
